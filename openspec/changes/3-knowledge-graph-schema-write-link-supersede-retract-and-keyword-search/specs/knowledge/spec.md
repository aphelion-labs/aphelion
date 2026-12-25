## Purpose

The knowledge base is the team's shared long-term memory: an agent-authored property graph of notes, decisions and the files, issues and sessions they concern, kept by the hub with provenance and full history, and searchable by keyword (ADR 0006).

## ADDED Requirements

### Requirement: Knowledge calls are served by the hub

The hub SHALL serve the knowledge base on its Unix socket (ADR 0017) as JSON over HTTP: `POST /kb/write`, `POST /kb/link`, `POST /kb/supersede`, `POST /kb/retract`, `GET /kb/node`, `GET /kb/neighbors` and `GET /kb/search`. A refused call SHALL answer with a JSON object holding `error`, and with status 400 for invalid input, 404 for an unknown node and 409 for a conflict with the stored graph. The calls SHALL name no agent product (ADR 0009).

#### Scenario: Write and get over the socket

- **WHEN** a client on the hub's socket writes a note and then gets it by its id
- **THEN** both calls succeed and the node returned holds the title, body and tags written

#### Scenario: Invalid input

- **WHEN** a client writes a node with an unknown kind
- **THEN** the hub answers 400 with an `error` that names the kind, and stores nothing

#### Scenario: Unknown node

- **WHEN** a client gets an id that does not exist
- **THEN** the hub answers 404

### Requirement: Nodes are authored or anchors

Every node SHALL have one kind. Authored kinds carry knowledge and are written by `write`; anchor kinds stand for a thing outside the knowledge base and are created only through refs. The lists of kinds are Open decision 7. Every node SHALL have an id that is unique in the database and that a client can pass wherever a node is named.

#### Scenario: Authored node

- **WHEN** a client writes a node of an authored kind
- **THEN** the answer holds the new node's id, and the node has that kind and status `active`

#### Scenario: Anchor kind refused on write

- **WHEN** a client writes a node whose kind is an anchor kind
- **THEN** the hub answers 400 and stores nothing

### Requirement: Every node belongs to one scope

What one knowledge base covers, its scope, is Open decision 4. Every node SHALL belong to one scope. Every write, link, supersede, retract and search SHALL name its scope, and so SHALL a get or neighbors call that names a node by canonical key. A call SHALL NOT read, link or close a node outside the scope it names. A canonical key SHALL be unique within its scope, not across scopes.

#### Scenario: Same key, two scopes

- **WHEN** one agent refs `issue:7` in one scope and another agent refs `issue:7` in a different scope
- **THEN** the two writes create two different anchors

#### Scenario: Link across scopes refused

- **WHEN** a client links two nodes of different scopes
- **THEN** the hub answers 400 and stores nothing

### Requirement: Writes that ref the same thing meet on one anchor

A write SHALL accept refs of the forms `file:<path>`, `symbol:<name>`, `issue:<n>`, `pr:<n>`, `session:<id>` and `entity:<name>`. For each ref the hub SHALL use the anchor with that canonical key in the scope, creating it if none exists, and SHALL add one edge from the new node to it: `touches_file`, `about_symbol`, `relates_issue`, `relates_pr`, `decided_in` and `mentions` respectively (PoC 03).

#### Scenario: Two agents, one file

- **WHEN** agent A writes a decision with refs `file:internal/daemon/watch.go` and `issue:7`, and agent B later writes a note with ref `file:internal/daemon/watch.go`
- **THEN** both nodes have a `touches_file` edge to the same anchor, and the scope holds one anchor with key `file:internal/daemon/watch.go`

#### Scenario: New anchor reported

- **WHEN** a write refs a key that has no anchor yet
- **THEN** the answer lists the edge to the new anchor and says that the anchor was created by this write

#### Scenario: Same ref twice in one write

- **WHEN** one write lists the same ref twice
- **THEN** it creates one anchor and one edge for it

### Requirement: Canonical keys are normalised

The hub SHALL normalise every ref and every key a client passes by the rules of Open decision 5 before it looks an anchor up or creates one, and SHALL refuse a ref that the rules reject with status 400.

#### Scenario: Spellings of one file

- **WHEN** two writes ref the same file with spellings that the rules of Open decision 5 treat as equal
- **THEN** both writes reach the same anchor

#### Scenario: Ref refused

- **WHEN** a write holds a ref with an unknown prefix or an empty value
- **THEN** the hub answers 400 and stores nothing

### Requirement: Edges are typed and unique

Every edge SHALL have a source node, a target node and one type from the list of Open decision 7. There SHALL be at most one edge for each source, type and target. An edge from a node to itself SHALL be refused.

#### Scenario: Duplicate link

- **WHEN** a client links `note-2 contradicts note-1` and the same edge already exists
- **THEN** the hub answers 409 and the graph is unchanged

#### Scenario: Unknown edge type

- **WHEN** a client links two nodes with a type that is not in the list
- **THEN** the hub answers 400 and stores nothing

#### Scenario: Self-loop

- **WHEN** a client links a node to itself
- **THEN** the hub answers 400 and stores nothing

### Requirement: Every node and edge carries provenance

Every node and edge written through the hub SHALL carry provenance: `agent`, `session`, `machine`, `branch`, `commit`, `ticket` and `source`, with `source` one of `agent`, `hook` or `import` (ADR 0006). The hub SHALL fill `machine` with the daemon's machine name, as in the feed. A call without `agent` or `source`, or without `session` when `source` is `agent` or `hook`, SHALL be refused.

#### Scenario: Write stamps everything it creates

- **WHEN** an agent writes a note with two refs, one to an anchor that does not exist yet, and one link
- **THEN** the note, the new anchor and all three edges carry the agent, session, branch, commit, ticket and source of that write, and the daemon's machine name

#### Scenario: Missing provenance

- **WHEN** a client writes a note without `agent`
- **THEN** the hub answers 400 and stores nothing

### Requirement: Nodes and edges have two time axes

Every node and edge SHALL carry valid time, `valid_from` and `valid_to`, for when the fact held, and transaction time, `recorded_at` and `expired_at`, for when the knowledge base held it (ADR 0006). The hub's clock SHALL set `recorded_at` and `expired_at`. A write MAY give `valid_from`, which otherwise is the write's `recorded_at`. Times SHALL be UTC RFC 3339.

#### Scenario: Valid from in the past

- **WHEN** an agent writes a decision on 2026-10-04 with `valid_from` 2026-10-02T00:00:00Z
- **THEN** the node's `valid_from` is 2026-10-02T00:00:00Z and its `recorded_at` is the time of the write

#### Scenario: Open intervals

- **WHEN** a node has just been written
- **THEN** its `valid_to` and `expired_at` are empty

### Requirement: A write is all or nothing

A write SHALL store its node, every anchor its refs create, every edge of its refs and links, and the effect of a `supersedes` link in one transaction. If any part fails, the hub SHALL store none of it.

#### Scenario: Failing link

- **WHEN** a write has two valid refs, one of them to a new anchor, and a link to a node that does not exist
- **THEN** the hub answers with an error, and the database holds no new node, no new anchor and no new edge

#### Scenario: Failing ref

- **WHEN** a write's second ref is refused by the key rules
- **THEN** the anchor of its first ref was not created and the node was not stored

### Requirement: A write reports similar nodes and never merges

Every write SHALL answer with the active authored nodes of its scope that are most like the new node by keyword search over its title, body and tags, excluding the new node. Each SHALL come with the terms the two share and any edges between them. The count is Open decision 8. A write SHALL never merge, change or delete another node because it is similar (ADR 0006).

#### Scenario: Likely duplicate shown

- **WHEN** a note about fsnotify missing events on NFS exists, and an agent writes a note saying inotify does fire on NFS for writes from the same host
- **THEN** the write answer lists the fsnotify note among the similar nodes, with shared terms such as `nfs`
- **AND** both notes exist unchanged

#### Scenario: Link already made

- **WHEN** a write links `links_to` a node that also comes back as similar
- **THEN** that similar node is listed with the edge `links_to`

#### Scenario: Closed nodes are not offered

- **WHEN** the most similar node in the scope is superseded or retracted
- **THEN** it is not among the similar nodes

### Requirement: A write reports anchors with similar keys

For each anchor a write creates, the answer SHALL list existing anchors of the same kind in the scope whose key contains the last path segment of the new key, when that segment has at least three characters, the shortest string SQLite's trigram tokenizer matches. The count is that of Open decision 8. Nothing SHALL be merged.

#### Scenario: Short path for a known file

- **WHEN** an anchor `file:internal/daemon/watch.go` exists and a write refs `file:watch.go`
- **THEN** the write creates the anchor `file:watch.go` and lists `file:internal/daemon/watch.go` as a similar key

### Requirement: Link adds a typed edge

`link` SHALL add one edge of a given type from a source node to a target node, each named by id or by canonical key. A link of type `supersedes` SHALL act as `supersede` with the source as the new node and the target as the old one.

#### Scenario: Recording a contradiction

- **WHEN** an agent links `note-11 contradicts note-8`
- **THEN** the neighbors of `note-8` include the edge `note-11 -contradicts-> note-8` with the agent's provenance
- **AND** both notes stay `active`

### Requirement: Supersede closes the old node

`supersede old new` SHALL set the old node's status to `superseded`, its `valid_to` to the new node's `valid_from` (or to the time of the call when that is not later than the old node's `valid_from`), and its `expired_at` to the time of the call, and SHALL add the edge `new -supersedes-> old` (PoC 03). Superseding a node that is not `active` SHALL be refused with 409, and superseding a node by itself with 400.

#### Scenario: Superseding a decision

- **WHEN** `dec-3`, valid from 2026-10-02T15:10:00Z, supersedes `dec-1` in a call on 2026-10-02T15:10:00Z
- **THEN** `dec-1` has status `superseded`, `valid_to` 2026-10-02T15:10:00Z and `expired_at` 2026-10-02T15:10:00Z, and the edge `dec-3 -supersedes-> dec-1` exists

#### Scenario: Already closed

- **WHEN** a client supersedes a node that is already superseded or retracted
- **THEN** the hub answers 409 and the graph is unchanged

### Requirement: Retract closes a node that was wrong

`retract` SHALL set an active node's status to `retracted` and its `expired_at` to the time of the call, SHALL keep the node and its edges, and SHALL record the provenance of the retraction. Retracting a node that is not `active` SHALL be refused with 409, so that no closed interval is moved.

#### Scenario: Retracting a wrong note

- **WHEN** agent claude retracts `note-6` on 2026-09-28T10:05:00Z
- **THEN** `note-6` has status `retracted` and `expired_at` 2026-09-28T10:05:00Z, its edges remain, and getting it shows that claude retracted it

#### Scenario: Retracting a superseded node

- **WHEN** a client retracts a superseded node
- **THEN** the hub answers 409 and the node's `expired_at` is unchanged

### Requirement: Who may close a node

Which callers may supersede or retract a node written by another agent is Open decision 6. Whoever closes a node SHALL be recorded with the provenance of the call: on the `supersedes` edge for a supersede, and in the retraction record for a retract.

#### Scenario: Closing is attributed

- **WHEN** agent codex supersedes a decision that agent claude wrote
- **THEN** the history shows the decision as superseded, and the `supersedes` edge carries codex's provenance

### Requirement: Nothing is deleted

No call SHALL delete a node, an edge or a retraction record, or change a node's title, body, tags, kind, scope, provenance or `recorded_at`. Supersede and retract SHALL change only the status, `valid_to` and `expired_at` of the node they close (ADR 0006).

#### Scenario: Supersede and retract keep every row

- **WHEN** a test writes nodes and edges, supersedes one node and retracts another
- **THEN** every node and edge row written is still in the database, with its title, body, tags and provenance unchanged

### Requirement: Get returns one node with its history

`get` SHALL return one node named by id or by canonical key, whatever its status, with every field, its provenance, the node that superseded it if any, and the retraction record if any.

#### Scenario: Get a superseded node

- **WHEN** a client gets `dec-1` after `dec-3` superseded it
- **THEN** the answer has status `superseded`, `valid_to` and `expired_at` set, and names `dec-3` as the node that superseded it

#### Scenario: Get an anchor by key

- **WHEN** a client gets `file:internal/daemon/watch.go` in its scope
- **THEN** the answer is that file anchor

### Requirement: Neighbors lists a node's edges

`neighbors` SHALL list every edge that starts or ends at one node, optionally only those of one type, each with its provenance and the other node's id, kind, title or key, and status.

#### Scenario: Both directions

- **WHEN** `note-11 -contradicts-> note-8` and `note-8 -touches_file-> file-2` exist and a client asks for the neighbors of `note-8`
- **THEN** both edges are listed, each with `note-8`'s place in it

#### Scenario: One type

- **WHEN** a client asks for the neighbors of `note-8` of type `contradicts`
- **THEN** only the `contradicts` edge is listed

### Requirement: Keyword search cannot be broken by its query

Search SHALL rank nodes by FTS5 BM25 over title, body and tags, kept up to date with every write. The hub SHALL split the query into words, quote each word and join them with OR, so that no character in the query is read as FTS5 syntax. Words left out of the query are those of Open decision 9. A query with no words left SHALL return no results and no error.

#### Scenario: Operator characters

- **WHEN** a client searches for each of `"unterminated`, `NEAR(a b)`, `a AND OR NOT b`, `col:term`, `prefix*`, `^start`, `(a OR b`, `{a b}` and `-x +y`
- **THEN** no search answers an error

#### Scenario: Only punctuation

- **WHEN** a client searches for `*()"`
- **THEN** the answer has no results and no error

#### Scenario: Stemmed match

- **WHEN** a note says "the lease expires after 30 minutes" and a client searches for `lease expired`
- **THEN** the note is a result

### Requirement: Search shows what is valid now by default

Search SHALL offer three views. Current, the default: status `active`, no `valid_to`, no `expired_at`, and `valid_from` not after now. As of a time T: `recorded_at` ≤ T < `expired_at` and `valid_from` ≤ T < `valid_to`, an empty end counting as open, both axes at the same instant. History: every node, with superseded nodes marked with the node that superseded them and when, and retracted nodes marked with when.

#### Scenario: Superseded decision hidden by default (PoC 03 scene 1)

- **WHEN** the PoC 03 demo data is loaded and a client searches `lease expired` in the current view
- **THEN** the superseded decision "advisory path claims with 30-min lease" is not a result

#### Scenario: History marks it (PoC 03 scene 2)

- **WHEN** the PoC 03 demo data is loaded and a client searches `lease expired` with history
- **THEN** "advisory path claims with 30-min lease" is a result marked superseded on 2026-10-02 by the decision "drop path claims in v1; pre-push hook refuses push only when main changed the same files"

#### Scenario: As of before the supersede (PoC 03 scene 3)

- **WHEN** the PoC 03 demo data is loaded and a client searches `lease expired` as of 2026-10-01T00:00:00Z
- **THEN** "advisory path claims with 30-min lease" is a result with no mark, and the decision "drop path claims in v1…", recorded on 2026-10-02, is not a result

#### Scenario: Retracted note

- **WHEN** a note was retracted and a client searches words of its title in the current view and then with history
- **THEN** it is hidden in the current view and a result marked retracted in the history view

### Requirement: Hidden nodes are listed with the reason

A search answer SHALL list the nodes that matched the query but were hidden by the view, best match first, each with the reason, such as superseded with the superseding node, retracted, not yet recorded, not yet valid, or no longer valid at T (PoC 03). The list SHALL hold no more nodes than the result count of the search.

#### Scenario: Reason for a superseded node

- **WHEN** the PoC 03 demo data is loaded and a client searches `lease expired` in the current view
- **THEN** the hidden list holds "advisory path claims with 30-min lease" with the reason superseded by the decision that replaced it

### Requirement: Search filters by kind

Search SHALL return authored kinds only unless the call names kinds, and SHALL return every kind when the call asks for all.

#### Scenario: Default kinds

- **WHEN** a client searches for a word that is in a file anchor's key and in a note's title
- **THEN** the note is a result and the anchor is not

#### Scenario: Decisions only

- **WHEN** a client searches with kind `decision`
- **THEN** every result is a decision

### Requirement: Search filters by file

Search with a file SHALL return only nodes that have an edge, visible in the view, to a file anchor matching it: the anchor whose key is that file's canonical key, or otherwise every file anchor of the scope whose key contains the given text. The answer SHALL list the anchor keys it used, and SHALL be empty, not an error, when no anchor matches.

#### Scenario: One file (PoC 03 scene 4)

- **WHEN** the PoC 03 demo data is loaded and a client searches `missed events` with file `internal/daemon/watch.go`
- **THEN** the results include the fsnotify and debounce notes and exclude the note about `GITHUB_TOKEN` events

#### Scenario: Part of a path

- **WHEN** a client searches with file `watch.go` and the only file anchor containing it is `file:internal/daemon/watch.go`
- **THEN** the answer used that anchor and lists its key

### Requirement: Search returns a bounded number of results

Search SHALL return at most the number of results a call asks for, best match first, and the number of Open decision 8 when the call does not ask.

#### Scenario: Default count

- **WHEN** more nodes match than the default count and the call names no count
- **THEN** the answer holds exactly the default count of results

#### Scenario: Count asked for

- **WHEN** a call asks for 2 results and 5 nodes match
- **THEN** the answer holds the 2 best matches

### Requirement: Search works without an embedder

Search SHALL return keyword results with no embedder configured and no vector stored.

#### Scenario: No embedder

- **WHEN** the daemon runs with no embedder setting and a client searches for a word in a note's title
- **THEN** the note is a result
