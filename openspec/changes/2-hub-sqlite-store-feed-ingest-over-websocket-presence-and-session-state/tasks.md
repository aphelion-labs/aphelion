# Tasks

Acceptance criteria (AC) are numbered in the order issue #2 lists them: AC1 golden fixtures ingested unchanged, AC2 disconnect and reconnect leave every event exactly once and in order, AC3 embedded mode opens no listening socket, AC4 non-loopback accept and refuse, AC5 presence, AC6 fetch and subscribe, AC7 `CGO_ENABLED=0` and `-race`. "OD n" is open decision n in design.md.

## 1. Open decisions and scaffolding

- [ ] 1.1 Record the owner's answer to each of the 13 open decisions in design.md, in this change's spec deltas, or in an ADR; verify that every constant the code uses cites a recorded answer, a spec requirement or an ADR, and that "Open decision" remains only where the owner deferred one
- [ ] 1.2 Add `modernc.org/sqlite` (1.60.1 or later) and its `modernc.org/libc` pin, then `github.com/coder/websocket`, each pinned exactly in its own commit; verify `make build` succeeds with `CGO_ENABLED=0` (ADR 0002)
- [ ] 1.3 Per OD 13, add the CI check that go.mod's `modernc.org/libc` equals the version `modernc.org/sqlite` requires; verify it passes, and fails when the pin is changed by hand
- [ ] 1.4 Add a `make test-nocgo` target running `CGO_ENABLED=0 go test ./...`, run it from `make check` and CI beside `make test` (`-race`) (AC7); verify both pass locally and in CI
- [ ] 1.5 Create `internal/hub/store`, `internal/hub` and `internal/uplink` with package doc comments (design D3); verify the existing import-boundary test covers them, and fails when a temporary adapter import is added to one of them

## 2. Store

- [ ] 2.1 Open the database with WAL, one writing connection and a read-only handle whose pool size is OD 6's answer, at the location from OD 8; verify a test reads `journal_mode` as `wal` and that a read returns while a write transaction is open
- [ ] 2.2 Add the embedded numbered-migration runner using `user_version`, and migration 1 with `feed_events`, `daemon_runs`, `sessions` and `presence` (ADR 0018); verify tests start from an empty database and from each earlier version and apply each missing migration once, in order
- [ ] 2.3 Store an event and its current-state update in one transaction, under a unique (run, sequence) key, with an increasing hub sequence; verify unit tests for insert, duplicate (no second row) and hub sequence order across two runs
- [ ] 2.4 Implement the retention policy from OD 4; verify a test that prunes events leaves every session's state and every run's last sequence unchanged

## 3. Ingest

- [ ] 3.1 Implement ingest over the D1 envelope (`hello`, `welcome`, `event`, `ack`, `refuse`): duplicates acknowledged and skipped, gaps refused with the last sequence held, unknown `schema` and unknown protocol version refused; verify unit tests for each case
- [ ] 3.2 Decode only `schema`, `machine`, `agent`, `session_id` and `type`, keep the event bytes as received and `raw` as `json.RawMessage`; verify a test whose `raw` holds unseen keys and nesting gets back an identical `raw`, and every other field unchanged
- [ ] 3.3 Ingest the golden fixtures `testdata/feed/claude-code/*.ndjson` read as files, as one run (AC1); verify the served state equals the last fixture event per session, `raw` byte for byte
- [ ] 3.4 On a new run for a known machine, drop that machine's earlier sessions from current state before the run's first event; implement OD 9's rule for sessions whose last event is `ended`; verify tests for a restart that loses session A and keeps its stored events, and for the ended-session rule with a fixed clock
- [ ] 3.5 Verify by a table test that no ingest path changes a `status` value: a disconnected machine's `waiting: question` session is still served as `waiting: question` (ADR 0008)

## 4. Presence

- [ ] 4.1 Mark a machine connected with its time on `hello`, disconnected with its time on close; a newer connection for the same machine closes and replaces the older one; the embedded hub's own machine is connected from start (AC5); verify tests for connect, close, replacement and embedded start
- [ ] 4.2 Detect dead connections per OD 5 (heartbeat interval and timeout); verify a test with a peer that stops answering is marked disconnected after the timeout, using a fake clock or short test values passed in, not new literals

## 5. Serving

- [ ] 5.1 Add the HTTP fetch of all session state, presence and the hub sequence it reflects, applying OD 3's visibility rule (AC6); verify an `httptest` test after the golden fixtures
- [ ] 5.2 Add the WebSocket subscription: full state, then changes in hub sequence order, registered under the broadcaster's lock (design, "Subscription without gaps") (AC6); verify a test that subscribes while events are stored concurrently and sees each event exactly once
- [ ] 5.3 Bound each subscriber's backlog per OD 10 and disconnect a subscriber that passes it; verify a test with a subscriber that stops reading is disconnected while ingest continues
- [ ] 5.4 Reach the embedded hub from local clients per OD 12; if OD 12 is (a), mount the client API on the hook listener and refuse requests with an `Origin` header or a foreign `Host`; verify tests for an allowed local request and both refusals

## 6. Daemon uplink

- [ ] 6.1 Give each daemon start a random run id and number events sent to a hub from 1; verify a test that two starts have different run ids and each starts at 1
- [ ] 6.2 Apply OD 2's per-field policy to events before they reach a hub, separately for the embedded and the remote hub, and never send a transcript; verify table tests per field and per hub kind, and that the stdout line for the same event is unchanged
- [ ] 6.3 Run the embedded hub in `aphelion daemon` when no hub address is given, fed in process through the same ingest function; verify a test with two recorded sessions finds both in the embedded hub's state
- [ ] 6.4 Assert that embedded mode opens no listening socket (AC3); verify a Linux test lists the process's listeners from `/proc` and finds only the hook address
- [ ] 6.5 Dial the configured hub over WebSocket, keep unacknowledged events up to OD 11's bound with its overflow behaviour, resend after `welcome`, and reconnect per OD 5's delay; verify tests through an injectable dialer
- [ ] 6.6 Drop the connection before the commit, after the commit, and after the commit but before the `ack`, then reconnect (AC2); verify each test ends with the run's events stored exactly once, in order

## 7. Standalone mode and the network policy

- [ ] 7.1 Start the standalone hub as OD 7 decides (subcommand or daemon option) and give daemons the hub address as OD 7 decides; verify a test runs a hub and a second daemon in one process over loopback and sees the second machine in presence and its sessions beside the first's
- [ ] 7.2 Implement OD 1's transport and authentication for non-loopback daemon and client connections, refusing before any event is read (AC4); verify tests that a non-loopback connection meeting the policy is accepted and one that does not is refused, stores nothing and is not marked connected, using a listener the test can present as non-loopback

## 8. Documentation and checks

- [ ] 8.1 Write `docs/hub.md` (modes, how to start and point a daemon at a hub, the database location, what leaves the machine, the fixed values from the owner's answers), update `docs/daemon.md` for the embedded hub and the uplink, and update the status lines in `README.md` and `CLAUDE.md`; verify each value in the docs matches a constant in the code
- [ ] 8.2 Verify `make check` passes, including `make lint` with `mnd`, `make test` with `-race` and coverage, `make test-nocgo`, the file-length check and `openspec validate --strict` (AC7)

## Workflow follow-up

- The owner moves draft ADRs 0017 and 0018 to `accepted` or asks for changes.
- `openspec archive 2-hub-sqlite-store-feed-ingest-over-websocket-presence-and-session-state --yes` runs inside this pull request after every task is ticked (ADR 0004).
