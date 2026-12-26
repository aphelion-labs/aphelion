## ADDED Requirements

### Requirement: Hooks also arrive over a private socket

While the hub is on, the daemon SHALL also receive hooks on a Unix socket at `$XDG_RUNTIME_DIR/aphelion/hooks.sock`, mode 0600, in the hub's folder of mode 0700. It SHALL serve `POST /hooks/<agent>` there with the same handler, limits and hook log as on its TCP address (owner decision, issue #10, 2026-12-26, OD 1; draft ADR 0035). A socket file that a killed daemon left behind SHALL be replaced, as the hub's is.

#### Scenario: Socket file left behind

- **WHEN** a killed daemon left `hooks.sock` and a new daemon starts
- **THEN** the new daemon records a hook sent to that socket

#### Scenario: A hook over the socket

- **WHEN** a client of the user's own account sends a `PermissionRequest` hook for `Bash` as JSON to `POST /hooks/claude-code` on the socket
- **THEN** the daemon answers with a success status and an empty body, and appends one record to the session's hook log

#### Scenario: Mode of the socket

- **WHEN** the daemon has started with `XDG_RUNTIME_DIR` set
- **THEN** `$XDG_RUNTIME_DIR/aphelion/hooks.sock` exists with mode 0600, and its folder has mode 0700

### Requirement: Without XDG_RUNTIME_DIR there is no hook socket

When `XDG_RUNTIME_DIR` is not set, the daemon SHALL open no hook socket, as it opens no hub socket (hub requirement "Only the user's own account can reach the hub"), and SHALL keep receiving hooks on its TCP address.

#### Scenario: No runtime folder

- **WHEN** the daemon starts without `XDG_RUNTIME_DIR`
- **THEN** it creates no `hooks.sock` anywhere and answers hooks on `127.0.0.1:18787`

### Requirement: The hook command forwards each hook

`aphelion hook <agent>` SHALL read one hook body from standard input and send it to `POST /hooks/<agent>` on the hook socket in `$XDG_RUNTIME_DIR/aphelion/`. It SHALL connect to nothing else and SHALL open no network connection. A body larger than the limit of the requirement "Hook bodies are limited in size" SHALL NOT be sent.

#### Scenario: Forwarded

- **WHEN** the daemon runs and a stand-in agent runs `aphelion hook claude-code` with a `PreToolUse` hook body for `AskUserQuestion` on standard input
- **THEN** the session's hook log gains one record for that hook

### Requirement: The hook command sends only into the user's own folder

`aphelion hook` SHALL send a hook only when `$XDG_RUNTIME_DIR/aphelion/` is a real folder of the user it runs as, with no access for group or others, as the requirement "Hook log directory is private to the user" says of that folder. When it is not, or `XDG_RUNTIME_DIR` is not set, the command SHALL send nothing and SHALL try no other folder and no TCP address (draft ADR 0035).

#### Scenario: No runtime folder in the agent's environment

- **WHEN** `aphelion hook claude-code` gets a hook body and `XDG_RUNTIME_DIR` is not set, also while a daemon listens on `127.0.0.1:18787`
- **THEN** nothing is recorded, no connection is opened, and the command writes nothing to standard output and exits with status 0

#### Scenario: A folder open to others

- **WHEN** `$XDG_RUNTIME_DIR/aphelion/` has mode 0777, a program listens on `hooks.sock` in it, and `aphelion hook claude-code` gets a hook body
- **THEN** that program receives nothing

### Requirement: The hook command never decides

`aphelion hook` SHALL write nothing to standard output and SHALL exit with status 0 in every case, also when no daemon runs, the socket is missing or the daemon refuses the body, so that it never makes a decision for the agent (ADR 0014).

#### Scenario: Answered

- **WHEN** the daemon records a hook that `aphelion hook claude-code` sent
- **THEN** the command writes nothing to standard output and exits with status 0

#### Scenario: No daemon

- **WHEN** no daemon runs and a hook body is given to `aphelion hook claude-code`
- **THEN** it writes nothing to standard output, exits with status 0, and opens no TCP connection

#### Scenario: Body over the limit

- **WHEN** a hook body larger than 10 MB is given to `aphelion hook claude-code`
- **THEN** nothing is recorded, and the command writes nothing to standard output and exits with status 0

## MODIFIED Requirements

### Requirement: Hooks are accepted only at the receiver's own address

The hook receiver's TCP listener SHALL answer a request whose `Host` header is not exactly the listener's address (`127.0.0.1:18787`, ADR 0014) with a client error and record nothing, so that a web page whose DNS name is rebound to the loopback address cannot post hooks (draft ADR 0027). Requests on the hook socket of the requirement "Hooks also arrive over a private socket" SHALL NOT be checked for their `Host` header, because no web page can reach a Unix socket.

#### Scenario: DNS rebinding

- **WHEN** the receiver gets a JSON hook with `Host` `attacker.example:18787` and `Origin` `http://attacker.example:18787`
- **THEN** it answers with a client error and records nothing

#### Scenario: Host names localhost

- **WHEN** the receiver gets a JSON hook with `Host` `localhost:18787`
- **THEN** it answers with a client error and records nothing

#### Scenario: Own address

- **WHEN** the receiver gets a JSON hook with `Host` `127.0.0.1:18787`
- **THEN** it answers with a success status and records it

#### Scenario: The private socket

- **WHEN** the receiver gets a JSON hook on the hook socket with `Host` `localhost`
- **THEN** it answers with a success status and records it
