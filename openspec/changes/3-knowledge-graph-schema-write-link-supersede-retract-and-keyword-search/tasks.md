# Tasks

Acceptance criteria (AC) are numbered in the order issue #3 lists them: AC1 supersede and retract never delete rows, and "as of" returns the fact valid then; AC2 two agents' writes about one file meet on one anchor; AC3 a failed write leaves nothing behind; AC4 every write returns similar active nodes and never merges or deletes; AC5 FTS5 operator characters do not error; AC6 default search hides superseded and retracted nodes, history marks them, PoC 03 demo scenes 2 and 3 pass as tests; AC7 every node and edge carries provenance; AC8 with no embedder, search returns keyword results. "OD n" is open decision n in design.md. Every test runs under `go test -race ./...`.

## 1. Owner decisions

- [ ] 1.1 Record the owner's answer to each of OD 1 to 9 in the hub and knowledge spec deltas, design.md and draft ADRs 0028 to 0030, and change the tasks below first if an answer differs from the recommendation; verify that no answered decision is still labelled open and that `openspec validate 3-knowledge-graph-schema-write-link-supersede-retract-and-keyword-search --strict` passes

## 2. Database (hub requirements; draft ADR 0028)

- [ ] 2.1 Add `modernc.org/sqlite` at the latest release and the `modernc.org/libc` version it requires, both pinned exactly, with a Dependabot group for the two and a `make check` step that fails when go.mod's `modernc.org/libc` differs from the one `modernc.org/sqlite` requires; verify `make build` passes with `CGO_ENABLED=0` (ADR 0002), and that the step fails after the libc pin is changed by hand
- [ ] 2.2 Add `internal/hubdb`: open the file of OD 1 with one connection, foreign keys and WAL, creating its directory and file with the modes of OD 2; verify tests for the modes of the directory, the file and its WAL and shared-memory files after a write, and for a missing parent directory
- [ ] 2.3 Add the migration runner of OD 3 and migration 1 with the schema of design.md D6; verify tests from an empty database, from each earlier version (keeping every row), for a newer database (refused, file unchanged) and for a migration that fails part way (version unchanged)
- [ ] 2.4 Open the database in `internal/daemon` after the hub's socket is up, pass it to the hub, close it on exit, and exit with an error naming the file when it cannot be opened; verify `cmd/aphelion` tests that a daemon without `XDG_RUNTIME_DIR` creates no database file, that a node written before a restart is served after it, and that the only files the daemon wrote are the socket, the hook log and the database files (requirement "Hub keeps its state in memory only")
- [ ] 2.5 Document the database file, its modes and its migrations in `docs/daemon.md`; verify the documented path and modes match the tests of 2.2

## 3. Graph write path (AC2, AC3, AC7)

- [ ] 3.1 Add `internal/kb` with the kinds and edge types of OD 7, the ids of design.md D5, the scope of OD 4 and the key rules of OD 5; verify table tests for every rule of OD 5, accepted and refused, and an import-boundary test that `internal/kb` imports no adapter package (ADR 0013)
- [ ] 3.2 Implement write: node, ref anchors, ref edges and links in one transaction, with provenance and the hub's `machine` on every node and edge, an injected clock for `recorded_at`, and `valid_from` from the call; verify tests that two agents' writes with the same file ref meet on one anchor (AC2), that a same-key ref in another scope makes another anchor, that a duplicate ref makes one edge, that every node and edge a write creates carries the write's provenance and a write without `agent`, `source` or a required `session` is refused (AC7), and that a write with a failing link or a refused second ref leaves no node, anchor or edge (AC3)
- [ ] 3.3 Implement link, supersede and retract with the closing rules of the spec and the `retractions` record; verify tests for a duplicate edge (409), an unknown type and a self-loop (400), a link across scopes (400), supersede through `link` and through `supersede`, closing an already closed node (409, `expired_at` unchanged), and that the `supersedes` edge and the retraction carry the caller's provenance (OD 6)
- [ ] 3.4 Add the schema test of ADR 0006's confirmation: write nodes and edges, supersede one and retract another, and check that every row is still there with title, body, tags and provenance unchanged (AC1)
- [ ] 3.5 Implement get and neighbors; verify tests for get by id and by key, a superseded node naming its successor, a retracted node naming who retracted it, neighbors in both directions, and the type filter

## 4. Keyword search and the duplicate report (AC1, AC4, AC5, AC6, AC8)

- [ ] 4.1 Add `nodes_fts` and `keys_trgm` with their triggers in migration 1, and the query builder with the stop words of OD 9; verify tests that each query of the spec scenario "Operator characters" and a punctuation-only query answer without error (AC5), and that `lease expired` matches "the lease expires"
- [ ] 4.2 Implement search with the current, as-of and history views, the hidden list with reasons, the kind filter, the file filter (exact key, trigram, `LIKE` under three characters) and the count of OD 8; verify unit tests for each view's boundaries (an as-of time equal to `recorded_at`, `expired_at`, `valid_from` and `valid_to`), each hidden reason, default and named kinds, a file filter that matches no anchor, and the default and asked-for counts
- [ ] 4.3 Add the PoC 03 demo data as a test fixture, written through the API with the injected clock, and port scenes 1 to 4 as tests: the superseded decision hidden in the current view with its reason, marked superseded on 2026-10-02 by its successor with history (scene 2), valid with no mark as of 2026-10-01 while its successor is not a result (scene 3), and the file filter of scene 4; verify the tests pass (AC1, AC6)
- [ ] 4.4 Add a test that a retracted note is hidden in the current view and marked retracted with history (AC6)
- [ ] 4.5 Implement the duplicate report: similar active authored nodes of the scope with shared terms and existing edges, and anchors with similar keys, both up to the count of OD 8; verify tests with PoC 03 scene 5 (the fsnotify note listed for the inotify note, both unchanged), a closed node not offered, a node just linked listed with its edge, and `file:watch.go` listing `file:internal/daemon/watch.go`; and a test that every write answer holds a similar list and that no write changes or deletes another row (AC4)
- [ ] 4.6 Add a test that a daemon started with no embedder setting returns a keyword result for a word in a note's title (AC8)

## 5. Hub API

- [ ] 5.1 Mount the `/kb/` handler of design.md D5 on the hub's socket with JSON errors and status 400, 404 and 409; verify tests through a real `internal/hub` on a Unix socket for each call, for invalid input, an unknown node and a conflict, and that the existing `/sessions` tests still pass
- [ ] 5.2 Write `docs/knowledge.md` with each call, its fields and an example request and answer, and update the status in `README.md`; verify each example request in the doc is sent by a test and gets the documented answer's shape

## 6. Integration

- [ ] 6.1 Run `make check`; verify it passes, including golangci-lint with `mnd`, and that each named constant cites a spec requirement, an ADR or the owner's answer to its open decision
- [ ] 6.2 Run `go test -race ./...` and check the coverage report in CI; verify both pass

## Workflow follow-up

- Archive the change in the same pull request (ADR 0004) and verify `openspec validate --strict` passes after the archive.
- The owner sets ADRs 0028 to 0030 to `accepted` once satisfied.
