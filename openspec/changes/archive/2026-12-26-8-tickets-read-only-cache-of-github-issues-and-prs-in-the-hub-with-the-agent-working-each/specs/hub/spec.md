## MODIFIED Requirements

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
