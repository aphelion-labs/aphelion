---
title: "Status facts carry their time as a field, inside aphelion.session.v0"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #72, 2026-12-25
---

# 0021 Status facts carry their time as a field, inside aphelion.session.v0

## Context and problem statement

Every feed event carries `status_facts`, the observed facts behind its status (ADR 0008, ADR 0009). Today each fact is one string that names its source and ends in a UTC time, for example `registry: status "busy" since 2026-12-25T15:17:40Z`. Issue #72 found these too technical and asks that facts "read as plain sentences with local times". The owner added that the TUI must not parse the fact strings, and asked which change to the daemon's feed or its facts this needs. ADR 0009 lists `status_facts` among the feed's fields but does not fix its shape. How should a fact carry its time so the TUI can show it in local time?

## Decision drivers

- The TUI never parses a fact (daemon requirement "Every status carries its facts": consumers do not need to parse them; owner, issue #72).
- Machine-readable times are UTC (ADR 0009; daemon requirement "Feed events follow the aphelion.session.v0 schema").
- The feed will one day travel between machines (issue #55), so a time must not depend on one machine's zone.
- The least change that does this (owner, issue #72).
- The owner deferred how the schema is versioned after `v0` (issue #1, 2026-12-23).

## Considered options

1. Each fact becomes an object `{text, at}`: `text` says the fact in plain words, names its source and holds no time, `at` the UTC time the source recorded, left out when there is none. The schema name stays `aphelion.session.v0`.
2. The daemon writes local times into the strings, for example `Busy since 15:17 (registry)`.
3. A new top-level field, for example `status_since`, next to the strings.
4. Option 1 under a new schema name, `aphelion.session.v1`.

## Decision outcome

Chosen option: 1, because it keeps every time in UTC and machine-readable, lets every client write it in its own zone and format, and needs no new field and no schema version.

- `status_facts` is a non-empty list of objects. `text` is required. `at` is optional and in UTC RFC 3339.
- A fact with no recorded time leaves out `at`, instead of writing a stand-in such as `unknown time`.
- A text has the useful words first and its source in brackets at the end, for example `Asked to use Bash (hook)`, `Waiting for permission prompt (registry)` or `Busy (registry)` (owner, 2026-12-25). The whole wording is in `openspec/changes/archive/2026-12-25-72-tui-colours-layout-and-a-style-guide/design.md`, "Status and facts". The golden feed fixtures pin it.
- The schema name stays `aphelion.session.v0`. The daemon, the hub and the TUI ship in one binary (ADR 0002), and nothing outside it reads the feed yet.

### Consequences

- Good, because the TUI, and later the status line (#11) and the MCP server (#7), can show times in the user's zone and format without parsing.
- Good, because the facts carry no time zone of their own, so they stay right when the hub carries them between machines.
- Good, because `unknown time` goes: a missing time is a missing field.
- Bad, because it changes the shape of a field inside `v0`. A script written against the pre-alpha feed that reads facts as strings breaks; `docs/daemon.md` says so.
- Bad, because the texts are English prose that tests compare, so a wording change regenerates the golden fixtures.

### Confirmation

- A daemon test that a fact's `at` is written in UTC when the local zone is not UTC, and that a fact with no time has no `at`.
- The golden feed fixtures in `testdata/feed/claude-code/` hold facts as objects.
- Review checks that no TUI code reads inside a fact's `text`.

## Pros and cons of the options

### Objects with text and at, in v0

- Good, because times stay UTC and machine-readable, and every client formats them.
- Good, because it needs no field outside ADR 0009's list.
- Bad, because it changes a field's shape without a new schema name.

### Local times in the strings

- Good, because it is the smallest code change: one formatting function and new wording.
- Bad, because the feed would carry the daemon machine's zone, which is wrong for a user on another machine once the hub spans machines (#55).
- Bad, because a bare `15:17` drops the date, and other clients would have to parse the strings to compare times.

### A new top-level field

- Good, because the strings keep their shape.
- Bad, because it adds a field outside ADR 0009's list and still leaves the times inside the strings.
- Bad, because the daemon would have to choose which fact the status started with, which the facts already show.

### Objects under aphelion.session.v1

- Good, because a reader of `v0` is never surprised by a new shape.
- Bad, because the owner deferred versioning after `v0`, and nothing outside the binary reads the feed yet, so a new name protects no one today.

## More information

- Issue #72, "Found while using the first version" and the owner's comment of 2026-12-25 (checked 2026-12-25).
- `internal/adapter/claudecode/status.go`, `factTime` and `registryFact`; `internal/feed/differ.go`, `factNotListed` (checked 2026-12-25).
- `docs/daemon.md`, the `status_facts` row (checked 2026-12-25).
- Refines ADR 0009, which lists `status_facts` but not its shape.
