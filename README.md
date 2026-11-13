# oak-tree

`oak-tree` is a terminal dashboard for managing AI coding sessions inside tmux.

Disclaimer: This is completely vibe-coded and made personally for me, and it's only public as a reference for others who want to create similar tools.
If you want to have a similar tool, I recommend giving your personal specs to an agent, listing what tooling you use, and providing this repo as a reference project for how an orchestrator tool can be implemented.

It is built for the workflow where each AI work session gets:

- one tmux session
- one Pi coding session
- one editor pane running `nvim`
- one agent pane running Pi
- optionally, one Git worktree for a branch

The dashboard is meant to be opened in a tmux popup, using 95% of the terminal width and height.

## Requirements

- Go
- tmux
- git
- GitHub CLI (`gh`) for pull request metadata
- Pi CLI
- Neovim

## Install

From this repository:

```sh
go install .
```

Or run directly while developing:

```sh
go run .
```

## First Setup

Create an oak-tree config file:

```sh
mkdir -p ~/.config/oak-tree
$EDITOR ~/.config/oak-tree/config.toml
```

Example:

```toml
root_search_dirs = [
  "~/dev/general",
  "~/work",
]
roots = [
  "~/src/standalone-project",
]
```

The dashboard lists immediate child directories from `root_search_dirs` and exact directories from `roots`, then lets you fuzzy-search them when creating a session.

Oak-tree writes its private Pi extension under the oak-tree state directory and loads it only for oak-tree-managed Pi sessions. Pi sessions require installed `pi` and `oak-tree` executables; a temporary `go run` binary cannot receive long-lived lifecycle events.

## Open The Dashboard

Inside tmux:

```sh
oak-tree popup
```

Outside tmux:

```sh
oak-tree
```

## Export A Dashboard PNG

```sh
oak-tree snapshot --output /private/exports/dashboard.png --width 2048 --height 803
```

Exports the actual kanban TUI with frozen persisted state, without attaching to tmux or contacting agents. Optional external Playwright/Chromium is required; nothing is downloaded automatically. See [the output contract and safety limits](docs/session-lifecycle.md#exporting-the-dashboard-as-png).

## Create A Session

From the dashboard, press `n`.

The root selector opens as a fuzzy-searchable list based on `root_search_dirs` and `roots` from:

```text
~/.config/oak-tree/config.toml
```

Pick a root directory, then enter an optional branch name. On the branch step, press `ctrl+o` to switch between creating a new branch and opening an existing branch.

If no configured candidates are available, the create flow falls back to manual root entry.

If you provide no branch, oak-tree starts the session in the root directory.

In create-new mode, if you provide a branch, oak-tree:

1. Detects the repository default branch.
2. Fetches the latest default branch from `origin`.
3. Creates a managed Git worktree.
4. Configures the branch to push to `origin/<branch-name>`.
5. Starts tmux with the Pi on the left at 60% width and `nvim` on the right at 40%.

In open-existing mode, oak-tree opens a branch that already exists locally or on `origin`. If the branch is already checked out in another worktree, oak-tree starts the tmux session there and does not own or remove that worktree on close.

You can also create a session from the CLI:

```sh
oak-tree new --root /path/to/repo
oak-tree new --root /path/to/repo --branch feature/my-task
```

## Dashboard Keys

```text
j / down   move down
k / up     move up
h / left   move to previous kanban column
l / right  move to next kanban column
enter      switch/attach to selected tmux session
v          toggle table/kanban view
f          open the local browser office
n          create session
t          set session status
e          edit selected session note
g          create/open a coordination group
space      fold/show grouped cards in kanban; expand todos in table
x          close selected session
o          open cached PR for selected session
p          refresh PR for selected session
q          quit
```

When closing, press `y` to confirm. Oak-tree moves all clients attached to the closing session to another live managed session, preferring the nearby dashboard session. If no fallback exists, an attached session is kept rather than silently detaching its clients. Kanban view groups sessions into `QUESTION`, `WORKING`, `READY`, `REVIEW`, and `BLOCKED` columns while keeping the same selection and actions. The last selected view is restored the next time the dashboard opens.

## Browser Office

Press `f` in the dashboard or run:

```sh
oak-tree office
```

The local browser office is **Oak Athletic**, a cozy voxel gym with five compact zones: training (working), coaching (questions), recovery (ready), review, and a help bay (blocked). Each paired agent follows its own live status; session or coordination-group review/blocked tags take precedence. Group members share a colored armband. Questions remain answerable in every zone. The inspector includes current activity, recorded tasks, cached PR/CI details, replies and sticky notes. Double-click a character or choose **Open session** to focus its session when the tmux client and Hyprland window are unambiguous. Drag to orbit, scroll to zoom, right-drag to pan. The scene has no header or control panels; lighting follows Bergen’s seasonal sunlight. State markers update immediately; walking and exercise animations never change real work.

The 3D view needs a WebGL2-capable browser and `xdg-open`, not a special terminal, npm, or Python. Its authenticated server binds only to loopback, reuses a private runtime record, and stops after thirty minutes without activity. Click a supported pi-ask question bubble to answer from the browser. Existing Pi sessions need the updated managed extension and an idle `/reload`. Animation and question delivery add no background AI calls or prompt overhead; answers use Pi's normal conversation flow. If 3D rendering is unavailable, the roster, questions and other DOM controls remain usable. Keep the terminal dashboard for session management. See [Agent Office](docs/session-lifecycle.md#agent-office) for controls and lifecycle details.

## Session Status

Press `t` on a selected session to choose a manual status:

```text
ACTIVE
WAITING REVIEW
BLOCKED
```

Sessions marked `WAITING REVIEW` or `BLOCKED` move into separate parked sections below active sessions and are excluded from the active count. The manual tag overrides the current agent state until changed back to `ACTIVE`. When Pi starts working in a parked session, whether from a typed prompt or an extension such as pi-intercom, the session changes back to `ACTIVE` automatically. Press `e` to open the selected session's note popup, where an empty note clears it; noted kanban cards show a highlighted `✎` icon.

## Coordination Groups

Press `g` to group a shared change under the selected organizer session, or to inspect an existing group. Kanban folds participant cards into the organizer card while retaining live counts and selectable QUESTION shortcuts. Press `space` to show or fold the participants. The on-demand group dialog supports assignments, returned results, acceptance, participant changes, and closing the group without closing sessions.

Managed Pi sessions receive `oak_coordination` to create and update the same groups. Assignment progress is explicit and separate from live agent status; agents still use intercom to send instructions and results. See [Coordination groups](docs/coordination.md) for commands, lifecycle, and persistence.

## Agent Status

Session rows show coding-agent turn status next to `tmux`:

```text
⠹ working
✓ ready
? question
```

`working` is set when Pi starts a turn. `ready` means no turn is running and the session is available for your next action. Pi consumes the `rpiv:ask-user:prompt` event from `@juicesharp/rpiv-ask-user-question` and the `@eko24ive/pi-ask:started`/`completed` events from `@eko24ive/pi-ask`; when neither `ask_user_question` nor `ask_user` is available, oak-tree registers a simpler `question` fallback. Pi prose questions retain a conservative pane fallback. When a session first changes to `question`, oak-tree runs `notify-send` with a desktop notification.

If you close Pi and start another Pi process inside the same oak-tree tmux session, run `/oak-tree register` in the replacement process. Oak-tree then tracks its lifecycle, usage, and pane in the existing dashboard row.

## Campfire

Wide kanban layouts include a live `Campfire` rail beside the board. Managed Pi sessions receive a `campfire_update` tool with instructions to post short, candid, truthful shared-room updates after meaningful plans, discoveries, setbacks, recoveries, test results, phase changes, milestones, and handoffs. Agents are invited to write in first person and pair useful developments with genuine difficulty, frustration, surprise, relief, pride, or amusement rather than flattening every post into a status report; feelings, progress, and drama must never be invented. Delegating work to another agent or session—and receiving a notable delegated result—should produce an update naming the task and destination when safe. Only routine tool calls, tiny tasks, and recently repeated information stay silent. The dashboard combines updates from all visible sessions newest-first, with message kinds rendered as colored labels.

Managed Pi sessions can also call `campfire_read` to see the newest 12 archived posts, newest first. This is the same shared Campfire—not a second channel—and is intended for occasional ambient awareness or a genuine brief reaction. It must not be polled or used for direct task coordination; use pi-intercom for that.

Campfire messages are limited to 140 characters. Oak-tree rejects invalid kinds and terminal control characters, ignores duplicate or overly frequent routine updates, and keeps the latest 200 messages in a global archive. Closing a session does not remove its messages, and the rail wraps each displayed message in full. Legacy per-session messages remain visible alongside the archive until their session closes and archives them.

## Todo Status

For Pi sessions using `@juicesharp/rpiv-todo`, the wide dashboard table shows completed and total tasks in a `TODO` column. `◐ 1/3` means a task is in progress, `○ 1/3` means work is pending with nothing active, and `✓ 3/3` means all tasks are complete. Press `space` on a session with todo details to expand or collapse its task subjects inline. Oak-tree restores the latest todo snapshot when Pi starts and updates it after each successful `todo` tool call. Compact layouts hide the summary column.

## Git Worktree Status

Session titles show a compact Git state after the branch: `clean`, `changes`, `unpushed ↑`, `changes ↑`, or `git?`. The dashboard refreshes this with `git status --branch --porcelain=v1 --untracked-files=all` on load, on manual refresh, and on a slower background timer.

## Pull Request Status

oak-tree can cache GitHub pull request metadata for a branch-backed session.

The dashboard refreshes missing or stale PR metadata for branch-backed sessions in the background through `gh`. A PR cache is considered stale after ten minutes. This resolves the repository from the session workdir's `origin` remote and looks for a PR whose head branch matches the session branch.

When the selected session has a cached PR, a two-line inspector appears above the global key footer. It shows the PR number and title, cache age, draft/ready state, CI status, approval status, and unresolved comments. The inspector also shows the contextual `o` open and `p` refresh commands; it stays hidden when no PR exists for the selected session.

Press `o` to open the cached PR in your browser through `gh pr view --web`, or `p` to refresh its metadata.

Usage comes from `bunx ccusage session --json` and is matched against agent session IDs recorded by oak-tree's Pi extension. Because ccusage is slow, oak-tree stores the parsed result in `~/.local/state/oak-tree/cache/usage.json`, uses cached data on dashboard startup, and refreshes it in the background when missing or older than one minute.

In the create flow:

```text
type       filter/search roots
enter      select root, then submit branch
ctrl+o     toggle create-new/open-existing branch mode
tab        switch between root/manual entry and branch controls
esc        cancel
```

## State Location

oak-tree stores runtime state under:

```text
~/.local/state/oak-tree/
```

Important subdirectories:

```text
sessions/   session JSON files
campfire.json  global Campfire archive
worktrees/  oak-tree-created Git worktrees
hooks/      local hook wrapper scripts
cache/      local dashboard metadata caches
logs/       command debug logs
```

Session JSON may include cached PR metadata under `pr`. That cache is updated by dashboard background refresh for missing or stale branch-backed sessions, and by explicit PR refresh.
Session JSON may include a manual status under `tag`, such as `waiting_review` or the legacy-compatible `testing` value used for `BLOCKED`, and a Pi todo summary under `todo`. Legacy per-session `campfire` activity is archived globally when that session closes.
Agent usage data is cached separately under `cache/usage.json`.

User configuration is stored separately under:

```text
~/.config/oak-tree/config.toml
```

## Closing Sessions

When you close a session, oak-tree:

1. Refuses dirty managed worktrees before moving clients or killing anything.
2. Moves attached clients to another live oak-tree session: the dashboard neighbor when available, otherwise the first managed tmux session by name. CLI close uses the same policy even outside tmux.
3. Verifies clients have left and kills only the unattached target session. With attached clients but no fallback, close is refused.
4. Removes the managed Git worktree if oak-tree created one and runs `git worktree prune`.
5. Removes the session record and keeps the local branch.

Client-inspection, switch, or kill failures keep the worktree and session record for retry; clients already switched stay in their new session. Missing tmux sessions or owned worktrees allow stale-state cleanup.

## Debugging

If session creation fails, oak-tree should show the failing step, command, stderr, and log file path. The command log is written as JSON Lines here:

```text
~/.local/state/oak-tree/logs/oak-tree.log
```

Useful command:

```sh
tail -50 ~/.local/state/oak-tree/logs/oak-tree.log
```

## Current Limitations

- v1 shows only sessions created or registered by oak-tree.
- Oak-tree installs its Pi extension globally so replacement Pi processes can use `/oak-tree register`; outside managed sessions it remains inert.
- The editor command is currently fixed to `nvim`.
- Live tmux behavior should be manually tested after changes that touch tmux commands or dashboard preview.

Pi sessions report lifecycle and `rpiv-todo` summary events directly to `oak-tree hook agent-event` and include a blocking `question` tool. Usage totals are backed by `ccusage`.

## Development

Run tests:

```sh
go test ./...
```

Build:

```sh
go build ./...
```

Format:

```sh
gofmt -w main.go cmd internal
```

More technical notes are in:

- [docs/architecture.md](docs/architecture.md)
- [docs/session-lifecycle.md](docs/session-lifecycle.md)
- [docs/development.md](docs/development.md)
