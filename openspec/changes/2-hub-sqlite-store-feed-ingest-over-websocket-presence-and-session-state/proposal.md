Issue: #2

# Proposal

## Why

The daemon's session feed goes only to stdout, so no other program can ask what the sessions on this machine are doing. The TUI (#9), the MCP server (#7) and the status line (#11) all need that. This change adds the hub in its smallest useful form: one machine, inside the daemon, with no network and nothing to configure. On 2026-12-24 the owner moved everything about several machines to a second ticket.

## What Changes

- A new `hub` capability inside `aphelion daemon`. It holds the current state of every session the daemon lists, in memory, and writes nothing to disk (draft ADR 0018).
- Local clients connect through a Unix socket that only the user's own account can open (draft ADR 0017). The hub opens no network socket.
- Two calls: fetch every session once, or follow. A client that follows gets the full list at once and again after every change.
- Sessions are served as the daemon's `aphelion.session.v0` events, unchanged (ADR 0009).
- The feed on stdout stays as it is.

Five decisions are open. design.md lists each with its options and a recommendation. The spec is written as recommended and marks each such place "Open decision"; nothing is built on one before the owner has answered it (ADR 0001).

## Capabilities

### New Capabilities

- `hub`: serves the state of agent sessions to local clients (ADR 0009). This change adds its first requirements: where it runs, who can reach it, what it holds, and the two calls.

### Modified Capabilities

- `daemon`: the requirement "Daemon command writes the feed to stdout" pointed to this issue for what may leave the machine. It now says that this is decided before the feed goes to a hub on another machine. Its behaviour does not change.

## Impact

- Code: a new package `internal/hub`; small additions to `internal/feed` and `internal/daemon`; `cmd/aphelion` passes the socket path. design.md has the layout.
- Dependencies: none. The Go standard library covers it.
- Files written: the socket, `$XDG_RUNTIME_DIR/aphelion/hub.sock`.
- Network: none beyond the existing hook listener.
- Out of scope, moved to the second ticket: hubs and daemons on other machines, their transport and authentication, what may leave a machine, replay, heartbeat, presence, the standalone hub and how it is found.
- Out of scope, left to the first ticket that must keep data (#3, #5 or #8): the SQLite database.
- Out of scope, their own tickets: the TUI, the MCP server and the status line.
