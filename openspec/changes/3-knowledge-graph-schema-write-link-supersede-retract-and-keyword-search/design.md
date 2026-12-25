# Design

## Context

See proposal.md for why. The hub (#2) runs inside `aphelion daemon`, keeps session state in memory, and serves plain HTTP on `$XDG_RUNTIME_DIR/aphelion/hub.sock`, which only the user's own account can open (ADR 0017, ADR 0018). Without `XDG_RUNTIME_DIR` the hub is off. There is no database yet: ADR 0018 says it arrives with the first feature that must keep data, and that is this one.

ADR 0006 fixes the shape: one SQLite database owned by the hub through `modernc.org/sqlite`, typed and agent-authored nodes and edges, provenance on every row, bi-temporal history where nothing is deleted, keyword and vector retrieval, and a duplicate report on write instead of a merge. PoC 03 (`~/DEV/aphelion-poc/03-knowledge-graph/`) built all of it as a command-line tool. This change ports its schema and write path and its keyword search, without vectors, fusion or hops, which come in `knowledge-hybrid-search`.

The owner's instruction for this proposal (issue #3, comment of 2026-12-25): decide the hub's database here; design away or postpone what this ticket does not need; bring only the decisions that matter, each with options and one recommendation. New ADRs use the numbers 0028 to 0030.

## Goals / Non-Goals

**Goals:**

- A database that the next features (#8 first) extend with a migration, not a redesign.
- Every acceptance criterion of issue #3 testable through the hub's socket.
- No value used that no spec, ADR or owner answer gives (ADR 0001). Where the PoC's number is not needed, it is designed away.

**Non-Goals:**

- Vectors, embedders, fusion, hop expansion and the edge weights that only hop expansion reads (`knowledge-hybrid-search`).
- Agent tools (#7), hook delivery into sessions, GitHub import, the eval harness.
- An `aphelion kb` command (see "Designed away or postponed").
- Sharing the knowledge base between machines (#55).
- Editing a node's text. A fact that changes is superseded by a new node (ADR 0006).

## Decisions

### D1. The hub's database (draft ADR 0028; open decisions 1 to 3)

One SQLite file holds the data of every feature that stores data. The daemon opens it once the hub's socket is up, so a daemon without `XDG_RUNTIME_DIR` writes no database, as it writes no socket. It applies the missing migrations before the hub serves the first knowledge call. A database it cannot open, or one written by a newer aphelion, stops the daemon with an error that names the file: a half-working hub would hide the problem, and the file stays untouched for the newer binary.

One connection does all reads and writes. Only the hub opens the file (open decision 2), so no other process holds a lock and no busy timeout is needed, and serialising every call through one connection makes each write's id allocation and anchor upsert race-free without extra locking. A read pool, with its size, can follow a measurement. The connection turns on foreign keys and the WAL journal, as PoC 03 and the store record kept in issue #55 did.

The `modernc.org/libc` version must equal the one `modernc.org/sqlite` requires, or the driver can fail at run time; `go get -u` can break this. The two are pinned exactly, Dependabot updates them as one group, and `make check` fails when they differ.

### D2. Scope, keys and closing (draft ADR 0029; open decisions 4 to 6)

Scope comes before the schema because it decides what a canonical key is unique within. `issue:7` and `file:main.go` mean different things in two repositories, so a knowledge base shared by all of a hub's repositories needs either a scope column or repository-qualified keys. The recommended scope column (open decision 4, a) keeps keys short for the agents that type them, and makes "search only this repository" a plain filter.

Provenance: the caller sends `agent`, `session`, `branch`, `commit`, `ticket` and `source`; the hub adds `machine` from the daemon's own machine name, the one in the feed. `agent` and `source` are always required, and `session` too unless the source is `import`, so that every row answers "who wrote this, in which session". `branch`, `commit` and `ticket` may be empty: an agent on `main` without a ticket has none. A retraction has no row of its own in the PoC; here it gets a `retractions` row with the call's provenance, so that "who closed this" is answered for retract as it is for supersede (open decision 6).

### D3. Vocabulary and keyword search (draft ADR 0030; open decisions 7 to 9)

The kind and edge-type lists are checked by the hub, not by SQL `CHECK` constraints. SQLite cannot change a `CHECK` without rebuilding the table and its triggers, and only the hub writes the file (open decision 2), so the check in code protects as much and lets a later ticket add a type without a rebuild.

Search turns the query into words of letters, digits and underscores, lowercased and de-duplicated, drops the words of open decision 9, quotes each word and joins them with OR. Quoting makes every character literal to FTS5, and OR with BM25 ranks notes that match more and rarer words first. The index is FTS5 with the tokenizer `porter unicode61 remove_diacritics 2`, as PoC 03; SQLite documents `remove_diacritics 2` as the mode that removes diacritics correctly from all Latin characters, where `1`, the default, is kept for backwards compatibility. Ranking uses `bm25()` with FTS5's default weight of 1 for every column (see "Designed away or postponed").

Search reads matches in rank order and applies the view, kind and file filters in turn, until it has the result count or runs out of matches. The hidden list collects view-hidden matches up to the same count. So no candidate-pool size is needed; PoC 03's `max(3k, 30)` existed only to feed fusion, which is not in this ticket.

The duplicate report runs the same query built from the new node's title, body and tags against active authored nodes of the scope. Shared terms are the words, after the same splitting and stop words, that occur in both texts. PoC 03 compared crude suffix-stripped stems and capped the list at six; here every shared word is listed, exactly as written, so neither a suffix list nor a cap is needed. The anchors with similar keys come from the `keys_trgm` trigram index over canonical keys, which the file filter also uses for partial paths. The trigram tokenizer matches nothing shorter than three characters (SQLite FTS5 documentation), so a shorter last segment is not looked up, and a file filter shorter than three characters falls back to `LIKE`.

### D4. Time

Times are stored as UTC RFC 3339 text to the second, as in PoC 03, so that text order is time order and SQL can compare them as strings. The API accepts RFC 3339 with any offset and converts it. The hub's clock sets `recorded_at` and `expired_at`; a caller may set only `valid_from`. Transaction time means "when the knowledge base learned it", so a caller cannot set it. Tests inject the clock, which is how the PoC 03 demo data, written over September and October 2026, is replayed.

Supersede sets the old node's `valid_to` to the new node's `valid_from`, or to the time of the call when that is not later than the old node's `valid_from`, as PoC 03 does, so an interval never ends before it starts. Edges carry both time axes as ADR 0006 asks. No call in this change closes an edge, so an edge's `valid_to` and `expired_at` stay empty; `valid_from` is its `recorded_at`.

### D5. API

JSON over the existing socket, under `/kb/`, in the hub's style: plain HTTP, the standard library, no new listener (ADR 0017). Request bodies have no size limit, because only the user's own account can connect.

| Call | Takes | Answers |
|---|---|---|
| `POST /kb/write` | scope, kind, title, body, tags, refs, links (`type` and `target`), optional `valid_from`, provenance | the node, each edge with its target's key and whether the anchor is new, the similar nodes, the similar keys |
| `POST /kb/link` | scope, source, type, target, provenance | the edge; for `supersedes`, also the closed node |
| `POST /kb/supersede` | scope, old, new, provenance | the closed node and the edge |
| `POST /kb/retract` | scope, node, provenance | the closed node and the retraction |
| `GET /kb/node` | node by id, or scope and canonical key | the node, its provenance, the node that superseded it, its retraction |
| `GET /kb/neighbors` | node as for `GET /kb/node`, optional type | every edge at the node, with the other node's id, kind, label and status |
| `GET /kb/search` | scope, query, view (`current`, `as_of` with a time, `history`), kinds or `all`, file, count | results with their marks, hidden nodes with reasons, the file keys used |

Errors are `{"error": "..."}` with 400, 404 or 409. Ids are PoC 03's: a prefix per kind and a number, such as `dec-3`, `note-7` and `file-2`, unique in the database. They are short enough for an agent to read in one answer and type into the next call.

### D6. Schema (first migration)

| Table | Holds |
|---|---|
| `nodes` | `id`, `scope`, `kind`, `canonical_key` (empty for authored nodes created by `write`; unique with `scope`), `title`, `body`, `tags` (JSON list), `status`, `valid_from`, `valid_to`, `recorded_at`, `expired_at`, provenance (`agent`, `session`, `machine`, `branch`, `commit_sha`, `ticket`, `source`) |
| `edges` | `id`, `src`, `type`, `dst` (unique together), both time axes, provenance |
| `retractions` | `node_id` (primary key), `recorded_at`, provenance |
| `nodes_fts` | FTS5 over `title`, `body`, `tags`, keyed by node id, kept in sync by triggers on `nodes` |
| `keys_trgm` | FTS5 `trigram` over `canonical_key`, filled by a trigger on `nodes` |

PoC 03's `edges.weight` and `vectors` are left out until `knowledge-hybrid-search`, the first feature that reads them, adds them in its own migration.

### D7. Package layout

| Package | Change |
|---|---|
| `internal/hubdb` | new: open the file with its modes, the migration runner, and the embedded numbered migrations of every feature |
| `internal/kb` | new: the graph operations, key rules, search, and the `/kb/` HTTP handler; imports no adapter (ADR 0013) |
| `internal/hub` | mounts the `/kb/` handler beside `/sessions` |
| `internal/daemon`, `cmd/aphelion` | open the database after the socket is up, pass it to the hub, close it on exit |

## Open decisions

Each has one recommendation. None of these values is used before the owner answers (ADR 0001); task 1.1 records the answers.

| # | Decision | Options | Recommendation |
|---|---|---|---|
| 1 | Where the database file lives (ADR 0018 left it to this ticket) | (a) `$XDG_DATA_HOME/aphelion/hub.db`, which is `~/.local/share/aphelion/hub.db` when the variable is unset, per the XDG Base Directory specification; (b) `$XDG_STATE_HOME/aphelion/hub.db`, `~/.local/state`; (c) a file inside each repository, such as `.aphelion/kb.db`; (d) no default, a required flag | (a). XDG names `DATA_HOME` for user data files and `STATE_HOME` for data that "is not important or portable enough" for it, such as logs and history; a team's decisions are the former. (c) fails because one hub serves every repository and every worktree on the machine, and (d) adds a setting where the hub otherwise has none |
| 2 | Who may read the database | (a) the user's own account only: directory 0700, file 0600, and only the hub opens it; clients use the hub's API; (b) the umask's defaults, usually 0755 and 0644, which other accounts can read; (c) readable by a group, for a team that shares one machine | (a), the same rule as the hub's socket (ADR 0017). Notes hold paths, commands and decisions. SQLite's unix VFS gives its WAL and shared-memory files the database file's mode, and a test checks it |
| 3 | How the schema changes later | (a) numbered SQL files embedded in the binary, applied in order at open, each in its own transaction, with SQLite's `PRAGMA user_version` holding the last one applied; a newer database is refused; (b) a migration library such as `pressly/goose` or `golang-migrate`; (c) `CREATE … IF NOT EXISTS` only, as PoC 03 | (a). It needs no dependency, and `user_version` is part of every SQLite file. (c) cannot change an existing table |
| 4 | Knowledge base scope (ADR 0006) | (a) per repository: every node carries its repository as GitHub's `owner/name` in lowercase, keys are unique within it, and calls stay inside it; (b) one knowledge base per hub with repository-qualified keys where needed (`issue:aphelion-labs/aphelion#7`, as the 2026-10-15 research sketch), searched across all repositories; (c) org-wide with no repository, so that `issue:7` of two repositories meet on one node | (a). (c) joins things that differ. (b) makes agents type longer keys and mixes other repositories into every search. A project with several repositories, and search across them, can come later as a filter over (a) |
| 5 | Canonical key rules (ADR 0006) | (a) PoC 03: drop a leading `./` and `#`, nothing else; (b) per prefix: `file:` is a path relative to the repository root, slash-separated and cleaned (`a/./b`, `a//b` and `a/x/../b` become `a/b`), and an absolute path, a path that leaves the root, or an empty one is refused; `issue:` and `pr:` take a positive decimal number, with an optional `#`; `symbol:`, `session:` and `entity:` are trimmed of surrounding white space and must not be empty; (c) (b), and the hub also checks that the file exists | (b). (c) needs the repository's files, which the hub does not have; the MCP server (#7) knows the session's folder and can turn an absolute path into a relative one. No rule can tell `file:watch.go` from `file:internal/daemon/watch.go` without the file tree; the similar-key list on write shows such a pair to the agent that wrote it |
| 6 | Who may supersede or retract another agent's node (ADR 0006) | (a) any caller, with the call's provenance recorded and shown in history; (b) only a caller with the same `agent` as the node's writer; (c) only a person, not an agent | (a). On one machine every caller is the same operating-system account and `agent` is what the caller says, so (b) and (c) cannot be enforced before there is authentication (#55). Recording who closed what makes a wrong close visible and reversible by a new node |
| 7 | Node kinds and edge types (ADR 0006) | (a) PoC 03's: kinds `note`, `decision`, `entity` (authored) and `file`, `symbol`, `issue`, `pr`, `session` (anchors); edges `touches_file`, `about_symbol`, `relates_issue`, `relates_pr`, `decided_in`, `supersedes`, `contradicts`, `depends_on`, `mentions`, `links_to`; (b) the 2026-10-15 research sketch, which adds kinds `agent`, `question`, `digest`, status `draft`, and edges `about`, `implements`, `resolves`, `blocks`, `duplicates`, `derived_from`, `relates_to`, `authored_in`; (c) (a) plus `duplicates` | (a). Every type in it has a writer in this change, refs or `link`. The extra types in (b) have none yet; a ticket that writes one adds it. A duplicate is recorded with `supersedes` or `links_to` |
| 8 | Result counts (ADR 0006) | (a) PoC 03's: 10 search results unless the call asks for another count, and 5 similar nodes on write, which also bounds the similar keys; (b) one number for both; (c) no default: every call must give a count | (a), as provisional defaults until the eval harness measures recall. A write answer goes into the writing agent's context, so it is kept shorter than a search the agent asked for |
| 9 | Words left out of the query | (a) none: BM25 gives a word found in most nodes almost no weight, but with OR such a word matches every node, so a search pads its results, and a write its similar list, with nodes that share only words such as "the"; (b) PoC 03's list of about 70 English function words, plus one-letter words; (c) none, and a minimum BM25 score instead | (b). It is the smallest change that stops the padding, and (c) needs a score cut-off with no source. The list lives in one place in the code and cites this decision |

## Designed away or postponed

The owner can overrule any of these.

| Item from the issue or PoC 03 | Here | Why |
|---|---|---|
| Edge weights and the default weight of `link` (PoC 03: 1) | postponed to `knowledge-hybrid-search` | only hop expansion reads a weight |
| BM25 column weights (PoC 03: title 3, body 1, tags 0.5) | designed away: FTS5's default, 1 for every column | no measurement chose 3, 1 and 0.5; the eval harness can |
| Query word caps (PoC 03: 32 for search, 24 for similar) | designed away: no cap | `modernc.org/sqlite` v1.60.1 (SQLite 3.53.4) answered an OR of 20,000 quoted words without error on 2026-12-25 |
| Shared-terms cap (PoC 03: 6) and suffix stemmer | designed away | every shared word is listed exactly as written |
| Candidate pool (PoC 03: `max(3k, 30)`) | designed away | it fed fusion; search reads matches in rank order until it has enough |
| Must an agent resolve a strong duplicate before its write is accepted (PoC 03 question 4) | designed away: no | ADR 0006 says the writing agent decides, the acceptance criteria say every write returns similar nodes and never merges, and "strong" needs a threshold with no source |
| An `aphelion kb` command (PoC 03's interface) | postponed | the hub's API is the interface, the tests drive it, and agents get tools in #7; a command gets its own ticket if wanted |
| Read pool size and busy timeout (PoC 03: 5,000 ms) | designed away | one connection, and only the hub opens the file |
| Request size limit | designed away | only the user's own account can connect (ADR 0017) |
| Vectors table | postponed to `knowledge-hybrid-search` | its first reader |

## Risks / Trade-offs

- [Agents spell one file two ways and the anchors drift apart] → the key rules refuse the obvious variants, and the similar-key list shows the rest to the writing agent, which can link the two. A merge of anchors needs its own ticket.
- [One connection serialises every call] → writes are one short transaction and searches are FTS5 lookups; measure before adding a pool.
- [The binary grows by about 6 MB] → accepted in ADR 0006 and measured in ADR 0018.
- [A `modernc.org/libc` mismatch after an update] → exact pins, one Dependabot group, and a `make check` step.
- [A newer database stops an older daemon] → the error names the file; the owner can move it aside. Nothing is changed in it.
- [Without hop expansion, scene 1 of the PoC 03 demo cannot reach the replacing decision from the incident note] → this change tests what keyword search alone shows: the old decision hidden, marked in history, valid as of before. The hop comes with `knowledge-hybrid-search`.
- [The stop words are English] → notes are written in English today; the list is revisited with the eval harness.

## Migration Plan

New data only. The first start with this change creates the database and applies migration 1. Rolling back to a build without it leaves the file unused. Rolling back to a build with an older schema after a newer one ran is refused (open decision 3) rather than risking the data.
