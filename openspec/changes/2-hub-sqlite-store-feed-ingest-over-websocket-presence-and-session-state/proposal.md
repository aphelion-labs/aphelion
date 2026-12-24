Issue: #2

# Proposal

## Why

The daemon's session feed (issue #1) goes only to stdout, so nothing can show a team's sessions in one place yet. The hub is the one place every daemon's feed lands and the source the TUI, the MCP server and the status line read from (ADR 0009). With it, one machine shows its own sessions with no network setup, and on a LAN every teammate's sessions and machines appear side by side.

## What Changes

- A new hub capability. It keeps one SQLite database (pure Go, WAL, one writer, a bounded read pool; ADR 0002, ADR 0006) that later also holds questions, the knowledge graph, the overlap view and the GitHub cache. Its schema is built by numbered migrations (draft ADR 0018).
- Ingest: daemons send `aphelion.session.v0` events unchanged. The hub stores each as a durable row, numbered per daemon run, exactly once and in order. A reconnecting daemon is told the last number the hub holds and replays from there (draft ADR 0017). The hub never parses `raw` (ADR 0009).
- Session state: the latest event per session. The hub never changes a status (ADR 0008); a session on a disconnected machine keeps its last observed state.
- Serving: an HTTP fetch of all session state and presence, and a WebSocket subscription that sends the full state and then every change in order.
- Presence: which machines' daemons are connected, and since when.
- Two modes. Embedded: the hub runs inside `aphelion daemon` and opens no listening socket; this is the default when no hub address is given. Standalone: the hub listens on a LAN address for other machines' daemons and clients.
- Daemon changes: each start is a new run; events sent to a hub carry a run id and a sequence number; the daemon keeps unacknowledged events and resends them after reconnecting; a per-field policy decides what leaves the machine. The stdout feed is unchanged.
- Two draft ADRs (status `proposed`): 0017, the ingest protocol (daemon-numbered runs, acknowledged replay, an idempotent store); 0018, the hub store layout (one database, an event log plus a current-state table, numbered migrations).

The issue lists seven open decisions. This change adds six more, found while specifying, that the implementation needs. None is chosen here (ADR 0001). design.md lists all 13 with options and a recommendation, including the field-by-field table of what may leave the machine that the owner asked for. The spec writes each as "Open decision", and the implementation uses a value only after the owner has answered.

## Capabilities

### New Capabilities

- `hub`: the shared service that collects the session feed from every daemon into one SQLite store and serves session state, changes and presence to clients (ADR 0009). This change adds its first requirements: the store, ingest with replay, session state, fetch and subscribe, presence, embedded and standalone modes, the non-loopback policy and event retention.

### Modified Capabilities

- `daemon`: the requirement "Daemon command writes the feed to stdout" loses its note deferring the decision on what may leave the machine to this issue, and now points to the new policy requirement. New requirements: runs, hosting the embedded hub, sending to a remote hub with replay, and the field policy.

## Impact

- Code: new hub packages for the store, ingest, presence and the HTTP and WebSocket handlers, plus a daemon-side uplink (layout in design.md). `cmd/aphelion` wires the embedded hub into `aphelion daemon`, and gains the standalone start once the owner chooses how it is started.
- Dependencies: `modernc.org/sqlite`, 1.60.1 or later, pure Go (ADR 0002, ADR 0006; Blueprint "Stack"), and a pure-Go WebSocket library (design.md D3). Each is pinned to an exact version in its own commit. `modernc.org/sqlite` requires go.mod to pin the same `modernc.org/libc` it pins (ADR 0002). Whether CI checks that pin is ADR 0002's open decision, and design.md asks the owner to settle it here.
- Files written: one database file, whose location is an open decision.
- Network: none in embedded mode beyond the existing hook listener. In standalone mode, one listening address, governed by the transport and authentication decision.
- Tests: the golden feed fixtures in `testdata/feed/claude-code/` are ingested unchanged (ADR 0009 confirmation).
- Out of scope: the TUI and its "hub connected" header, the MCP server, the status line, the ask API over A2A (ADR 0015), questions, the knowledge graph, the overlap view, the GitHub cache, cross-network use (ADR 0009 roadmap), and serving full transcripts. This change only decides how transcripts will reach clients.
