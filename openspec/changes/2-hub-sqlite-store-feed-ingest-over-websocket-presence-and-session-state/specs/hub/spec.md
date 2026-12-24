## ADDED Requirements

### Requirement: Hub store is one SQLite database

The hub SHALL keep its data in one SQLite database opened through a pure-Go driver, so the binary builds with `CGO_ENABLED=0` (ADR 0002, ADR 0006). The database SHALL use write-ahead logging, one writing connection, and a bounded pool of read-only connections (Blueprint, "Stack", Storage row). Open decision: the read pool size. Open decision: where the database file lives on disk.

#### Scenario: Write-ahead logging

- **WHEN** the hub opens a new database file
- **THEN** the database's journal mode is WAL

#### Scenario: Data survives a restart

- **WHEN** the hub stores events, stops, and starts again on the same database file
- **THEN** every stored event and the current state of every session are still served

#### Scenario: Reads while writing

- **WHEN** a client reads session state while the hub is storing a batch of events
- **THEN** the read returns without waiting for the batch to commit

### Requirement: Hub schema is built by numbered migrations

The hub SHALL create and upgrade its schema by numbered migrations, applying each missing one once, in order, before it accepts any connection (draft ADR 0018).

#### Scenario: Upgrade an older database

- **WHEN** the hub starts on a database created by an earlier schema version
- **THEN** it applies each missing migration once, in order, before accepting connections

### Requirement: Hub ingests the session feed unchanged

The hub SHALL accept `aphelion.session.v0` events exactly as the daemon writes them (ADR 0009) and SHALL serve each stored event back with the same field values. It SHALL refuse an event whose `schema` is not `aphelion.session.v0` and SHALL store nothing for it.

#### Scenario: Golden fixtures

- **WHEN** the events in `testdata/feed/claude-code/*.ndjson` are sent to the hub in file order
- **THEN** every event is stored
- **AND** the session state the hub serves equals, for each session, the last fixture event for that session

#### Scenario: Unknown schema

- **WHEN** a daemon sends an event whose `schema` is `aphelion.session.v9`
- **THEN** the hub refuses it, stores nothing for it, and reports the refusal to that daemon

### Requirement: Hub never parses raw

The hub SHALL treat each event's `raw` value as opaque: it SHALL NOT read, validate or change anything under `raw`, and SHALL serve it back unchanged (ADR 0009). No hub package SHALL import an adapter package (ADR 0013).

#### Scenario: Unknown raw content

- **WHEN** a daemon sends an event whose `raw` holds keys and nesting the hub has never seen
- **THEN** the hub stores the event
- **AND** the `raw` value it serves is identical to the one sent

#### Scenario: Import boundary

- **WHEN** the import-boundary test parses the hub's Go files
- **THEN** none of them imports a package under `internal/adapter/`

### Requirement: Events are numbered per daemon run

Each event a daemon sends SHALL carry a sequence number that starts at 1 for each run of that daemon and increases by one per event, and the hub SHALL store each event of a run exactly once, in sequence order (draft ADR 0017). An event whose number the hub already holds for that run SHALL be acknowledged and not stored again. An event that skips a number SHALL be refused and not stored, and the daemon SHALL be told the last number the hub holds.

#### Scenario: Duplicate event

- **WHEN** a daemon sends event 7 of its run a second time
- **THEN** the hub acknowledges it and still holds exactly one event 7 for that run

#### Scenario: Gap

- **WHEN** the hub holds events 1 to 5 of a run and receives event 7
- **THEN** it refuses event 7, stores nothing, and tells the daemon it holds up to 5

### Requirement: Every stored event has a hub sequence number

The hub SHALL give every stored event its own hub sequence number, increasing in the order events are stored, which orders all events from all daemons.

#### Scenario: Hub order

- **WHEN** two daemons send events in an interleaved order
- **THEN** every stored event has a distinct hub sequence number, and numbers increase in the order the hub stored the events

### Requirement: Reconnecting daemons replay from the hub's last sequence

When a daemon connects, the hub SHALL tell it the last sequence number it holds for that daemon's run, or none for a new run, and the daemon SHALL send its events from the next number onwards (Blueprint, "Stack", Hub API row; draft ADR 0017). A daemon that disconnects mid-stream and reconnects SHALL leave the store holding every event of its run exactly once, in order.

#### Scenario: Drop mid-stream

- **WHEN** a daemon's connection drops after the hub stored events 1 to 40 of a run and before it stored events 41 to 60, and the daemon reconnects
- **THEN** the hub reports that it holds up to 40
- **AND** after the daemon resends, the store holds events 1 to 60 of that run exactly once, in order

#### Scenario: Drop before acknowledgement

- **WHEN** the hub stores event 41 but the connection drops before the daemon receives the acknowledgement, and the daemon reconnects and resends event 41
- **THEN** the store still holds exactly one event 41 for that run

### Requirement: Session state is the latest observed event

The hub SHALL keep the current state of every session, keyed by `machine`, `agent` and `session_id`, as that session's most recent stored event. The hub SHALL NOT change, infer or time out a session's `status` (ADR 0008); a session of a disconnected machine SHALL keep its last observed state, and that machine's presence tells clients it may be stale. Open decision: how long a session whose last event is `ended` stays in current state.

#### Scenario: Status change

- **WHEN** the hub stores an `updated` event that moves a session from `working` to `idle`
- **THEN** the session state the hub serves for it has status `idle`

#### Scenario: Machine disconnects

- **WHEN** a machine's daemon disconnects while one of its sessions reads `waiting: question`
- **THEN** the hub still serves that session as `waiting: question`
- **AND** serves the machine as disconnected

### Requirement: A new daemon run replaces its machine's sessions

When a daemon starts a new run, the hub SHALL drop from current state the sessions that the same machine's earlier runs reported, before it stores the new run's first event. Stored events SHALL be kept (draft ADR 0017).

#### Scenario: Daemon restarts

- **WHEN** a machine's daemon run reported sessions A and B, and a new run of that machine's daemon reports only session B
- **THEN** the hub no longer serves session A in current state
- **AND** the events stored for session A remain in the store

### Requirement: Clients can fetch all session state

The hub SHALL answer an HTTP request with the current state of every session it holds, the presence of every machine it has seen, and the hub sequence number that state reflects. Open decision: whether every client sees the whole workspace, or each person sees their own sessions plus those shared with them.

#### Scenario: Fetch

- **WHEN** a client requests session state after the hub stored the golden fixtures
- **THEN** the response holds one state per session in the fixtures, each machine's presence, and the hub sequence number of the last stored event

### Requirement: Clients can subscribe to changes

The hub SHALL offer a WebSocket subscription that first sends the same full state as a fetch, then sends every later session change and presence change in hub sequence order, with no change missed or repeated between the full state and the first change. A subscriber that falls further behind than the backlog bound SHALL be disconnected, so a slow client never delays ingest; it recovers by subscribing again. Open decision: the backlog bound.

#### Scenario: Subscribe then change

- **WHEN** a client subscribes and a daemon then sends an `updated` event for one of its sessions
- **THEN** the client receives the full state, then one change carrying that event and its hub sequence number

#### Scenario: Change during subscribe

- **WHEN** events are being stored while a client subscribes
- **THEN** every event is reflected exactly once across the full state and the changes that follow it

#### Scenario: Slow subscriber

- **WHEN** a subscriber stops reading and its backlog passes the bound
- **THEN** the hub disconnects that subscriber
- **AND** ingest from daemons continues without waiting for it

### Requirement: Presence shows which machines' daemons are connected

The hub SHALL record, for every machine whose daemon has connected, whether its daemon is connected now and since when. A machine SHALL be marked connected when its daemon connects and disconnected, with the time, when its connection closes or is detected dead. A newer connection for the same machine SHALL replace an older one. In embedded mode the hosting daemon's machine SHALL be connected from the hub's start. Open decision: how a dead connection is detected, and any heartbeat interval.

#### Scenario: Connect

- **WHEN** a daemon for machine `beta` connects
- **THEN** the hub serves `beta` as connected, since the time of the connection

#### Scenario: Drop

- **WHEN** `beta`'s daemon connection is closed or detected dead
- **THEN** the hub serves `beta` as disconnected, since the time it was closed or detected
- **AND** subscribers receive the presence change

#### Scenario: Replace a half-open connection

- **WHEN** `beta`'s daemon connects again while the hub still holds its previous connection open
- **THEN** the hub closes the previous connection and serves `beta` as connected through the new one

### Requirement: Embedded mode opens no listening socket

The hub SHALL run inside the daemon process when the daemon hosts it, and in that mode SHALL open no listening socket of its own: the daemon's feed reaches it by an in-process call that follows the same numbering and exactly-once rules as a network connection (Blueprint, "Deployment scenarios"). Open decision: how local clients (TUI, MCP server, status line) reach the embedded hub without a new listening socket.

#### Scenario: No new listener

- **WHEN** the daemon runs with the embedded hub
- **THEN** the process listens on no address other than the daemon's hook address

#### Scenario: Local sessions without network setup

- **WHEN** the daemon runs with the embedded hub and two local sessions are live
- **THEN** the hub's session state holds both sessions with no hub address configured

### Requirement: Standalone mode accepts daemons on a LAN

In standalone mode the hub SHALL listen on a configured address and accept daemon connections and client connections there (Blueprint, "Deployment scenarios": static hub address on a LAN). Open decision: whether standalone mode is its own subcommand or a daemon option, and how a daemon is given the hub's address.

#### Scenario: Remote daemon joins

- **WHEN** a daemon on another machine connects to the standalone hub's address and sends its feed
- **THEN** that machine appears in presence and its sessions appear in the session state beside the hub machine's own

### Requirement: Non-loopback connections follow the transport and authentication policy

The hub SHALL accept a connection from a non-loopback address only when it meets the owner's transport and authentication policy, and SHALL refuse every other non-loopback connection before reading any event from it (ADR 0009). Open decision: that policy. The Blueprint proposes an outbound WebSocket from each daemon, per-person bearer tokens, self-signed TLS pinned on join, and refusing non-loopback plaintext unless explicitly overridden.

#### Scenario: Refuse

- **WHEN** a connection from a non-loopback address does not meet the policy
- **THEN** the hub refuses it, stores nothing from it, and does not mark its machine connected

#### Scenario: Accept

- **WHEN** a connection from a non-loopback address meets the policy
- **THEN** the hub accepts it and ingests its events

### Requirement: Stored events are retained by policy

The hub SHALL keep stored events according to the owner's retention policy, and pruning events SHALL NOT change the current state of any session. Open decision: the retention policy (no source gives one).

#### Scenario: Pruning keeps state

- **WHEN** events older than the retention policy allows are pruned
- **THEN** the current state of every session is unchanged
