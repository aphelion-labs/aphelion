## MODIFIED Requirements

### Requirement: Tickets are never written to disk

The hub SHALL keep what it learned from GitHub in memory only, and SHALL write none of it to disk. After a restart of the daemon the first check SHALL fill it again (owner decision, issue #8, 2026-12-25). The hub's database holds none of it (requirement "Hub keeps its data in one SQLite database").

#### Scenario: Restart

- **WHEN** the daemon has served tickets, stops and starts again, and a client fetches
- **THEN** the hub checks with GitHub without an ETag and serves the tickets
- **AND** the only files it wrote are the hub's socket, the hook log, and the hub's database with SQLite's files beside it
- **AND** the database holds nothing the hub learned from GitHub
