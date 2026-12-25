## MODIFIED Requirements

### Requirement: Hub runs inside the daemon with no network

The hub SHALL run inside the `aphelion daemon` process with nothing to configure, and SHALL listen on no network socket (Blueprint, "Deployment scenarios": on one machine, "Hub embedded in the daemon, no network, no tokens"). Its only outgoing network connections SHALL be the read-only GitHub requests of capability `tickets` (issue #8). Without a GitHub credential the hub SHALL serve sessions as before.

#### Scenario: Nothing to set up

- **WHEN** `aphelion daemon` starts with no hub setting while two sessions are live
- **THEN** a local client can fetch both sessions from the hub

#### Scenario: No network listener

- **WHEN** the daemon runs with its hub
- **THEN** the only network address the process listens on is its hook address

#### Scenario: Outgoing requests

- **WHEN** the daemon runs with its hub and tickets are on
- **THEN** every outgoing request the hub sends goes to the GitHub API and is a `GET`
