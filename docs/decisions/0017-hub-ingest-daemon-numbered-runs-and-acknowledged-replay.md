---
title: "Hub ingest: daemon-numbered runs, acknowledged replay, idempotent store"
status: proposed
date: 2026-12-24
deciders: product owner
consulted: Claude, propose run for issue #2, 2026-12-24
---

# 0017 Hub ingest: daemon-numbered runs, acknowledged replay, idempotent store

## Context and problem statement

Issue #2 asks the hub to store every `aphelion.session.v0` event as a durable row with a sequence number, and says that a reconnecting daemon replays from the last sequence the hub holds (Blueprint, "Stack", Hub API row). Its acceptance criterion: after a daemon disconnects mid-stream and reconnects, the store holds every event exactly once, in order. Daemons dial out to the hub (ADR 0015). The v0 event has a fixed set of top-level fields and no sequence number (ADR 0009), and the daemon keeps no state on disk apart from its hook log (ADR 0014). Who numbers the events, what does a daemon resend after a reconnect, and how does the hub avoid storing a resent event twice?

## Decision drivers

- Exactly once and in order across a dropped connection, including a drop between the hub's commit and the daemon receiving the acknowledgement.
- The v0 schema and its golden fixtures stay unchanged (ADR 0009).
- The embedded hub and the network hub share one ingest path, so one set of tests covers both.
- The daemon needs no new on-disk state.
- No broker or extra service (ADR 0002, ADR 0009).

## Considered options

1. The daemon numbers events per run; the hub stores them under a unique (run, sequence) key, acknowledges commits, and tells a connecting daemon the last sequence it holds.
2. The hub assigns the numbers; the daemon tracks the last hub number it was told and resends anything not acknowledged.
3. No replay: on every reconnect the daemon sends a fresh snapshot of its sessions.
4. At-most-once: send each event once and accept losses on a drop.

## Decision outcome

Chosen option: 1, because a number assigned by the sender is the only kind a resent event still carries, so the hub can recognise a duplicate by its key alone.

- Each start of `aphelion daemon` is a run with a random identifier. Events are numbered 1, 2, 3 and so on within the run.
- The v0 event is wrapped, not extended: an `event` frame carries the sequence number beside the unchanged event. The other frames are `hello` (protocol version, `machine`, run id), `welcome` (the last sequence held for the run, 0 if new), `ack` (the highest sequence committed) and `refuse` (reason and last sequence held, then the connection closes).
- The hub stores each event under a unique (run, sequence) key. It acknowledges a duplicate without storing it again, and refuses a gap, so a run's events are stored exactly once and in order.
- The daemon keeps each event until it is acknowledged, and on every connection resends from the number after `welcome`'s.
- The hub also gives every stored event its own increasing hub sequence number, which orders events across daemons for subscribers.
- A `hello` with a new run id for a known machine drops that machine's earlier sessions from current state; the new run's snapshot is authoritative.
- The embedded hub calls the same ingest function in process with the same envelope.
- Open decision: how many unacknowledged events the daemon keeps while disconnected, and what happens at that bound (change 2's design.md, open decision 11).
- Open decision: the reconnect delay, the heartbeat interval and dead-connection detection (change 2's design.md, open decision 5).
- Open decision: the policy for a protocol version mismatch beyond refusing it, which follows ADR 0009's open decision on schema versioning.

### Consequences

- Good, because a drop at any point (before the commit, after the commit, or before the acknowledgement) ends with each event stored once.
- Good, because the feed schema and its fixtures are untouched.
- Good, because the daemon keeps no new state on disk; a daemon restart is a new run with a fresh snapshot.
- Bad, because events that happen while the daemon itself is stopped are never observed. They were not observed before either (ADR 0014), and the next run's snapshot restores current state.
- Bad, because the daemon holds unacknowledged events in memory, which needs a bound (open decision).
- Bad, because the protocol is aphelion's own and needs a version field and tests.

### Confirmation

- Tests drop the connection before the commit, after the commit and before the acknowledgement. After the reconnect, each asserts that the store holds the run's events exactly once, in order.
- A test sends a duplicate and a gap and checks the acknowledgement, the refusal and the store.
- The schema test in `internal/feed` still passes unchanged.

## Pros and cons of the options

### Daemon-numbered runs

- Good, because duplicates are found by key, with no comparison of contents.
- Bad, because the hub must track the last sequence per run, including for runs whose events were pruned.

### Hub-assigned numbers

- Good, because there is one numbering scheme.
- Bad, because a resent event has no hub number yet, so after a drop between commit and acknowledgement the hub cannot tell a resend from a new event without comparing contents. Two genuinely identical events would then be merged.

### Fresh snapshot on reconnect

- Good, because the daemon keeps no outbox.
- Bad, because the events between the drop and the reconnect are lost, which breaks the acceptance criterion and the Blueprint's replay.

### At-most-once

- Good, because it is the simplest.
- Bad, because it loses events on every drop.

## More information

- Issue #2, "Details" and "Acceptance criteria" (2026-12-24).
- Blueprint, "Stack", Hub API row: "Events are durable rows replayed by sequence number on reconnect." (`research/2026-10-15-followup/aphelion-blueprint.html`, checked 2026-12-24).
- Change folder: `openspec/changes/2-hub-sqlite-store-feed-ingest-over-websocket-presence-and-session-state/design.md`, D1.
