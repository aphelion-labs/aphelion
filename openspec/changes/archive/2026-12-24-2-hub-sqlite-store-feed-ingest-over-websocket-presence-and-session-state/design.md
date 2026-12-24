# Design

## Context

See proposal.md for why. `aphelion daemon` (issue #1) takes a snapshot of its sessions at start, after file changes and on every rescan, and writes one feed event per meaningful change to stdout. It has one listener, for hooks, on `127.0.0.1:18787` without authentication (ADR 0014). The TUI, the MCP server and the status line will be separate processes and need the same information.

The first version of this proposal covered several machines, stored every event in SQLite and left 13 decisions open. On 2026-12-24 the owner split the ticket. This version covers one machine. The rule for it is the owner's: the least that solves the problem.

## Goals / Non-Goals

**Goals:**

- A client on this machine can show every session and follow changes, with nothing to configure.
- No other user of the machine and no web page can read the sessions.
- No number that somebody had to choose.

**Non-Goals:**

- Several machines. The second ticket has it, with the text removed here.
- A database. It arrives with the first ticket that must keep data (D3).
- The clients themselves, and a client package for them. The first client ticket adds what it needs.

## Decisions

### D1. Clients connect through a Unix socket (draft ADR 0017)

| | Unix socket | Hook listener with header checks | Hook listener with checks and a token | A file that clients poll |
|---|---|---|---|---|
| Web pages in the browser | cannot connect | kept out, if both checks are right | kept out | cannot read it |
| Other users of the machine | refused by the operating system | can read everything | kept out | refused by the operating system |
| Secrets to manage | none | none | one token | none |
| Live changes | yes | yes | yes | no, clients poll |
| Can carry the later calls (#3, #5, #8) | yes | yes | yes | no |

The first draft recommended the hook listener because an acceptance criterion ruled out any new listening socket. That criterion was about the network, and a Unix socket is not on the network. The hook listener would let any other user of the machine read folder paths and pieces of commands. The new criterion is "no network socket".

The daemon takes the hook address first. Only one daemon on a machine can hold it, so a socket file already at the path was left by a killed daemon and can be replaced.

### D2. Every message is the full session list (draft ADR 0017)

`GET /sessions` answers with the list. `GET /sessions/watch` sends the same object at once and again after every change, one per line. The hub keeps only the newest list. When a client is ready for more, it gets the newest list, whatever it missed in between. So there is no queue, no queue length, no order to keep and no notice for sessions that left.

This is a plain HTTP response that stays open. The issue and the Blueprint name a WebSocket, which is needed when both sides send. Here only the hub does, so no library is added.

### D3. State stays in memory; SQLite waits (draft ADR 0018)

A stored session list is out of date the moment the daemon stops, and the next start replaces it. An event log has no reader: no open ticket uses past session events, and the TUI's history pane reads the transcript (ADR 0007). SQLite now would add 6 MB to the binary and four decisions, and would change nothing for #9, #7 or #11. The first of #3, #5 and #8 to be built adds the database together with its own tables. That is the same work, done where the first real table shows what it needs.

### D4. Package layout

| Package | Change |
|---|---|
| `internal/hub` | new: the current list, a publish function and an HTTP handler. It imports `internal/feed` and no adapter (ADR 0013) |
| `internal/feed` | the differ also returns the last event of every session the daemon lists now |
| `internal/daemon` | publishes that list when a snapshot wrote an event or dropped a session, and serves the hub's handler on the socket |
| `cmd/aphelion` | passes the socket path |

## What stays ready for several machines

Three properties let the second ticket add to this without rework. None needs extra code now.

- Every session already carries its `machine`, so more machines are more entries in the same list.
- The hub takes feed events only and knows nothing of Claude Code.
- The HTTP handler does not know what it listens on, so it can also be served on a network address behind authentication.

## Approach

**Ended sessions.** The feed writes no event when an exited session passes its retention window. The hub is given the whole list each time, so such a session is gone from the next list, and the hub needs no time limit of its own.

**First answer.** Until the daemon's first snapshot, requests wait. An empty list therefore always means that there are no sessions.

**How fresh the state is.** A session is served as its last feed event. As in the feed, a change of `last_activity_at` or `raw` alone is not shown until the next meaningful change.

## Measurements

Taken on 2026-12-24 on the owner's machine with a build of main (c6c8df8) in a scratch folder. Only counts, sizes and times were recorded.

| What | Result |
|---|---|
| Real sessions, 10 minutes at a quiet time | 6 sessions, 4 changes |
| Size of one session | 1,004 bytes on average, 1,027 at most |
| Size of the full list with 6 sessions | 6 KB |
| Changes per second at most: one made-up session with 842 tool calls in 34 seconds | 2, set by the 500 ms coalescing window (owner decision 5 of issue #1) |
| Binary size, `CGO_ENABLED=0`, linux/amd64 | 10.3 MB now, 16.3 MB with `modernc.org/sqlite` v1.60.1 linked in |
| Scratch test of D2: 10,000 lists of 100 KB published while a client did not read | slowest publish about 1 ms; the client then read 4 lists, the last one the newest |

The full list is therefore sent at most about twice a second. With ten sessions that is about 20 KB a second for each following client, on a local socket. The quiet run says little about a normal working day; the limit of two a second holds on any day.

## Recorded decisions

The owner answered all five decisions on issue #2 on 2026-12-24, each with option (a) (owner decision, issue #2, 2026-12-24).

| # | Decision | Options | Owner's answer and reason |
|---|---|---|---|
| 1 | Where state is kept | (a) in memory, with SQLite arriving with the first feature that must keep data; (b) SQLite now, current state only; (c) SQLite now, with an event log | (a). Nothing in this version has to survive a restart, and (b) and (c) save later tickets only the setup |
| 2 | How local clients connect | (a) a Unix socket only the user's account can open; (b) the hook listener with `Origin` and `Host` checks; (c) the same with a token in a private file; (d) a file that clients poll | (a). It is the only one that keeps out other users and web pages without a secret to manage |
| 3 | Where the socket lives | (a) `$XDG_RUNTIME_DIR/aphelion/hub.sock`, and without that variable the hub is off and the daemon says so; (b) the same, falling back to a folder under the system temp directory; (c) a folder in the home directory | (a). The directory exists for this and is private by definition. In the temp directory another user can create the folder first (issue #45, item 1) |
| 4 | What a following client receives, and how | (a) the full list after every change, over plain HTTP; (b) only the sessions that changed; (c) every event from a queue; each of them also possible over a WebSocket | (a). It needs no queue, no limit and no new dependency, and costs a few kilobytes per change |
| 5 | What the hub holds about a session on the same machine (the owner's question of 2026-12-24 on the issue) | for `activity.target`, `cwd`, `branch`, `name`, `status_facts`, `raw` and `machine`: (a) all unchanged; (b) shorten or leave out some | (a). Only the user's own account can read the socket, and that account can already read the files the daemon reads. The transcript is not part of it |

Decisions of the first draft that are gone:

- How long an ended session stays: the daemon's own window decides.
- The length of a subscriber's queue: there is no queue.
- The database's location, its read pool, event retention and the `modernc.org/libc` check: they wait for the database.
- Transport and authentication, what may leave a machine, visibility, heartbeat, the standalone hub and the daemon's unsent events: they moved to the second ticket.

## Risks / Trade-offs

- [If the reader of the daemon's stdout stops reading, the daemon waits for it, as it does today, and the hub stops updating too] → the hub is updated before stdout is written, and docs/daemon.md says to send stdout to `/dev/null` when the daemon runs in the background.
- [The hub is off without `XDG_RUNTIME_DIR`, for example under `cron`] → the daemon logs it. A systemd login sets the variable.
- [The full list is sent again for one changed session] → a session is about 1 KB. If a list ever gets large, the message can change, because all clients ship in the same binary.
- [The first ticket that stores data gets bigger] → accepted; ADR 0018 names what it has to add.
- [#5, #9 and #12 mention other machines] → those parts need the second ticket as well.

## Migration Plan

None. Nothing reads a hub today. The feed on stdout and the hook listener stay as they are.
