# tyci

**tyci** is a CLI tool that runs AI agents powered by large language models (LLMs).
It provides a multi-turn agent loop with tool execution, session persistence, streaming responses,
and a rich TUI — all configurable through a simple JSON model registry.

## Features

- **Multi-provider support** — OpenAI-compatible, Anthropic, Gemini, and custom API types
- **Agent loop** — model calls, tool execution, iteration, fallback models
- **Tool system** — built-in tools: `bash`, `find`, `read`, `write`, `todo`, `subagent`, `lua`, `wait`, `jobs`, `session_list`, `session_read`, `remind`, `lock`, `skills`, `agents`, `web`
- **Background commands** — a shell command still running after 30s moves to the background; the agent gets its result as a late notice when it finishes
- **Hooks** — run your own commands before and after any tool call, to gate it or feed its result back
- **Project instructions & memory** — `AGENTS.md` plus notes the agent writes for its own future sessions
- **Prompt caching** — Anthropic cache breakpoints on the schemas, system prompt and conversation
- **`@` file completion** — type `@` in the TUI to pick a path
- **Display modes** — `tui` (Bubble Tea terminal UI) and `run` (plain text, one-shot)
- **Session persistence** — automatic save/resume of conversations (JSONL)
- **Streaming** — real-time thought, text, and tool output streaming
- **Agent definitions** — markdown agent files with YAML frontmatter, plus three builtin agents
- **Provider registration** — `tyci provider add` / `provider refresh` CLI to add or sync providers without editing JSON manually

## Installation

### Prerequisites

- Go 1.26.0 or later
- A terminal with true-color support (for TUI mode)
- macOS or Linux — Windows is not a supported target (`internal/readline/read.go` and `tools/bash.go` use unix-only syscalls and will not build on Windows)

### Build from source

```bash
git clone https://github.com/crazy-goat/tyci-agent.git
cd tyci-agent

# Development build (with debug symbols)
make build

# Optimized release build (stripped, smaller binary)
make release

# Minimal build (exclude Anthropic and Gemini providers)
make minimal
```

The binary is named `tyci` in the current directory. Each target stamps a
version into the binary, shown by `tyci --version`: by default the nearest
`git describe` tag, or an explicit one with `make release VERSION=v0.2.0`.

### Install to ~/local/bin

```bash
make install
```

### Update a release binary

`tyci update` downloads the latest release for your platform, checks its SHA-256
against `checksums.txt` and replaces the running binary. The new file is written
next to the old one, so the directory must be writable. A wrong or missing
checksum stops the update and leaves the binary unchanged.

```bash
tyci update                 # install the latest release
tyci update --check         # only show the latest version
tyci update --version v0.9.0  # install a specific release
tyci update --force         # replace a dev build, or re-install the same version
```

Set `GITHUB_TOKEN` or `GH_TOKEN` to avoid the GitHub API rate limit. Restart
`tyci` to use the new version.

## Issue-to-merge workflow

`tyci` can take a GitHub issue to a merged pull request. The chat has four tools:
`workflow_start`, `workflow_status`, `workflow_list`, `workflow_resume` and `workflow_stop`. The issue needs the label
`accepted`, and its author needs write access.

`workflow_start` needs the workflow name, `workflow`, and the positional values of the workflow, `params`, a list of strings. For example: `{"workflow": "issue-to-merge", "params": ["160"]}`. The tool description lists the workflows of the project and of `~/.tyci/workflows/` with their params, as they were at session start. A workflow added later is not in that list. When you ask for a name that is not in it, the tool checks the current workflows and the error lists them. A missing required param makes the model ask you for it. When the model starts a run, the chat shows a line such as `model started /issue-to-merge 160`.

#### More than one repository in one session

The chat can start and watch runs in more than one repository. The open repositories are the repository of the current directory and each repository in `repos` of `~/.tyci/config.json` that has a `path`:

```json
{
  "repos": {
    "acme/api": { "path": "/home/user/work/api" },
    "group/sub/web": { "forge": "gitlab", "url": "https://gitlab.example.com", "path": "/home/user/work/web" }
  }
}
```

- `path` must be an absolute path to a local clone. The `origin` remote of the clone must be the repository of the key. If not, the repository does not open and the error says why.
- Name the repository with `owner/name#N`, for example `acme/api#12`. `workflow_start` also accepts the argument `repo`. A bare `#12` is accepted only when one repository is open. With more open repositories, a bare ref is refused as ambiguous.
- Run ids follow the same rule. With more open repositories, `workflow_start` returns a run id such as `acme/api#17`, and `workflow_list` returns one page for each repository.
- `workflow_status` without a run shows the newest run of the repository of the current directory. `replace_agent` with a bare `<run>/<role>` goes to the repository where the run is active. If the run is active in more than one repository, name the repository: `acme/api#7/worker`.
- A registry entry that does not open (no directory, wrong `origin`) does not count as open. A ref that names it gives the reason.
- Each repository has its own run dir and its own worktrees. All repositories share one `orchestrator.workers` limit.
- Known limits:
  - Project-local hooks, Lua tools, the local cron dir and `mcp.json` come only from the repository of the current directory.
  - The orchestrator works only in the repository of the current directory.
  - The Runs tab, `/stop` and the TUI run views show only the runs of the repository of the current directory. Stop a run of another repository with `workflow_stop`.
  - The worker limit comes from `orchestrator.workers`, and it applies only after the orchestrator starts in the session.

A run can be stopped. The model calls `workflow_stop`. You type `/stop <run> [reason]` in the chat. On the Runs tab, you select a running run, press `x`, then `y`. These stop a run of the current tyci session. `tyci workflow stop <run-id>` stops a run that no live tyci process owns. A stopped run gets the status `stopped`. It keeps its worktree and its pull request, and it cannot be resumed.

The orchestrator can replace a stuck agent. The model calls `replace_agent` with `agent_id` (`<run>/<role>`, for example `run-7/worker`), the `role` of the new agent and a `reason`. The old agent is cancelled first and must stop within 10 s. If it does not stop in time, the call fails and no new agent starts. The old agent was already cancelled, so its step ends as `error` and the state takes its `error` route, or the run fails. If the old agent stops in time, the new agent runs in the same worktree and state visit, and it gets a summary of the old agent's work. Only one replacement is allowed per state visit. The replacement is saved as `replaced` in the run's `state.json`. A subagent cannot call `replace_agent`.

The model calls `workflow_list` to see the runs of the project, newest first. By default it lists only running and paused runs. With `archived: true` it also lists done, stopped and failed runs. `limit` (default 20) and `offset` page the list, and the result gives the `total` and whether `more` runs exist. `tyci workflow list [--archived] [--limit n] [--offset n] [--json]` prints the same list in the current project.

`tyci` has no built-in workflow. Run `tyci workflow init issue-to-merge` in the repository before the first run. The orchestrator also needs the workflow `roadmap` for its oracle step. Run `tyci workflow init roadmap` too. See "Create or change a workflow" below.
The optional workflow `milestone-close` moves the open issues without milestone into a milestone when the last issue of the milestone closes. Run `tyci workflow init milestone-close` to use it. It needs the param `milestone`, for example `workflow_start milestone-close v0.10.0`.
The optional workflow `release` prepares a release of a milestone. Run `tyci workflow init release` to use it. It checks the milestone and CI, asks for a human `yes` in the chat, then writes the CHANGELOG section, merges the pull request, creates the annotated tag, waits for the GitHub release and closes the milestone. It needs the param `milestone`, for example `workflow_start release v0.10.0`. See `docs/release-workflow.md`.
The optional workflow `rebalance` proposes how to spread the open issues without milestone over the open milestones, and creates new milestones when needed. Run `tyci workflow init rebalance` to use it. The proposal is shown as a table in the chat. It writes the new milestones and issue assignments to GitHub only after a human `yes`; a `no` changes nothing. It has no params, for example `workflow_start rebalance`.
The optional workflow `fix-ci` repairs a red default branch. Run `tyci workflow init fix-ci` to use it. It reads the failed CI log of the default branch, redacts secrets from it, and lets a worker fix the code. It verifies the fix with build and tests, pushes it, waits for CI and merges it after green. It has no params, for example `workflow_start fix-ci`.
The optional workflow `dependency-bump` updates the Go dependencies. Run `tyci workflow init dependency-bump` to use it. It commits the go.mod and go.sum changes, verifies them, waits for CI and shows the diff in the chat. It merges only after a human `yes`; a `no` ends the run without a merge. It has no params, for example `workflow_start dependency-bump`.

- Config: `~/.tyci/config.json` (and `.tyci/config.json` for trusted projects)
- Worktrees: `~/.tyci/worktrees/<owner+name>/issue-N`. `<owner+name>` is the full repository path with `+` in place of `/`, for example `crazy-goat+tyci-agent`. A worktree from an older tyci stays in `~/.tyci/worktrees/<name>/`.
- Project files in a worktree: tyci reads each `.tyci` file from the worktree first. If the worktree does not have the file, tyci reads it from the main checkout. The trust answer of the main checkout applies to the worktree. A subagent in a worktree reads the agents, skills, `AGENTS.md` and memory of the project in the same way. A memory note that the worktree does not override is written to the main checkout.
- Setup script: if the file `bin/worktree-setup.sh` in the repository is executable and the project is trusted, tyci runs it once in the new worktree. In an untrusted project tyci creates the worktree and skips the script. If the script fails or the run is cancelled, the run stops and tyci removes the worktree and its branch.
- Run state: `~/.tyci/runs/<owner+name>/<run>/state.json`. Two repositories with the same name, for example `acme/demo` and `other/demo`, get different run dirs (#846). tyci does not move the runs of an older tyci from `~/.tyci/runs/<name>/`. It still reads them when their `repo` field is the current repository. A new run number starts above the numbers of these old runs.
- Run usage: agent steps in `state.json` carry `stats` (tokens, cost, turns); `workflow_status` and the Runs tab show it
- Run artifacts: `~/.tyci/runs/<owner+name>/<run>/artifacts/NNN-<state>/` (one dir per step; checks write `output.log`, agents must write `report.md`)
- Workflows: `.tyci/workflows/<name>/` of a trusted project, then `~/.tyci/workflows/<name>/`. The first directory that exists is used. Each directory holds `workflow.json`, `checks/`, `tasks/` and `prompts/`. Check scripts, task templates and `@file` prompts are read only from that directory. There is no built-in workflow at run time.

A run survives a crash or a kill (`kill <pid>`, `kill -9`). A normal quit (Ctrl+C in the TUI) cancels the active runs and saves them as `failed`, so they are not resumed. `state.json` keeps the owner process (`pid`) and the number of
resumes (`resumed`). It also keeps `entry_pending`. This is `true` after a change to a new state, until the visit of that state is saved. A resumed run counts that visit. When `tyci` or `tyci tui` starts, it resumes nothing by itself.
It pauses every `running` run of the current repository whose owner process is gone (state
`ask`, reason `resume:<state>`). Then the chat shows one question that lists all paused runs
(run id, issue, last step and key, PR) with their answers. Answer `resume` (continue at the
saved state in the same worktree), `stop`, or nothing: a run without an answer stays paused.
A paused run blocks a new run for its issue. The orchestrator watches the paused runs (they
count as workers) and sees how each one ends after the answer, so it never starts a second run
for the issue. An answer `resume` is refused while `orchestrator.workers` runs are active. A `workflow_start` is also refused while `orchestrator.workers` runs are active. The error gives the number of active runs, and tells you to wait for a run (`workflow_status`) or to stop one (`workflow_stop`). The notice
names the limit. An apply or reject of a workflow proposal counts as an active run, so it takes a worker slot too. The run stays paused until you answer again. A run that cannot pause (its workflow has no `ask` state) fails, and the chat
shows a notice for it. With no unfinished runs, start-up does not ask. A `workflow_start` of an issue whose `running` run has
a dead owner (another tyci process stopped) still resumes it. The resumed run counts as a worker. When `orchestrator.workers` runs are active, the start is refused and the run stays stale. A `workflow_start` of an issue whose `running` run has a live owner (another tyci process) is refused. A run resumed 3 times, or a run whose worktree is gone, pauses for an answer.

A failed check script prints a `RESULT`/`STEP`/`WHAT`/`STATE`/`LIKELY CAUSE`/`SUGGESTED`
block to its `output.log`. The run then goes to the `fixer` role, which fixes small problems
and answers `ok` (the step runs again) or `failed`. On `failed` the `oracle` answers
`goto:<state>`, `stop` or `ask <reason>`. After 2 fixer runs and 1 oracle run for the same
step, the run pauses. The limits apply to the states named `fixer` and `oracle`, not to
their agent role. With an open, unmerged PR, `stop`, `goto:merge` and a goto to a state that ends the run pause at `ask` for a human.

The `issue-to-merge` workflow sends an unknown result of the gate `check_done` (the script `checks/issue_done.sh`) to the state `ask_check`. The run does not go to the fixer. A human answers `retry` to run the gate again, or `stop` to end the run. The oracle never answers this pause. A copied workflow does not get this change. To get it, move or delete `.tyci/workflows/issue-to-merge` in the project, then run `tyci workflow init issue-to-merge` again.

### Human review mode

A workflow runs in `auto` mode by default. Set `mode` to `semi` in its
`workflow.json`, or override one workflow in `config.json`:

```json
{
  "workflows": {
    "issue-to-merge": { "mode": "semi" }
  }
}
```

The user config overrides the workflow definition; a trusted project's config
overrides the user config. An omitted mode inherits the earlier setting. An
explicit `auto` overrides `semi`. Other values are errors. New runs save their
resolved mode in `state.json`, so a config change does not change a run's mode
after a restart.

In `semi`, the `review` state's `ACCEPT` outcome enters `human_review` and pauses
for a human. The oracle never answers this state. Answer with `workflow_resume`
in the chat, or `tyci workflow resume <run-id> <answer>`:

- `accept` continues along the workflow's mapped route. In `issue-to-merge`, it
  continues through `lock` and `update` before CI, as an accepted auto review does.
- `fix` runs the mapped code state. Optional text, for example `fix add a nil
  check`, becomes a note to the worker. After the worker answers `done`, the run
  returns directly to human review without another LLM review.
- `decline` follows its mapped route. The template sends it to code too; optional
  text becomes the worker's note, and a successful fix returns to human review.

Human outcomes keep the existing visit counts. Each fix uses another `code`
visit, bounded by its `max_visits` (3 in the template). The pause, decision,
worker note and fix return route use the existing `state.json` and history and
survive a restart. A run waiting in human review keeps a worker slot, including
after a restart and when the worker limit is shared across repositories.
The shared limit reads current saved human reviews at admission, including
reviews started or completed through a standalone CLI process. That process
keeps the reservation while fixing or continuing an accepted review and at a
renewed human-review pause. The reservation is released when the run ends.
When a human fix reaches the visit limit, the run stays at human review with a
limit message. No worker or oracle runs another fix; accept follows the mapped
route, and decline follows its mapped route subject to the same visit limit.
Recovery retries of a failed human fix keep that same code budget. The oracle
may retry the requested code state or return to human review; it cannot advance
the pending request to publishing or CI before a human accepts it.

A semi workflow must have a state named `human_review` with the dedicated
`"human_review": true` kind and explicit `accept`, `fix` and `decline` routes:

```json
"human_review": {
  "human_review": true,
  "on": { "accept": "lock", "fix": "code", "decline": "code" }
}
```

`tyci workflow validate <name>` checks the effective mode and these routes.
Existing workflow copies need this state before enabling semi mode. To get the
updated template, move the old `.tyci/workflows/issue-to-merge` aside and run
`tyci workflow init issue-to-merge` again.

### Pauses and the oracle

The `oracle` agent answers a pause at an `ask` state before a human sees it. The oracle answers one of these forms. The key line is the first line that starts with one of them; the other lines give the reason:

- `retry`: the run tries the work again.
- `retry <note>`: the run tries again. The note goes to the worker prompt.
- `goto:<state>`: the run continues at that state.
- `stop`: the run ends without a merge.
- `ask`: a human must decide.

Each oracle answer is a history step in `state.json` and a notice, for example `workflow run 606: oracle answered retry: CI runner has exception_ignore_args=On`. A run gets at most 2 oracle answers. Set `defaults.oracle_answers` in the workflow to change the limit. Set it to `0` to turn the oracle off.

The oracle reads the task file `tasks/ask.md` of the workflow. `tyci workflow init` copies it when the template has an `ask` state. A workflow with an `ask` state that does not set `"human": true` needs this file, unless `defaults.oracle_answers` is `0`. `tyci workflow validate` reports the file when it is missing.

An oracle state with `"saves": true` saves its answer as `output.txt` in its artifact dir, and the state writes no `report.md`. The next state reads the answer. The builtin `milestone-close` and `rebalance` templates set this flag. A workflow with no `saves` flag saves the answer of the tasks `pick_critical`, `rebalance_split` and `plan`. A check reads the path of the newest saved answer from `TYCI_ANSWER`.

The oracle never answers these pauses. A human answers them:

- a pause at an ask state with `"human": true`,
- an apply or reject of a workflow proposal,
- a merge to a protected branch, and an oracle answer that moves the run to a guarded state. A state with `"guard": true` is guarded. In a workflow with no `guard` flag, the state named `merge` is guarded,
- a step that ends the run, or a step of the `oracle` agent, while the run has an open PR. The oracle can propose the step, and a human confirms it.

An answer that is not valid, and an oracle error, go to a human. The pause message gives the reason. A pause that waits for a human says `needs a human` in the notice and on the Runs tab.

### Create or change a workflow

Run `tyci workflow init issue-to-merge` to create the workflow `issue-to-merge` from the
template. The command writes `.tyci/workflows/issue-to-merge/` in the repository. The
directory holds `workflow.json`, the check scripts in `checks/`, the task templates in
`tasks/` and the role prompts in `prompts/`. Change the files in that directory.

Run `tyci workflow init <template> [name]` to use another name. The command never
overwrites an existing directory. It does not change `.tyci/config.json`. `--dir <path>`
selects the repository. A run in a trusted project then uses the workflow directory.

A file `prompts/<role>.md` sets the prompt of the agent states of that role. It replaces
`roles.<role>.prompt` in `.tyci/config.json`. A state with its own `prompt` keeps that prompt.
A role other than `worker`, `review`, `fixer`, `oracle` or `planner` still needs a `roles` entry in
`.tyci/config.json`.

An agent state can set its own prompt for that state only:
`"prompt": "@prompts/<file>.md"` (relative to the workflow directory; no
absolute path, no `..`, no symlink).

A workflow declares its positional params in `workflow.json`, in the list `params`. Each param has a `name`, a `description` and `required`. A name matches `^[a-z][a-z0-9_]*$`. A run gets the values as strings, in the order of the params. Extra values are an error. A missing required value is an error that names the param.

The task templates read a value as `{{.Params.<name>}}`. The param `issue` is the issue number of the run. A workflow without an `issue` param has no issue. Its worktree and branch are named after the run id, `run-<run id>`. `tyci workflow status` shows the params of a run.

Migration: a `workflow.json` without `params` cannot start with an issue. The CLI command `tyci workflow run` and the orchestrator send one issue number, and they bind it to the param named `issue` only. The chat tool `workflow_start` sends the `params` that the model gives, in their order. To migrate, add `"params": [{"name": "issue", "description": "GitHub issue number", "required": true}]` to `workflow.json`. The start fails until the param exists.

The `post_review` check state of a custom workflow must have a `default` key, or one key for each answer of `post_review.sh`.
The answers are `ok`, `skip` and `fail`.
The script answers `skip` when the run has no review step, for example a run that continues an open PR.
If a needed key is missing, the run fails with `unknown transition key "<key>" in state "post_review"`.

### Start a workflow from the TUI

Type `/<name>` and the params in the chat to start a workflow. For example, `/issue-to-merge 160`. The line does not go to the model. The params are positional. Their order is the order of `params` in `workflow.json`. You can start a workflow while the model is busy. The running turn is not changed.

- Type `/` at the start of the input to open the list. The list shows the builtin commands and the workflows. Each workflow row shows its params and its source: `project` or `home`. Up and Down move the highlight. Tab takes the highlighted row. Enter takes it too, unless the typed name is already the full name of the row. Esc closes the list. The list narrows while you type.
- A workflow that does not load is listed with the reason. Its row cannot be taken into the input.
- If a required param is missing, the run does not start. The model asks you for the value. Then the model starts the run.
- `/workflow <name> [params]` always starts a workflow. Use it for a workflow whose name is a builtin command.
- The builtin commands are `btw`, `compact`, `exit`, `msg`, `new`, `plan`, `resume` and `workflow`. A workflow with one of these names is an error. tyci shows the error at start-up and in the list. Start that workflow with `/workflow <name>`.

### Plan with a planner

Type `/plan [topic]` in the chat to start a planner. The topic is the first message to the planner. Without a topic, the planner asks you what to plan. Each `/plan` starts one new planner. Several planners can run at the same time.

- A planner works in its own git worktree under `~/.tyci/worktrees/`. It does not change your checkout.
- A planner does not take a worker slot of the orchestrator.
- A notice shows the job id and the worktree of the planner when it starts.
- The planner stays open until tyci exits. You can resume it after its answer, in the agent view or with the chat tool `resume`. Each resumed turn works in the planner worktree, under the planner policy.
- When tyci exits, a turn that still runs is stopped first. Then the worktree of a planner with no change is removed.
- When tyci exits, the worktree of a planner that changed a file is kept, with its branch `plan-<id>`. A notice on the terminal shows the path.
- The planner rules for issues (no milestone, no `accepted` label, an issue only after you say "create it") live only in its prompt, and its `bash` tool is not sandboxed, so tyci does not enforce these rules.

### Workflow proposals

When the workflow cannot handle a failure, or the same step failed with the same cause
in an earlier run, the fixer writes `proposal.md` and `proposal.patch` (a diff of the
repository's `.tyci/workflows/<name>/` files only) in its artifact dir. When the run pauses, the notice
says so and `workflow_status` shows the summary and the patch under `proposal` (a long
patch is cut; `patch_file` is the path of the full patch that `apply` uses). Answer
`apply` or `reject` with `workflow_resume`:

- `apply`: tyci makes the branch `tyci/proposal-<run>-<hash>` from the default branch in a
  temporary worktree, applies the patch, pushes and opens a PR. The default branch must
  contain `.tyci/workflows/<name>/workflow.json`, or the apply fails: commit the workflow
  first. A patch that changes a file outside `.tyci/workflows/<name>/` (also as the source
  of a rename) is refused. Your checkout does not change. When the run used a workflow
  from `~/.tyci/workflows/`, `apply` is refused: a proposal changes only the repository's
  `.tyci/workflows/<name>/` files.
  When `gh pr create` fails, tyci deletes the pushed branch, so you can try again.
- `reject`: nothing changes; the proposal is recorded in
  `~/.tyci/runs/<owner+name>/rejected-proposals` and is not shown again.

The run stays paused after either answer and waits for its normal answer.

When a fixer answers `ok`, the run does not pause. If the run then ends, tyci sends a
notice that names the proposal. The run is done, so you cannot answer the proposal.
Its files stay in the artifact dir.

When a run fails, the notice names the step where it stopped. If a fixer answered `ok`
before the failure, the notice also names its proposal.

See [docs/dogfooding.md](docs/dogfooding.md) for the full runbook.

Orchestrator keys (section `orchestrator`; the project file wins key by key):

| Key | Default | Rule |
|---|---|---|
| `orchestrator.workers` | 3 | integer >= 0; 0 = unlimited |
| `orchestrator.plan_timeout_sec` | 0 | integer >= 0; 0 = no timeout |
| `orchestrator.accepted_label` | `accepted` | non-empty string |
| `orchestrator.auto_close` | `true` | `false` = when the last issue of a milestone closes, only the chat line is shown; `true` = start `milestone-close` once |

An invalid value stops the orchestrator start and the message names the key and the file.

#### GitLab repositories

The orchestrator and the workflows read GitHub by default. To use a GitLab project, add it to `repos` in
`~/.tyci/config.json`. Set `forge.repo` to the same path, or keep `"auto"` (see below):

```json
{
  "forge": { "repo": "group/project" },
  "repos": { "group/project": { "forge": "gitlab", "url": "https://gitlab.example.com" } }
}
```

- tyci reads the token from `TYCI_GITLAB_TOKEN`, else from `GITLAB_TOKEN`. It sends the token in the `PRIVATE-TOKEN` header and never writes it to a log, an error or a transcript.
- `url` must start with `https://`. A project file `.tyci/config.json` cannot set `repos`, because the token goes to `url`.
- tyci uses the GitLab REST API v4. It does not use `glab`.
- A merge request is a change, a pipeline is its check, and a project milestone is a milestone. A user with Developer access or more can write.
- `forge.repo` `"auto"` (or empty) reads the `origin` remote. A remote on the host of a `repos` URL, with a path that is a `repos` key, selects that GitLab project. The remote can be `https://`, `ssh://` or `git@host:group/project.git`.
- Do not use the milestone titles `None`, `Any`, `Upcoming` or `Started`. GitLab reads them as filter keywords, so tyci does not support them.
- The check scripts call the hidden command `tyci forge` on a GitLab project, not `gh`. The run gives them `TYCI_FORGE=gitlab` and `TYCI_BIN` (the path of the tyci binary).
- These workflows work on GitLab: `issue-to-merge` and `dependency-bump`. The findings step of `issue-to-merge` creates GitLab issues.
- These workflows work only on GitHub: `fix-ci`, `milestone-close`, `rebalance` and `release`. On GitLab, their first GitHub-only step returns its failure result and tells a human to do the step by hand. Set `orchestrator.auto_close` to `false`, so the orchestrator does not start `milestone-close`.
- `issue-to-merge` continues only a merge request from the run branch `issue-<N>`. GitLab gives no closing issues, so a merge request from another branch is not found.
- The check `ci-ok` is the head pipeline of the merge request. The merge needs a passed pipeline of the head commit. A skipped pipeline or a manual pipeline is not a pass, so the run waits.
- A workflow copy in `.tyci/workflows/` from an older tyci does not get the GitLab path. Its scripts and its findings task still call `gh`, so do not use it on GitLab. Move or delete the copy, then run `tyci workflow init <name>` again.

### Headless CLI

Use the `workflow` commands to run and check a workflow from a terminal or a script. These commands do not open the chat or the TUI. They never ask for an answer.

| Command | Action | Exit code 0 | Exit code 1 |
|---|---|---|---|
| `tyci workflow run <name> <issue>` | Run a workflow for a GitHub issue | `done` or `paused` | `failed` or invalid |
| `tyci workflow resume <run-id> <answer>` | Answer a paused run, then wait like `run` | `done` or `paused` | `failed`, a bad answer, or a run that is not paused |
| `tyci workflow validate <name>` | Check a workflow. Do not start a run. | valid | invalid or unknown |
| `tyci workflow status <run-id>` | Show the saved state of a run | `running`, `paused`, `done` or `stopped` | `failed`, unknown or ambiguous |
| `tyci workflow stop <run-id>` | Stop a running run that no live tyci process owns | `stopped` | not running, owned by a live process, unknown or ambiguous |
| `tyci workflow list` | List the runs of the project, newest first. `--archived` adds finished runs. | listed | an error, for example a bad `--limit` |

- The second argument of `run` is the issue number. Example: `tyci workflow run issue-to-merge 191`.
- `run` and `validate` take a workflow name, not a file path.
- Use `--dir <path>` with `run` and `validate` to select the repository. The default is the current directory.
- Use `--json` to print one JSON object on stdout. Progress and warnings go to stderr.
- `run` writes a debug log to `~/.tyci/debug/`. Use `--no-debug` to turn it off.

The `run` command waits until the run ends or pauses at an ask or human review state. A paused run is not an error. The command then prints `waiting at ask state <name>` on stderr. Answer the paused run with `workflow_resume` in the chat or `tyci workflow resume`.

This example shows the JSON output of a run that paused at an ask state:

```bash
tyci workflow run issue-to-merge 191 --json
```

```json
{"run_id":"#17","workflow":"issue-to-merge","state":"ask","status":"paused","state_file":"/home/user/.tyci/runs/tyci-agent/17/state.json"}
```

A failed run adds the field `error` with the reason. `validate` prints the list of problems in the field `errors`.

If the project is not trusted, tyci skips the workflows in `.tyci/workflows/` and prints a note on stderr. Run `tyci tui` in the directory to get the trust question. Or edit `~/.tyci/trust.json`.

The agents of a run use the same providers, hooks, Lua tools and MCP servers as `tyci run`. In a project that is not trusted, tyci does not load the project-local hooks, Lua tools and MCP servers.

`validate` checks the workflow the same way a run checks it. It does not start a run or change a file.

A run has a number that counts up for each repository: `#1`, `#2`, and so on. Runs made before this change keep their old id, `YYYYMMDD-HHMMSS-<issue>`. `status` and `stop` accept the number with or without `#`, and the old id.

`resume` works on a run of the repository of `--dir`. Use the run number without `#` in a shell, because the shell reads `#` as the start of a comment.

`status` searches the runs of every repository under `~/.tyci/runs/`, so it needs no `--dir`. If `tyci daemon` runs, `status` asks the daemon over its socket. If the daemon does not answer, `status` reads the run files. Two repositories can each have run `#17`. Then the number is ambiguous: the command fails and lists the state files of the matching runs. Use the old id of the run instead.

### Daemon

`tyci daemon` runs tyci in the foreground without a chat. It polls at an interval and starts workflow runs. It has three triggers:

| Trigger | When | Workflow |
|---|---|---|
| `issue` | An open issue of the lowest `vX.Y.Z` milestone has the accepted label, and its author has write access. | `issue-to-merge` |
| `ci_failure` | The newest completed CI run on the default branch failed. | `fix-ci` |
| `cron` | A job in `cron.json` is due. The daemon does a cron tick every minute. | the cron job |

- The `issue` and `ci_failure` triggers watch only the repositories in `daemon.repos`. The repository of `--dir` needs only its name in this list. Each other repository also needs `repos.<owner/name>.path` in `~/.tyci/config.json` (see "More than one repository in one session"). The daemon writes a log line for each repository that it cannot open, and skips it. An explicit `forge.repo` applies only to the repository of `--dir`. Each other repository polls its own forge repository. Without repositories, the daemon runs the cron trigger only.
- Project-local hooks, Lua tools, the local cron dir and `mcp.json` come only from the repository of `--dir`. This is a known limit.
- The `ci_failure` trigger reads the CI workflow `TYCI_CI_WORKFLOW`. The default is `tests.yaml`, the same as `ci_failure.sh`. A cancelled, skipped or neutral CI run does not count.
- The daemon keeps no database. A run file in `~/.tyci/runs/` stops a second run for the same issue. This is also true after a restart.
- A `fix-ci` run that the daemon starts keeps the head SHA of the red CI run in its run file (`trigger`). The daemon starts only one `fix-ci` run for a SHA, also when CI runs again on the same SHA and also after a restart.
- The daemon does not start a `fix-ci` run in these cases:
  - A `fix-ci` run of the repository is running or paused.
  - The newest `fix-ci` run since the last green CI run failed or was stopped.
  - 3 `fix-ci` runs started since the last green CI run.

  "The last green CI run" is the last green CI run that the daemon saw, or the daemon start.

  A green CI run on the default branch, or a daemon restart, ends this limit. The daemon writes one log line when the limit stops a `fix-ci` run.
- In each issue comment, the daemon replaces token-like text (for example `ghp_...` or `Bearer ...`) with `***`.
- The daemon starts a maximum of `daemon.workers` runs at the same time.
- If a run stops at an ask state, the run stays paused. No timeout ends it. The daemon writes one comment on the issue. Then a human continues the run with `tyci workflow resume <run-id> <answer>`.
- If a run fails, the daemon writes one comment on the issue and does not start the run again. A `fix-ci` run has no issue, so the daemon only writes its log.
- If the forge gives an error, the daemon writes it to the log and tries again at the next interval.

Only one daemon runs for each user. A second `tyci daemon` stops with `daemon already running (pid N)`. The daemon writes its log to stderr. Ctrl+C or SIGTERM stops the polls. The daemon waits 30 seconds for the runs, then it stops. A run that did not end stays `running`, and the next daemon start continues it.

Configure the daemon in the `daemon` section of `~/.tyci/config.json`. A key in the project `.tyci/config.json` replaces the same key of the user file.

```json
{
  "daemon": {
    "enabled": true,
    "poll_interval": "60s",
    "workers": 3,
    "triggers": {"issue": true, "ci_failure": true, "cron": true},
    "repos": ["crazy-goat/tyci-agent"]
  }
}
```

| Key | Default | Meaning |
|---|---|---|
| `enabled` | `true` | If `false`, `tyci daemon` does not start. |
| `poll_interval` | `"60s"` | The time between two polls of the forge. The minimum is `5s`. |
| `workers` | `3` | The maximum number of runs at the same time. `0` means no limit. |
| `triggers` | all `true` | Turn one trigger on or off. |
| `repos` | none | The `owner/name` repositories that the `issue` and `ci_failure` triggers watch. |

The daemon answers JSON-RPC 2.0 on the unix socket `~/.tyci/daemon/daemon.sock`. The socket directory has the mode `0700` and the socket has the mode `0600`. Each request and each answer is one line of JSON. The daemon has no TCP port.

| Method | Params | Result |
|---|---|---|
| `status` | none | The pid, the start time, the repositories, the worker limit, the runs of the daemon, and the last poll of each trigger |
| `runs.list` | none | The `running` and `paused` runs of the repositories, with the ask text of a paused run |
| `runs.get` | `{"run": "<run-id>"}` | The saved state of the run and the path of its state file |

This example asks the daemon for its status:

```bash
echo '{"jsonrpc":"2.0","id":1,"method":"status"}' | nc -U ~/.tyci/daemon/daemon.sock
```

### MCP server

`tyci mcp serve` is an MCP server on stdin and stdout. Another program, for example Claude Code, can use it to read the tyci runs. To add it to Claude Code, run this command in the project directory:

```bash
claude mcp add tyci -- tyci mcp serve
```

The server has two tools. Both tools are read-only. No tool starts, changes or stops a run.

| Tool | Arguments | Result |
|---|---|---|
| `tyci_runs_list` | none | The `running` and `paused` runs as JSON, the same as `runs.list` |
| `tyci_run_status` | `{"run": "<run-id>"}` | The saved state of the run and the path of its state file as JSON, the same as `runs.get` |

- If `tyci daemon` runs, the tools ask the daemon over its socket. Then `tyci_runs_list` lists the runs of the daemon repositories.
- If no daemon answers, the tools read the run files in `~/.tyci/runs/`. Then `tyci_runs_list` lists the runs of the repository of the current directory. Outside a repository, the list is empty.
- `tyci_run_status` finds a run of any repository, the same as `tyci workflow status`.
- The server writes its log to stderr. Stdout carries only the protocol messages.

## Quick Start

### 1. Configure a provider

On first run, `tyci` auto-fetches the provider catalog from [models.dev](https://models.dev)
and caches it to `~/.tyci/providers.json`. To pull the latest catalog at any time:

```bash
tyci provider refresh
```

For custom endpoints, add a provider manually:

```bash
tyci provider add my-provider \
  --api openai \
  --url https://api.example.com/v1 \
  --token $MY_API_KEY
```

The API key is stored in `~/.tyci/auth.json` (permissions `0600`); only model
definitions are kept in `~/.tyci/model.json`.

Or edit `~/.tyci/model.json` directly:

```json
{
  "my-provider": {
    "my-model": {
      "uri": "openai://my-model@$MY_API_KEY@api.example.com/v1"
    }
  }
}
```

URI format: `<api-type>://<model>@<token-or-env-var>@<base-url>`

Supported wire protocols are `openai` (Chat Completions), `anthropic`,
`gemini`, and `responses`. For a per-model Responses API override, keep the
provider scheme as `openai` and add `?api=responses`; for example:

```text
openai://GPT 5.6 Luna@@api.nexos.ai/v1?api=responses&reasoning=xhigh
```

`reasoning=xhigh` is forwarded as `reasoning: {"effort":"xhigh"}` by the
Responses connector. The same option also works for other protocols:
`openai` (Chat Completions) sends it as `reasoning_effort` (a number is not
sent); `gemini` maps `low`, `medium`, `high` to a `thinkingConfig` budget of
1024, 4096 or 16384 tokens, or takes a number as the budget; other words
(for example `xhigh`) are ignored there. `anthropic` ignores the option,
because thinking blocks are not yet sent back in tool loops. The bare `responses://...` scheme is accepted as an alias.

`?fallbacks=false` is forwarded verbatim as a `?fallbacks=false` query
parameter on the outgoing request, for gateways like Nexos that read it to
disable their own server-side provider fallback for that request. It merges
with `api=` and `reasoning=` without dropping or duplicating either. This is
unrelated to tyci/OpenCode/Pi's own application-level fallback lists (which
model to try next when a request fails) — those stay configured separately.

### 2. Run the agent

Set the model in `~/.tyci/config.json`. The format is `provider/model`:

```json
{"default_model": "my-provider/my-model"}
```

Run a one-shot prompt, or start the TUI:

```bash
# One-shot prompt
tyci run --prompt "What is the capital of France?"

# TUI mode (rich terminal UI)
tyci tui
```

The sidebar (Ctrl+T) has a width you can change. Shift+Left makes it wider and Shift+Right makes it narrower, one column per press. With the sidebar focused, `<` and `>` do the same. The width is a percentage of the terminal width, and it is saved globally in `~/.tyci/tui-state.json` (`sidebar_width_percent`, default `40`). The sidebar keeps at least 36 columns and the chat keeps at least 40.

Focus moves between the sidebar and the chat only by a mouse click or by Shift+Tab. Shift+Tab also opens a closed sidebar. Left and Right switch the sidebar's tabs while the sidebar has focus. At the first tab Left does nothing, and at the last tab Right does nothing. No other key moves focus.

The Runs tab lists the workflow runs, active runs first, then at most the 5 newest finished runs. Each run row unfolds into the agents that work for it, with Enter or a click; the agents are read-only and show their description, indented by depth. An agent that waits for an answer shows `asks: <question>`. A running agent is green, an agent that missed its ping is yellow, a failed agent is red and a done agent is grey. Agents that have no run are listed under the `ad-hoc` row, which unfolds with Enter like a run row. Up and Down select a row. Enter on an agent row opens the log of that agent in a viewer titled `<run> / <agent>`. The viewer follows the log while the agent runs. An ad-hoc agent has no log and shows `(no log yet)`. Esc closes the viewer. Esc returns to the input.

The Bus tab lists the recent messages of the bus, newest first. One line shows the state (`📤` sent, `📥` received, `❌` failed), the sender, the receiver (`*` for a broadcast) and the text. A long line ends with `...`. Up and Down select a message. Enter opens a preview pane under the list that shows the full text. PgUp and PgDn scroll the pane. Enter again closes it. Secrets in the text are redacted.

Click a tool or thinking line in the chat to show its body below the line. A tool body shows its arguments and its output, and a running tool shows its live output. A body of more than 20 lines shows only its newest lines, with a `... N more lines` line first. A thinking body shows the full text. Click the line again to fold the body. The hint at the end of the line says `- click to expand` or `- click to fold`. A click in an agent view works the same way. The header line of a block keeps its row when its body opens, also at the bottom of the transcript. The view then leaves the bottom and does not follow new output until you scroll down.

Press Enter on a subagent in the Subagents list to open its conversation. Text you type there goes to that agent: a running agent reads it as a message before its next turn. A finished agent is resumed with the text, but only after a second Enter, which shows the context size and the estimated cost first; any other key cancels. A resumed agent is a side conversation, so its reply does not change its workflow run. Only an agent of a run in the `done` or `paused` state, or an agent of no run, can be resumed. The resume is refused when the worktree of the run is gone, or when a state file of a run cannot be read. The resumed job is listed under the job it continues, marked with `↻`. A resumed role agent keeps its role policy and its worktree.

## Run transcripts

Every agent visit of a flow run writes its messages to
`~/.tyci/runs/<owner+name>/<run>/agents/NNN-<role>.jsonl` (session JSONL format,
file mode 0600) and a `.md` dump with the same base name (mode 0644, built from the redacted events). `NNN` is `agent_seq` from `state.json`. A resumed run starts a
new file; old files are never appended to.

Secrets are removed before the bytes reach the disk: provider keys from
`auth.json` and the environment, and common token shapes (GitHub, `sk-`, AWS,
bearer headers, `*_TOKEN=`/`*_PASSWORD=` style values, private keys). They show
as `[REDACTED]`. Redaction is best effort; do not rely on it for secrets of
other shapes.

Runs with status `done` or `failed` whose `state.json` is older than
`logs.retention_days` are deleted at start and every 24 hours. The default is
30. Set `{"logs": {"retention_days": 0}}` in `~/.tyci/config.json` to keep all
runs. A negative value is a config error.

## Directory Layout

```
~/.tyci/
├── providers.json      # Cached models.dev provider catalog (auto-downloaded)
├── nexos-models.json   # Cached nexos API prices and limits (refreshed every 6 h)
├── model.json          # Custom provider / model definitions (from `provider add`)
├── auth.json           # API keys per provider (permissions 0600)
├── agents/             # Markdown agent definitions (<name>.md, global)
│   └── .managed.json   # sha256 bookkeeping for the builtin definitions (see below)
├── history             # Readline history file
├── tui-state.json      # TUI UI state, e.g. the sidebar width (written by the TUI)
├── debug/              # Debug logs (when --no-debug is not set)
├── sessions/           # Auto-generated session files (JSONL)
└── worktrees/          # Fixed-path issue worktrees (<owner+name>/issue-N)
```

## CLI Reference

### Commands

| Command | Description |
|---------|-------------|
| `run` | One-shot prompt (requires `--prompt`) |
| `tui` | Rich terminal UI (Bubble Tea) |
| `provider` | Manage provider settings |
| `cron` | List and run scheduled prompts |
| `daemon` | Run without a chat: start runs for accepted issues, a red default branch and cron jobs |
| `remind` | List or cancel one-shot reminders |
| `completion` | Generate shell completion script |

### Version

```bash
tyci --version
```

Prints the version of the running binary, which depends on how it was built:

- A **release binary** (`.github/workflows/release.yaml`) stamps the release
  tag, for example `tyci version v0.2.0`.
- The **Makefile targets** `build`, `release` and `minimal` stamp the output of
  `git describe --tags --always --dirty` — for example `v0.2.0-12-gabc1234`,
  `v0.2.0-dirty`, or a bare commit hash when no tag is reachable. Without Git
  they stamp `dev`. Pass `VERSION=v0.2.0` to pin it:
  `make release VERSION=v0.2.0`.
- A binary with **no stamp** reports the main-module version the Go toolchain
  recorded: a tag for a build at an exact tag, or a pseudo-version for a commit
  after a tag, as produced by `go install` or a plain `go build`.
- A build with **no version information at all** (`go build -buildvcs=false`, a
  source tarball) reports `dev`.

Please include the `tyci --version` output in bug reports.

### Common Flags

These flags work with `run` and `tui`:

| Flag | Default | Description |
|------|---------|-------------|
| `--max-retries` | `5` | Max retries on transient errors (0 to disable) |
| `--max-iterations` | `-1` | Max tool-call iterations (-1 = unlimited) |
| `--history-file` | `""` | Path to history file (default: `~/.tyci/history`) |
| `--session` | `""` | Session file path (default: auto-generated in `~/.tyci/sessions/`) |
| `--no-session` | `false` | Disable session persistence |
| `--no-debug` | `false` | Disable API request/response debug logging |

The debug log is on by default. It is written to `~/.tyci/debug/`. Use `--no-debug` to turn it off.

### `run` flags

| Flag | Default | Description |
|------|---------|-------------|
| `--prompt` | `""` | **Required.** Prompt for a one-shot response |

### Subcommands

#### `tyci provider list`

List registered providers. Providers marked with `✓` are configured (have
an API key in `auth.json` or a token in their URI); otherwise they are shown
as `not configured`.

```bash
tyci provider list
```

Use `--models` to also list each provider's models:

```bash
tyci provider list --models
```

#### `tyci provider add <name>`

Add a custom provider (fetches models from the API, saves the key to
`~/.tyci/auth.json`, writes models to `~/.tyci/model.json` without tokens).

```bash
tyci provider add my-provider \
  --api openai \
  --url https://api.example.com/v1 \
  --token $MY_API_KEY \
  [--test] [--test-model <model>]
```

- `--api` — API type: `openai`, `anthropic`, `gemini`
- `--url` — API base URL
- `--token` — API key or `$ENV_VAR` reference
- `--test` — Test connectivity after adding
- `--test-model` — Model to test with (default: first model)

For a model that requires Responses API, add `?api=responses` (and optionally
`&reasoning=xhigh`) to its URI in `~/.tyci/model.json`.

#### `tyci provider refresh`

Refresh the cached provider catalog from models.dev.

```bash
tyci provider refresh [--provider <id1,id2,...>] [--dry-run]
```

#### `tyci provider auth`

Manage API keys stored in `~/.tyci/auth.json`.

```bash
tyci provider auth set <provider> [<key>]
tyci provider auth get <provider>
tyci provider auth list
tyci provider auth rm <provider>
```

#### Markdown agent definitions

An agent can be declared as a markdown file with
YAML frontmatter. The body becomes the agent's system prompt — by default *appended*
as a role on top of the standard subagent prompt (see `system_prompt_mode` below), so
you only need to describe what the agent specializes in, not restate its contract.

tyci reads definitions from two locations. A project definition overrides a global
definition with the same name:

- `./.tyci/agents/<name>.md` — project-local, committed with the repo
- `~/.tyci/agents/<name>.md` — global

```markdown
---
description: Reviews Go diffs for correctness
model: anthropic/claude-sonnet-5
tools: read, find, bash
# max_iterations is accepted for compatibility but ignored; subagents are unlimited
max_iterations: 20
---

You review Go diffs. Report only defects that change behavior.
```

| Field | Effect |
|-------|--------|
| `description` | Listed in the parent's system prompt so the model knows the agent exists |
| `model` | Model the child runs on (`provider/model`); overridden by a per-call `model` |
| `tools` | Comma-separated whitelist; enforced in the child's schema *and* at call time |
| `max_iterations` | Legacy compatibility field; ignored for subagents, which run until completion or cancellation |
| `temperature` | Sampling temperature, `0`–`2`. `0` is a real value ("deterministic"), not "unset" |
| `fallback` | Models tried in order when the primary fails; an unresolvable spec is skipped, never fatal |
| `system` | Optional — overrides the markdown body as the *source text* used for the system prompt (still subject to `system_prompt_mode` below) |
| `system_prompt_mode` | `append` (default) or `replace` — see below |

`system_prompt_mode` controls how the body (or `system`, if set) is combined with the
standard subagent system prompt (contract, date/cwd/OS, tool descriptions, the
project's `AGENTS.md`, available skills):

- `append` (default): the body is a **role** layered on top of that standard prompt —
  the agent keeps the subagent contract and every bit of environment context, and only
  needs to describe its specialization.
- `replace`: the body **is** the entire system prompt, verbatim. Full control, but full
  responsibility for restating anything the agent needs — including the subagent
  contract and `AGENTS.md` — since none of it is added automatically.

Omitting `system_prompt_mode` is equivalent to `append`. This is a deliberate behavior
change: earlier versions always replaced the whole prompt with the body, which silently
dropped the project's `AGENTS.md` and the subagent contract — harmful for an agent that
writes to the repo. Definitions that relied on full replacement must now set
`system_prompt_mode: replace` explicitly.

Invoke one with the `subagent` tool: `subagent(agent: "reviewer", task: "...")`.
An unknown agent name is an error, not a silent fallback. `subagent` is never granted
to a child, even if listed in `tools` — subagents cannot spawn subagents.

A `temperature` outside `0`–`2` makes the whole definition unparseable, and unparseable
definitions are skipped silently — the agent simply will not appear in the list.
Anthropic accepts only `0`–`1`; the narrower limit is enforced by its API, not here,
since a definition does not know which provider it will ultimately run on.

##### Builtin agents

tyci ships three ready-to-use definitions baked into the binary — `locator`, `reviewer`,
`implementer` — so `subagent(agent: "locator", ...)` works with no setup. On every
startup tyci unpacks them into `~/.tyci/agents/`, updating any that changed in a newer
tyci release, **but only for files it can prove it last wrote and you have not touched**:

- Never edited a builtin file? It gets updated automatically when you upgrade tyci.
- Edited it yourself (even a whitespace change)? That freezes it — permanently. tyci
  will never overwrite it again on its own, so your edit is safe across every future
  upgrade. Copy it to `.tyci/agents/` (project-local) if you want your own version to
  win over a future global one instead.
- Deleted it? That is respected as a deliberate choice, not resurrected on the next run.
  To restore it, remove its entry from `~/.tyci/agents/.managed.json`. The next start of
  tyci writes the stock file again.

The builtin definitions deliberately omit `model`, so they inherit whatever model the
parent agent is running on and work unmodified with every provider — nothing to
configure to try them.

#### `tyci cron`

List and run the scheduled prompts created by the agent's `cron` tool (jobs live in
`~/.tyci/cron.json`, plus a project-local `.tyci/cron.json` when the project is trusted).

```bash
tyci cron list                 # List scheduled jobs: schedule, next/last run, status
tyci cron run <name>           # Run one job immediately, regardless of its schedule
tyci cron run_now <name>       # Alias for `run`
tyci cron tick                 # Run every job that is currently due, then exit
```

Schedules are `every 30m`, `at 07:30` and the one-shot `in 5m`; a one-shot job is removed after it runs. The tool stores a one-shot job in `cron.json` as `once <RFC3339>`; write that form if you edit the file by hand, because `in 5m` there would move on every load.

Normally, jobs only fire while some tyci session (the TUI) is open — that
session runs a scheduler that ticks every minute in the background. `tyci cron tick`
is the standalone alternative: a single check-and-dispatch that needs no session at
all, meant to be invoked periodically by the OS's own scheduler (a `cron` entry, a
`launchd` job, a systemd timer) so scheduled prompts keep firing even when nobody has
tyci open. It always exits `0` once the check has run; an individual job's failure is
recorded in that job's own log and status, not surfaced as `tick`'s exit code.

Two `tick` invocations (or `tick` overlapping a live session's own ticker) racing the
same due job is expected and handled: `tick` takes an exclusive, non-blocking
cross-process lock before dispatching, so an overlapping invocation just prints
`another tick is already running, skipping` and exits `0` instead of double-running
anything.

`list` and `tick` resolve project-local `.tyci/cron.json` jobs from the current
directory, same as any other tyci command — but a crontab/launchd/systemd entry runs
with its own cwd (commonly `$HOME`), not your project's. Either `cd` into the project
first, or pass `--dir <project>` explicitly. Example crontab entry to check every 5
minutes:

```
*/5 * * * * cd /path/to/project && /path/to/tyci cron tick >> ~/.tyci/cron-tick.log 2>&1
# or, equivalently:
*/5 * * * * /path/to/tyci cron tick --dir /path/to/project >> ~/.tyci/cron-tick.log 2>&1
```

#### Reminders

A reminder is a one-shot notice for the orchestrator. It lives in its own file,
`~/.tyci/reminders.json`, not in `cron.json`. Use `cron` for repeating schedules;
a reminder is one-shot only.

```json
{
  "reminders": [
    {
      "id": "3f9a1c2e",
      "text": "check the PR",
      "dir": "/path/to/project",
      "fires_at": "2026-10-09T10:20:00+02:00",
      "created_at": "2026-10-09T10:00:00+02:00",
      "delivered": true
    }
  ]
}
```

The `when` of a reminder takes one of these forms:

- `in 20m`: after a duration from now.
- `at 15:00`: at a local time today, or tomorrow when that time has passed.
- `once 2026-10-09T12:00:00Z`: at an RFC3339 time. Write this form if you edit the file by hand.

##### Using remind

The chat tool `remind` has three actions:

- `add` with `when` and `text`: stores a reminder and returns its `id`.
- `list`: lists the reminders that are not delivered yet.
- `cancel` with `id`: removes a reminder.

When a reminder is due, the cron ticker sends it as a notice, and the notice wakes an idle chat. The notice text is `reminder <id>: <text>`. A reminder that is more than two minutes late adds ` (late by <duration>)`, for example `(late by 3h12m)`. A reminder set in another directory adds ` (set in <dir>)`. A reminder is delivered once.

Delivery happens only while an interactive session runs the ticker. A reminder that is due while no session is open waits until a session is open.

#### `tyci remind`

`tyci remind list` prints the reminders that are not delivered yet, one per line: id, local fire time, text and directory. The chat command `/reminders` prints the same list. The Tasks tab of the TUI sidebar shows each one as `reminder in 12m: <text>`, or `reminder due: <text>` when it is past due.

```bash
tyci remind list                 # List undelivered reminders, or "no reminders"
tyci remind cancel 3f9a1c2e      # Cancel one reminder by its id
```

### Display Modes

- **run** — Plain text: only the final answer on stdout; errors, retry, fallback and max-iterations notices on stderr
- **tui** — Bubble Tea TUI with split-pane layout and mouse support

#### `tyci completion`

Generate shell completion script (`bash`, `zsh`, `fish`, `powershell`).

```bash
source <(tyci completion bash)
# or add to .bashrc:
tyci completion bash > /etc/bash_completion.d/tyci
```

## Project instructions and memory

Two things are loaded into the system prompt at the start of every session, so
the agent does not begin each one knowing nothing but the working directory.

**`AGENTS.md`** — what you want every agent working here to know: the build
command, the test command, layering rules, what not to touch. Read from
`~/.tyci/AGENTS.md` (yours, applies everywhere) and then from the nearest
`AGENTS.md` at or above the working directory, searching no further up than the
repository root — so running `tyci` from a subdirectory still finds it.

**`.tyci/memory/*.md`** — notes the agent writes for its own future sessions
with the `memory` tool:

```
memory(action="write", name="test-command",
       content="make check runs the golden tests too; go test ./... skips them.")
memory(action="list")      # also read, delete
```

A note is for something that is *not* obvious from the code and would otherwise
have to be worked out again — a command, a rule the compiler does not enforce, a
decision and its reason. Writing the same name again corrects a note. Notes are
capped (50 files, 8 KiB each) and the whole block is capped at 32 KiB, because
all of it is re-sent on every request.

**Role notes** — a workflow role keeps one private note for its own next
session. The role writes it with `memory(scope="role", action="write", content="...")`
and reads it with `memory(scope="role", action="read")`. The file is
`~/.tyci/memory/<repo>/<role>.md`, outside the repository. `<repo>` is the base
name of the repository directory. Only the role of the run reads its note. The
note is loaded into the system prompt of that role. Tyci loads at most the last
16 KiB of the file and logs a warning when the file is larger.

## Reply length and caching

`max_tokens` caps one reply. It defaults to a conservative 4096, because
Anthropic rejects a value above the model's own output limit and that limit
differs per model — so raise it for the models you use, either with
`--max-tokens` for one run or once in `~/.tyci/config.json`:

```json
{ "max_tokens": 16000 }
```

An agent definition can set its own with `max_tokens:` in the frontmatter.

## Provider timeouts

A provider that does not answer is retried. `first_byte_timeout_sec` limits the
wait for the response, `stream_idle_timeout_sec` limits the silence in a running
stream. Both default to 30 (0 or absent) in `~/.tyci/config.json`:

```json
{ "first_byte_timeout_sec": 30, "stream_idle_timeout_sec": 30 }
```

A watchdog reports a running subagent that shows no activity. After `idle_after` it
messages the parent, after each further `escalate_after` the next ancestor, and last the
human (once). It never kills a job. Global `~/.tyci/config.json` only; defaults are 3m.

```json
{ "watchdog": { "idle_after": "3m", "escalate_after": "3m" } }
```

Every agent posts a progress line at least every `ping_interval` (default `5m`, global
`~/.tyci/config.json` only). At half of it the model gets a nudge to call `report_progress`;
if it stays silent, the harness posts `[auto] <last tool call>` itself.

```json
{ "ping_interval": "5m" }
```

Anthropic **prompt caching** is on by default, with cache breakpoints after the
tool schemas, after the system prompt, and at the end of the conversation — the
parts that are identical on every turn. The cache read/write counts already
appear in the usage line. Turn it off with `{"prompt_cache": false}` in
`~/.tyci/config.json` if your endpoint rejects the `cache_control` field.

**Context limits.** Two limits, in tokens, control compaction. Past the soft
limit the agent gets a notice and may call `compact`. Past the hard limit
tyci compacts without asking. Set them in `~/.tyci/config.json`:

```json
{ "compact_soft_limit": 100000, "compact_hard_limit": 150000 }
```

Subagents read `compact_soft_limit` and `compact_hard_limit` from the agent definition
frontmatter. Flow roles use `roles.<name>.compact_soft_limit` and
`roles.<name>.compact_hard_limit` in the flow config.

Flow roles also take `roles.<name>.effort` (`low`, `medium`, `high`, `xhigh` or
`max`) and the flow config takes `default_effort` for roles without one. A
`?reasoning=` option in the model URI wins over both.

Each flow role also takes these keys in the flow config:

1. `roles.<name>.fallback`: a list of model aliases or provider URIs. The agent
   tries them in order when the model fails. Default: `[]` (no fallback).
2. `roles.<name>.permission`: `read-only`, `worktree-write` or `full`. Default:
   `worktree-write`. `read-only` refuses `write`, `edit`, `bash` and `kill_job`.
   It also refuses every MCP tool. A `read-only` role does not see MCP tools in its
   schema, even when `tools` names them.
   `worktree-write` refuses `write` and `edit` outside the worktree. `full` has no such limit.
   The limit does not cover `bash`. `bash` runs in the worktree, but it is not sandboxed.
   A command with an absolute path or `cd` can change files outside the worktree.
   A `worktree-write` run also gets one line in its system prompt that names the worktree
   and says that `bash` is not sandboxed. A `read-only` or `full` run gets no such line.
3. `roles.<name>.network`: `true` or `false`. Default: `true`. `false` removes
   the `web` tool and the MCP tools that are not listed in `tools`.
   `network: false` does not stop network access from `bash`, because `bash` is not
   sandboxed.
4. `roles.<name>.tools`: the tools the role can use. Default: the tools of the
   permission. A role can only narrow the tools of the global config.
5. `roles.<name>.limits.rounds`: the number of tool rounds. Default: `0`
   (no limit). A run that reaches the limit takes the `limit` key of its state.
6. `roles.<name>.limits.time_min`: the wall-clock time in minutes. Default: `0`
   (no limit). A run that reaches the limit takes the `limit` key of its state.
7. `roles.<name>.limits.tool_calls`: the number of tool calls. Default: `0`
   (no limit). A run that makes a call past the limit stops after that batch of
   calls and takes the `limit` key of its state.
8. `roles.<name>.limits.ping_min`: the values are read and checked, but they do
   not change the run yet. Default: `0`.

A flow state without a `limit` key takes the `error` key when a limit stops its run.
A project `.tyci/config.json` can narrow these keys only when the folder is trusted.

A limit is capped by the model window. An unset soft limit is 80% and an unset
hard limit is 95% of the window. The legacy `auto_compact_percent` sets the
hard limit only when no hard limit is set; a negative value disables it. The
window of nexos models comes from the nexos API (see `nexos-models.json`).
The hard limit leaves room for the summary call: a tenth of the window, at most
8192 tokens. So the automatic hard limit is lower for a window below 163840
tokens: 90% of the window up to 81920 tokens, and the window minus 8192 tokens
above that. A window of 163840 tokens or more keeps 95%. A user hard limit is
capped the same way.

The main conversation checks the limits when the turn ends. Subagents and flow
roles check them after each tool round.

Past the hard limit, tyci first asks the model for a summary of the
conversation. The call uses the same model and no tools. Its reply is at most
6144 tokens, and at most the room left in the window. Its usage and cost count
in the status bar and the ledger. If the room is less than 1024 tokens, tyci
makes no call. If the call fails, returns no text or takes longer than 60
seconds, tyci uses a fixed note instead. The turn does not wait longer than
that.

The main conversation keeps the summary as its first message, then the path to
the session file and its markdown dump, then the last 8 messages. Subagents and
flow roles compact in memory: they keep the task, a note with the summary, and
the last 8 messages.

Each compaction shows a divider line in the chat. The divider shows the kind of
compaction, for example `auto compaction`, `/compact` or `in-loop compaction`.
It adds `(summarized)` when a summary was used, and the context size before the
compaction when it is known. A session resume shows the same dividers. The
session file stores the compaction fields `kind`, `summarized` and
`tokens_before`. The stored `kind` is an id: `auto`, `command`, `tool` or
`in_loop`. The divider text is not stored. Older session files have no `kind`,
so their divider shows `compaction`. Older files without these fields still load.

## Long subagents

A blocking `subagent` call waits until its children finish. The call has no
handoff to the background. If the call's context ends first, the children that
still run are cancelled. Use `async=true` to get job ids at once and to let the
children run after the call returns. See `docs/async-tools.md`.

## Tool timeouts before background

A tool call that runs longer than its wait moves to the background. The model gets
a placeholder, and the result arrives later as a `tool.result` notice. The placeholder
names the call id (`started, id=cN`). `wait` and `kill_job` accept that id. The wait is
not a kill deadline: the tool keeps running, and its own timeout still applies.

Tools have two classes. Fast tools wait 2.5s, slow tools wait 60s. Fast tools are
`read`, `find`, `skills`, `agents`, `todo`, `write`, `edit`, `lock`, `unlock` and
`report_progress`. Every other tool is slow, including MCP tools. `subagent`
and `wait` always block, and their values are ignored. `ask_parent` returns at
once and never backgrounds.

Set the values in the `tools` block of `~/.tyci/config.json`. The defaults apply
when a key is absent:

```json
{
  "tools": {
    "background_after_fast_sec": 2.5,
    "background_after_slow_sec": 60,
    "background_after_sec": { "bash": 10 },
    "result_tail_bytes": 16384
  }
}
```

- `background_after_sec` sets the wait of one tool by name. It wins over the class value.
- `0` moves the call to the background at once.
- A negative value is a config error. The `background_after_sec.subagent` key is an error too.
- `result_tail_bytes` is the size limit of a late result. A late result longer than
  the limit keeps only its last bytes, and the full output is saved under
  `~/.tyci/tool-results/<session-id>/<call-id>.txt` (mode 0600). The notice names the
  file. `0` is allowed. The default is 16384.
- A project file `.tyci/config.json` can set the same keys. A value it sets wins, `0` included.
  For `background_after_sec` the two files merge per tool name.

See `docs/async-tools.md` for the difference between the background wait and the kill deadline.

## Long background commands

A bash call never blocks for more than 30s. A command that still runs after 30s
moves to the background, and it keeps running there. Its `timeout` (default 120s)
is the total run limit, also in the background. A larger timeout is limited to
3600s. If every background slot is busy, the command stops at 30s with an error.
At the one-minute mark the agent gets one line back: the time since the command
started, and nothing else. It repeats every five minutes after that.

It asks for nothing on purpose. A typo that turns a five-second command into a
hang looks exactly like a legitimately slow build from the outside, and only
the model knows which one it wrote; telling it to stop and re-check would
interrupt real work most of the time the notice fired. The age is the useful
part, so that is all the notice carries.

A subagent uses the same hand-off. Its notice goes to the subagent that
started the command. When the subagent ends, its background commands are
stopped.

The `jobs` tool lists the live jobs (running or waiting for an answer), with
`kind`, `status`, `all` as filters. It shows the jobs in the job registry. A background
bash command is in that registry while it runs, so it is listed. A subagent sees only
the jobs in its own subtree. An unknown id in `kill_job` gets the same list of live jobs.

## Answers while the assistant is busy

In the TUI, a line typed while a turn is running still waits in the queue for the main assistant. The same line also starts a read-only `/btw` fork that answers it. The answer appears in the chat at once. The main assistant gets it as a `[btw suggestion]` message at its next drain, and that message does not wake an idle chat. The fork can read and search, but it cannot run commands, write files, start subagents or stop jobs. It only suggests, and it never promotes. An idle chat starts no fork. This is always on, and it shares the 32-evaluation limit with `/btw`.

## Stream guards

Two things are watched on every OpenAI-compatible stream, because neither the
provider nor the agent loop notices them on its own:

- **Leaked control markers.** Some models are trained with template markers
  delimited by `｜` (DeepSeek's `<｜DSML｜parameter>` family). When a gateway
  forgets to strip them they arrive as ordinary content. They are removed
  before the text reaches the screen *or* the history — a model that sees its
  own leaked markers in the transcript produces more of them.
- **Escape sequences.** Model text and command output are arbitrary bytes drawn
  into a terminal that reads some of them as commands: `\x1b[2J` clears the
  screen, `\r` overwrites whatever was on the line, and `git diff --color` or
  `npm install` emit both. They are stripped on the way into the transcript,
  where the TUI's own colour codes are not yet mixed in.
- **A run of identical lines.** Collapsed to two copies and a count once the
  block settles, so a stuck model or a repetitive log cannot cost the whole
  viewport. Long identical lines are left alone — those are usually real data.
- **A reply cut off by `max_tokens`.** `finish_reason: "length"` is now
  reported instead of silently swallowed; a truncated tool call otherwise
  surfaced as "invalid arguments" and sent the model hunting a bug in JSON it
  had written correctly and simply not finished.
- **A model that stops making progress.** A degenerate model emits the same
  short line without end; one real session spent 78 seconds producing several
  hundred copies of `</invoke>`. After 24 consecutive identical lines the
  request is cut off, so the agent falls back to another model instead of
  paying for the loop to reach its token limit — in wall-clock, in tokens, and
  in a transcript that would carry those lines into every later request.

## Hooks

Hooks run a shell command around every tool call. They live in
`~/.tyci/hooks.json` (yours) and `./.tyci/hooks.json` (the project's); both
are loaded, global first, when the project is trusted. In an untrusted project,
tyci warns that project-local hooks, Lua tools, the local cron directory and
MCP configuration are skipped; global `~/.tyci/` content still loads.

A linked worktree of a project uses the trust answer of the main checkout. A
checked-out branch can bring its own `.tyci/hooks.json`, so trust only the
repositories whose contents you trust. The worktree file is read first when
it exists (see Worktrees).

```json
{
  "hooks": [
    {
      "event": "post_tool",
      "tools": ["write"],
      "paths": ["**/*.go"],
      "name": "gofmt",
      "command": "gofmt -l \"$TYCI_TOOL_PATH\""
    },
    {
      "event": "post_tool",
      "tools": ["write"],
      "paths": ["**/*.php"],
      "name": "php-lint",
      "command": "php -l \"$TYCI_TOOL_PATH\""
    },
    {
      "event": "pre_tool",
      "tools": ["write"],
      "paths": ["**/.env", "**/*.pem"],
      "name": "protect-secrets",
      "command": "echo 'refusing: that file is off limits'; exit 1"
    }
  ]
}
```

- `pre_tool` runs before the tool. A **non-zero exit blocks the call**, and
  whatever the hook printed becomes the error the model sees.
- `post_tool` runs after. What it prints is appended to the tool result, so
  the model reads it in the same turn it made the change. Add
  `"blocking": true` to also mark the result failed on a non-zero exit — the
  tool's own effects have already happened, and the message says so.

`paths` restricts a hook to the files it is actually about, which is what lets
one config serve a mixed repository: `gofmt` on `**/*.go` and `php -l` on
`**/*.php` never see each other's files. Patterns are globs — `**` crosses
directories, `*` does not, so `**/*.go` is nearly always what you want. A
hook with `paths` never fires on a call that has no path (`bash`, `find`), and
an invalid pattern is reported at startup instead of quietly matching nothing.
Omit `paths` to match every call.

Each hook receives the full call as JSON on stdin
(`{event, tool, args, success, content, error}`) plus `$TYCI_TOOL`,
`$TYCI_TOOL_PATH`, `$TYCI_TOOL_COMMAND`, `$TYCI_TOOL_SUCCESS` and
`$TYCI_HOOK_EVENT`. `$TYCI_PROJECT_DIR` is the main checkout of the project,
even when the hook file comes from a linked worktree. Omit `tools` to match
every tool. Default timeout is 10s (`"timeout"` overrides); output is capped
at 8 KiB.

A relative path in `hooks.json` and `mcp.json` is relative to the working
directory of the tyci process, not to the file. Use `$TYCI_PROJECT_DIR` in a
hook command to reach a file of the project.

Hooks wrap the dispatcher, so they see MCP tools and calls made from inside a
Lua script too. A config error is reported on startup rather than ignored: a
hook that silently never fires is worse than no hook.

## Reload the settings

Type `/reload` in the TUI to reload these settings without a restart:

1. Hooks (`hooks.json`, global and project).
2. Lua tools (`~/.tyci/tools` and the project `tools` directory).
3. Cron jobs (`cron.json`, global and project).
4. MCP servers of the project.

A file with an error keeps its previous settings. The reload shows the error.

The MCP servers restart only when an MCP file (`mcp.json`) changed. A broken Lua
tool file keeps its old tool; the other Lua tools load.

The reload does not change the trust decision of the project. A change of
trust, a provider key or a provider setting needs a restart.

To reload the settings when their files change, set this in
`~/.tyci/config.json`. Only the global file counts:

```json
{ "defaults": { "watch_config": true } }
```

The TUI checks the files every 2 seconds and reloads after the files stop
changing for 500 milliseconds. The default is `false`. The watcher watches the
hooks, cron and MCP files (`mcp.json` only for a trusted project), and the Lua
tool directories; `~/.tyci/config.json` is not watched, so a change to it needs a restart.

## `help`

`help()` lists every available tool; `help(tool="lua")` returns the long
article, worked examples included. Schema descriptions are re-sent with every
request, so they stay short — the examples that actually teach a tool live here
and cost nothing until asked for. Tools without an article fall back to their
description and parameter list, so `help` answers for MCP and `.lua` tools too.

## The `lua` tool

The agent can run a Lua script that calls other tools. It exists because every
tool call costs a request/response round trip, so anything shaped like "for
each of these N things, do X" costs N of them. A script pays one.

Inside a script:

- `tool(name, args)` → `{success, content, error}` — any tyci tool, including
  MCP tools. Goes through the same dispatcher, so hooks and the write
  freshness guard still apply.
- `log(...)` — progress, streamed live to the TUI and included in the result.
- `json_encode` / `json_decode`, and the `args` table passed in.
- `return value` hands the answer back; a table comes back as JSON.

Bounded by a wall-clock timeout (default 300s), 500 tool calls, and caps on
log and return size. `tool("lua", ...)` is refused, and a script cannot reach
a tool its agent was denied.

The script is sandboxed to the pure part of the language: `string`, `table`,
`math`, `coroutine` and the `os` clock functions. `io`, `os.execute`,
`require`, `load` and `loadfile` are removed, so the only way out of the VM is
`tool()` — which means hooks, the write freshness guard and a subagent's tool
allowlist all still apply. `print` is rebound onto `log`.

Separately, `.lua` files in `~/.tyci/tools/` or `./.tyci/tools/` are loaded as
named tools of their own. Their top-level code has a 5s limit when loaded at
startup or on `/reload`; a timeout is reported as a load error, and a reload
keeps that file's previous tool. Each call has a 300s internal limit, covering
both top-level code and the `run` function. An earlier caller deadline or
cancellation still stops the call sooner. At load time and during a call,
`print(...)` sends one line to the tool output stream, with a tab between
arguments. When no stream is attached, the line is discarded.

The `tool_create` tool makes a Lua tool while the agent works. Its `source` is a
script in the same format as a `.lua` file. The script is written into the run
folder, and the tool is registered at once. Call the new tool with
`tool("<name>", {...})` in the `lua` tool. The tool is removed when the run or
the session ends. The script and each test run under a 2 s limit. The optional
`tests` input is a list of `{args, expect}`: each case runs the tool with `args`, and
its result must contain `expect`. If a case fails, the script is removed and nothing
is registered. The main chat has `tool_create`. A workflow role has it only
when its `tools` list names it. A role or named agent can call a tool it created only
through `tool()` in the `lua` tool, and only when its `tools` list names the new tool.
The main chat sees a tool made in the session on its next request. A workflow role or
named agent keeps the tool list it had at spawn, so it does not see a new tool until
it starts again.

When a paused run starts again, also after a tyci restart, tyci loads the tool files
of its run folder again. A file that fails the same checks as `tool_create` is skipped
with a warning, and the other files load. When tyci starts, it removes the session
folders of tyci processes that have exited. A session folder name holds the PID of its
owner. A folder without a PID, made by an older tyci, is removed after 24 hours.

The `tool_promote` tool copies a Lua tool from the run folder into the project. It
writes `.tyci/tools/<name>.lua` in the current worktree. Before the copy, a read-only
safety review reads the script. The copy happens only when the whole answer is exactly
`SAFE`. Any other answer copies nothing. A `SAFE` answer with more text is also refused.
A refused call fails, and its error gives the reason. Then the chat asks the user. The
tool never commits, pushes or merges, and it does not overwrite an existing file. It
runs only in a git worktree: a linked worktree or a submodule. It does not run in the
main checkout. The main chat has
`tool_promote`. A workflow role has it only when its `tools` list names it and its
permission is `worktree-write` or `full`. A `read-only` role never gets it, even when
its list names it.

## Write freshness

`write` refuses to modify a file that already exists unless it was read first
and has not changed since. Both write mode and edit mode replace whole files,
so writing from a stale copy silently discards someone else's work — a human
saving in their editor, a generated file, a parallel subagent. Creating a new
file and `range: "append"` need no prior read.

## Session Management

Sessions are automatically saved to `~/.tyci/sessions/` as JSONL files.
The chat tool `session_list` lets the model list the saved sessions, newest first (`all: true` includes other projects). It does not read message content. A row of another project has `"readable": false`; the rows of the current project have no such field.
The chat tool `session_read(path, max_messages?)` returns the last messages of a session of the current project from `session_list` (default 20, maximum 100). It shows user and assistant text only, not tool calls, tool results or thinking. Each message is cut to 2000 characters. It refuses any path that is not a session of the current project, so `session_list` with `all: true` shows other projects but `session_read` does not read them.
Subagents that run as jobs write their own files to `~/.tyci/sessions/<project>/agents/`. The file name ends with the job id. `tyci session list` does not show these files, and nothing deletes them yet. Agents of a workflow run write to the run dir instead (see Run transcripts).
`bus-<pid>-<start>.jsonl` is the message journal of one tyci process; it is not a session and the session list skips it. When a tyci process starts, it deletes the journals of processes that are no longer running and that are older than 7 days. A journal of a running process is kept.
Each line is a complete event (message, tool call, result, usage).

A session can have a name. It is a `title` event: `{"type":"title","id":"<session id>","timestamp":"<RFC 3339>","title":"<text>"}`. `/rename <title>` and the chat tool `session_rename` append it. The last `title` event in the file wins. The `/resume` picker shows the title instead of the first prompt, and `tyci session list` shows it before the path. Old files have no `title` event. They still work, and they show the first prompt.

- Re-run with `--session <path>` to resume a previous session
- Session replay shows history before continuing
- Use `--no-session` to disable persistence

## Security Notes

- API tokens are stored in `~/.tyci/auth.json` with permissions `0600`. Protect
  this file with appropriate file permissions.
- The `bash` tool executes shell commands. Review tool call arguments
  before approving if you enable tool confirmation.
- Environment variables referenced in URIs (e.g. `$MY_API_KEY`) are
  expanded at runtime — the raw variable name is stored, not the value.
- Debug logs in `~/.tyci/debug/` may contain API request/response data.
  Clean them if you share your machine.

## Development

### Project Structure

```
tyci/
├── agent/            # Agent loop, message management, iteration logic
├── api/              # HTTP client, retry logic, streaming helpers
├── display/          # Display interfaces and implementations (TUI)
├── docs/             # Planning documents and specifications
├── internal/
│   ├── connect/      # Provider registration via CLI
│   ├── debug/        # Debug logging infrastructure
│   └── readline/     # Line editing and history
├── providers/        # LLM provider implementations and model registry
├── session/          # Session persistence (JSONL save/resume)
├── stream/           # Streaming types (Usage, Stats, event handling)
├── tools/            # Tool implementations (bash, glob, grep, read, write, etc.)
├── main.go           # CLI entry point and flag handling
└── Makefile          # Build targets (build, release, minimal)
```

### Running Tests

```bash
# All tests
go test ./... -count=1

# With race detection
go test -race ./... -count=1

# Static analysis
go vet ./...
```

### Code Style

This project follows standard Go conventions. Run `gofmt` before committing:

```bash
gofmt -l -w .
```

### Build Variants

```bash
make build     # Debug build (with debug symbols)
make release   # Release build (stripped, optimized)
make minimal   # Minimal build (exclude some providers via build tags)
```

## License

MIT — see [LICENSE](./LICENSE).
