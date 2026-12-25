## ADDED Requirements

### Requirement: Hub keeps its data in one SQLite database

The hub SHALL keep the data that must outlive the daemon in one SQLite database file, the same file for every feature that stores data (ADR 0006, ADR 0018). The file's location is Open decision 1. The daemon SHALL open the database only while the hub is on, and SHALL NOT open it when the hub is off for want of `XDG_RUNTIME_DIR` (requirement "Only the user's own account can reach the hub").

#### Scenario: Data survives a restart

- **WHEN** a client writes a knowledge node, and the daemon stops and starts again
- **THEN** a client can get the same node from the hub

#### Scenario: Hub off

- **WHEN** the daemon starts without `XDG_RUNTIME_DIR`
- **THEN** it creates and opens no database file

#### Scenario: First start

- **WHEN** the daemon starts with its hub on and no database file exists
- **THEN** it creates the file and any missing parent directories, and serves knowledge calls on an empty database

### Requirement: Only the user's own account can read the database

The database file and SQLite's files beside it SHALL be readable and writable by the user's own account only, and only the hub SHALL open them; clients reach the data through the hub's socket (ADR 0017). The modes are Open decision 2.

#### Scenario: Private files

- **WHEN** the daemon has created the database and written a node
- **THEN** the database file and its WAL and shared-memory files carry the modes of Open decision 2, and so does the directory the daemon created for them

### Requirement: The database schema changes by numbered migrations

The hub SHALL bring the database to the schema its version expects before it serves any knowledge call, by the method of Open decision 3. A migration SHALL be applied completely or not at all. The daemon SHALL refuse to start, and SHALL name the file, when the database was written by a newer schema than it knows or cannot be opened.

#### Scenario: Older database

- **WHEN** the daemon starts on a database created at an earlier schema version
- **THEN** it applies each missing migration once, in order, keeps every existing row, and then serves knowledge calls

#### Scenario: Newer database

- **WHEN** the daemon starts on a database written by a newer schema than it knows
- **THEN** it exits with an error that names the file, and leaves the file unchanged

#### Scenario: A migration fails

- **WHEN** a migration fails part way through
- **THEN** the database is left at the schema version it had before that migration

## MODIFIED Requirements

### Requirement: Hub keeps its state in memory only

The hub SHALL keep session state in memory and SHALL write none of it to disk (draft ADR 0018). Owner decision, issue #2, 2026-12-24: state stays in memory, and SQLite arrives with the first feature that must keep data. That feature is the knowledge base (issue #3); its database holds no session state (requirement "Hub keeps its data in one SQLite database").

#### Scenario: Daemon restarts

- **WHEN** the daemon listed sessions A and B, stops, and starts again when only B is left
- **THEN** the hub serves B and does not serve A

#### Scenario: Nothing on disk

- **WHEN** the daemon has run with its hub
- **THEN** the only files it wrote are the hub's socket, the hook log, and the hub's database with SQLite's files beside it
- **AND** the database holds no session state
