---
title: "Local clients read the hub over a Unix socket, and every message is the full session list"
status: proposed
date: 2026-12-24
deciders: product owner
consulted: Claude, propose run for issue #2, 2026-12-24
---

# 0017 Local clients read the hub over a Unix socket, and every message is the full session list

## Context and problem statement

The hub's first version serves one machine from inside the daemon (issue #2, owner decision of 2026-12-24). The TUI (#9), the MCP server (#7) and the status line (#11) are separate processes that need the current sessions, and the TUI also needs to follow changes. Session state holds folder paths and up to 60 characters of commands.

The daemon already has one listener, the hook receiver on `127.0.0.1:18787`, which has no authentication (ADR 0014). Every user on the machine can connect to it, and so can web pages in the user's browser (issue #45, item 3). The first draft of issue #2 ruled out any new listening socket, a rule written with the network in mind. How do local clients reach the hub, and what does it send them?

## Decision drivers

- Only the user's own account may read session state. The Blueprint's rule for one machine is "no network, no tokens", with trust in the operating system user.
- The least code that shows and follows live state, and no number that has to be chosen (ADR 0001).
- Later features add their own calls to the same hub: knowledge (#3), ask over A2A, which is JSON-RPC over HTTP (ADR 0015, #5), and tickets (#8).
- A second ticket serves other machines later. It should not have to rewrite this.

## Considered options

How clients connect:

1. A Unix socket that only the user's account can open.
2. The daemon's hook listener on `127.0.0.1:18787`, with checks on the `Origin` and `Host` headers.
3. The hook listener with those checks and a secret token kept in a private file.
4. No connection: clients read a file that the hub writes, such as a database, and poll it.

What a client that follows changes receives:

1. The full session list again after every change.
2. Only the latest state of each session that changed, and a notice for each session that left the list.
3. Every event in order, from a queue per client.

## Decision outcome

Connection option 1 and message option 1.

- The hub listens on `$XDG_RUNTIME_DIR/aphelion/hub.sock`. The socket has mode 0600 and its directory 0700, so the operating system refuses every other account except root. A browser cannot open a Unix socket.
- It speaks plain HTTP with the Go standard library. `GET /sessions` returns `{"sessions": [...]}`. `GET /sessions/watch` sends the same object at once and again after every change, one JSON object per line. Each entry is a feed event, unchanged (ADR 0009).
- A client that is slow to read gets the newest list when it is ready and skips the ones in between. Nothing is queued, so there is no queue length to choose, and a slow client cannot hold up the daemon.
- The hook address is taken first. Only one daemon on a machine can hold it, so a socket file already at the path was left by a daemon that was killed, and it is removed.
- Without `XDG_RUNTIME_DIR` the daemon opens no socket and logs that the hub is off. It does not fall back to the system temp directory, where another user can create the folder first (issue #45, item 1).
- Owner decision, issue #2, 2026-12-24: the owner confirmed the connection, the location and the message (the issue's decisions 2 to 4), and that every field of the feed is served unchanged on the same machine (decision 5).

### Consequences

- Good, because access is checked by the kernel. There is no token to create, store, send or leak, and no header check to get right.
- Good, because it needs no WebSocket library. Only the hub sends, so a plain HTTP response that stays open is enough.
- Good, because a client keeps no state of its own: each message replaces the one before it, so nothing can be missed or applied twice.
- Good, because the handler does not know what it listens on, so the ticket for several machines can serve it on a network address behind authentication.
- Bad, because the daemon now has two listeners. Hooks stay on the loopback address, since Claude Code's `http` hooks need a URL.
- Bad, because the full list is sent again when one session changes. A session is about 1 KB, and the daemon's 500 ms coalescing window allows about two changes a second, so ten sessions cost about 20 KB a second on a local socket.
- Bad, because it does not work without `XDG_RUNTIME_DIR`, for example under `cron`. A systemd login sets it.

### Confirmation

- A test checks the modes of the socket and its directory, and that the daemon's only network listener is the hook address.
- A test leaves a socket file behind and checks that the daemon starts and serves.
- A test stops reading, publishes many lists, and checks that publishing never waits and that the client then reads the newest one.

## Pros and cons of the options

### Unix socket

- Good, because it is the only option that keeps out other users and web pages with nothing to configure.
- Good, because the XDG specification names sockets as a use of `$XDG_RUNTIME_DIR` and requires mode 0700 and the user as its owner.
- Bad, because POSIX does not promise that a socket's own mode is honoured everywhere. Linux honours it, and the private directory covers the rest (`man 7 unix`).

### Hook listener with header checks

- Good, because it adds no listener.
- Bad, because the checks stop web pages only. Any other user on the machine can send the right headers and read the state.

### Hook listener with header checks and a token

- Good, because it keeps out other users too.
- Bad, because it protects the token with file permissions, which the socket does directly, and adds a secret and two checks on top.

### A file that clients poll

- Good, because file permissions protect it.
- Bad, because every client needs a polling interval, sees changes late, and depends on the file's layout. Later features need calls, not only reads.

### Full list on every change

- Good, because it is the smallest: one message shape, and no removal notices.
- Bad, because it sends more bytes than needed.

### Only the sessions that changed

- Good, because messages are smaller.
- Bad, because the hub must track what each client has seen, and clients must merge changes and removals, to save a few kilobytes a second on one machine.

### Every event from a queue

- Good, because a client sees each step in between.
- Bad, because a client that stops reading needs a queue limit and a rule for what happens at the limit. The clients show current state and do not use the steps in between.

## More information

- Scratch test on 2026-12-24 (Go 1.27.2, race detector on): 10,000 lists of 100 KB were published to a client that had stopped reading. The slowest publish took about 1 ms, and the client then read 4 lists, the last one the newest. A connection to a socket without write permission was refused, and listening over a leftover file failed until it was removed.
- `man 7 unix`, "Pathname socket ownership and permissions": on Linux, connecting requires write permission on the socket (checked 2026-12-24).
- XDG Base Directory specification, `$XDG_RUNTIME_DIR`: https://specifications.freedesktop.org/basedir/latest/ (checked 2026-12-24).
- MCP servers and the status line command run outside Claude Code's Bash sandbox, so it does not block the socket for them: https://code.claude.com/docs/en/sandbox-reference (checked 2026-12-24).
- Blueprint, "Deployment scenarios", "Same machine, same user" row (`research/2026-10-15-followup/aphelion-blueprint.html`, checked 2026-12-24).
- Change folder: `openspec/changes/2-hub-sqlite-store-feed-ingest-over-websocket-presence-and-session-state/design.md`, D1 and D2.
