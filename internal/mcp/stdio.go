package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"
)

// closeGracePeriod is how long Close waits for the child process to exit on
// its own (after closing stdin) before force-killing its process group.
const closeGracePeriod = 500 * time.Millisecond

// Ensure we use context
var _ = context.Background

// StdioClient communicates with an MCP server over stdio.
type StdioClient struct {
	name    string
	command string
	args    []string

	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader

	mu                 sync.Mutex
	nextID             int
	pending            map[int]chan *Response
	samplingHandler    SamplingHandler
	elicitationHandler ElicitationHandler

	// closeOnce guards the body of Close so it runs at most once even if
	// called concurrently -- e.g. a deferred shutdown and a signal handler
	// racing to close the same client. Without it, two goroutines could
	// both reach cmd.Wait() below: exec.Cmd documents that as not safe to
	// call more than once (concurrently or otherwise), and it mutates
	// cmd.ProcessState, which the "did it exit on its own" select also
	// reads.
	closeOnce sync.Once
	closeErr  error
}

// NewStdioClient creates a new stdio-based MCP client.
func NewStdioClient(name, command string, args []string) *StdioClient {
	return &StdioClient{
		name:    name,
		command: command,
		args:    args,
		nextID:  1,
		pending: make(map[int]chan *Response),
	}
}

// Name returns the server name.
func (c *StdioClient) Name() string {
	return c.name
}

// Initialize performs the MCP handshake over stdio.
//
// This method does not hold c.mu across the handshake: sendRequest/
// sendNotification take the lock themselves (only to protect nextID and the
// pending-request map), and sync.Mutex is not reentrant, so holding it here
// for the whole call would deadlock on the first request. There is exactly
// one Initialize per client today, and it never runs concurrently with any
// other method (the only caller, connectOne in client.go, calls it once per
// client before handing the client to anyone else) -- but that invariant is
// easy to break in future wiring, so the process/pipe fields (cmd, stdin,
// stdout) are built in locals first and only published onto c under c.mu
// once, right before readLoop starts. That gives Close (which reads them
// under c.mu) a real happens-before edge instead of relying on the
// informal single-caller invariant holding forever.
func (c *StdioClient) Initialize(ctx context.Context) error {
	// Start the process
	cmd := exec.CommandContext(ctx, c.command, c.args...)
	cmd.Stderr = nil // Discard stderr for now
	setProcAttrs(cmd)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("creating stdin pipe: %w", err)
	}

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("creating stdout pipe: %w", err)
	}
	stdout := bufio.NewReader(stdoutPipe)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting process: %w", err)
	}

	// Publish the setup fields under the lock before anything that reads
	// them under c.mu (Close) or in a separate goroutine (readLoop) can
	// observe them.
	c.mu.Lock()
	c.cmd = cmd
	c.stdin = stdin
	c.stdout = stdout
	c.mu.Unlock()

	// Start response reader goroutine
	go c.readLoop()

	// Send initialize request
	c.mu.Lock()
	initReq := InitializeRequest(c.nextID)
	c.nextID++
	c.mu.Unlock()

	resp, err := c.sendRequest(ctx, initReq)
	if err != nil {
		_ = c.Close()
		return fmt.Errorf("initialize: %w", err)
	}

	if resp.Error != nil {
		_ = c.Close()
		return fmt.Errorf("initialize error: %s", resp.Error.Message)
	}

	// Send initialized notification
	notif := InitializedNotification()
	if err := c.sendNotification(notif); err != nil {
		_ = c.Close()
		return fmt.Errorf("sending initialized: %w", err)
	}

	return nil
}

// ListTools returns available tools from the server.
func (c *StdioClient) ListTools(ctx context.Context) ([]Tool, error) {
	c.mu.Lock()
	req := ToolsListRequest(c.nextID)
	c.nextID++
	c.mu.Unlock()

	resp, err := c.sendRequest(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("tools/list: %w", err)
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("tools/list error: %s", resp.Error.Message)
	}

	var result ToolListResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("parsing tools/list result: %w", err)
	}

	return result.Tools, nil
}

// CallTool invokes a tool on the server.
func (c *StdioClient) CallTool(ctx context.Context, name string, arguments json.RawMessage) (*CallToolResult, error) {
	c.mu.Lock()
	req := ToolsCallRequest(c.nextID, CallToolParams{
		Name:      name,
		Arguments: arguments,
	})
	c.nextID++
	c.mu.Unlock()

	resp, err := c.sendRequest(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("tools/call: %w", err)
	}
	if resp == nil {
		// Defensive: sendRequest should never return (nil, nil), but don't
		// let a future regression there turn back into a nil dereference.
		return nil, fmt.Errorf("tools/call: no response from %q", c.name)
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("tools/call error: %s", resp.Error.Message)
	}

	var result CallToolResult
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("parsing tools/call result: %w", err)
	}

	return &result, nil
}

// SetSamplingHandler sets the handler for sampling/createMessage requests.
func (c *StdioClient) SetSamplingHandler(handler SamplingHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.samplingHandler = handler
}

// SetElicitationHandler sets the handler for elicitation/create requests.
func (c *StdioClient) SetElicitationHandler(handler ElicitationHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.elicitationHandler = handler
}

// Close shuts down the client. It closes stdin to ask the process to exit,
// waits up to closeGracePeriod for it to do so, and only then force-kills
// its process group (so an "npx"-style wrapper's real child dies too,
// instead of being orphaned). Either way it reaps the process, and wakes
// any in-flight sendRequest with an error rather than a nil response.
//
// The actual work runs inside closeOnce so a second (or concurrent) call
// is a no-op that returns the first call's result, rather than re-running
// cmd.Wait() -- see the closeOnce field comment for why that matters now
// that MCPToolRunner.Close closes clients concurrently instead of
// serially under its own lock.
func (c *StdioClient) Close() error {
	c.closeOnce.Do(func() { c.closeErr = c.doClose() })
	return c.closeErr
}

func (c *StdioClient) doClose() error {
	c.mu.Lock()
	stdin := c.stdin
	cmd := c.cmd
	c.mu.Unlock()

	// Close stdin to signal the process to exit
	if stdin != nil {
		stdin.Close()
	}

	// Wait for the process to exit, with a bounded grace period before we
	// force-kill it. This does not hold c.mu: sendRequest/readLoop only need
	// it briefly, and cmd.Wait() can take arbitrarily long.
	if cmd != nil && cmd.Process != nil {
		done := make(chan struct{})
		go func() {
			_ = cmd.Wait() // the exit status of a closed server does not matter
			close(done)
		}()

		select {
		case <-done:
			// Process exited on its own within the grace period.
		case <-time.After(closeGracePeriod):
			// Still running: kill its whole process group and reap it.
			killProcessGroup(cmd)
			<-done
		}
	}

	// Close all pending channels so any in-flight sendRequest wakes up
	// instead of blocking forever.
	c.mu.Lock()
	for id, ch := range c.pending {
		close(ch)
		delete(c.pending, id)
	}
	c.mu.Unlock()

	return nil
}

// sendRequest sends a JSON-RPC request and waits for the response.
func (c *StdioClient) sendRequest(ctx context.Context, req Request) (*Response, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')

	// Create pending channel
	ch := make(chan *Response, 1)
	c.mu.Lock()
	c.pending[req.ID] = ch
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.pending, req.ID)
		c.mu.Unlock()
	}()

	// Send request
	if _, err := c.stdin.Write(data); err != nil {
		return nil, fmt.Errorf("writing request: %w", err)
	}

	// Wait for response. If the client is closed while we're waiting, Close
	// closes ch: the receive then returns the zero value (nil, false)
	// instead of blocking forever, and we must not hand a nil *Response
	// back to a caller that dereferences it.
	select {
	case resp, ok := <-ch:
		if !ok || resp == nil {
			return nil, fmt.Errorf("mcp: connection to %q closed while waiting for response", c.name)
		}
		return resp, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// sendNotification sends a JSON-RPC notification (no response expected).
func (c *StdioClient) sendNotification(req Request) error {
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}
	data = append(data, '\n')

	if _, err := c.stdin.Write(data); err != nil {
		return fmt.Errorf("writing notification: %w", err)
	}

	return nil
}

// rawMessage is used to detect if a message is a request or response.
type rawMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	ID      int             `json:"id"`
	Params  json.RawMessage `json:"params"`
}

// readLoop reads responses from stdout and dispatches them.
func (c *StdioClient) readLoop() {
	for {
		line, err := c.stdout.ReadBytes('\n')
		if err != nil {
			// EOF or error, stop reading
			return
		}

		// First, try to detect if this is a request from the server
		var raw rawMessage
		if err := json.Unmarshal(line, &raw); err != nil {
			// Skip malformed messages
			continue
		}

		// Server requests have a method and typically ID=0 (or no ID)
		if raw.Method != "" && (raw.ID == 0 || raw.Method == "sampling/createMessage" || raw.Method == "elicitation/create") {
			var req Request
			if err := json.Unmarshal(line, &req); err == nil {
				c.handleServerRequest(req)
				continue
			}
		}

		// Otherwise, treat as a response
		var resp Response
		if err := json.Unmarshal(line, &resp); err != nil {
			continue
		}

		// Dispatch to pending request
		c.mu.Lock()
		if ch, ok := c.pending[resp.ID]; ok {
			ch <- &resp
		}
		c.mu.Unlock()
	}
}

// handleServerRequest processes requests from the server (sampling, elicitation).
func (c *StdioClient) handleServerRequest(req Request) {
	// Marshal params to raw JSON
	paramsJSON, err := json.Marshal(req.Params)
	if err != nil {
		return
	}

	switch req.Method {
	case "sampling/createMessage":
		c.mu.Lock()
		handler := c.samplingHandler
		c.mu.Unlock()

		if handler == nil {
			c.sendErrorResponse(req.ID, -32601, "sampling not supported")
			return
		}

		var samplingReq SamplingRequest
		if err := json.Unmarshal(paramsJSON, &samplingReq); err != nil {
			c.sendErrorResponse(req.ID, -32700, "parse error")
			return
		}

		// Call handler (blocking)
		ctx := context.Background()
		result, err := handler(ctx, c.name, &samplingReq)
		if err != nil {
			c.sendErrorResponse(req.ID, -32603, err.Error())
			return
		}

		c.sendResultResponse(req.ID, result)

	case "elicitation/create":
		c.mu.Lock()
		handler := c.elicitationHandler
		c.mu.Unlock()

		if handler == nil {
			c.sendErrorResponse(req.ID, -32601, "elicitation not supported")
			return
		}

		var elicitationReq ElicitationRequest
		if err := json.Unmarshal(paramsJSON, &elicitationReq); err != nil {
			c.sendErrorResponse(req.ID, -32700, "parse error")
			return
		}

		// Call handler (blocking)
		ctx := context.Background()
		result, err := handler(ctx, c.name, &elicitationReq)
		if err != nil {
			c.sendErrorResponse(req.ID, -32603, err.Error())
			return
		}

		c.sendResultResponse(req.ID, result)
	}
}

// sendErrorResponse sends a JSON-RPC error response.
func (c *StdioClient) sendErrorResponse(id int, code int, message string) {
	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &RPCError{Code: code, Message: message},
	}
	c.sendResponse(resp)
}

// sendResultResponse sends a JSON-RPC success response.
func (c *StdioClient) sendResultResponse(id int, result interface{}) {
	resultJSON, err := json.Marshal(result)
	if err != nil {
		c.sendErrorResponse(id, -32603, "failed to marshal result")
		return
	}

	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  resultJSON,
	}
	c.sendResponse(resp)
}

// sendResponse sends a JSON-RPC response.
func (c *StdioClient) sendResponse(resp Response) {
	data, err := json.Marshal(resp)
	if err != nil {
		return
	}
	data = append(data, '\n')

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stdin != nil {
		_, _ = c.stdin.Write(data)
	}
}
