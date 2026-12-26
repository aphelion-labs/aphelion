# hub Specification

## Purpose
The hub serves the current state of agent sessions to aphelion's clients: the TUI, the MCP server and the status line. It runs inside the daemon and serves the sessions of that machine (ADR 0009).

## Requirements

### Requirement: Hub runs inside the daemon with no network

The hub SHALL run inside the `aphelion daemon` process with nothing to configure, and SHALL listen on no network socket (Blueprint, "Deployment scenarios": on one machine, "Hub embedded in the daemon, no network, no tokens"). Its only outgoing network connections SHALL be the read-only GitHub requests of capability `tickets`, which it sends only while a client asks for tickets (owner decision, issue #8, 2026-12-25).

#### Scenario: Nothing to set up

- **WHEN** `aphelion daemon` starts with no hub setting while two sessions are live
- **THEN** a local client can fetch both sessions from the hub

#### Scenario: No network listener

- **WHEN** the daemon runs with its hub
- **THEN** the only network address the process listens on is its hook address

#### Scenario: Outgoing requests

- **WHEN** a client asks for tickets while a session runs in a repository on GitHub
- **THEN** every outgoing request the hub sends goes to the GitHub API and is a `GET`

#### Scenario: No client asks for tickets

- **WHEN** the daemon runs with its hub and clients ask only for sessions
- **THEN** the hub sends no outgoing request

#### Scenario: No GitHub

- **WHEN** no session runs in a repository on GitHub, or there is no GitHub credential
- **THEN** the hub serves sessions as before

### Requirement: Only the user's own account can reach the hub

The hub SHALL listen on a Unix socket at `$XDG_RUNTIME_DIR/aphelion/hub.sock`. The socket SHALL have mode 0600 and its directory mode 0700, so that no other account except root can connect (draft ADR 0017; owner decision, issue #2, 2026-12-24).

When `XDG_RUNTIME_DIR` is not set, the daemon SHALL log that the hub is off, SHALL open no socket elsewhere, and SHALL keep writing the feed to stdout (owner decision, issue #2, 2026-12-24).

#### Scenario: Private socket

- **WHEN** the daemon has opened the hub's socket
- **THEN** the socket's mode is 0600 and its directory's mode is 0700

#### Scenario: Socket file left behind

- **WHEN** a killed daemon left its socket file and a new daemon starts
- **THEN** the new daemon replaces the file and local clients can connect

#### Scenario: No runtime directory

- **WHEN** the daemon starts without `XDG_RUNTIME_DIR`
- **THEN** it logs that the hub is off and opens no hub socket
- **AND** it writes the feed to stdout as usual

### Requirement: Hub holds what the daemon lists now

For every session the daemon lists, the hub SHALL hold the last feed event the daemon wrote for it, and SHALL hold nothing for a session the daemon no longer lists. An exited session therefore stays as long as the daemon lists it (daemon requirement "Exited sessions stay listed for a retention window"), and the hub has no time limit of its own. The hub SHALL NOT change, infer or time out a status (ADR 0008).

#### Scenario: Status change

- **WHEN** the daemon writes an `updated` event that moves a session from `working` to `idle`
- **THEN** the hub serves that session as `idle`

#### Scenario: Exited session

- **WHEN** a session exits
- **THEN** the hub serves it as `exited` while the daemon still lists it
- **AND** no longer serves it once the daemon stops listing it

### Requirement: Hub keeps its state in memory only

The hub SHALL keep session state in memory and SHALL write none of it to disk (draft ADR 0018). Owner decision, issue #2, 2026-12-24: state stays in memory, and SQLite arrives with the first feature that must keep data.

#### Scenario: Daemon restarts

- **WHEN** the daemon listed sessions A and B, stops, and starts again when only B is left
- **THEN** the hub serves B and does not serve A

#### Scenario: Nothing on disk

- **WHEN** the daemon has run with its hub
- **THEN** the only files it wrote are the hub's socket and the hook log

### Requirement: Sessions are served as unchanged feed events

The hub SHALL serve each session as the `aphelion.session.v0` event the daemon wrote for it, with every field and value unchanged (ADR 0009). It SHALL NOT read or change anything under `raw`, and no hub package SHALL import an adapter package (ADR 0013). Owner decision, issue #2, 2026-12-24: every field of the feed is served unchanged on the same machine.

#### Scenario: Golden fixtures

- **WHEN** the hub holds the events of a file in `testdata/feed/claude-code/`
- **THEN** a fetch returns those events with the same fields and values

#### Scenario: Unknown raw content

- **WHEN** an event's `raw` holds keys and nesting the hub has never seen
- **THEN** the hub serves the same `raw`

#### Scenario: Import boundary

- **WHEN** the import-boundary test reads the hub's Go files
- **THEN** none of them imports a package under `internal/adapter/`

### Requirement: Clients can fetch every session

The hub SHALL answer `GET /sessions` with one JSON object whose `sessions` list holds every session it has. A client that asks before the daemon's first snapshot SHALL get its answer after that snapshot, so that an empty list always means that there are no sessions.

#### Scenario: Fetch

- **WHEN** the daemon lists three sessions and a client fetches
- **THEN** the answer's `sessions` holds three events, one per session

#### Scenario: No sessions

- **WHEN** the daemon has taken a snapshot and lists no session
- **THEN** the answer's `sessions` is an empty list

#### Scenario: Before the first snapshot

- **WHEN** a client fetches before the daemon has taken its first snapshot
- **THEN** the answer arrives after that snapshot and holds the sessions it found

### Requirement: Clients can follow changes

The hub SHALL answer `GET /sessions/watch` with a response that stays open and carries one JSON object per line, in the same form as a fetch. The first line SHALL be the current list. After every change the hub SHALL send the full list again, and SHALL send nothing while nothing changes (draft ADR 0017). Owner decision, issue #2, 2026-12-24: the full list after every change, over plain HTTP.

#### Scenario: A change

- **WHEN** a client is following and a session goes from `working` to `waiting: question`
- **THEN** the client receives a new line whose list shows that session as `waiting: question`

#### Scenario: A session leaves the list

- **WHEN** a client is following and the daemon stops listing an exited session
- **THEN** the client receives a new line whose list no longer holds that session

#### Scenario: A change while connecting

- **WHEN** a session changes while a client is connecting
- **THEN** the client's newest line shows the change

### Requirement: A slow client gets the newest list

A following client that reads slowly SHALL get the newest list next and skip the ones in between, and SHALL NOT delay the daemon or another client (draft ADR 0017). The hub keeps no queue for a client, so there is no limit to choose.

#### Scenario: Slow client

- **WHEN** a following client stops reading while the list changes many times, then reads again
- **THEN** the last line it reads is the newest list
- **AND** the daemon and the other clients never waited for it
