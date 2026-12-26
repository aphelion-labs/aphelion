# daemon Specification

## Purpose
The daemon is the per-machine process that observes every local coding-agent session, through one adapter per agent and without owning any terminal, and emits the agent-neutral `aphelion.session.v0` session feed that the hub, the TUI and the MCP tools consume (ADR 0008, ADR 0009).

## Requirements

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

### Requirement: Observation never controls a session

The daemon SHALL observe sessions only by reading files the agent already writes and by receiving hooks. It SHALL NOT own, wrap, attach to or type into any terminal, and SHALL NOT create, modify or delete any file under the agent's own directories (for Claude Code, `~/.claude`).

#### Scenario: Claude Code directory untouched

- **WHEN** the daemon runs against a Claude Code directory and then stops
- **THEN** no file under that directory was created, modified or deleted by the daemon

### Requirement: Claude Code sessions are discovered from the registry

The Claude Code adapter SHALL list every session that has a parseable `*.json` entry in `~/.claude/sessions/` backed by a live process, whatever started it: an interactive terminal session, a `claude -p` run or a background session. Claude Code rewrites entries in place, so while an entry's file exists but cannot be read or parsed, the adapter SHALL keep the entry it last parsed from that file.

#### Scenario: Interactive session

- **WHEN** a registry entry has `entrypoint` `cli` and `kind` `interactive`, and its process is live
- **THEN** the session is listed

#### Scenario: Headless run

- **WHEN** a `claude -p` run is live, which registers with `kind` `interactive` and an `entrypoint` starting with `sdk`
- **THEN** the session is listed

#### Scenario: Background session

- **WHEN** a registry entry has `kind` `bg` and its process is live
- **THEN** the session is listed

#### Scenario: Half-written entry

- **WHEN** a live session's registry file is empty or cut short while Claude Code rewrites it
- **THEN** the session keeps its last parsed entry and no event is written

#### Scenario: Unreadable registry

- **WHEN** the registry directory exists but cannot be read
- **THEN** the daemon logs the error and writes no event until it can be read again

### Requirement: Session kind is derived from entrypoint then registry kind

The Claude Code adapter SHALL set `kind` as PoC 01 does: `headless` when the registry `entrypoint` starts with `sdk`; otherwise `interactive` when the registry `kind` is empty or `interactive`; otherwise the registry `kind` passed through verbatim.

#### Scenario: claude -p reads headless

- **WHEN** a registry entry has `entrypoint` `sdk-cli` and `kind` `interactive`
- **THEN** the session's `kind` is `headless`

#### Scenario: Terminal session reads interactive

- **WHEN** a registry entry has `entrypoint` `cli` and `kind` `interactive`
- **THEN** the session's `kind` is `interactive`

#### Scenario: Background kind passes through

- **WHEN** a registry entry has `entrypoint` `cli` and `kind` `bg`
- **THEN** the session's `kind` is `bg`

### Requirement: Registry secret files are never opened

The Claude Code adapter SHALL read only `*.json` files in the registry directory and SHALL NOT open, read or stat the contents of any `*.key` file there, because those files are secrets (ADR 0008).

#### Scenario: Key file beside a registry entry

- **WHEN** the registry directory holds `4266.json` and `4266.key`
- **THEN** the adapter opens `4266.json` and never opens `4266.key`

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

### Requirement: Transcripts are read whole once, then by appended bytes

The Claude Code adapter SHALL find a session's transcript at `~/.claude/projects/<slug>/<sessionId>.jsonl`, falling back to a search by session id when the slug does not match. It SHALL read a transcript whole the first time and afterwards read only bytes appended since the last read.

#### Scenario: Appended record

- **WHEN** a transcript already read gains one new line
- **THEN** the adapter reads only the appended bytes and applies the new record

#### Scenario: Slug mismatch

- **WHEN** the transcript is not under the slug derived from the session's `cwd` but exists under another project folder
- **THEN** the adapter finds it by session id

### Requirement: Parsers tolerate unknown and malformed input

Every parser of agent files (registry entries, transcripts, hook logs) SHALL treat every field as optional, skip lines it cannot parse, ignore record types it does not know, and never crash or stop the daemon because of file content (ADR 0008).

#### Scenario: Unknown record type

- **WHEN** a transcript contains a record whose type the adapter does not know
- **THEN** the record is ignored and the remaining records are applied

#### Scenario: Truncated last line

- **WHEN** a transcript's last line is half-written
- **THEN** the line is skipped without error
- **AND** once the rest of the line is written, the complete record is applied

#### Scenario: Missing fields

- **WHEN** a registry entry lacks `status`, `name` and `cwd`
- **THEN** the session is still listed and the missing fields are empty

### Requirement: Subagent count comes from subagent transcripts

The Claude Code adapter SHALL report in `subagents` the number of subagent transcripts (`<sessionId>/subagents/agent-*.jsonl`) the session has written, finished ones included. Owner decision (2026-12-23, issue #1): the transcript count is used; the `SubagentStart` and `SubagentStop` hooks are not.

#### Scenario: Two subagent transcripts

- **WHEN** a session's folder holds two `agent-*.jsonl` subagent transcripts
- **THEN** the session's `subagents` is 2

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

### Requirement: Hook log stores no tool input and no prompt text

Each hook log record SHALL hold only the time received (UTC), the hook event name, the session id, the tool name and the notification type. It SHALL NOT hold tool input, tool output, prompt text or any other field of the hook body. Owner decision (2026-11-18, issue #1): the hook log lives under `$XDG_RUNTIME_DIR` (`$XDG_RUNTIME_DIR/aphelion/hooks/claude-code/<sessionId>.jsonl`) and is never pruned by the daemon.

#### Scenario: PreToolUse with tool input

- **WHEN** the receiver gets a `PreToolUse` hook whose body carries `tool_input`
- **THEN** the stored record holds the tool name and no part of `tool_input`

#### Scenario: UserPromptSubmit with prompt

- **WHEN** the receiver gets a `UserPromptSubmit` hook whose body carries `prompt`
- **THEN** the stored record holds no part of the prompt

### Requirement: Status rules apply in a fixed order

The Claude Code adapter SHALL derive a live session's `status` by testing these rules in order and taking the first that matches (ADR 0008): `waiting: question`, `waiting: permission`, `waiting: <value>`, `working`, `idle 60s+`, `idle`. A session with no live registry entry SHALL read `exited`.

#### Scenario: Question beats permission

- **WHEN** a session has both an open question fact and an open permission fact
- **THEN** its status is `waiting: question`

#### Scenario: Waiting beats busy

- **WHEN** the registry says `busy` and a permission fact is open
- **THEN** its status is `waiting: permission`

### Requirement: Waiting on a question

A session SHALL read `waiting: question` when its transcript has an `AskUserQuestion` tool_use with no matching tool_result, or when a `PreToolUse` or `PermissionRequest` hook for `AskUserQuestion` has arrived and not been cleared.

#### Scenario: AskUserQuestion fires PermissionRequest

- **WHEN** hooks `PreToolUse` and then `PermissionRequest` arrive for `AskUserQuestion`, followed by a `permission_prompt` Notification
- **THEN** the status is `waiting: question`, not `waiting: permission`

#### Scenario: Transcript only, no hooks

- **WHEN** no hook log exists and the transcript ends with an `AskUserQuestion` tool_use with no tool_result
- **THEN** the status is `waiting: question`

### Requirement: Waiting on a permission

A session SHALL read `waiting: permission` when a `PermissionRequest` hook for any tool other than `AskUserQuestion`, or a `permission_prompt` Notification while no question is open, has arrived and not been cleared; or when the registry says `status` `waiting` with `waitingFor` `permission prompt`.

#### Scenario: Tool approval from a hook

- **WHEN** a `PermissionRequest` hook for `Bash` arrives and no clearing hook follows
- **THEN** the status is `waiting: permission`

#### Scenario: Tool approval from the registry only

- **WHEN** no hook log exists and the registry says `status` `waiting`, `waitingFor` `permission prompt`
- **THEN** the status is `waiting: permission`

#### Scenario: Notification only

- **WHEN** a `permission_prompt` Notification arrives while no question is open and no clearing hook follows
- **THEN** the status is `waiting: permission`

### Requirement: Other registry waits pass through

A session SHALL read `waiting: <value>`, with the registry's `waitingFor` passed through verbatim, when the registry says `status` `waiting` with any `waitingFor` other than `permission prompt` and no question or permission fact applies.

#### Scenario: Input needed

- **WHEN** the registry says `status` `waiting`, `waitingFor` `input needed`, and no hook or transcript fact is open
- **THEN** the status is `waiting: input needed`

### Requirement: Registry statuses without a rule pass through

When no rule above matches a live session, its `status` SHALL be the registry's `status` passed through verbatim, or `unknown` when the registry entry has no `status`, as PoC 01 did. This states only what the registry says and infers nothing (ADR 0008).

#### Scenario: Unrecognised registry status

- **WHEN** the registry says `status` `compacting` and no question or permission fact is open
- **THEN** the status is `compacting`, with the fact text `Compacting (registry)`

#### Scenario: Waiting without a reason

- **WHEN** the registry says `status` `waiting` with no `waitingFor`, and no question or permission fact is open
- **THEN** the status is `waiting`

#### Scenario: No status field

- **WHEN** a live registry entry has no `status`
- **THEN** the status is `unknown`, with the fact text `No status (registry)`

### Requirement: Working

A session SHALL read `working` when the registry says `status` `busy` and no waiting fact applies. `working` SHALL have no timeout.

#### Scenario: Busy without waiting facts

- **WHEN** the registry says `busy` and no question or permission fact is open
- **THEN** the status is `working`

### Requirement: Idle and idle 60s+

A session SHALL read `idle 60s+` when the registry says `status` `idle` and an `idle_prompt` Notification arrived after the registry's last status change, and `idle` when the registry says `idle` otherwise. The 60 seconds are Claude Code's, which sends `idle_prompt` (ADR 0008); the daemon measures no time.

#### Scenario: Idle prompt after the status change

- **WHEN** the registry says `idle` since 10:00:00 and an `idle_prompt` Notification arrives at 10:01:00
- **THEN** the status is `idle 60s+`

#### Scenario: Idle prompt before the status change

- **WHEN** an `idle_prompt` Notification arrived at 10:01:00 and the registry changed to `idle` again at 10:02:00
- **THEN** the status is `idle`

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

### Requirement: Agent needs input maps to no state

An `agent_needs_input` Notification SHALL be recorded under `raw` and SHALL NOT change `status`. Owner decision (2026-12-23, issue #1): it maps to no state.

#### Scenario: agent_needs_input arrives

- **WHEN** an `agent_needs_input` Notification arrives for an idle session
- **THEN** the status stays `idle`

### Requirement: No state depends on elapsed time

No status rule SHALL depend on elapsed time or on the text of a message, apart from how long exited sessions stay listed (ADR 0008).

#### Scenario: Long busy session

- **WHEN** the registry has said `busy` for many hours with no other fact
- **THEN** the status is still `working`

#### Scenario: Question in prose

- **WHEN** the last assistant message ends with a question mark and no question tool or hook fact exists
- **THEN** the status is derived from the registry alone

### Requirement: Exited sessions stay listed for a retention window

A session with no live registry entry whose transcript was written within the retention window SHALL be listed with status `exited`. When the window has passed it SHALL be dropped with no further event. The same window bounds discovery of sessions that never registered. Owner decision (2026-11-18, issue #1): the retention window is 2 minutes.

#### Scenario: Process exits

- **WHEN** a live session's registry entry disappears
- **THEN** the daemon writes one `ended` event for it with status `exited`
- **AND** the session stays listed as `exited` until the retention window passes

#### Scenario: Unregistered session

- **WHEN** a transcript was written within the retention window and no registry entry names its session
- **THEN** the session is reported once as `ended` with status `exited`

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

### Requirement: Feed events follow the aphelion.session.v0 schema

Each feed line SHALL be one JSON object with `schema` `aphelion.session.v0` and the ADR 0009 fields: `schema`, `ts`, `machine`, `type`, `agent`, `session_id`, `name`, `kind`, `status`, `status_facts`, `pid`, `cwd`, `branch`, `activity`, `started_at`, `last_activity_at`, `subagents`, `changed`, `raw`. Machine-readable times SHALL be UTC RFC 3339. How the schema is versioned after `v0` is deferred (owner decision, 2026-12-23, issue #1).

#### Scenario: Line shape

- **WHEN** the daemon writes any event
- **THEN** the line parses as one JSON object whose `schema` is `aphelion.session.v0`
- **AND** every top-level key is one of the ADR 0009 fields

#### Scenario: UTC times

- **WHEN** the machine's local time zone is not UTC
- **THEN** `ts`, `started_at`, `last_activity_at`, `activity.at` and the `at` of every entry of `status_facts` are written in UTC

### Requirement: No message excerpt and no ticket number in the feed

The feed SHALL NOT carry a last-message excerpt or a ticket number, in any field or under `raw` (owner decisions, 2026-12-23, issue #1).

#### Scenario: Session with assistant text on a ticket branch

- **WHEN** a session's transcript ends with assistant text and its branch is `12-show-blocked-reason`
- **THEN** its event has no field holding that text and no ticket field

### Requirement: Field names are agent-neutral

No top-level feed field name SHALL refer to a specific agent. `agent` SHALL name the adapter (`claude-code` for Claude Code), and every agent-specific value SHALL sit under `raw` (ADR 0009).

#### Scenario: Schema test

- **WHEN** the schema test checks the top-level field names of the feed event type
- **THEN** none of them contains an agent's name, and the test fails if one does

#### Scenario: Registry details

- **WHEN** a Claude Code session's event is written
- **THEN** its registry `entrypoint`, `version` and file path appear only under `raw`

### Requirement: Session identity and context fields

For Claude Code, `session_id` SHALL be the registry or transcript session id; `name` the registry name, else the transcript title, else `claude-` plus the id's first group (PoC 01); `cwd` the registry's; `branch` the transcript's last git branch; `pid` the registry's; `machine` the host name.

#### Scenario: Unnamed session

- **WHEN** a session has no registry name and no transcript title, and its id is `d29977a1-3cd7-43f5-ac35-12540355414e`
- **THEN** its `name` is `claude-d29977a1`

### Requirement: Activity reports the latest action

`activity` SHALL hold the session's most recent action: `action` (the tool name), `target` (an excerpt of the tool's main input), `at` (UTC) and `running` (true until a result is recorded). Owner decision (2026-11-18, issue #1): `target` is capped at 60 runes, and the cap applies to every input that is not a file path.

#### Scenario: Running tool

- **WHEN** the transcript's last tool_use is `Read` on `main.go` with no tool_result yet
- **THEN** `activity` is action `Read`, target `main.go`, `running` true

#### Scenario: Finished tool

- **WHEN** that tool_use gains its tool_result
- **THEN** `activity.running` is false

### Requirement: Event types describe the session lifecycle

`type` SHALL be `snapshot` for every session listed when the feed starts, `started` for a session first seen afterwards, `updated` for a change to a listed session, and `ended` when a session becomes `exited` or its source stops listing it. `updated` and `ended` events SHALL list the changed fields in `changed`.

#### Scenario: New session

- **WHEN** a session starts after the snapshot lines were written
- **THEN** the daemon writes one `started` event for it

#### Scenario: Status change

- **WHEN** a listed session goes from `working` to `idle`
- **THEN** the daemon writes one `updated` event whose `changed` includes `status` and `status_facts`

### Requirement: Events only on meaningful change

The daemon SHALL write an event for a listed session only when one of `name`, `kind`, `status`, `status_facts`, `cwd`, `branch`, `activity` or `subagents` differs from its last event. A change to `last_activity_at` or `raw` alone SHALL NOT produce an event.

#### Scenario: Only last activity moved

- **WHEN** a transcript gains records that change only the session's `last_activity_at`
- **THEN** no event is written

### Requirement: Changes are noticed from file events and a rescan

The daemon SHALL take a new snapshot when a watched file changes, coalescing events that arrive within the coalescing window, and on a fixed rescan interval so that a process that died without removing its registry file is noticed. Owner decision (2026-11-18, issue #1): the coalescing window is 500 ms and the rescan interval is 2 s.

#### Scenario: Crash without file removal

- **WHEN** a session's process is killed and its registry file stays on disk
- **THEN** within one rescan interval the daemon writes an `ended` event for it

#### Scenario: Burst of transcript writes

- **WHEN** a transcript is appended to several times within one coalescing window
- **THEN** the daemon takes one snapshot for the burst

### Requirement: Golden feed fixtures for the Claude Code adapter

The repository SHALL hold golden NDJSON fixtures produced by the Claude Code adapter from recorded registry files, transcripts and hook logs, covering every status. A test SHALL fail when the adapter's output for those inputs differs from the fixtures, so hub and TUI tests can consume them unchanged (ADR 0009).

#### Scenario: Adapter output drifts

- **WHEN** a code change alters the feed produced from the recorded inputs
- **THEN** the golden test fails until the fixtures are deliberately regenerated and committed

### Requirement: Read errors do not end a session

When the registry directory or the projects directory exists but cannot be read, the daemon SHALL log the error and skip that snapshot, so that no session is reported as ended because of it. When one process's `/proc/<pid>/stat` or one project folder exists but cannot be read, the daemon SHALL log the error and change only the sessions behind it: that session keeps the liveness it had at the last snapshot, and that folder affects only its own sessions.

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

### Requirement: Hooks are accepted only as JSON

The hook receiver SHALL answer a request whose `Content-Type` is not `application/json`, parameters such as `charset` aside, with 415 and record nothing, so that a web page cannot post a hook without a CORS preflight.

#### Scenario: JSON with a charset

- **WHEN** the receiver gets a hook with `Content-Type` `application/json; charset=utf-8`
- **THEN** it answers with a success status and records it

### Requirement: Each fact carries its time as a field

Each entry of `status_facts` SHALL carry `at`, the time its source recorded for the fact, in UTC RFC 3339, and SHALL leave it out when the source recorded none. The entry's `text` SHALL hold no time (draft ADR 0021).

#### Scenario: The time is a field

- **WHEN** the registry says `status` `busy`, last changed at 2026-12-25T15:17:40Z
- **THEN** the session's `status_facts` hold an entry with `text` `Busy (registry)` and `at` `2026-12-25T15:17:40Z`

#### Scenario: No time recorded

- **WHEN** a fact's source recorded no time
- **THEN** its entry has no `at`, and its `text` holds no stand-in for the time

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

### Requirement: An unreadable project folder keeps its sessions

While a project folder exists but cannot be read, the sessions that it listed at the last snapshot SHALL stay listed, from their transcripts as last read, until their retention window passes, so that a session that ended is reported as ended once (issue #94).

#### Scenario: Project folder unreadable for a moment

- **WHEN** a session listed as `exited` has its transcript in a project folder that cannot be read for one snapshot and can be read again within the retention window
- **THEN** the session stays listed as `exited` with the same facts and no second `ended` event is written for it

### Requirement: Hook logs go only through the folder that was checked

After the check of the requirement "Hook log directory is private to the user", the daemon SHALL open the hook log folder once and read and write hook logs only through it, never through its path again. Before each use it SHALL check that the folder is still the user's with no access for group or others. A folder deleted while the daemon runs is then not written to, and whatever takes its place is neither written to nor read from (issue #94, draft ADR 0026).

#### Scenario: Folder replaced while the daemon runs

- **WHEN** the daemon runs, `<tmp>/aphelion-<uid>` is deleted, and another user creates `<tmp>/aphelion-<uid>/hooks/claude-code` again with mode 0777 and a symbolic link in it named after a session id
- **THEN** a hook for that session is answered with a server error
- **AND** the link's target is unchanged and nothing it holds is read as a hook record

#### Scenario: Folder opened to others while the daemon runs

- **WHEN** the daemon runs and the hook log folder's mode changes to 0777
- **THEN** a hook is answered with a server error and nothing is recorded
- **AND** each snapshot fails with an error that names the folder, and is skipped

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
