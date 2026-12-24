---
title: "Hub store: one SQLite database with an event log, a current-state table and numbered migrations"
status: proposed
date: 2026-12-24
deciders: product owner
consulted: Claude, propose run for issue #2, 2026-12-24
---

# 0018 Hub store: one SQLite database with an event log, a current-state table and numbered migrations

## Context and problem statement

The hub owns one SQLite database through the pure-Go `modernc.org/sqlite` (ADR 0002, ADR 0006). Issue #2 creates it, and says the same database later holds questions, the knowledge graph, the overlap view and the GitHub cache. The issue also asks for durable event rows, current session state for clients, presence, WAL with one writer and a bounded read pool, and an event retention policy still to be decided. How are session data laid out, and how does the schema grow as later tickets add tables?

## Decision drivers

- Clients fetch the current state of every session quickly, however many events are stored.
- Pruning old events must never lose current state, nor the last sequence a reconnecting daemon needs (ADR 0017).
- Later tickets add tables to the same database without a redesign.
- No new dependency beyond the SQLite driver; one static binary (ADR 0002).
- The hub never parses `raw` (ADR 0009).

## Considered options

1. An append-only event log plus a current-state table updated in the same transaction; numbered SQL migrations embedded in the binary and tracked by SQLite's `user_version`.
2. The event log alone, with current state computed at read time.
3. Current state alone, with no event log.
4. A separate database file per concern (sessions, knowledge, overlap).
5. A migration framework or ORM.

## Decision outcome

Chosen option: 1, because it serves state with one indexed read, keeps the log for replay and later history, and lets retention prune the log without touching state.

- Tables for session data: `feed_events` (the hub sequence as the integer primary key; run id and run sequence, unique together; machine; received time; the event JSON as received), `daemon_runs` (run id, machine, first seen, last sequence held), `sessions` (key `machine`, `agent`, `session_id`; the reporting run; the hub sequence and JSON of its latest event) and `presence` (machine, connected, since).
- An event and its state update are written in one transaction.
- The event JSON is stored exactly as received. The hub decodes only the top-level keys it needs, and keeps `raw` as an opaque value.
- Migrations are numbered SQL files embedded with `embed`, applied in order at start, each in its own transaction, with `PRAGMA user_version` set to the last one applied. A later ticket adds its tables as the next migration.
- WAL mode; one writing connection; reads through a separate read-only handle with a bounded pool.
- Open decision: the read pool size (change 2's design.md, open decision 6).
- Open decision: where the database file lives (open decision 8).
- Open decision: event retention (open decision 4).

### Consequences

- Good, because a fetch reads one row per session.
- Good, because pruning `feed_events` leaves `sessions` and `daemon_runs` intact.
- Good, because migrations need nothing beyond the standard library and the driver.
- Bad, because state is stored twice, in the log and in the state table; the single transaction keeps them consistent.
- Bad, because migrations only go forward; a downgrade needs a restored backup.

### Confirmation

- A test opens a database at each earlier `user_version` and checks that start applies the missing migrations once, in order.
- A test prunes events and checks that the served session state and each run's last sequence are unchanged.
- A test checks that the database reports `journal_mode` WAL.

## Pros and cons of the options

### Log plus current state, numbered migrations

- Good, because reads are cheap and retention is safe.
- Bad, because every event is two writes in one transaction.

### Log only

- Good, because there is one source of truth.
- Bad, because every fetch scans for each session's latest event, and pruning can delete a session's only event.

### State only

- Good, because it is the smallest.
- Bad, because the issue asks for durable event rows with sequence numbers, and replay needs them.

### A database per concern

- Good, because each file is small.
- Bad, because the issue and ADR 0006 name one database, and cross-concern queries (sessions joined to knowledge or overlap) would need attached databases.

### Migration framework or ORM

- Good, because it adds down migrations and tooling.
- Bad, because it is a dependency for a handful of SQL files, and some frameworks need cgo drivers.

## More information

- Issue #2, "Details" (2026-12-24).
- Blueprint, "Stack", Storage row: "WAL, FTS5 ... One writer, bounded read pool."
- SQLite `user_version` pragma: https://www.sqlite.org/pragma.html#pragma_user_version.
- Change folder: `openspec/changes/2-hub-sqlite-store-feed-ingest-over-websocket-presence-and-session-state/design.md`, D2.
