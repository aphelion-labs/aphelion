---
title: "The hub keeps session state in memory; SQLite arrives with the first feature that must keep data"
status: proposed
date: 2026-12-24
deciders: product owner
consulted: Claude, propose run for issue #2, 2026-12-24
---

# 0018 The hub keeps session state in memory; SQLite arrives with the first feature that must keep data

## Context and problem statement

ADR 0006 gives the hub one SQLite database for the knowledge base, and issue #2 first asked for that database now, with a log of every session event. On 2026-12-24 the owner cut issue #2 to one machine. There, the daemon writes a full snapshot of its sessions at every start, and the hub runs inside the daemon. Does the hub need an event log, or a database at all, yet?

## Decision drivers

- The least that solves the problem: show and follow the sessions of this machine.
- No table before the feature that reads it.
- The first feature that must keep data should not pay more because it was not done here.

## Considered options

1. Current state in memory. The first feature that must keep data adds SQLite.
2. SQLite now, with a current-state table and no event log.
3. SQLite now, with a current-state table and an event log.

## Decision outcome

Chosen option: 1, because nothing in this version has to outlive the daemon. After a restart, a stored session list would be wrong until the first snapshot replaced it.

- The hub holds one list: the last feed event of every session the daemon lists now. The daemon replaces the list after each change.
- There is no event log. No open issue reads past session events; the TUI's history pane reads the transcript (ADR 0007).
- ADR 0006 is unchanged: when the database arrives it is one SQLite database owned by the hub. It arrives with whichever of #3 (knowledge), #5 (stored questions and answers) and #8 (GitHub cache that survives a restart) is built first.
- Owner decision, issue #2, 2026-12-24: the owner confirmed this (the issue's decision 1).

What the choice costs the tickets that follow:

| Ticket | Memory now | SQLite now |
|---|---|---|
| The first of #3, #5 and #8 | adds the driver, the file, its settings and the migration step together with its own tables | adds only its own tables |
| #9, the TUI | nothing; it reads the hub's socket either way | nothing |
| #7 (MCP server) and #11 (status line) | nothing | nothing |
| #2, this one | nothing | the driver and eight modules it needs, 6 MB more in the binary, and answers on the file's location, the read pool, event retention and the `modernc.org/libc` check |

### Consequences

- Good, because the hub writes no file, so there is nothing to locate, migrate, prune or back up.
- Good, because the questions about the database are answered by the ticket that has data to put in it.
- Bad, because the first ticket that stores data grows by that setup.
- Bad, because the hub cannot answer what a session was doing an hour ago. The transcript can.

### Confirmation

- A test runs the daemon with the hub and checks that the only files it wrote are the socket and the hook log.
- A test restarts the daemon with one session gone and checks that the hub does not serve that session.

## Pros and cons of the options

### Memory now

- Good, because it is the smallest, and a restart always starts from what is true.
- Bad, because the database work moves to another ticket; it does not disappear.

### SQLite with current state only

- Good, because the later tickets find the database ready.
- Bad, because it stores a list that every start throws away.

### SQLite with an event log

- Good, because past events could be read later.
- Bad, because nobody reads them, they contain paths and commands, and they need a retention rule for which there is no source.

## More information

- Issue #2 and its owner decision of 2026-12-24. Issues #3 to #19, read on 2026-12-24 for any use of stored session events.
- Binary size on 2026-12-24, `CGO_ENABLED=0`, linux/amd64: 10,253,152 bytes for main, and 16,303,414 bytes with `modernc.org/sqlite` v1.60.1 linked in.
- The earlier draft of this record described the database: an event log, a state table and numbered migrations. Its text is kept in the ticket for several machines, for the ticket that builds the store.
- Change folder: `openspec/changes/2-hub-sqlite-store-feed-ingest-over-websocket-presence-and-session-state/design.md`, D3.
