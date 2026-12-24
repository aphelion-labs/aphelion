# Design

## Context

See proposal.md for why. `aphelion daemon` (issue #1) writes the `aphelion.session.v0` feed to stdout and runs one loopback HTTP listener for hooks (`127.0.0.1:18787`, ADR 0014). `internal/feed` holds the event type, and the golden fixtures in `testdata/feed/claude-code/` are the contract the hub consumes (ADR 0009, ADR 0013). There is no hub PoC. The inputs are PoC 01's feed (`~/DEV/aphelion-poc/01-session-board/`, "Feed schema") and PoC 06's client expectations (`~/DEV/aphelion-poc/06-exec-view-tui/`: a "hub connected" header, pushed session events).

Constraints that shape the approach:

- One static binary with cgo off, and pure-Go SQLite (ADR 0002, ADR 0006).
- The hub never parses agent internals (ADR 0009) and never infers a state (ADR 0008).
- Daemons sit behind NAT and dial out to the hub (ADR 0015, context).
- Every value without a spec or ADR source is an open decision (ADR 0001). The table under "Open decisions" collects them.

## Goals / Non-Goals

**Goals:**

- Every acceptance criterion of issue #2 is a test that runs offline, with no live Claude Code and no second machine.
- A dropped daemon connection loses no event and stores none twice.
- The same database and migration mechanism can take the later tables (questions, knowledge graph, overlap, GitHub cache) without a redesign.

**Non-Goals:**

- Any client: the TUI, the MCP server, the status line. This change provides the API they will use.
- The ask API (A2A, ADR 0015) and the daemon-side task channel it needs.
- Serving full transcripts. Open decision 2 only decides how they will reach a client.
- Cross-network use (ADR 0009 roadmap).

## Decisions

### D1. Ingest protocol: daemon-numbered runs, acknowledged replay, idempotent store (draft ADR 0017)

Each daemon start is a run with a random identifier. The daemon numbers the events it sends 1, 2, 3 and so on within the run, and keeps each one until the hub acknowledges it. A connection carries text frames of JSON:

| Frame | Direction | Carries |
|---|---|---|
| `hello` | daemon to hub | protocol version, `machine`, run id |
| `welcome` | hub to daemon | the last sequence number the hub holds for that run, 0 for a new run |
| `event` | daemon to hub | sequence number and the v0 event, unchanged |
| `ack` | hub to daemon | the highest sequence number committed |
| `refuse` | hub to daemon | reason and the last sequence number held; the hub then closes the connection |

The v0 event is wrapped, not extended, so the feed schema and its golden fixtures stay as they are (ADR 0009). The hub stores events under a unique (run, sequence) key. A duplicate is acknowledged and skipped, and a gap is refused, which gives exactly once and in order. A `hello` with a new run id for a known machine drops that machine's earlier sessions from current state (spec, "Session state is the latest observed event"), because only the new run's snapshot is authoritative. The embedded hub uses the same ingest function in process, with the same envelope, so one code path is tested for both modes. The alternatives were hub-assigned numbers with a daemon cursor, a fresh snapshot on every reconnect instead of replay, and at-most-once delivery. ADR 0017 explains why each was rejected.

### D2. Store layout: one database, an event log plus a current-state table, numbered migrations (draft ADR 0018)

| Table | Holds |
|---|---|
| `feed_events` | hub sequence (integer primary key), run id, run sequence (unique with run), machine, received time, the event's JSON as received |
| `daemon_runs` | run id, machine, first seen, last sequence held, kept even when that run's events are pruned, so replay still works |
| `sessions` | key (`machine`, `agent`, `session_id`), the run that reported it, the hub sequence of its latest event, that event's JSON |
| `presence` | machine, connected or not, since |

The event and its current state are written in one transaction, so a read never sees one without the other. The event JSON is stored as received and served back without decoding `raw`. The hub decodes only the top-level keys it needs (`schema`, `machine`, `agent`, `session_id`, `type`), into a struct whose `raw` is `json.RawMessage`. Migrations are numbered SQL files embedded in the binary, applied in order in one transaction each, with SQLite's `user_version` holding the last one applied. Writes go through one connection. Reads go through a second, read-only handle with a bounded pool (open decision 6). The alternatives were the event log alone with state computed at read time, state alone with no log, a database per concern, and an ORM or migration framework. ADR 0018 explains why each was rejected.

### D3. Package layout

This follows ADR 0013's pattern: agent-neutral packages, and nothing outside `cmd/aphelion` imports an adapter. The existing import-boundary test (`internal/adapter/boundary_test.go`) already covers new packages.

| Package | Holds |
|---|---|
| `internal/hub/store` | open (WAL, one writer, read pool), migrations, queries for events, runs, sessions and presence |
| `internal/hub` | ingest (D1), presence, the change broadcaster, HTTP fetch and WebSocket subscribe handlers, the daemon WebSocket endpoint, embedded and standalone construction |
| `internal/uplink` | the daemon side of D1: run id, numbering, the unacknowledged-event outbox, dial, replay, reconnect, the field policy (open decision 2) |
| `internal/feed` | unchanged; the hub reuses its event type |

## Approach

These follow from the issue, the ADRs or D1 to D3 and need no new decision.

**Embedded mode.** With no hub address, `cmd/aphelion` builds the hub with no listener and hands the daemon an in-process sink that calls the same ingest function as the WebSocket endpoint. The daemon's events still go to stdout as before.

**Proving no listening socket.** A Linux-only test (the daemon is Linux-only already, owner decision 13 of issue #1) starts the daemon with the embedded hub in process. It lists the process's listening TCP and Unix sockets from `/proc/self/fd` and `/proc/net/{tcp,tcp6,unix}`, and asserts that the only listener is the hook address.

**Disconnect tests.** The uplink dials through an injectable dialer. A test transport drops the connection after a chosen frame, before or after the hub's commit and before or after the `ack`. The tests then reconnect and assert that the store holds every event of the run exactly once, in order.

**Subscription without gaps.** The broadcaster publishes each change after its transaction commits, under the same lock that registers a new subscriber. A new subscriber reads the full state at a known hub sequence and then receives only changes with a higher hub sequence, so nothing is missed or repeated.

**Golden fixtures.** A hub test reads `testdata/feed/claude-code/*.ndjson` as files, sends every line as one run, and compares the served state with the last fixture event per session, field by field, `raw` byte for byte.

**`CGO_ENABLED=0` and `-race`.** `make build` already sets `CGO_ENABLED=0`. The race detector needs cgo, so `make test` runs `go test -race` as today. A new `make test-nocgo` target runs `CGO_ENABLED=0 go test ./...` to prove the SQLite driver works without cgo. `make check` and CI run both targets.

**Dependencies.** `modernc.org/sqlite`, 1.60.1 or later (Blueprint "Stack"), with its `modernc.org/libc` pin copied into go.mod (ADR 0002). For WebSocket, `github.com/coder/websocket` (ISC): it is pure Go, its connections take a `context.Context`, and it allows concurrent writes. `github.com/gorilla/websocket` needs a single writer per connection, which the broadcaster would have to serialise. `golang.org/x/net/websocket`'s own documentation points users to the other two. Each dependency is pinned to the release current at implementation time, in its own commit.

## Open decisions

The issue lists decisions 1 to 7. Decisions 8 to 13 came up while writing this proposal. Each needs the owner's answer before the implementation uses its value (ADR 0001). The recommendation is only a recommendation.

| # | Decision | Options | Recommendation |
|---|---|---|---|
| 1 | Daemon-to-hub transport and authentication (ADR 0009) | (a) Blueprint: outbound WebSocket, per-person bearer tokens, self-signed TLS pinned on join, non-loopback plaintext refused unless explicitly overridden; (b) plaintext WebSocket plus bearer token, relying on the team's VPN or SSH for encryption; (c) mutual TLS with a certificate per machine; (d) the hub listens on loopback only and remote daemons arrive through SSH tunnels | (a). It works on a plain LAN with no extra setup and keeps one auth mechanism for daemons and clients, which ADR 0015 wants for the A2A card. If (a) is chosen, still open: how tokens are issued and revoked, how the pin is shown and accepted on join, the override's name, and any token length or certificate lifetime |
| 2 | What may leave a machine, and how a remote session's full transcript reaches the TUI (ADR 0009; PoC 01 question 7) | per field: see the table below | see the table below |
| 3 | Visibility | (a) every client sees the whole workspace; (b) each person sees their own sessions plus explicitly shared ones | (a) for v1. One hub serves one team, and per-person sharing needs a person model that tokens (decision 1) would introduce first |
| 4 | Event retention | (a) keep every event; (b) prune events older than an age; (c) keep a number of events per session | (b), with the age chosen by the owner. Current state and each run's last sequence live outside the event log (D2), so pruning loses neither |
| 5 | Dead-connection detection, heartbeat interval, and the daemon's reconnect delay | (a) WebSocket ping from the hub every interval, connection dead after a timeout with no pong; (b) TCP keepalive only, with Go's defaults; (c) only close and read errors | (a), with the interval and timeout chosen by the owner; for reconnects, exponential backoff between a floor and a cap the owner chooses |
| 6 | Read pool size | (a) a fixed number; (b) `runtime.GOMAXPROCS(0)` | (b). It follows the machine and adds no constant. WAL readers do not block the writer |
| 7 | How the standalone hub is started and how daemons find it | start: (a) `aphelion hub` subcommand, (b) `aphelion daemon --hub-listen <addr>`; discovery: (c) `--hub <url>` flag, (d) a config file, (e) mDNS | (b) and (c). The hub machine usually runs sessions too, so one process per machine holds (ADR 0014's driver), and the Blueprint names a static hub address |
| 8 | Where the database file lives | (a) `$XDG_DATA_HOME/aphelion/hub.db`, falling back to `~/.local/share`; (b) `$XDG_STATE_HOME`; (c) beside the hook log under `$XDG_RUNTIME_DIR`, which is cleared at logout | (a). It is user data that must survive a reboot |
| 9 | How long a session whose last event is `ended` stays in current state | (a) the daemon's exited-retention window, 2 minutes (owner decision 2 of issue #1), counted from the hub's receipt; (b) dropped at once; (c) kept until a client dismisses it | (a). Clients show exited sessions for as long as the daemon itself lists them |
| 10 | Subscriber backlog bound | (a) a bounded queue per subscriber, disconnected on overflow; (b) unbounded; (c) drop the oldest changes | (a), with the size chosen by the owner. The client resubscribes and gets the full state, so nothing is silently lost |
| 11 | Unacknowledged events the daemon keeps while disconnected | (a) unbounded, in memory; (b) a bound in memory, and on overflow a new run with a fresh snapshot (current state is right, the intermediate events are lost and logged); (c) an on-disk outbox | (b), with the bound chosen by the owner. Within the bound no event is lost; beyond it, state recovers without unbounded memory |
| 12 | How local clients (TUI, MCP server, status line) reach the embedded hub, given that it opens no listening socket | (a) mount the hub's client API on the daemon's existing loopback hook listener, refusing requests that carry an `Origin` header (browsers always send one on WebSocket) or a `Host` other than the listener's address; (b) clients open the database file read-only and poll it; (c) a Unix socket, which the acceptance criterion forbids as written | (a). It adds no socket, gives clients push, and the two header checks keep web pages out, as the 415 rule does for hooks (ADR 0014) |
| 13 | A CI check that go.mod's `modernc.org/libc` matches the version `modernc.org/sqlite` pins (ADR 0002's open decision; the Blueprint says CI asserts it) | (a) add the check in this change, which first imports `modernc.org/sqlite`; (b) a separate chore | (a) |

### Open decision 2: what may leave a machine

The owner asked for each field once for the embedded hub on the same machine and once for a hub on another machine (issue #2 comment, 2026-12-24). The options for each field are: send unchanged, shorten, or leave out. The current contents are from `docs/daemon.md`, "The feed". Fields not listed (`schema`, `ts`, `type`, `agent`, `session_id`, `kind`, `status`, `pid`, `started_at`, `last_activity_at`, `subagents`, `changed`) carry nothing private beyond what the listed ones do, and are sent unchanged in both cases.

| Field | Carries | Embedded hub, same machine | Hub on another machine |
|---|---|---|---|
| `activity.target`, file paths | absolute or relative paths, uncapped | send unchanged | shorten to a path relative to `cwd` when it lies under `cwd`, else the base name only |
| `activity.target`, other input | up to 60 runes of a command, pattern or URL | send unchanged | leave out; keep `activity.action`. A command line can hold a secret, and 60 runes does not prevent that |
| `cwd` | folder path, with the home directory and so the user name | send unchanged | shorten: replace the home directory with `~` |
| `branch` | branch name | send unchanged | send unchanged; the overlap view and ticket mapping need it |
| `name` | session name | send unchanged | send unchanged; it is how people tell sessions apart |
| `status_facts` | observed facts: tool names, times, pids | send unchanged | send unchanged; a status is trusted because of its facts (ADR 0008) |
| `raw` | registry and transcript paths, tmux pane, version | send unchanged; jump on the same machine needs the tmux pane (ADR 0007) | leave out; nothing in it is usable on another machine |
| `machine` | host name | send unchanged | send unchanged; presence needs a name people recognise. Alternative: a label the user sets |
| Full transcript | the whole conversation and tool output | never in the feed | not stored on the hub. Recommended: fetched on demand from the owning daemon through its hub connection, and unavailable while that daemon is offline. Alternatives: relayed and stored by the hub; never leaves the machine |

The stdout feed is unchanged in every case (daemon requirement "Daemon command writes the feed to stdout").

## Risks / Trade-offs

- [Two daemons on one machine under different OS users report the same `machine`, and each connection replaces the other] → recorded here; presence is per machine as the issue asks. If the owner wants a daemon per OS user, the key becomes machine plus user, and that needs an owner decision.
- [Clearing a machine's sessions on a new run makes clients briefly see the sessions removed, then re-added by the snapshot] → accepted; the alternative needs a snapshot-complete marker in the protocol, which D1 avoids.
- [A daemon down for a long time leaves its sessions listed with their last state] → by design (ADR 0008); presence shows the machine disconnected, and clients mark the sessions stale.
- [`modernc.org/sqlite` requires a matching `modernc.org/libc` pin, and `go get -u` breaks it] → open decision 13; Dependabot groups the two modules.
- [The embedded hub makes `aphelion daemon` write a database file by default] → pre-alpha, no users yet; docs/daemon.md documents the file once its location is decided.
- [The protocol version in `hello` needs a policy for mismatches] → the hub refuses a version it does not speak; the version policy follows ADR 0009's open decision on schema versioning.

## Migration Plan

None. Nothing reads a hub today. The daemon's stdout feed keeps its behaviour, and the hook listener keeps its address.
