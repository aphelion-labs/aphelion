## ADDED Requirements

### Requirement: Hook log directory is private to the user

The daemon SHALL keep hook logs only in folders that are real directories, not symbolic links, owned by the user it runs as, with no access for group or others (mode 0700, as the XDG Base Directory specification requires of `$XDG_RUNTIME_DIR`). This holds for each folder from `aphelion`, or `aphelion-<uid>` under the system temp directory, down to the hook log one. A missing folder SHALL be created so; one in any other form SHALL make the daemon refuse to start, naming it (draft ADR 0026).

#### Scenario: Folder made by another user

- **WHEN** `XDG_RUNTIME_DIR` is not set and `<tmp>/aphelion-<uid>` already exists, owned by another user
- **THEN** the daemon exits with an error that names that folder
- **AND** it writes nothing into it

#### Scenario: Folder open to others with a planted link

- **WHEN** `<tmp>/aphelion-<uid>/hooks/claude-code` exists with mode 0777 and holds a symbolic link named after a session id
- **THEN** the daemon exits with an error that names that folder
- **AND** the link's target is unchanged

#### Scenario: Folder is a symbolic link

- **WHEN** `<tmp>/aphelion-<uid>` is a symbolic link to a directory the user owns
- **THEN** the daemon exits with an error that names that folder

#### Scenario: First start

- **WHEN** no hook log folder exists yet
- **THEN** the daemon creates each folder with mode 0700 and starts

### Requirement: Hooks are accepted only at the receiver's own address

The hook receiver SHALL answer a request whose `Host` header is not exactly the listener's address (`127.0.0.1:18787`, ADR 0014) with a client error and record nothing, so that a web page whose DNS name is rebound to the loopback address cannot post hooks (draft ADR 0027).

#### Scenario: DNS rebinding

- **WHEN** the receiver gets a JSON hook with `Host` `attacker.example:18787` and `Origin` `http://attacker.example:18787`
- **THEN** it answers with a client error and records nothing

#### Scenario: Host names localhost

- **WHEN** the receiver gets a JSON hook with `Host` `localhost:18787`
- **THEN** it answers with a client error and records nothing

#### Scenario: Own address

- **WHEN** the receiver gets a JSON hook with `Host` `127.0.0.1:18787`
- **THEN** it answers with a success status and records it

### Requirement: Hook bodies are limited in size

The hook receiver SHALL answer a hook body larger than 10 MB with 413 and record nothing. Owner decision (2026-12-24, issue #45): in 208 local Claude Code transcripts the largest tool result was 0.49 MB, so 10 MB leaves about 20 times the largest real event; the limit only protects the daemon's memory. 10 MB means 10,485,760 bytes (owner decision, 2026-12-25, issue #45).

#### Scenario: Body over the limit

- **WHEN** the receiver gets a hook body larger than 10 MB
- **THEN** it answers 413 and records nothing
- **AND** the daemon keeps running

#### Scenario: Large body within the limit

- **WHEN** the receiver gets a valid hook whose body is exactly as large as the limit allows
- **THEN** it answers with a success status and records it

### Requirement: Termination stops the daemon like an interrupt

The `aphelion daemon` subcommand SHALL stop on a termination signal (SIGTERM) exactly as it stops on an interrupt, so that a service manager can stop it cleanly.

#### Scenario: SIGTERM

- **WHEN** the daemon receives SIGTERM after writing its snapshot lines
- **THEN** it exits with success without writing a partial line

### Requirement: A stalled reader does not hold the daemon at exit

When the daemon is interrupted or terminated while a write to standard output is blocked because the reader stopped reading, it SHALL exit without waiting for the reader. A pipe takes a write of up to `PIPE_BUF` bytes whole or not at all (pipe(7)), so only a line longer than `PIPE_BUF` can then be cut, and only the last line. Owner decision (2026-12-25, issue #45): this limit is accepted and documented.

#### Scenario: Stalled reader, short line

- **WHEN** the daemon is interrupted while a write of a line no longer than `PIPE_BUF` is blocked by a reader that stopped reading
- **THEN** it exits, and the reader later finds only whole lines

#### Scenario: Stalled reader, long line

- **WHEN** the daemon is interrupted while a write of a line longer than `PIPE_BUF` is blocked by a reader that stopped reading
- **THEN** it exits without waiting for the reader
- **AND** every line before the last is whole

## MODIFIED Requirements

### Requirement: Liveness is checked against the recorded process start

On Linux the Claude Code adapter SHALL treat a registry entry as live only when its `pid` is running and, when the entry records `procStart`, field 22 of `/proc/<pid>/stat` equals `procStart`. A process whose state, field 3 of that file, is `Z` (zombie) or `X` (dead) is not running (proc(5)). Owner decision (2026-12-23, issue #1): liveness is implemented for Linux only for now, behind a build tag; on other operating systems no registry entry is live.

#### Scenario: Stale file after a crash

- **WHEN** a registry entry's `pid` is not running
- **THEN** the entry is not live

#### Scenario: Reused PID

- **WHEN** a registry entry's `pid` is running but `/proc/<pid>/stat` field 22 differs from its `procStart`
- **THEN** the entry is not live

#### Scenario: Unreaped process

- **WHEN** a session's process was killed and its parent has not reaped it, so `/proc/<pid>/stat` field 3 is `Z` and field 22 still equals `procStart`
- **THEN** the entry is not live
- **AND** the daemon writes an `ended` event for the session

### Requirement: Hook receiver never makes a decision

The daemon SHALL receive Claude Code `http` hooks and answer each with an empty success response that carries no decision, so a hook can never change what a session does. A request without a session id or event name SHALL be rejected and not recorded. A hook that cannot be recorded SHALL get a server error, which Claude Code treats as a non-blocking error. Owner decision (2026-12-23, issue #1): the receiver listens on `127.0.0.1:18787` with no authentication.

#### Scenario: PermissionRequest hook

- **WHEN** the receiver gets a `PermissionRequest` hook for `Bash`
- **THEN** it answers with a success status and an empty body
- **AND** it appends one record to the session's hook log

#### Scenario: Malformed hook body

- **WHEN** the receiver gets a body that is not a hook JSON object with a session id and event name
- **THEN** it answers with a client error and records nothing

#### Scenario: Hook posted by a web page

- **WHEN** the receiver gets a hook body with `Content-Type` `text/plain`
- **THEN** it answers 415 and records nothing

#### Scenario: Hook log cannot be written

- **WHEN** the receiver gets a valid hook and its session's hook log cannot be written
- **THEN** it answers 500
- **AND** the daemon keeps running and answers the next hook

### Requirement: Waiting facts are cleared by later observations

An open question or permission fact SHALL be cleared by a later `PostToolUse`, `PostToolUseFailure`, `Stop` or `UserPromptSubmit` hook for the session, or by a registry status newer than the fact that is not `waiting` (ADR 0008). That registry status SHALL be the last one the daemon saw that is not `waiting`, even when one seen before it carries a later time, so a clock that steps back does not keep clearing facts recorded after the next status change (owner decision, 2026-12-25, issue #45).

#### Scenario: Question answered

- **WHEN** a `PreToolUse` hook for `AskUserQuestion` is followed by `PostToolUse` for `AskUserQuestion`
- **THEN** no question fact remains open

#### Scenario: Permission approved before a slow tool ends

- **WHEN** a `PermissionRequest` hook for `Bash` is followed by a registry status change to `busy`, with no `PostToolUse` yet
- **THEN** no permission fact remains open and the status is `working`

#### Scenario: Failed tool

- **WHEN** a `PermissionRequest` hook for `Bash` is followed by `PostToolUseFailure`
- **THEN** no permission fact remains open

#### Scenario: Clock stepped back

- **WHEN** the registry said `idle` at 15:00, the clock is then set back one hour, the registry says `busy` at 14:05 and a `PreToolUse` hook for `AskUserQuestion` arrives at 14:06
- **THEN** the status is `waiting: question`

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

#### Scenario: Entry now names another session

- **WHEN** the registry entry of live process 4266 changes its session id from that of session A to that of session B
- **THEN** A's `ended` event has a registry fact with `text` `Entry for process 4266 now names another session (registry)`
- **AND** no fact of A says the entry was removed

### Requirement: Read errors do not end a session

When the registry directory or the projects directory exists but cannot be read, the daemon SHALL log the error and skip that snapshot, so that no session is reported as ended because of it. When one process's `/proc/<pid>/stat` or one project folder exists but cannot be read, the daemon SHALL log the error and change only the sessions behind it: that session keeps the liveness it had at the last snapshot, and that folder hides only its own sessions.

#### Scenario: Unreadable process

- **WHEN** a live session's `/proc/<pid>/stat` exists but cannot be read
- **THEN** the session stays listed as live and no `ended` event is written for it

#### Scenario: Unreadable process does not stop the feed

- **WHEN** one live session's `/proc/<pid>/stat` stays unreadable for many snapshots and another session's status changes
- **THEN** the daemon writes the event for the other session

#### Scenario: Unreadable process never seen live

- **WHEN** a registry entry first appears while its `/proc/<pid>/stat` exists but cannot be read
- **THEN** the session is not listed until its process can be read

#### Scenario: Project folder of another user

- **WHEN** the user has no permission to read a project folder
- **THEN** the sessions of every other folder are still reported

#### Scenario: Project folder with a lasting read error

- **WHEN** a project folder fails to read with an error other than a permission error, on every snapshot
- **THEN** the sessions of every other folder are still reported and their changes are written
