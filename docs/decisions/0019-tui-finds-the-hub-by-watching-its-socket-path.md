---
title: "The TUI finds the hub by watching its socket path, not by retrying on a timer"
status: accepted
date: 2026-12-24
deciders: product owner
consulted: Claude, propose run for issue #9, 2026-12-24
---

# 0019 The TUI finds the hub by watching its socket path, not by retrying on a timer

## Context and problem statement

The TUI's session list (issue #9) reads the hub on `$XDG_RUNTIME_DIR/aphelion/hub.sock` (ADR 0017). The issue requires that without a running daemon the screen says how to start one and "connects by itself once there is one", and that "a daemon that stops is shown as gone, never as a list that looks live". It also asks that a number be designed away where possible (ADR 0001). How does the TUI notice that a daemon started, and that it stopped?

## Decision drivers

- No number that someone has to choose, such as a retry interval (ADR 0001).
- The TUI changes nothing on the machine (issue #9: "it changes nothing").
- The sessions appear as soon as the daemon serves them.
- A stopped daemon never leaves a list on screen that looks live.

## Considered options

1. Watch the socket path with `fsnotify` and try to connect on each event for it.
2. Retry the connection on a fixed interval.
3. Retry when the user presses a key.
4. Start the daemon from the TUI when none runs.

## Decision outcome

Chosen option: 1, because it needs no interval, reacts to the daemon's own file events, and uses a library the daemon already depends on.

- The TUI watches `$XDG_RUNTIME_DIR` until `aphelion/` exists, then that folder. After adding each watch it tries to connect once, so a socket created before the watch was in place is not missed. After that it tries on every event for `hub.sock`, and when the watch reports an error, because events may then be lost; on no other occasion.
- The daemon calls `net.Listen` and then changes the socket's mode (`internal/daemon/hubsocket.go`), so the last event for a new socket comes after it accepts connections.
- A refused connection, as on a socket file left by a killed daemon, means that no daemon runs. The next daemon removes and recreates the file, which produces new events.
- The end of the `GET /sessions/watch` response means that the daemon stopped. The kernel ends the connection when the process exits, however it exits. The TUI drops the list at once, says the daemon stopped, and goes back to watching.
- Without `XDG_RUNTIME_DIR` there is no path to watch. `aphelion tui` says that the hub is off and why, as the daemon does, and does not start (ADR 0023).

### Consequences

- Good, because there is no interval to choose, and a new daemon's sessions appear at once.
- Good, because a stopped daemon shows as gone at once, with no timeout.
- Good, because it adds no dependency: the daemon already uses `fsnotify`.
- Bad, because it depends on the order in which the daemon creates and chmods its socket. A test that runs the daemon's real socket code guards that order.
- Bad, because a daemon that hangs with its socket open looks live: the hub sends nothing while nothing changes, so silence is normal. Telling the two apart needs a heartbeat, which issue #55 covers.
- Bad, because the watch on `$XDG_RUNTIME_DIR` sees the events of other programs' files there, which the TUI ignores by name.

### Confirmation

- A test starts the TUI with no daemon, then starts `aphelion daemon` with recorded inputs, and checks that the sessions appear with no key pressed.
- A test leaves a socket file behind, starts the TUI, then starts a daemon, and checks that the screen first says that no daemon runs and then shows the sessions.
- A test stops the hub while the list is shown and checks that the list is gone and the screen says that the daemon stopped.
- Review checks that the TUI has no timer that retries a connection.

## Pros and cons of the options

### Watch the socket path

- Good, because it needs no number and reacts at once.
- Bad, because it relies on file events, which the daemon could change by accident; the confirmation tests catch that.

### Retry on a fixed interval

- Good, because it is simple and does not depend on file events.
- Bad, because the interval is a number to choose, and the sessions appear up to one interval late.

### Retry on a key

- Good, because it needs no number and no watch.
- Bad, because it does not meet the issue's "connects by itself".

### Start the daemon from the TUI

- Good, because the user never sees the screen without a daemon.
- Bad, because the TUI would start a long-running process, against the issue's "it changes nothing", and would have to decide where the daemon's stdout goes and when the daemon stops.

## More information

- Scratch test on 2026-12-24 (Go 1.27.2, `fsnotify` v1.10.1, Linux): a watcher on a temporary folder saw `CREATE aphelion`, `CHMOD aphelion`, `CREATE hub.sock` and `CHMOD hub.sock` when the folder and socket were made in the daemon's order. A connection on the `hub.sock` events succeeded in three runs out of three.
- `man 7 inotify`: events for files created in a watched folder (checked 2026-12-24).
- Issue #9, "Details" and acceptance criteria (checked 2026-12-24).
- Change folder: `openspec/changes/archive/2026-12-25-9-tui-live-list-of-the-sessions-on-this-machine/design.md`, D1.
