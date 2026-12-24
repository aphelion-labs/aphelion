# Tasks

Acceptance criteria (AC) are numbered in the order issue #2 lists them after the split: AC1 golden fixtures served unchanged, AC2 every listed session with nothing configured, AC3 no network socket, AC4 socket modes and a leftover socket file, AC5 fetch and follow, AC6 a client that stops reading, AC7 sessions leave with the daemon's list and across a restart, AC8 `CGO_ENABLED=0` and `-race`. "OD n" is decision n in design.md, "Recorded decisions", answered by the owner on issue #2 on 2026-12-24.

## 1. Owner decisions

- [x] 1.1 Record the owner's answer to each of the five open decisions in the spec delta, design.md and ADRs 0017 and 0018; verify that no "Open decision" label is left on an answered one, and change the tasks below first if an answer differs from the recommendation

## 2. Hub

- [ ] 2.1 Add `internal/hub` with the current list, a publish function and an HTTP handler for `GET /sessions` and `GET /sessions/watch` (OD 4) (AC5); verify tests for a fetch, an empty list, a request before the first list, a line per change, and no line without one
- [ ] 2.2 Serve a slow client the newest list next, without a queue (AC6); verify a test that stops reading, publishes many lists, checks that publishing never waited and that a second client got the newest list meanwhile, then reads the newest list
- [ ] 2.3 Serve the golden fixtures in `testdata/feed/claude-code/` unchanged (AC1, OD 5); verify a test that compares every field, and one with unseen content under `raw`; the existing import-boundary test covers the new package

## 3. Daemon

- [ ] 3.1 Let the feed differ return the last event of every session the daemon lists now (AC7); verify tests that an exited session is in it until the retention window passes, and that a session its source stopped listing is not
- [ ] 3.2 Publish that list to the hub after each snapshot that wrote an event or dropped a session, before writing to stdout; verify a test that a rescan without changes publishes nothing
- [ ] 3.3 Listen on `$XDG_RUNTIME_DIR/aphelion/hub.sock` after taking the hook address, with mode 0600 in a directory with mode 0700, replacing a leftover file (OD 2, OD 3) (AC4); verify tests for the modes, for a leftover file, and for an unset `XDG_RUNTIME_DIR`, where the daemon logs that the hub is off and still writes the feed
- [ ] 3.4 Wire the socket path into `aphelion daemon` (AC2); verify a test over the recorded inputs that a client on the socket gets every session with the same values as the feed on stdout
- [ ] 3.5 Verify a Linux test that lists the process's TCP and UDP sockets from `/proc` and finds only the hook address (AC3)
- [ ] 3.6 Verify a test that restarts the daemon with one session gone and does not get that session from the hub, and that the daemon wrote no file other than the socket and the hook log (OD 1) (AC7)

## 4. Documentation and checks

- [ ] 4.1 Add a section on the hub to `docs/daemon.md`: the socket, the two calls with a `curl --unix-socket` example, `XDG_RUNTIME_DIR`, and what to do with stdout in the background; update the status lines in `README.md` and `CLAUDE.md`; verify the example by running it
- [ ] 4.2 Verify `make build` (`CGO_ENABLED=0`) and `make check` (`-race`, `mnd`, file length, `openspec validate --strict`) pass (AC8)

## Workflow follow-up

- The owner moves draft ADRs 0017 and 0018 to `accepted` or asks for changes.
- `openspec archive 2-hub-sqlite-store-feed-ingest-over-websocket-presence-and-session-state --yes` runs inside this pull request after every task is ticked (ADR 0004).
