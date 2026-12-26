Issue: #10

# Proposal

## Why

ADR 0022 makes starting an agent from inside aphelion the normal way, with the agent below its code, so the user answers it without leaving the window. #79 built the window with the list and the code; the agent's place, the key that starts one, `alt-n` and the hooks that make its questions visible are still missing. Without hooks, a question and some permission prompts are invisible to the daemon (#11), and the agents aphelion starts should have them without `aphelion install` and without changing the user's settings.

## What Changes

- One key in the list starts an agent, through its adapter, in the selected session's folder, or in the window's own folder when the list is empty. The new session appears in the list. aphelion starts no agent without that key press.
- The agent runs in a pane below its session's code, in aphelion's tmux server, and the user answers it there. aphelion types nothing into it. Out of sight it keeps running in a hidden tmux window with its code.
- The agents aphelion starts get aphelion's hooks on their command line (`--settings` for Claude Code). They add to the user's own hooks and change no file of the user's.
- The hooks reach the daemon through a `command` hook, `aphelion hook claude-code`, over a Unix socket in the hub's private folder, so no stranger who holds the TCP port can receive prompts or tool input (recommendation of OD 1; draft ADR 0035 amends ADR 0014 for these agents). The daemon accepts hooks on that socket as well as on its TCP address.
- `alt-n` goes to the agent of the next session that waits for the user, from the list, from Neovim in every mode and from an agent. For a waiting session started elsewhere it shows the code and says that it is answered in its own terminal; with nobody waiting it says so.
- `ctrl-j` in Neovim's normal mode moves down to the agent and `ctrl-k` in the agent moves up to the code (recommendation of OD 6).
- An agent survives the window's terminal closing, with a waiting question still answerable. Quitting on purpose names the running agents in the quit question and ends them on `y`.
- An agent that ended keeps its last screen, its title says so, and the start key starts a new one in its place.
- Starting for a ticket, in that ticket's worktree, is left to a later ticket (recommendation of OD 4): #60, which puts tickets in the list, is not built.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui`: the start key, the agent's pane below the code, `alt-n`, `ctrl-j` and `ctrl-k`, the key line and key help, rows for started agents, ended agents, closing the terminal and quitting with agents, and what the TUI may write.
- `daemon`: hooks also arrive over a Unix socket in the hub's folder, through the `aphelion hook` command, which forwards each hook and decides nothing; the `Host` check applies to the TCP listener only.

## Impact

- `internal/window`: the agent pane, its parking with the code, `ctrl-j`/`ctrl-k`/`alt-n` bindings, ending agents on quit.
- `internal/tui`: the start key, `alt-n`, rows for started agents, the key line and help, the quit question.
- `internal/adapter/claudecode`: how a Claude Code agent is started (its command and its `--settings` hooks), offered to the window through an agent-neutral interface in `internal/session` (ADR 0013).
- `internal/daemon` and `cmd/aphelion`: the hook socket and the `aphelion hook` subcommand.
- `docs/tui.md`, `docs/daemon.md`: starting agents, the keys, the hooks aphelion gives its agents.
- Draft ADRs 0035 to 0037. Order: #94 and #105 are merged before this is built (owner, issue #10).
