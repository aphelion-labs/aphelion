Issue: #9

# Proposal

## Why

The hub (#2) serves the live state of every agent session on this machine, but only to programs that speak HTTP over a Unix socket. Nobody can see at a glance which sessions are working, which are waiting for them, and why. This change adds the first screen of the TUI (ADR 0007): one live list of the sessions on this machine. On 2026-12-24 the owner split the ticket to keep this first screen small.

## What Changes

- A new `tui` capability: one command opens a full-screen, keyboard-only list of the sessions on this machine (ADR 0007). The command is `aphelion tui` (owner decision, issue #9, 2026-12-25).
- The list reads only the hub's `GET /sessions/watch` on its Unix socket (ADR 0017). It reads no transcript, no Claude Code file and nothing from GitHub, and it writes nothing except to the terminal.
- Each session shows its name, its status exactly as the hub serves it, its latest activity, its folder and its branch. The selected session also shows its `status_facts`, so the user sees why it has that status (ADR 0008).
- Sessions that wait for the user stand out, and a status aphelion does not know is marked as a custom one (owner requirement, issue #9, 2026-12-24). Neither relies on colour alone.
- Without a daemon the screen says so and how to start one. It connects by itself when a daemon starts, with no retry interval (draft ADR 0019). A daemon that stops is shown as gone.
- Text from sessions cannot move the cursor, change colours or break the layout.
- `?` lists every key; `q` leaves.

The proposal left eight decisions open. On 2026-12-25 the owner chose the recommended answer to each (issue #9). design.md draws the screen for each case, and lists every decision with its options and the owner's answer; the spec records each answer where it applies.

## Capabilities

### New Capabilities

- `tui`: aphelion's terminal UI (ADR 0007). This change adds its first requirements: the live session list of this machine, where it reads from, what it shows, and how it behaves without a daemon.

### Modified Capabilities

None. The hub and the daemon stay as they are.

## Impact

- Code: a new package `internal/tui`, and a new command `aphelion tui` in `cmd/aphelion`. design.md has the layout.
- Dependencies: `charm.land/bubbletea/v2`, `charm.land/bubbles/v2` and `charm.land/lipgloss/v2`, pinned (ADR 0002), and `github.com/charmbracelet/x/exp/teatest/v2` for tests, which the issue's acceptance criteria name. `github.com/fsnotify/fsnotify` is already a dependency.
- Files written: none. The TUI only reads the hub's socket.
- Docs: a new `docs/tui.md`, and the status in `README.md`.
- Out of scope, their own tickets: the issues and pull requests panel (#60), the full transcript (#61), asking a session (#62), tmux jump and popup (#10), the overlap count (#12), and sessions of other machines and people (#55).
