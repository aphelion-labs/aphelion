Issue: #3

# Proposal

## Why

Agents on a team forget what other sessions learned and decided, and Claude Code's own memory stays on one machine (ADR 0006). This change adds the first half of the shared knowledge base: an agent-authored property graph in the hub's SQLite, where nothing is deleted, every row says who wrote it, and a keyword search can show what is true now or what was true then. Vectors, embedders, fusion and hop expansion follow in the ticket `knowledge-hybrid-search`; the work was split because one pull request would be too large.

It is also the first feature that must keep data, so it brings the hub's database (ADR 0018). The owner asked this ticket to decide the library, where the file is, who may read it and how its schema changes later (issue #3, comment of 2026-12-25).

## What Changes

- The hub gets one SQLite database file. It is opened only while the hub is on, only the user's own account can read it, and its schema grows by numbered migrations (draft ADR 0028).
- A new `knowledge` capability, served by the hub on its Unix socket (ADR 0017) as JSON over HTTP under `/kb/`. Agent tools come later in the `mcp` capability (#7).
- Nodes: authored kinds (note, decision, entity) and anchor kinds (file, symbol, issue, pr, session). An anchor is created the first time a write refers to it, and later writes that refer to the same canonical key meet on the same anchor, so two agents' notes about one file are linked.
- Edges are typed, one per (source, type, target).
- Every node and edge carries provenance: agent, session, machine, branch, commit, ticket and source.
- Bi-temporal history. Supersede and retract close a node's time intervals and never delete a row, so a search can ask for the present, for a moment in the past, or for the whole history.
- Operations: write (a node with its anchors and edges in one transaction), link, supersede, retract, get and neighbors.
- Each write returns the most similar active nodes and the existing anchors whose keys look alike. Nothing is merged; the writing agent decides whether to link, supersede or record a contradiction (ADR 0006).
- Keyword search over FTS5. Query text can never break the query syntax. Views: currently valid (the default), as of a time, and with history; filters by kind and by file. Nodes a view hides are listed with the reason.
- The hub's requirement "Hub keeps its state in memory only" changes: session state stays in memory, and the database file joins the socket and the hook log as the files the daemon writes.

Nine decisions are open. design.md gives each one its options and one recommendation, and lists what was designed away or postponed so the owner can overrule it. The spec cites the open decision wherever its answer goes, and no value of an open decision is used before the owner answers (ADR 0001).

## Capabilities

### New Capabilities

- `knowledge`: the shared, agent-authored knowledge graph: its nodes, edges, provenance and time axes, the write, link, supersede, retract, get and neighbors operations, the duplicate report, and keyword search with its views and filters.

### Modified Capabilities

- `hub`: the hub keeps one SQLite database (ADDED requirements on its location, access, migrations and when it is opened), and the requirement "Hub keeps its state in memory only" now names the database among the files the daemon writes. Session state stays in memory.

## Impact

- Code: a new package for the database (open, access, migrations), a new package `internal/kb` for the graph and its HTTP handler, and the hub mounts that handler on its socket. design.md has the layout.
- Dependencies: `modernc.org/sqlite` (ADR 0006), pure Go with FTS5, and its exact `modernc.org/libc` pin. The binary grows by about 6 MB (ADR 0018, measured 2026-12-24).
- Files written: one database file and SQLite's WAL and shared-memory files beside it (open decision 1).
- Docs: a new `docs/knowledge.md` for the API, `docs/daemon.md` for the file the daemon now writes, and the status in `README.md`.
- Other tickets: #8 (GitHub cache) adds its tables to the same database as a later migration. `knowledge-hybrid-search` adds vectors, edge weights and hop expansion. #7 (MCP server) adds the agent tools.
- Out of scope: vectors and embedders, fusion, hop expansion, edge weights, GitHub import, hook delivery into sessions, the eval harness, an `aphelion kb` command, sharing the knowledge base between machines (#55).
