## MODIFIED Requirements

### Requirement: Daemon command writes the feed to stdout

The `aphelion daemon` subcommand SHALL run until it is interrupted and SHALL write the session feed to standard output as NDJSON, one event per line. It SHALL first write one `snapshot` event per listed session, then one event per meaningful change. The feed on standard output SHALL carry every field unchanged; what may leave the machine applies only to events sent to a hub (requirement "Only permitted feed fields leave the machine").

#### Scenario: Start with two live sessions

- **WHEN** `aphelion daemon` starts while two Claude Code sessions are live
- **THEN** it writes two lines of `type` `snapshot`, one per session, before any other line

#### Scenario: A change after start

- **WHEN** a listed session's status changes after the snapshot lines were written
- **THEN** the daemon writes one further line for that session

#### Scenario: Interrupt

- **WHEN** the daemon receives an interrupt signal
- **THEN** it stops and exits without writing a partial line

## ADDED Requirements

### Requirement: Each daemon start is a new run

Each start of `aphelion daemon` SHALL begin a new run with an identifier no earlier run used. Every event the daemon sends to a hub SHALL carry the run identifier and a sequence number that starts at 1 for the run and increases by one per event (draft ADR 0017).

#### Scenario: Restart

- **WHEN** the daemon stops and starts again
- **THEN** the new run has a different identifier, and its first event sent to a hub has sequence number 1

### Requirement: Daemon hosts the embedded hub when no hub address is given

When no hub address is configured, the daemon SHALL run the hub inside its own process and pass every feed event to it in process, opening no listening socket for it (Blueprint, "Deployment scenarios": on one machine the hub runs inside the daemon with no network listener).

#### Scenario: Single machine

- **WHEN** `aphelion daemon` starts with no hub address while two sessions are live
- **THEN** the embedded hub's session state holds both sessions
- **AND** the daemon listens on no address other than its hook address

### Requirement: Daemon sends the feed to a remote hub

When a hub address is configured, the daemon SHALL dial out to the hub over WebSocket, send every feed event of its run, and reconnect after a dropped connection (ADR 0015: daemons dial out to the hub). Open decision: the reconnect delay.

#### Scenario: Remote hub configured

- **WHEN** `aphelion daemon` starts with a hub address while one session is live
- **THEN** it connects to that hub and sends the session's `snapshot` event as event 1 of its run

### Requirement: Daemon replays unacknowledged events after reconnect

The daemon SHALL keep each event sent to a remote hub until the hub acknowledges it, and on every connection SHALL resend, in order, every event after the last sequence number the hub reports holding (draft ADR 0017). Open decision: how many unacknowledged events the daemon keeps while disconnected, and what it does when that bound is reached.

#### Scenario: Hub unreachable for a while

- **WHEN** the hub is unreachable while the daemon writes events 10 to 25 of its run, and the hub then becomes reachable
- **THEN** the daemon reconnects and sends events 10 to 25 in order
- **AND** the hub holds each of them exactly once

#### Scenario: Acknowledged events are not resent

- **WHEN** the hub reports holding up to event 25 on reconnect
- **THEN** the daemon sends no event numbered 25 or lower

### Requirement: Only permitted feed fields leave the machine

Before an event is passed to a hub, the daemon SHALL send, shorten or leave out each of `activity.target`, `cwd`, `branch`, `name`, `status_facts`, `raw` and `machine` according to the owner's policy, which may differ between the embedded hub and a hub on another machine (ADR 0009). Open decision: the policy for each field and each kind of hub; design.md lists the options with a recommendation.

#### Scenario: Field left out for a remote hub

- **WHEN** the policy leaves a field out for a hub on another machine and the daemon sends an event to such a hub
- **THEN** the event the hub receives does not carry that field's value
- **AND** the line the daemon writes to standard output for the same event still carries it

### Requirement: No transcript is sent with the feed

The daemon SHALL NOT send a session's full transcript to any hub as part of the feed. Open decision: how a client on another machine reads a session's full transcript; design.md lists the options with a recommendation.

#### Scenario: No transcript in the feed

- **WHEN** the daemon sends any event to any hub
- **THEN** the event carries no transcript content beyond the feed fields
