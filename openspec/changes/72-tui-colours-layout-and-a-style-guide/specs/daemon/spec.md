## ADDED Requirements

### Requirement: Each fact carries its time as a field

Each entry of `status_facts` SHALL carry `at`, the time its source recorded for the fact, in UTC RFC 3339, and SHALL leave it out when the source recorded none. The entry's `text` SHALL hold no time (draft ADR 0021).

#### Scenario: The time is a field

- **WHEN** the registry says `status` `busy`, last changed at 2026-12-25T15:17:40Z
- **THEN** the session's `status_facts` hold an entry with `text` `Busy (registry)` and `at` `2026-12-25T15:17:40Z`

#### Scenario: No time recorded

- **WHEN** a fact's source recorded no time
- **THEN** its entry has no `at`, and its `text` holds no stand-in for the time

## MODIFIED Requirements

### Requirement: Every status carries its facts

Every feed event SHALL carry a non-empty `status_facts` list of objects. The `text` of each SHALL say in plain words, useful words first, a fact that produced or supports the status, and SHALL end with its source in brackets: `registry`, `transcript`, `hook`, or `source` when the adapter no longer lists the session (owner decision, issue #72, 2026-12-25). Consumers SHALL NOT need to parse `text`.

#### Scenario: Permission event

- **WHEN** a session reads `waiting: permission` from a `PermissionRequest` hook for `Bash`
- **THEN** its event's `status_facts` include an entry whose `text` is `Asked to use Bash (hook)` and whose `at` is the time the hook was received

#### Scenario: Permission from the registry

- **WHEN** the registry says `status` `waiting` with `waitingFor` `permission prompt`
- **THEN** the session's `status_facts` include an entry with `text` `Waiting for permission prompt (registry)`

#### Scenario: Exited event

- **WHEN** a session that its adapter still lists reads `exited`
- **THEN** its event's `status_facts` hold one entry whose `text` ends in `(registry)` and one whose `text` ends in `(transcript)`, which say what produced it

### Requirement: Registry statuses without a rule pass through

When no rule above matches a live session, its `status` SHALL be the registry's `status` passed through verbatim, or `unknown` when the registry entry has no `status`, as PoC 01 did. This states only what the registry says and infers nothing (ADR 0008).

#### Scenario: Unrecognised registry status

- **WHEN** the registry says `status` `compacting` and no question or permission fact is open
- **THEN** the status is `compacting`, with the fact text `Compacting (registry)`

#### Scenario: Waiting without a reason

- **WHEN** the registry says `status` `waiting` with no `waitingFor`, and no question or permission fact is open
- **THEN** the status is `waiting`

#### Scenario: No status field

- **WHEN** a live registry entry has no `status`
- **THEN** the status is `unknown`, with the fact text `No status (registry)`

### Requirement: Feed events follow the aphelion.session.v0 schema

Each feed line SHALL be one JSON object with `schema` `aphelion.session.v0` and the ADR 0009 fields: `schema`, `ts`, `machine`, `type`, `agent`, `session_id`, `name`, `kind`, `status`, `status_facts`, `pid`, `cwd`, `branch`, `activity`, `started_at`, `last_activity_at`, `subagents`, `changed`, `raw`. Machine-readable times SHALL be UTC RFC 3339. How the schema is versioned after `v0` is deferred (owner decision, 2026-12-23, issue #1).

#### Scenario: Line shape

- **WHEN** the daemon writes any event
- **THEN** the line parses as one JSON object whose `schema` is `aphelion.session.v0`
- **AND** every top-level key is one of the ADR 0009 fields

#### Scenario: UTC times

- **WHEN** the machine's local time zone is not UTC
- **THEN** `ts`, `started_at`, `last_activity_at`, `activity.at` and the `at` of every entry of `status_facts` are written in UTC
