# Changelog

All notable changes to this project are documented in this file.
The format is based on [Keep a Changelog](https://keepachangelog.com/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Changed
- A build from source now needs Go 1.27 or later, because `tls-client` 1.18.0 needs it (#868).

### Added
- Workflows: `mode: auto | semi` in `workflow.json` and `workflows.<name>.mode` in config. Auto remains the default. Semi pauses after `review` ACCEPT at the dedicated `human_review` state, with `accept`, `fix` and `decline` routes. Human fixes return directly to human review, preserve the `code` visit limit, and survive a restart through the existing run state. The `issue-to-merge` template includes the gate; existing workflow copies need the new state before enabling semi mode. `workflow validate` checks the effective mode and required routes (#219).
- Workflows: recovery of a failed human fix preserves its visit budget and human gate; the oracle cannot advance it to publishing before human accept. Shared worker limits observe saved human reviews created or completed through a standalone CLI process (#219).

### Fixed
- Lua tools: `print(...)` now sends output to the tool stream during loading and execution, keeping stdout clear in the TUI and in `tyci run` print mode (#756).

## [0.12.0] - 2026-10-29

### Added
- Daemon: the new command `tyci daemon` runs tyci without a chat. It starts `issue-to-merge` for an accepted issue of the lowest milestone, `fix-ci` for a red default branch (one run for each red SHA, a maximum of 3 runs between green CI runs), and the due cron jobs. The `daemon` section of `config.json` sets `enabled`, `poll_interval`, `workers`, `triggers` and `repos`. A run that stops at an ask state stays paused, and the daemon writes one issue comment. The daemon answers `status`, `runs.list` and `runs.get` on the unix socket `~/.tyci/daemon/daemon.sock` (#215).
- CLI: the new command `tyci workflow resume <run-id> <answer>` answers a paused run and waits until it ends or pauses again (#215).
- CLI: `tyci workflow status` asks the daemon over its socket when the daemon runs (#215).
- Forge: a GitLab adapter over the REST API v4 (`internal/forge/gitlab`). The `repos` key in `~/.tyci/config.json` selects it, for example `{"repos": {"group/project": {"forge": "gitlab", "url": "https://gitlab.example.com"}}}`. The token comes from `TYCI_GITLAB_TOKEN` or `GITLAB_TOKEN`. The adapter merges a merge request only when its pipeline passed, and it sends the head commit, so a moved head fails. `forge.repo` now also accepts a nested GitLab path such as `group/sub/project` (#216).
- Workflows: `issue-to-merge` and `dependency-bump` run on a GitLab project. `forge.repo` `"auto"` selects a GitLab project when the `origin` remote is on the host of a `repos` URL. On GitLab the check scripts call the hidden command `tyci forge` instead of `gh`, and the findings task creates GitLab issues. `fix-ci`, `milestone-close`, `rebalance` and `release` stay GitHub-only: on GitLab their first GitHub-only step fails and tells a human to do it by hand. A workflow copy in `.tyci/workflows/` from an older tyci still calls `gh`. To get the GitLab path, move or delete the copy, then run `tyci workflow init <name>` again (#216).
- MCP: the new command `tyci mcp serve` is an MCP server on stdin and stdout. It has two read-only tools: `tyci_runs_list` lists the running and paused runs, and `tyci_run_status` shows the saved state of one run. If the daemon runs, the tools ask it. If no daemon runs, the tools read the run files. Add it to Claude Code with `claude mcp add tyci -- tyci mcp serve` (#217).
- Chat: one session can run workflows in more than one repository. `repos.<owner/name>.path` in `~/.tyci/config.json` opens a local clone. The chat tools accept `owner/name#N` refs, and `workflow_start` accepts the argument `repo`. A bare `#N` is refused when more than one repository is open. A registry entry that does not open does not count. All repositories share one `orchestrator.workers` limit. Project-local hooks, Lua tools, the cron dir and MCP come only from the repository of the current directory (#218).
- Daemon: the daemon watches each `daemon.repos` entry that has `repos.<owner/name>.path`, not only the repository of `--dir`. An entry that does not open is logged and skipped. An explicit `forge.repo` applies only to the repository of `--dir`; each other repository polls its own forge repository (#218).

### Changed
- Workflows: `orchestrator.workers` now also limits `workflow_start`. A start while that number of runs is active is refused, and the error says how to wait for a run or stop one. The orchestrator keeps its issues and tries again later (#218).
- Workflows: run worktrees are in `~/.tyci/worktrees/<owner+name>/`, for example `crazy-goat+tyci-agent`. Existing runs keep their saved worktree (#218).
- Lua tools: `tool_promote` copies a tool only when the safety review answers exactly `SAFE`. An answer that has more text, also one that starts with `SAFE`, is refused (#815).
- Internal: `SubagentToolCreateGate` is renamed `SubagentRoleToolGate`. It checks the role-gated tools `tool_create` and `tool_promote` (#815).
- Docs: the README says that the planner rules for issues live only in its prompt, and that its `bash` tool is not sandboxed (#808).

### Deprecated
- CLI: the `--debug` flag has no effect and is hidden. It is still accepted, and it prints a deprecation notice. The debug log in `~/.tyci/debug/` is always on; use `--no-debug` to turn it off (#786).

### Removed
- Internal: the unused `debug` setting of the agent config and of the connector request is removed (#786).

### Fixed
- Workflows: the run dir is `~/.tyci/runs/<owner+name>/<run>`, so `acme/demo` and `other/demo` no longer share runs. tyci does not move old runs. It still reads a run in `~/.tyci/runs/<name>/` when its `repo` is the current repository, and a new run number starts above the old numbers (#846, #218).
- Lua tools: a refused `tool_promote` call returns a failure, not a success. The error gives the reason and says to ask the user (#815).
- Workflows: an unknown result of the `issue-to-merge` gate `check_done` no longer goes to the fixer. The run pauses at the new state `ask_check`, which the oracle never answers. A human answers `retry` to run the gate again, or `stop` to end the run. A copied workflow does not get the fix. To get it, move or delete `.tyci/workflows/issue-to-merge` in the project, then run `tyci workflow init issue-to-merge` again (#810).
- Lua tools: a paused run that starts again, also after a tyci restart, loads the tool files of its run folder again. A bad file is logged and skipped, and the run starts (#813).
- Lua tools: at start, tyci removes the session folders `tyci-session-*` of tyci processes that have exited. A folder without a PID, made by an older tyci, is removed after 24 hours (#813).
- Flow: a saved oracle answer no longer depends on the task or state name. A state with `"saves": true` saves its answer as `output.txt`, and the check gets its path in `TYCI_ANSWER`. The builtin `milestone-close` and `rebalance` templates set the flag, so a copied workflow with a renamed state still moves its findings or validates its split. A workflow with no `saves` flag keeps the task names `pick_critical`, `rebalance_split` and `plan` (#784).
- Transcripts: the `cwd` in the header of a subagent transcript is the working directory of its run, not the process directory (#791).

### Security
- Roles: a role job that is resumed keeps its tool policy and its worktree. Before, the chat tool `resume` and the agent view resumed it with no tool gate and no write root, so it could write outside its worktree (#791).
- Roles: a role with the permission `read-only` refuses every MCP tool, also when its `tools` list names it. The refusal applies to a direct call, to `tool()` in `lua` and to the tool schema. The plan steps and the read-only text runs get the same rule (#804).
- Memory: project notes in `.tyci/memory/` are written with mode `0600`, as role notes are, and a note that already exists with a looser mode is tightened on the next write. This repository's `.gitignore` ignores `.tyci/memory/`, so `git add -A` does not commit the notes. tyci does not write a `.gitignore` for other projects; add `/.tyci/memory/` to the `.gitignore` of a project that uses memory notes (#795).
- Roles: the write root of a `worktree-write` role limits only `write` and `edit`. `bash` runs in the worktree but is not sandboxed, so a command with an absolute path or `cd` can still change files outside it. The docs now say this, and a `worktree-write` run gets a system prompt line that names its worktree and this limit (#790).

## [0.11.0] - 2026-10-28

### Added
- Chat: `/plan [topic]` starts a planner job in its own worktree, with the builtin `planner` role. The job runs beside the other jobs and takes no worker slot. The planner stays open until tyci exits, and can be resumed in its worktree, from the agent view or the chat tool `resume`. At exit a turn that still runs is stopped first, then a clean worktree is removed, and a kept one is shown on the terminal (#799).
- Flow: `planner` is a builtin role with the permission `worktree-write` and network on. Its prompt tells it to read the code and the open issues, search for duplicates, create an issue only after the user says "create it", never set a milestone or the `accepted` label, and write files only in its own worktree (#798).
- Lua tools: the `tool_create` tool lets the main chat, and a workflow role whose `tools` list names it, create a Lua tool in the run or session folder. The tool lasts until that run or session ends (#213).
- Lua tools: the `tool_promote` tool copies a Lua tool made in this run or session to `.tyci/tools/<name>.lua` of the worktree, only when a read-only safety review answers `SAFE`. Otherwise nothing is copied and the chat asks the user. The copy is not committed (#213).
- Memory: a workflow role keeps one private note in `~/.tyci/memory/<repo>/<role>.md`. The role writes it with `memory(scope="role")`, and the note is loaded into the system prompt of that role only. The file is outside the repository (#211).
- Workflows: the `issue-to-merge` workflow assigns the issue to the account that runs it. The gate skips an issue that another account is assigned to, so two runs on two machines are unlikely to work on the same issue. A short check-then-assign window remains: two runs that start within seconds of each other can both assign the issue. The assignment stays after the run ends. A run of another account then skips the issue with no message. Release it with `gh issue edit <N> -R <repo> --remove-assignee <login>` (#753).
- Workflows: the `issue-to-merge` workflow asks for a plan before the code step of an issue with the label `risky`. An oracle reviews the plan. The run pauses at `ask_plan` after a doubt or three rejected plans, and a human answers `approve`, `replan` or `stop`. A copied workflow does not get the gate. To get it, move or delete `.tyci/workflows/issue-to-merge` in the project, then run `tyci workflow init issue-to-merge` again (#214).
- Workflows: the `issue-to-merge` workflow pauses at the new state `ask_protected` when the pull request changes protected paths (`.github/`, `.tyci/`, `internal/flow/checks/`). A human answers `approve` to merge the pull request through the run, or `stop` to end the run. The oracle never answers this pause, and it cannot send the run to the approved merge (#753).

### Changed
- Chat: `plan` is a reserved workflow name, like the other builtin commands. A workflow named `plan` cannot start with `/plan` (#799).
- Workflows: the title of a run's pull request is the subject of the first non-merge commit since the default branch. A sync merge as the last commit no longer becomes the title (#753).
- Workflows: the review prompt tells the reviewer to check the coder's claims against the code, to check the issue numbers that a diff cites, and to drop findings without a file and line. A review round reads the earlier review reports and looks first at the new commits. The worker fixes every hit of a pattern that a review lists (#753).

### Removed
- Lua tools: the unsandboxed Lua tools are removed. A Lua tool has no `os.execute`, `io`, `require` or `load`, at load time and in `run`, and a cancel stops a pure-Lua loop. `ctx.run`, `ctx.read` and `ctx.write` go through the `bash`, `read` and `write` tools, so hooks, tool gates and the write freshness guard apply. Scripts see these changes: `ctx.write` fails on an existing file that the script did not read first and no longer creates parent directories; `ctx.run` has the bash timeout of 120 s and the bash output cap; `ctx.read` gives at most 2000 lines or 50 KB; relative paths of all three resolve against the agent's work directory, not the process directory (#210).

### Fixed
- Lua tools: a top-level loop stops with a load error after 5s instead of hanging startup or `/reload`. Each call also has a 300s internal limit, even without a caller deadline; earlier deadlines and cancellation still apply (#755).
- Display: the Runs tab keeps the selection on the same run when runs change state. The cursor no longer moves to another run when a run finishes and the rows reorder (#553).
- Flow: a retried worker gets the error of the failed step in its task text, under "Run so far". The error is masked and cut to 2000 bytes (#445).
- CLI: `tyci run` prints the max-iterations warning on stderr, not stdout (#466).
- Flow: start-up does not pause a run that another tyci process resumes at the same time (#432).
- Flow: the `milestone-close` apply step joins the doubtful issue numbers after it converts them to text, so jq 1.5 no longer fails and exits without a key (#741).
- Orchestrator: when `milestone-close` does not start, the notice says how to install it, with `tyci workflow init milestone-close`. The hint is added after the cut error text, so a long error does not hide it (#741).
- Agent: a job or run notice no longer resets the end-of-turn job reminder budget. Only a real user message resets it. The todo reminder budget follows the same rule (#484).
- CLI: `tyci workflow run` writes the debug log to `~/.tyci/debug/`, and `--no-debug` turns it off (#515).
- Subagents: `wait`, `wait` with ids and background `bash` use the same subagent rule as `kill_job` (#724).
- Workflows: the `release` workflow question tells the human to answer `goto tag` after the CHANGELOG pull request is merged, and `goto wait` if the release tag is already on origin. It also says that `retry` at that point runs the worker on an empty `[Unreleased]` (#739).
- Workflows: a role agent that is resumed to write its `report.md` keeps its tool policy. Its `write` and `edit` refuse paths outside the run worktree, as in the first visit (#446).
- Workflows: the `rebalance` workflow shows the reason why the proposal is not valid when the split pauses after three invalid proposals. The ask text no longer says that a proposal is shown below in that case, and it says to answer `yes` only for a valid proposal (#740).
- Flow: the orchestrator releases its paused runs when it stops. They no longer take a worker slot, so a resume of another run is not refused at `orchestrator.workers` (#731).
- Flow: a text run (the `roadmap` oracle) runs read-only in an empty temporary dir, not in the main checkout. It can no longer write files there (#789).

## [0.10.0] - 2026-10-14

### Added
- Workflows: the `fix-ci` workflow repairs a red default branch. It reads the failed CI log, redacts secrets from it, and lets a worker fix the code, verify it, push it and wait for CI. The `dependency-bump` workflow updates the Go dependencies, shows the diff and merges only after a human `yes` (#209).
- Workflows: the `milestone-close` workflow moves the open issues without milestone (the findings) into a milestone. The oracle picks the critical findings, a script moves them, and the doubtful ones wait for a human answer in the chat. The result of an end state is shown in `workflow_status`, and the orchestrator starts the workflow when the last issue of a milestone closes (`orchestrator.auto_close`, default `true`) (#206).
- Workflows: the `release` workflow runs the release steps of `docs/release-workflow.md`. It checks the milestone and CI, asks a human yes or no in the chat, writes the CHANGELOG section and merges its pull request. After a yes it creates an annotated tag (never moved or deleted), waits for the GitHub release and closes the milestone (#207).
- Workflows: the `rebalance` workflow proposes how to spread the open issues without milestone over the open milestones, and creates new ones when needed. The oracle proposes the split, a script checks every rule of it (each issue once, known milestones, valid titles) and the valid split is shown as a table in the chat. The milestones and issue assignments are written only after a human `yes`. An invalid split runs the oracle again, up to three times (#208).

### Fixed
- Bus: the journal cleanup deletes only files named `bus-<pid>-<start>.jsonl`, and keeps the journal of a process that is still running, even when it is older than 7 days (#696).
- Sessions: a session that is still open in a running tyci process is no longer moved from the old session layout into its project directory, even when its file is older than ten minutes. The move waits until the writer closes the file (#692).
- Subagents: `kill_job`, `wait` and `jobs` refuse or hide every job outside the caller's subtree when a subagent lost its sink context key. The subtree rule now fails closed (#698).
- Display: a `/resume` answer given during a turn no longer gets lost when an earlier answer (a session or an Esc cancel) is still unread. The newest answer replaces it (#481).
- Flow: the run counter is written through a temp file and a rename, so a crash cannot leave an empty counter. A run without an issue skips a number whose `run-<id>` branch still exists. `workflow_status`, `workflow_stop` and `workflow_resume` show the run as `#17`, as `workflow_start` does, and the Runs tab shows the run id next to the issue (#673).
- Flow: the oracle answer is read from its first key line, which may follow prose lines. The pause oracle and the recover oracle accept the same forms (`goto:<state>`, `goto <state>`, `stop`, `ask`), the stop check with an open PR is in one place, and the recover task lists the goto states of the run (#697).
- TUI: the orchestrator start reads the repository and the orchestrator config once, and a broken workflow file gives one line in the chat (#691).
- Flow: a resume checks `orchestrator.workers` against the paused runs that the orchestrator holds too, so a manual resume is refused when they fill the limit (#509).
- Reload: `/reload` and the settings watcher restart the MCP servers only when an MCP file changed. A broken Lua tool file keeps its old tool and the other Lua tools load. The watcher line names only the parts that changed, as `reloaded: hooks, lua tools` (#712).
- Flow: an oracle answer that sends the run to a state with `"guard": true` goes to a human, under any state name. A chain of states that ends the run is blocked while the PR is open, and the `release` workflow sends an oracle `goto:tag` to a human. A workflow with no `guard` flag still guards its `merge` state (#562).
- Tools: `session_list` with `all: true` marks a session of another project with `"readable": false`, because `session_read` refuses it (#719).
- Flow: the release tag is created only on a merge commit that is on `origin/<default branch>`. A commit that exists only locally is refused, and no tag is created or pushed (#738).

## [0.9.0] - 2026-10-13

### Added
- CLI: `tyci update` downloads the latest release, checks its SHA-256 and replaces the binary; `--check`, `--version` and `--force` (#621).
- Tools: the chat tool `session_read(path, max_messages?)` returns the last messages (default 20, max 100) of a session that `session_list` returns, as user and assistant text only, each cut to 2000 characters. Only sessions of the current project are read; any other path is refused. A subagent cannot use it (#590).
- TUI: the Runs tab shows the agents under each run. A run row unfolds into its agents, with the ping state as colour and the question of an agent that waits for an answer. Agents without a run are listed under `ad-hoc`. A missed ping stays yellow until the agent shows activity again or finishes (#203).
- TUI: Enter on an agent row of the Runs tab opens its log in a viewer titled `<run> / <agent>`. The viewer follows the log while the agent runs and keeps a scrolled position. An ad-hoc agent shows `(no log yet)`. A job started from an agent records its transcript path (#205).
- TUI: `/reload` reloads the hooks, the Lua tools, the cron jobs and the MCP servers of the project without a restart. A broken file keeps its previous settings and shows the error. Set `defaults.watch_config` to `true` in `~/.tyci/config.json` to reload these settings when their files change (#620).

### Fixed
- Tools: a tool call that runs during `/reload` no longer uses a closed MCP runner. The call fails with a message to run it again, and a reload still reports busy while an MCP call runs (#714).
- Flow: the worktree setup script `bin/worktree-setup.sh` runs only in a trusted project; an untrusted project gets the worktree without it (#495).
- Subagents: a resumed subagent can wait for or stop only the jobs in its own subtree, as a new subagent can (#503).
- TUI: Enter or a click on a Tasks row (a Bash row, or a subagent row without a transcript) opens the result modal and keeps the sidebar open. A refused `/resume` on the Sessions tab keeps it open too (#549).
- Flow: while a run has an open PR, a recover oracle answer `stop`, `goto:merge` or a goto to a state that ends the run now pauses at `ask` for a human, as the pause oracle already does (#561).
- TUI: the orchestrator does not start when the `roadmap` or the configured orchestrator workflow is missing. It posts one line that names `tyci workflow init <name>` (#569).
- Tools: `session_read` reads only sessions of the current project. A session of another project is refused with an error, as an unlisted path is (#708).
- TUI: an agent marked yellow by a missed ping turns green again when it shows activity (new bus kind `ping.ok`), and a truncated agent is grey. A missed ping is published once, so the journal and the Bus tab show one `ping.missed` line per alarm (#702).
- Ask: a question from a job no longer races with the job's finish when its route is pruned. The route check reads the job status under the registry lock (#705).
### Changed
- Bus: each tyci process writes its own journal, `bus-<pid>-<start>.jsonl`, in the session directory, instead of one shared `bus.jsonl`. Journals older than 7 days are deleted at start. Sequence numbers start at 1 for each process (#599).
### Fixed
- Flow: starting a workflow from chat or the TUI refuses a workflow without `tasks/ask.md`, as `tyci workflow run` does (#575).
- TUI: with the sidebar focused, the resize flush is no longer dropped, so the sidebar width is saved. A width change made less than 500 ms before quit is saved too (#607).
- Sessions: an old session directory with a file written in the last 10 minutes is no longer moved into the project directory. It is moved on a later listing (#490).
- Agent: the "they typed that while work was running" note is added only when a person typed a line. A batch of orchestrator notices alone no longer gets it (#686).

## [0.8.0] - 2026-10-13

### Changed
- Flow: a run has a number per repository, `#1`, `#2`, and so on. It never reuses a number. The number is shown in notices, tool output and the Runs tab, and `status`, `stop` and `resume` accept `17`, `#17` or the old id. Runs made before this change keep their old id `YYYYMMDD-HHMMSS-<issue>` and still load and list. The issue number stays in `state.json`. A bare number that two repositories share is ambiguous for `status` and `stop` (#557).
- TUI: focus moves between the sidebar and the chat only by a mouse click or by Shift+Tab. Ctrl+Right no longer enters the sidebar, and Ctrl+Left and Ctrl+Right no longer leave it. At the first tab Left does nothing, and at the last tab Right does nothing (#591).
- TUI: a click on a tool or thinking line expands its body in place, below the line, instead of opening a modal. A second click folds it. The hint reads `- click to expand` or `- click to fold`. An expanded tool shows its arguments and output (the newest 20 lines), and a running tool shows its live output. A click in an agent view works the same way (#604).
- Worktrees: tyci reads each project `.tyci` file (config, hooks, Lua tools, MCP, workflows, agents, skills, memory and cron) from the worktree first, then from the main checkout. A linked worktree of a trusted project uses the trust answer of its main checkout. Worktree names use the name of the main checkout. `TYCI_PROJECT_DIR` is set for hooks (#619).
- Subagents: a subagent works in its worktree. Its system prompt names the worktree, and it reads the project's `AGENTS.md`, agents, skills and memory from it. A memory note goes to the main checkout unless the worktree has its own `.tyci/memory` (#619).
- Bus: an agent sends `agent.message` only to its parent or to its own child. Another route fails with the tool error `message not delivered: an agent can only message its parent`. The orchestrator and the person (`/msg`) are not limited. (#597).
- TUI: less work per job event and per frame. Job updates from the bus arrive in one batch per drain, and the ledger caches its totals until the next record (#636).

### Removed
- Tools: the 60s handoff of a blocking `subagent` call is removed. The call blocks until its children finish, and a cancel of the call cancels the children that still run. A child that is stopped by kill_job is reported as stopped by the user.
- Bash: the automatic move to the background after a timer (`background_after`), and the move when a user types while the command runs. The `run_in_background` argument is kept.
- Agent: the internal observer `SetJobObserver` and the context key `AskUnroutableCtxKey` are removed. Nothing in tyci used them.

### Added
- Flow: `limits.tool_calls` of a role stops the run. A call past the limit is not run, and the run takes the `limit` key of its state.
- Tools: `wait` takes `kinds` only as `["ask.reply"]`. With `kinds`, the wait wakes only on a new notice of that kind. Other notices do not end it. Repeated ids count once after the call ids are resolved, so `c3` and its job id are one job (#651).
- TUI: new sidebar tab "Bus" lists the recent bus messages, newest first, one line each: state emoji, sender, receiver (`*` for a broadcast) and text. A long line ends with `...`. Up and Down select a message, and Enter opens a preview pane below the list with the full text. PgUp and PgDn scroll the pane. The text is redacted. The tab is read-only (#648).
- Bus: `Bus.Events()` returns the last 200 delivery events, oldest first. Each event has the message and a state: `Sent` (queued for at least one receiver, some have not taken it), `Received` (every receiver took it with `Drain`) or `Failed` (`Publish` returned an error, or no subscription received it). A direct message to an agent that is not live gets `Failed` for that agent, and then the state of its delivery to the orchestrator (`Sent`, or `Failed` without an orchestrator subscription). A broadcast is `Received` only after all its live receivers drained it. The call is read-only and does not change delivery (#578).
- Workflows: the orchestrator tool `replace_agent(agent_id, role, reason)` stops a stuck agent of a run (`agent_id` is `<run>/<role>`) and starts an agent of another role in the same worktree, run and state visit. The new agent gets a summary of the old agent's work (the stop reason, `git diff --stat`, the commits since `origin/<default>`, and the last progress lines, at most 4096 bytes). The old agent is cancelled first and must stop within 10 s. If it does not, the call fails: no new agent starts, and the old agent's step ends as `error` (the state's error route, or the run fails). One replacement per state visit; visits are not reset. The history step records the role that ran last. The replacement is saved as `replaced` in `state.json` and sent as a chat notice. A subagent cannot call it (#202).
- Config: flow roles take `fallback`, `permission` (`read-only`, `worktree-write`, `full`), `network`, `tools` and `limits` (`rounds`, `time_min`, `tool_calls`, `ping_min`). A project config can only narrow a role. `read-only` and `worktree-write` refuse writes outside the policy, and `network: false` hides `web` and unlisted MCP tools. A run that reaches `rounds` or `time_min` takes the `limit` key of its state (#201).
- Tools: `ask_parent` does not block. It returns at once with a question id (`q<N>`). The answer arrives as a `tyci-notice kind=ask.reply` notice. `wait` takes `kinds=["ask.reply"]` to wait for it (#200).
- Agent: a late result of a background call that is longer than `tools.result_tail_bytes` (default 16384) keeps only its last bytes. The notice starts with a line that gives the size and the path of the full output. The full output is saved in `~/.tyci/tool-results/<session-id>/<call_id>.txt` (mode 0600). The `tool.result` notice shows `truncated` and `full_path`. Inline results are not cut (#199).
- Config: the `tools` block of `config.json` sets when a tool call moves to the background: `background_after_fast_sec` (default 2.5), `background_after_slow_sec` (default 60), `background_after_sec` (one value per tool name) and `result_tail_bytes` (default 16384). A project file can set the same keys and wins for each key it sets, `0` included. A negative value, or `background_after_sec.subagent`, is a config error at startup (#198).
- Tools: `wait` takes `ids` (a list of job ids), `mode` (`any` or `all`) and keeps `job_id` as an alias for one id. Repeated ids count once (#197).
- Tools: mutations of one worktree (`write`, `edit`, `bash` without `parallel=true`, Lua `ctx.run` and `ctx.write`) run in call order: the dispatcher takes their place in the queue in the order of the batch, before each call starts. Reads stay parallel. `bash` takes `parallel=true` to skip the queue (#197).
- Bus: the kind `tool.result` (payload `call_id`, `content`, `failed`, `duration_ms`, `truncated`, `full_path`) carries the late result of a tool call that moved to the background. The dispatcher that starts such calls is live in the main conversation (#197).
- Agent: a tool call that runs past its wait moves to the background when the agent has a bus. The model gets a placeholder (`started, id=cN`), and the real result arrives as a `<tyci-notice kind=tool.result>` user text block at the end of the conversation. The loop waits for these results before a turn ends, unless a user is pending. A background call keeps running after its turn ends; only ESC or closing the session cancels it. A blocking call (`subagent`, `ask_parent`, `wait`, and serial tools) never moves to the background. Only the main conversation backgrounds calls. In a subagent every call blocks until it finishes or the turn is cancelled, so a subagent never loses a late result when its run ends. A `tyci run` waits for its background calls before it exits, and a resumed session gets a failed result for each open call (#197).
- Reminders: the command `tyci remind list` and `tyci remind cancel <id>`, the chat command `/reminders`, and one row per undelivered reminder in the Tasks tab of the TUI sidebar (#587).
- Tools: the chat tool `session_list` lists your saved sessions, newest first, with the path, title and first prompt. It lists the current project, or every project with `all: true`. A subagent cannot use it.
- Sessions: a session can have a title. The `title` event is appended to the session file, the last one wins. `/rename <title>` and the chat tool `session_rename` set it. The `/resume` picker and `tyci session list` show it. Old session files still work.
- Tools: the chat tool `jobs` lists the background jobs (filters `kind`, `status`, `all`). A subagent sees only its own subtree. An unknown id in `kill_job` now names the live jobs the caller may stop.
- Reminders: the store `~/.tyci/reminders.json` and the parser of one-shot times (`in <duration>`, `at HH:MM`, `once <RFC3339>`). The file format is documented in the README.
- Tools: the chat tool `remind` (`add`, `list`, `cancel`) sets a one-shot reminder. The cron ticker delivers a due reminder as a notice, which wakes an idle chat. A reminder that is late says how late, and it is delivered once. Delivery works only in the process that runs the ticker, an interactive session (#586).
- Flow: the chat tool `workflow_stop`, the `/stop <run> [reason]` command and the Runs tab key `x` (then `y` to confirm) stop an active run of the current session (#583).
- Flow: the chat tool `workflow_list` and the command `tyci workflow list [--archived] [--limit n] [--offset n] [--json]` list the runs of the project, newest first. By default only running and paused runs are listed; `archived` adds done, stopped and failed runs. The page size is 20 by default, and the result gives the total and whether more runs follow. A subagent cannot use the tool (#577).
- Flow: a run can be stopped. A stopped run has the status `stopped`, keeps its worktree and its pull request, and cannot be resumed. `tyci workflow stop <run-id> [--reason text] [--json]` stops a running run that no live tyci process owns. The Runs tab and `tyci workflow status` show the status. `tyci workflow status` exits with code 0 for `stopped` (#582).
- Agent: `wait` (`ids` and `job_id`) and `kill_job` accept the call id of a backgrounded call (`c1`, `c2`, and so on, from the `started, id=cN` placeholder) as an alias of the job id. The alias is bound per agent (#651).
- Agent: a resumed session starts the call ids again at `c1`. The newer call replaces the alias of an old call with the same id. The old calls are already ended by the restart (#651).

### Changed
- Tools: a call of a fast tool (`read`, `find`, `skills`, `agents`, `todo`, `write`, `edit`, `lock`, `unlock`, `report_progress`) moves to the background after 2.5s. Every other tool, including MCP tools and unknown names, moves after 60s. Before, only `bash` and `lua` waited 60s, and every other tool waited 2.5s. The kill deadline of each tool is unchanged (#198).
- Subagent: a blocking `subagent` call from a subagent never moves to the background. The `subagent` tool itself has no 60s handoff any more (see Removed) (#197).
- Locks: a lock without `seconds` lives until the agent ends, not until the tool call ends (#197).
- TUI: streamed output (text, thinking and tool output) is drawn at most once per second, except that a change of block kind or tool index draws the previous content at once. So several parallel tools with mixed progress can still draw once per line. The first chunk after a quiet period is drawn at once, and the end of a turn draws the rest at once. The status bar and the background job times are refreshed once per second, and the status bar shows elapsed times in whole seconds, for example `12s`, not tenths. Keyboard, mouse, resize and modal redraws are not delayed (#630).
- Agent: the full output of a late tool result goes to the result directory of the session that started the call, not the one that is current when the call ends (#651).
- Agent: a late tool result is escaped in both cases, so `<tyci-notice` and `</tyci-notice` in the content cannot open or close the notice tag, in any letter case (#651).
- Agent: a resumed session puts each synthetic `cancelled` result right after the assistant message that holds its call (#651).
- TUI: each tool block is matched to its start and end by the provider call id. A parallel batch that ends out of order updates the right block (#651).

### Fixed
- TUI: streamed text and thinking no longer force a heap scavenge (`debug.FreeOSMemory`) on each flush, which ran 10 to 30 times per second. The scavenge runs after blocks are flushed to disk, at most once every 10 seconds, on its own goroutine. Streaming benchmark: 17.6 ms/op before, 8.8 ms/op after (#623, #595).
- TUI: a redraw with the Tasks tab open uses about 45% less time and about 90% fewer allocations. `cellWidth` no longer builds a token per grapheme cluster, and each `fillWidth` call measures a sidebar row once, not up to three times. A job event builds the Tasks rows at most twice, and not at all when no row can move (for example a running job that reports output). The displayed text does not change (#636).
- TUI: the `main` row of the Tasks tab (Subagents group) shows the cost of the main conversation only, without subagents. It now matches the token column of the same row. The status bar total does not change (#592).
- TUI: the session block of the Tokens tab lines up. The token and cost columns are right aligned to the widest value of the block, so the rows no longer shift (#601).
- TUI: the agent view shows the start prompt of the agent as its first block, labelled `Task:`. A resumed agent and a /btw job show their prompt too. A prompt longer than 12 lines is cut, with a line that says how many lines are left (#580).
- TUI: chat text wraps and the sidebar measures rows per grapheme cluster, not per rune. Combining text (Devanagari, accented letters, skin-tone and ZWJ emoji) no longer splits across lines and no longer moves the sidebar border (#579).
- TUI: the sidebar Tasks tab styles only the rows in the visible window, not the whole list, and sorts the background job list once per redraw instead of three times. The displayed text does not change (#630).
- TUI: when more finished background jobs are kept than the limit, the ones evicted are the same on every run. Jobs with the same finish time are ordered by start time, then by ID (#630).
- TUI: the sidebar Tasks tab uses less CPU. Each redraw, key press, click and job event built the Subagents, Bash and Lua rows several times; now a redraw builds them once, a key or click at most twice, and a job event twice (it was five times). The displayed text does not change (#545).
- TUI: a redraw is cheaper when the model id is not in the pricing catalog. The status bar looked up the model's context limit with a full scan and sort of the catalog on every redraw, so each wheel event paid for it. The lookup is now remembered per provider and model. The freeze on fast scrolling reported in #595 was not reproduced. This change only lowers one measured per-redraw cost (#595).
- TUI: a redraw with many flushed blocks above the viewport is cheaper. `renderWidth`, `mainColumnWidth` and `sidebarColumnWidth` copied the whole model once per flushed block, so each wheel event got slower as the session grew. They now use pointer receivers. The freeze reported in #595 was not reproduced in a real terminal (#595).

## [0.7.0] - 2026-10-09

### Changed
- Internal: the `eventbus/` package, `Registry.Post`, `Registry.DrainMessages`, `jobs.Notifier` and `SetOnEvent` are removed. `Registry.Post`, `Registry.DrainMessages` and `jobs.Notifier` were removed in #194. Job status goes to the TUI as `job.status` bus messages. `jobs.NewRegistry` takes an `EventPublisher` instead of `SetOnEvent`. `TUI.SetJobEventBus` is now `TUI.SetJobEvents` (#195).
- Automatic compaction at the hard limit asks the model for a summary first. The call uses the same model and no tools, and its usage counts in the status bar and the ledger. The summary leads the compacted history. If the call fails, returns no text or takes longer than 60 seconds, a fixed note is used. The hard limit leaves room for the call: a tenth of the window, at most 8192 tokens. For a window below 163840 tokens the automatic hard limit is lower: 90% of the window up to 81920 tokens, the window minus 8192 tokens above that. Windows of 163840 tokens and more are unchanged. The call asks for at most the room left in the window, and is made only when that is at least 1024 tokens. Otherwise the fixed note is used (#533).
- Flow: the chat tool `workflow_start` takes a required `workflow` name and `params`, a list of strings, instead of the `issue` number. The tool description lists the workflows with their params as they were at session start. An unknown name gets the current list in the error. A missing required param makes the model ask you. A run that the model starts shows the chat line `model started /<workflow> <params>`. The `issue` argument is refused with a message that says to use `params` (#522).
- Flow, migration: `tyci workflow run` and the orchestrator start a workflow with an issue number only. Such a workflow must declare the param `issue`. Add `"params": [{"name": "issue", "description": "GitHub issue number", "required": true}]` to its `workflow.json`. Without it the start fails with a message that gives this hint (#520).
- Workflows: each workflow is one directory, `.tyci/workflows/<name>/` of a trusted project or `~/.tyci/workflows/<name>/`. It holds `workflow.json`, `checks/`, `tasks/` and `prompts/`. Check scripts, task templates and `@file` prompts are read only from that directory. The built-in workflows are no longer used at run time. `tyci workflow init <template> [name]` copies a template into a new workflow directory. It replaces `tyci workflow eject`, never overwrites, and does not change `config.json`. `workflow.json` needs a one-line `description`. The optional `name` must equal the directory name. A role prompt in `prompts/<role>.md` beats `roles.<role>.prompt`. A proposal apply needs a committed workflow. The workflows of an untrusted project are skipped with a warning. An old `.tyci/workflows/<name>.json` file is named in the error of a workflow that is not found (#519).
- TUI: the Bash and Lua lists on the sidebar Tasks tab show only the jobs of one agent: `main` or a subagent. Press Enter, or click, on a row of the Subagents list to select that agent. Moving the cursor does not change the selection. With `main` selected, the lists also show the jobs of a subagent that is no longer in the Subagents list. Enter on a subagent without a live transcript still closes the sidebar, so it cannot select that agent (#523).
- TUI: the Subagents list on the sidebar Tasks tab shows the active subagents first, newest start first. A separator line follows them, then the finished subagents, most recently finished first. The cursor stays on the same subagent when it moves to the finished part (#526).
- Flow: the notice of a paused run says `needs a human` and names the answers, for example `workflow_resume: retry|stop|retry <note>|goto <state>`. The Runs tab shows `needs a human: <state>` instead of `ask: <state>` (#531).

### Added
- TUI: text typed in an agent view (Enter on a subagent in the Subagents list) goes to that agent. A running agent gets it as a message. A finished agent is resumed after a second Enter that confirms the context size and the estimated cost. A resumed job is listed under the job it continues, and its reply does not change the workflow run it came from (#530).
- TUI: a line typed while a turn is running also starts a read-only `/btw` fork that answers it. The answer shows in the chat, and the main assistant gets it as a `[btw suggestion]` message. The fork only suggests, and it cannot run commands, write files, start subagents or stop jobs (#196).
- TUI: a compaction shows a full-width divider in the chat, with its kind, `(summarized)` when a summary was used, and the context size before the compaction when known. Session replay and the agent view of a subagent show the dividers too. The compaction event in the session file has the optional fields `kind`, `summarized` and `tokens_before`. The `kind` value is an id: `auto`, `command`, `tool` or `in_loop`. Older files without them still load (#532).
- TUI: type `/<name> params` to start a workflow from the chat, and `/workflow <name> params` to start one whose name is a builtin command. Type `/` for a list of the builtin commands and the workflows, with their params and source. A missing required param makes the model ask you. A workflow named like a builtin command is an error (#521).
- TUI: Shift+Left and Shift+Right resize the sidebar by one column (with `<` and `>` when the sidebar has focus). The width is a percentage of the terminal width, saved globally in `~/.tyci/tui-state.json`, not in `config.json` (#535).
- Flow: a workflow declares its positional params in `workflow.json` (`params`: `name`, `description`, `required`). The task templates read them as `{{.Params.<name>}}`. The param `issue` is the issue number of the run. A workflow without `issue` runs without an issue, and its worktree and branch are named after the run id. A run saves its params in `state.json`, and `tyci workflow status` shows them (#520).
- TUI: Shift+Tab moves focus between the prompt and the sidebar. With the sidebar closed, it opens the sidebar and focuses it (#511).
- Flow: the `oracle` agent answers a pause at an `ask` state before a human sees it. It answers `retry`, `retry <note>`, `goto <state>` or `stop`, or it answers `ask` to pass the pause to a human. An answer that is not valid goes to a human. Each oracle answer is a history step and a notice. A run gets 2 oracle answers at most. Set `defaults.oracle_answers` to change the limit, and `0` to turn the oracle off (#531).
- Flow: the oracle never answers a state with `"human": true`. It also never answers an apply or reject of a workflow proposal, a merge to a protected branch, a move to the `merge` state, or a step that ends a run while its pull request is open (#531).
- Bus: the new `bus` package adds a message bus for in-process messages. Each message has a JSON payload. A message goes to one address, or down a subtree of agents. Durable messages are never dropped. Latest messages keep only the newest message per key (#192).
- Bus: Durable messages can be written to a journal file, one redacted JSON line per message, with mode 0600. The bus continues Seq from the file after a restart. A queue that holds 1024 unread Durable messages makes the bus publish one notice to the parent of that agent. The package adds the kinds `job.status`, `notice.completion`, `ask.request`, `agent.message`, `btw.answer` and `ping.missed` (#193).
- Bus: the bus is now the process-wide `appBus`. It journals to `bus.jsonl` in the session directory when that directory exists, with secrets redacted. The bus routes to the agent tree of the job registry. A subscription has a `Done` channel and `CloseAndDrain`. A message to an agent that is not live carries its original recipient in `orig_to` (#194).
- Background command completion notices go through the bus. A notice for a subagent that has already finished reaches the main conversation and names that agent, `for agent <id>`, where it used to name `for job <id>` (#194).
- Subagent completion notices, questions, btw answers, agent messages and the `/msg` command go through the bus. Each one reaches its recipient once. A Durable message to a live agent goes to that agent's inbox only. A message that is still in the inbox of an agent when it finishes goes to the main conversation with a tag that names the agent. A new message to a finished agent is refused, as before. A cron notice that is not for a person waits for the next drain and does not wake an idle chat (#194).
- `/msg` shows a bus publish error to the person. A publish error from a job is logged and does not stop the job (#194).
- Every notice that does not come from a person starts with the tag `[notice from=<sender> kind=<kind>]`. The model can tell it from a user message (#194).
- `tyci run` gives background notices to the model. `tyci run` and `tyci workflow run` print a line on stderr that counts the notices that arrive too late to be shown (#194).
- The session lists skip `bus.jsonl`, the message journal of the bus (#194).

### Fixed
- TUI: the Tasks tab shows the tokens and the cost of each row, `main` and the subagents, in two right-aligned columns at the right edge of the sidebar. The columns line up in all rows. In a narrow row, the label is cut first. Then the tokens are dropped, then the cost (#527).
- TUI: the Runs tab shows the duration of a run in its own right-aligned column, just left of the cost. Durations and costs line up in all rows. In a narrow row, the label is cut first. Then the duration is dropped, then the cost (#525).
- TUI: the sidebar key line is on the last row on every tab. On the Tasks tab, the history note is now above the key line. A long line in a sidebar tab is cut at the sidebar width with "…" and no longer wraps onto an extra row (#514).
- TUI: while an agent view is open, the status bar shows the viewed subagent: its model, its state (or `done`, `failed` or `truncated` when it ended), its tokens and its cost. The session total stays on the right. Before, the bar showed the main conversation's model, state and context figure. Esc shows the main status again (#528).
- TUI: the sidebar background covers the full width of each row. This applies to the tab row, the hint and key lines on every tab, all Runs rows (also the expanded rows) and the Tasks heading rows (Subagents, Bash, Lua). Before, some of these rows had a gap in the background (#529).
- TUI: the Bash and Lua lists on the sidebar Tasks tab show the oldest row first, so the newest row is at the bottom. The status column of the Bash rows lines up when a job id grows from one digit to two. The duration of a Bash job or a Lua run is at the right edge of the sidebar. The description, or the Lua name, is cut first (#524).

## [0.6.0] - 2026-10-08

### Added
- CLI: `tyci workflow run <name> <issue>`, `tyci workflow validate <name>` and `tyci workflow status <run-id>` run and check workflows without the chat or the TUI. Each command has `--json`. `run` and `validate` have `--dir`. A run that pauses at an ask state has the status `paused` and exits with code 0 (#191).
- TUI: the `main` row in the sidebar Tasks tab can be selected. Enter or a click on a subagent row shows that agent's conversation in the main window, and it updates live. The header names the viewed agent. Enter on `main`, or Esc, shows the main conversation again with its scroll position. Input still goes to the main conversation. Resumed jobs, promoted /btw jobs and /btw evaluations show their conversation the same way (#453).

### Changed
- Flow: an apply or reject of a workflow proposal takes a worker slot, as before. The refusal of a start-up `resume` while `orchestrator.workers` runs are active now says so (#418).
- Wait: `wait` also ends early when a new notice reaches the agent that calls it, for example a watchdog alarm or another job's completion. The main agent watches the shared notice queue. A subagent watches its own mailbox. The notice is still delivered as before. A notice that was already queued does not end the wait (#438).
- Bash: a call blocks for at most 30s. A command that still runs after 30s moves to the background, and it keeps running there. `timeout` (default 120s) is the total run limit, also in the background. A larger timeout is limited to 3600s. A command with the default timeout stops 120s after it starts, also in the background. Before this change, a backgrounded command could run up to 3600s. Use a larger `timeout` for long builds. If every background slot is busy, the command stops at 30s with an error (#436).
- Subagents: a bash command that runs longer than 30s moves to the background inside a subagent too. The completion notice goes to the subagent that started the command (#435).
- Subagents: a subagent that lists `bash` in its `tools:` also gets `wait` and `kill_job`. It can wait for or stop only the jobs it started (#435).
- TUI: the Runs tab shows one line per run, for example `#472 done (merged) 12m3s`, with the total cost at the end. Active runs come first, newest start first. Finished runs follow, newest end first. Enter or a click expands a run and shows every step visit with its duration and cost. The tab row is as wide as its labels, not split evenly over the sidebar (#310).
- TUI: Enter or a click on a subagent row in the Tasks tab no longer opens the read-only transcript modal. It shows the live conversation in the main window instead (#453).
- `tyci run --prompt` prints only the final answer on stdout, with one trailing newline. Tool calls and progress are no longer printed; errors, retry and fallback notices go to stderr (#189).
- TUI: consecutive tool and thinking steps in the chat form one group line. The group is collapsed by default (#399).
- TUI: while a step runs, the group line shows the step count and the latest step. When all steps finish, it shows the counts and the total time.
- TUI: a click on the group line, or Ctrl+O, expands or collapses the group. A single step is not grouped.
- Flow: the fixer and oracle caps apply to the workflow states named `fixer` and `oracle`. Before, they applied to the agent role names, so a custom workflow with other role names had no caps. The caps do not change: the fixer runs at most 2 times, the oracle once per failed step (#385).
- TUI: the Tokens tab lists the main session model first, then the subagent and scout rows. The `of that delegated` line is renamed `subsession`, and `total` is the last line (#455).

### Removed
- Bash: the `background_after` parameter is removed. The move to the background always starts at 30s. An old call that sends `background_after` still runs, and the parameter has no effect (#436).
- Lua workflows: the `.tyci/agents/*.lua` scripts and the `tyci workflow run` and `tyci workflow list` commands are removed. Use JSON workflows (v0.3.0) instead. `tyci workflow eject` stays.
- `tyci console` and the `minimal`, `normal` and `interactive` display modes. Use `tyci tui` (interactive) or `tyci run --prompt` (one-shot) (#189).
- TUI: the `/model` command, the model picker and the favorite models are removed. Tab, Shift+Tab and Ctrl+P no longer open a model picker. `/model` is handled like any unknown slash command (#190).
- CLI: the `--model` and `--agent` flags, the `tyci agent` command and the agent presets in `agents.json` are removed. Set the model with `default_model` in `~/.tyci/config.json` (#190).
- Config: the project file `.tyci/model.json` is no longer merged into the provider list. Only `~/.tyci/model.json` counts (#190).
- Cron: the job `model` field and the `model` argument of the cron tool are removed. Jobs run on `default_model`. An old `model` key in `cron.json` is ignored and dropped on the next save (#190).

Existing agents.json, .tyci.json and .tyci/model.json files are ignored (not deleted, not migrated).

### Fixed
- Subagents: when a subagent ends, the background commands it started are stopped. No process stays after the subagent ends (#435).
- Flow: the README states the keys that the `post_review` check state of a custom workflow needs: a `default` key, or one key for each answer of `post_review.sh` (`ok`, `skip` and `fail`). The runner does not change (#402).
- Flow: a new issue worktree runs the repository's executable `bin/worktree-setup.sh`. Unlike `bin/worktree.sh`, tyci does not write `.env.worktree` or set `COMPOSE_PROJECT_NAME` before the script runs. A failing or cancelled script stops the run before it starts. The run removes the worktree and its branch, so a retry works (#449).
- TUI: a click on the sidebar Sessions tab no longer freezes the UI. The session list loads in the background and is cached for 5 seconds. The Runs tab detects the repository once per session. Closing the resume picker during a turn no longer blocks the event loop (#462).
- Flow: the review verdict is also read from a `report.md` that starts with a heading. Before, a report whose first line was not exactly `ACCEPT` or `CHANGES` gave `CHANGES`, so a run paused on `max_visits` after three rounds although every review accepted. The verdict is now the only line that reads `ACCEPT` or `CHANGES`, with an optional `Verdict:` prefix and Markdown markers. Both verdicts, or none, still give `CHANGES` (#470).
- TUI: mouse wheel events no longer appear as text in the input box. A fast burst of wheel events could split an escape sequence at the read buffer end, and the input box then received it as text. A lone Esc key is released after 50 ms. Pasted text that looks like a mouse event is inserted (#426).
- Flow: two `tyci` processes that resume the same run at the same time take a lock in the run dir (`claim.lock`). Only one process claims the run (#350).
- Flow: a `workflow_start` of an issue refuses a run that another live `tyci` process owns. It returns a busy error and does not create a second run (#350).
- Flow: a resumed run counts a visit of a state when the crash came after the state change and before the visit was saved. This applies to the first entry and to a later entry of the state. No visit is lost. The file `state.json` has the new field `entry_pending` for this check (#350).
- Flow: a `workflow_start` that resumes a run counts the run as a worker. When `orchestrator.workers` runs are active, the resume is refused and the run stays stale. The orchestrator takes the slot of the resumed run at its next fill (#350).
- Flow: a resumed agent job redacts the messages it writes after the resume, as its run transcript does. Before, these messages were written without redaction (#363).
- Flow: the answer `resume` for a run paused at start-up keeps the visit counts of its saved state; it no longer counts a new visit. A run adopted by the orchestrator is forgotten when it ends (#388).
- Flow: the answer `resume` for a run paused at start-up is refused while `orchestrator.workers` runs are active. The run stays paused. The refusal names the limit (#388).
- Orchestrator: the paused runs are adopted when `Start` returns, before the plan, so an answer given before the plan cannot start a second run of the same issue (#388).
- Flow: `open_pr.sh` also finds the open pull request of the issue when it is open from another branch and GitHub links it as closing the issue (for example `Closes #N`). The run continues that pull request and does not code the issue again. `push.sh` pushes to the head branch of that pull request. A pull request from a fork is never used (#374).
- Flow: when a fixer answers `ok` and the run ends, tyci names the workflow proposal in a notice. Before, a run that did not pause never showed it. A done run cannot answer the proposal (#392).
- TUI: the status bar shows the context percentage for a model with a known context limit. The lookup did not get the provider, so a `provider/model` name never found its limit (#331).
- Orchestrator: the roadmap oracle is no longer told to write `report.md`, because the roadmap run has no artifact dir. The start-up plan does not wait for an extra model turn. The `recover` step still writes `report.md` (#379).
- Flow: the failed run notice names the step where the run stopped. A run that fails after a fixer answers `ok` also names the pending workflow proposal (#333).
- Flow: `post_review.sh` posts the review of a workflow whose review state has another name. Before, it looked only for a state named `review`, so the review was not posted (#356).
- Flow: a resumed run posts its review when the workflow renamed the review state. Each agent step in the `state.json` history has a new field, `task`. The run finds the review by the role of the step. Before, `post_review.sh` skipped the review (#403).
- Cost: a model id that several providers list gets the same rates and limits on each lookup without a provider. The status bar context percentage and the step cost do not change between calls (#419).
- Cost: a case-insensitive model match returns the same catalog entry on every call when several models share that lower-case id, display name or nexos id (#425).
- Agent: in the console and the TUI, the reminder about background jobs at the end of a turn is sent only for a job that waits for an answer. A running job, such as a workflow run, sends its own notice when it ends, so it no longer makes the model nag while it runs. `tyci run` still reminds about running jobs, because nothing reads their notices there (#448).
- Agent: a role agent (subagent) retries a provider that does not answer up to 5 times, as the main agent does. Before, it retried only once (#447).
- Agent: the error for a provider that does not answer does not say "retrying" any more. The retry line already shows the retry count (#447).
- Watchdog: a role agent and a backgrounded subagent that stream output count as active. Before, their streamed text did not reset the job's activity time, so the watchdog reported a busy agent as idle after 3 minutes (#437).

## [0.5.0] - 2026-10-08

### Changed
- Orchestrator: the TUI chat now does direct user requests (run a command, edit a file, add a label, comment) with its tools instead of refusing; issue work still goes through workflows (#381).
- Agent: the `todo` tool is optional. The plan guard is removed: a model can call any tool in its first turn, and the prompts no longer demand a plan first (#377).

### Added
- Flow: `tyci workflow eject <name> [--force] [--dir]` copies a builtin workflow, its check scripts, task templates and role prompts into `.tyci/` and points `roles.<role>.prompt` to `@prompts/<role>.md`. Task templates now resolve from `<repo>/.tyci/tasks/<name>.md` (trusted), then `~/.tyci/tasks/<name>.md`, then the builtin copy. An agent state can set `"prompt": "@prompts/<file>.md"`. `workflow_status` shows `workflow_source`. The fixer can write a workflow proposal (`proposal.md`, `proposal.patch` for `.tyci/` only; a change or rename source outside `.tyci/` is refused); a pause shows it and `workflow_status` gives `patch_file` (the full patch), and the answer `apply` opens a PR from a new branch (it ejects only the missing builtin files and keeps existing `.tyci/` files; refused for a workflow from `~/.tyci/workflows/`), `reject` hides it for good. `state.json` `ask` gets `proposal` (#372).
- Flow: every check script prints a block on a failure (`RESULT`, `STEP`, `WHAT`, `STATE`, `LIKELY CAUSE`, `SUGGESTED`) to its `output.log`, also when a command stops the script without a key. Failed checks go to the new `fixer` role: it fixes small problems and answers `ok` (the failed step runs again, on target `$failed`) or writes `failed.log` and answers `failed`. Then the `oracle` (new task `recover`) answers `goto:<state> <note>`, `stop` or `ask <reason>`; the reason is in the pause message. The fixer runs at most 2 times and the oracle once per failed step, then the run pauses (#369).
- Flow: roles get `effort` and the flow config gets `default_effort` (`low`, `medium`, `high`, `xhigh`, `max`); the effort goes to the model request, and a `?reasoning=` option in the model URI wins. Step `stats` in `state.json` and `workflow_status` show the `effort` (#186).
- Flow: every agent visit of a run writes a redacted transcript `~/.tyci/runs/<repo>/<run>/agents/NNN-<role>.jsonl` (`NNN` is `agent_seq`) plus a `.md` dump; these agents write no file to `~/.tyci/sessions/<project>/agents/`. Finished runs older than `logs.retention_days` (default 30, `0` keeps all) are deleted at start and every 24 h (#183).
- Models: `?reasoning=<effort>` now also sets `reasoning_effort` (Chat Completions) and the Gemini `thinkingConfig` budget; the catalog keeps `reasoning`, `reasoning_options` and `tool_call` (#120).
- Flow: every agent must write `report.md` in its artifact dir; the runner reminds it twice in the same session, then pauses the run with the reason `no artifact from <role>`. Every agent task lists the run so far (steps since its last visit with their artifact files). The review verdict now comes from the review `report.md`, which `post_review.sh` posts, and `fetch_comments.sh` writes `comments.md` into its artifact dir; the run dir has no `review.md` or `comments.md` any more (#340).
- Flow: every agent step in `state.json` history gets `stats` (model, input, output, cache read/write tokens, `cost_usd`, `turns`, `tool_calls`). `workflow_status` returns it per step plus `totals` and per-role `roles`; the Runs tab shows one line per step and a total line per run (#314).
- Orchestrator: the TUI shows one notice per start-up stage (reading the forge, issue count, planning, fallback reason) before the greeting (#312).
- Agent: every agent posts a progress line at least every `ping_interval` (global `config.json`, default `5m`). The model gets the `report_progress` nudge at half of it; if it stays silent the harness posts `[auto] <last tool call>`. `report_progress` is always allowed, whatever the tool whitelist. Invalid value fails at start (#184).
- Watchdog: a running subagent with no activity for `watchdog.idle_after` (default 3m) gets a notice sent to its parent; after each further `watchdog.escalate_after` (default 3m) the notice goes one level up, ending at the human, once. It never kills or nudges a job. Global `config.json` only; invalid durations fail at start (#185).
- Flow: `tyci` resumes runs from `state.json` after a crash or kill, at the saved state and without a new visit; `state.json` gets `pid`, `resumed` and `agent_seq`, and `merge.sh` returns `merged` for a PR that is already merged (#182).
- Cron: new one-shot schedule `in 5m` (stored as `once <RFC3339>` in `~/.tyci/cron.json`); the job is removed after its run and the log stays. New `caller` field in a job records who scheduled it (#316).
- Flow: every check and agent step of a run gets an artifact dir `~/.tyci/runs/<repo>/<run>/artifacts/NNN-<state>/` (new `state.json` history field `artifact`, new check env `TYCI_ARTIFACT_DIR`); checks save their full stdout and stderr to `output.log`, and `ci_wait.sh` saves the failed CI job log on `red` (#339).
- Config keys `compact_soft_limit` and `compact_hard_limit` (config.json, agents.json, agent frontmatter, flow roles) set the context notice and auto-compaction limits in tokens. Subagents and flow roles now compact automatically past the hard limit (#304).
- Flow: role agents of a run are jobs named `<run-id>/<role>` (the `message` tool reaches them), and an `ask` answer can be `retry <note>` (the note goes into the next worker prompt) or `goto <state>` (#327).
- Flow: the final review is posted as a PR review, and new PR comments from team members go back to the worker (#187).
- TUI: new sidebar tab "Runs" shows recent flow runs with status, current state, role, time in state and last steps (#296).
- Orchestrator: `workers > 1` now runs several issues at the same time, and the roadmap oracle order replaces `fallbackOrder` (#283).

### Changed
- Flow: at start-up `tyci` no longer resumes unfinished runs by itself. It pauses the `running` runs whose owner process is gone (reason `resume:<state>`) and asks in the chat, in one message, whether to resume, stop or leave paused each paused run. The new `workflow_resume` answer `resume` continues such a run at its saved state. A paused run blocks a new run for its issue; the orchestrator watches the paused runs as workers and sees how they end after the answer, so it never starts a second run for the issue. A run whose workflow has no `ask` state fails with a notice (#370).
- Flow: the `merge_decision` role and state are removed; a failed merge goes to the fixer. A run paused in `merge_decision` cannot resume; start the issue again (#369).
- Subagents that run as jobs write their own session file to `~/.tyci/sessions/<project>/agents/<time>_<id>_<job-id>.jsonl` plus a `.md` dump. `tyci session list` does not show them, and nothing deletes them yet (#121).
- Context notice now starts at 80% of the window (was 50%) and auto-compaction at 95% (was 85%) when no limit is set (#304).

### Fixed
- TUI: the selected row in the sidebar Tasks tab is highlighted across the full line, and other rows keep the panel background after the status icon (#387).
- Orchestrator: the TUI chat prompt is short and imperative: one tool list with when to use each tool, and what each `ask` answer (`retry`, `retry <note>`, `stop`, `goto <state>`) does plus a default rule. The TUI chat has no "create a plan first" todo gate any more. The oracle prompt and the `workflow_*` tool descriptions are shorter and clearer (#371).
- Flow: a new run for an issue with an open PR from an earlier run continues that PR. The new state `open_pr` (`checks/open_pr.sh`) moves the worktree to the PR head and goes to `lock`, `update` (merge of `origin/<default>`) and `ci`; it does not code the issue again. Without an open PR the run codes from `origin/<default>` as before. `post_review.sh` returns `skip` when the run has no review. `rebase.sh` names the conflicting files and the fix, and `push.sh` says when the branch diverged, so the next agent or the human knows what to do (#368).
- Chat: the "Release needed" greeting no longer invites you to ask tyci for a release; it says to release outside tyci (docs/release-workflow.md) (#289).
- Cron: a scheduled run no longer blocks the next tick, a repeating job's notice does not start a model turn in an idle chat (and carries no log tail), and a notice goes to the job that scheduled it (with the end of the log) (#316).
- Flow: `merge.sh` returns `behind` (rebase) when `ci-ok` is missing and the PR is behind the default branch, like `ci_wait.sh` (#326).
- TUI: the status line elapsed time ("bash 3.2s", "waiting for response 12.0s") keeps ticking while a picker, modal or other overlay is open (#319).
- Flow: parallel runs of one repository now merge one at a time (new `lock` state after review, then an `update` state merges the default branch and pushes, held through CI and merge), and `rebase` keeps both sides of a `CHANGELOG.md`-only conflict (#324).
- Flow: the run-finished notice says merged only after the merge step merged the PR; a stopped run says stopped, with the open PR if there is one; a skipped run says skipped (#323).
- Cost: prices and context windows of all nexos models now come from the nexos API, cached in `~/.tyci/nexos-models.json` for 6 hours and refreshed in the background (#329).
- Flow: the ask message shows the last step, its key and the last stderr line of a check, and `ci_wait.sh` prints why it returns `conflict`, `behind` or `fail` (#321).
- Flow: `ci` sends a conflicting or behind PR to `rebase` instead of `ask`, and a PR without checks no longer fails after 3 polls (#320).
- API: a provider that sends no first byte or stalls mid-stream now ends with a retryable error after `first_byte_timeout_sec` or `stream_idle_timeout_sec` (default 30 s) and the agent retries (#317).
- Orchestrator: the roadmap oracle role without `model` now uses `default_model` instead of the alias `opus` (#313).
- Flow configuration now accepts direct `provider/model` names in `default_model` and role `model` fields without requiring identity aliases.
- Flow: a failed agent state now saves its error in the `error` field of the `state.json` history entry and shows it in the ask message (#300).
- Flow: a merged issue-to-merge run now removes its worktree and branch; the run dir with `state.json` stays (#299).
- Saving TUI settings (sidebar, default model, favorites) no longer drops unknown keys (`models`, `roles`, `orchestrator`, `forge`) from `~/.tyci/config.json` (#298).

## [0.4.0] - 2026-10-07

### Added
- Config section `orchestrator` in `~/.tyci/config.json` and `.tyci/config.json`: `workers` (default 3, 0 = unlimited), `plan_timeout_sec` (default 0), `accepted_label` (default `accepted`); the project file wins key by key; invalid values stop the orchestrator start with a message naming key and file (#179)
- TUI start-up greeting with counts, plan and worker slots; starts the orchestrator on a new session; config keys `forge.kind` and `forge.repo` (#180)
- TUI chat uses its own orchestrator system prompt: only workflows, never ad-hoc process work (#181)

### Fixed
- `~/.tyci/config.json` with agent keys (`favorite_models`, `max_tokens`, `prompt_cache`, `sidebar_visible`, `auto_compact_percent`) now loads instead of failing with an unknown field error (#275)

## [0.3.0] - 2026-10-07

### Added
- Issue-to-merge workflow and runbook (`docs/dogfooding.md`). New on-disk formats: `~/.tyci/config.json` and `.tyci/config.json` (`models`, `default_model`, `roles`), `~/.tyci/worktrees/<repo>/issue-N`, `~/.tyci/runs/<repo>/<run>/state.json`, `.tyci/workflows/` and `.tyci/checks/`. New chat tools: `workflow_start`, `workflow_status`, `workflow_resume` (#175)
- `internal/worktree.AddIssue` creates fixed-path issue worktrees at `~/.tyci/worktrees/<repo>/issue-N` on branch `issue-N` from `origin/<default branch>`; `Remove` deletes only the issue leaf so sibling worktrees survive (#158)

## [0.2.0] - 2026-10-05

### Added
- `tyci --version` prints the build version: release binaries stamp the release tag, Makefile builds stamp `git describe` output (or `dev` without Git, overridable with `VERSION=`), an unstamped binary reports the main-module version the Go toolchain recorded, and a build with no version information reports `dev` (#117)
- `eventbus.Bus.SubscribeCoalesced`: a subscription that keeps only the latest event per key, so a slow consumer never loses the newest state (#113). The optional `eventbus.WithReplaces` decides which of two events with the same key is kept (#131)

### Changed
- `golangci-lint` now enforces the staticcheck style/quickfix checks ST1005, ST1011, QF1001, QF1003, QF1008, QF1011 and QF1012; the unknown-command error in TUI and interactive mode is now lowercase (#116)
- Three exported Go symbols were renamed for the ST1011 cleanup: `jobs.Job.ExtensionSeconds` → `jobs.Job.ExtensionDuration`, `tools.SubagentBackgroundAfterSec()` → `tools.SubagentBackgroundAfter()`, and `tools.SetSubagentBackgroundAfterSecForTests()` → `tools.SetSubagentBackgroundAfterForTests()`. Go callers must use the new names; no compatibility aliases were kept (#116)
- A failure to close the debug log now prints `Warning: debug log: close: ...` to stderr instead of being silently discarded; the command still succeeds, and a second close on a nil file returns nil (#118)

### Fixed
- Untrusted-project warnings for agent commands now name the skipped local cron directory and MCP configuration as well as hooks and Lua tools, using the same warning helper as workflow runs (#126)
- The TUI jobs panel no longer shows a finished job as running when a progress snapshot taken just before the job ended reaches it after the terminal event; job snapshots published to `onEvent` now carry a per-job `EventSeq`, and both the TUI's coalescing subscription and the model ignore older ones (#131)
- The TUI jobs panel no longer shows a finished job as running forever when a burst of `job.updated` events overflows the 32-slot bus while the TUI is busy; the TUI now subscribes with per-job coalescing (#113)
- The status bar now clamps its right part to the terminal width instead of relying on each right-side item to bound itself, so a future over-long right item can no longer wrap the row and break the fixed frame height (#125)
- The status bar no longer truncates the session cost mid-number on a narrow terminal: the right side's width budget is one function (`display.statusRightBudget`), and when a figure does not fit, it is dropped whole instead of being cut, so a narrow bar now loses the bill rather than showing a shortened one (#153). The left side of the bar is unchanged and still truncates from the tail
- The Go module now declares `github.com/crazy-goat/tyci-agent`, matching the repository and fixing Go module installation and dependency resolution (#115)

## [0.1.0] - 2026-10-02

First release: a CLI that runs LLM agents with a multi-turn agent loop, tool execution, session persistence, streaming responses and a TUI, configured through a JSON model registry.

### Added
- `bin/lint.sh` runs `golangci-lint fmt --diff`, `golangci-lint run`, `go vet` and shellcheck; `--fix` applies `golangci-lint fmt` first. `make lint` calls it and the CI `lint` job runs only this script with pinned golangci-lint and shellcheck (#102)
- `docs/workflow.md` and `docs/release-workflow.md` follow the shared crazy-goat templates; project commands live in the new `AGENTS.md`
- `bin/` has the shared issue and worktree helper scripts, plus `worktree-setup.sh` and `worktree-teardown.sh`
- CI: aggregate `ci-ok` check; heavy jobs are skipped for documentation-only changes; a fast `docs` job checks Markdown
- Release workflow: pushing a `vX.Y.Z` tag publishes a GitHub release with notes from this file and `tyci` binaries for linux and darwin (amd64, arm64)
- Dependabot for Go modules and GitHub Actions
- A pull request template

### Changed
- `WORKFLOW.md` is replaced by `docs/workflow.md`
- Documentation under `docs/` and `TODO.md` is translated to English; Polish remains only as test data in the subagent test plans
- The CI workflow `ci.yml` is now `tests.yaml` and reads the Go version from `go.mod`
- `.golangci.yml`: the `misspell` check no longer forces the US locale, style-only staticcheck checks (ST, QF) are not enforced, and tests are excluded from `errcheck`

### Removed
- Dead code reported by the `unused` linter

### Fixed
- Findings of `golangci-lint` (unchecked errors, deprecated `x/ansi` mode constants, empty branches, redundant conversions and unformatted files), so `lint` passes again (#102)
- Tests no longer depend on the developer's `~/.tyci`, the PTY tests work on Linux CI, and the CI test jobs pass again
