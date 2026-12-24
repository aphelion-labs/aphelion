## MODIFIED Requirements

### Requirement: Daemon command writes the feed to stdout

The `aphelion daemon` subcommand SHALL run until it is interrupted and SHALL write the session feed to standard output as NDJSON, one event per line. It SHALL first write one `snapshot` event per listed session, then one event per meaningful change. Owner decision (2026-12-23, issue #1): no field is withheld from the feed on standard output. What may leave the machine is decided before the feed is sent to a hub on another machine; the hub inside the daemon stays on this one (capability `hub`).

#### Scenario: Start with two live sessions

- **WHEN** `aphelion daemon` starts while two Claude Code sessions are live
- **THEN** it writes two lines of `type` `snapshot`, one per session, before any other line

#### Scenario: A change after start

- **WHEN** a listed session's status changes after the snapshot lines were written
- **THEN** the daemon writes one further line for that session

#### Scenario: Interrupt

- **WHEN** the daemon receives an interrupt signal
- **THEN** it stops and exits without writing a partial line
