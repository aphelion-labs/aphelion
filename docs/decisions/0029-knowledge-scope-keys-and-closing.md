---
title: "Knowledge base: one scope per repository, fixed key rules, and anyone may close a node on the record"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #3, 2026-12-25
---

# 0029 Knowledge base: one scope per repository, fixed key rules, and anyone may close a node on the record

## Context and problem statement

ADR 0006 left three questions open: what one knowledge base covers (per repository, per project or org-wide), how canonical keys are normalised so that `file:watch.go` and `file:internal/daemon/watch.go` cannot drift apart, and who may supersede or retract another agent's decision. The hub runs inside the daemon and serves every repository on the machine (ADR 0017). `issue:7` and `file:main.go` mean different things in two repositories. Every caller of the hub is the user's own account, and the `agent` a caller names is not checked. What is the scope, what are the key rules, and who may close a node?

## Decision drivers

- Links from different agents must meet on one anchor, and links about different things must not.
- Agents type keys; short keys get typed right more often.
- The hub has no copy of the repository's files.
- Nothing can be enforced that the hub cannot check.
- Every row says who wrote it (ADR 0006), and so should every close.

## Considered options

Scope:

1. Per repository: every node carries its repository as GitHub's `owner/name` in lowercase; keys are unique within it; calls stay inside it.
2. One knowledge base per hub with repository-qualified keys where needed, searched across all repositories.
3. Org-wide, with no repository.

Key rules:

1. PoC 03: drop a leading `./` and `#`.
2. Rules per prefix: cleaned repository-relative paths for `file:`, positive numbers for `issue:` and `pr:`, trimmed non-empty values for `symbol:`, `session:` and `entity:`.
3. Option 2, and the hub checks that the file exists.

Who may close:

1. Any caller, with the call's provenance recorded.
2. Only a caller with the same `agent` as the writer.
3. Only a person.

## Decision outcome

Proposed: scope 1, key rules 2 and closing 1. Each is open decision 4, 5 and 6 of the change folder for #3 until the owner answers.

- Every node has a `scope`; canonical keys are unique per scope; a link between two scopes is refused. Search, the duplicate report and key lookups stay in the scope the call names.
- `file:` keys are relative to the repository root, slash-separated and cleaned; absolute paths, paths that leave the root, and empty paths are refused. `issue:` and `pr:` are positive decimal numbers and accept a leading `#`. `symbol:`, `session:` and `entity:` are trimmed and must not be empty.
- On every write, each new anchor comes back with the existing anchors of its kind whose keys contain its last path segment, so the agent sees `file:internal/daemon/watch.go` when it wrote `file:watch.go` and can link them. Nothing is merged.
- Any caller may supersede or retract any node. A supersede is recorded on the `supersedes` edge with the call's provenance, and a retract in a retraction record with the call's provenance, so history shows who closed what.
- Provenance on every node and edge: the caller gives `agent`, `session`, `branch`, `commit`, `ticket` and `source`; the hub adds `machine`. `agent` and `source` are required, and `session` unless the source is `import`.

### Consequences

- Good, because keys stay as short as in PoC 03, and two repositories never share an anchor by accident.
- Good, because the rules refuse the commonest drifts without the file tree.
- Good, because a wrong close is visible and is undone by a new node, like any other fact.
- Bad, because no rule can join `file:watch.go` and `file:internal/daemon/watch.go`; that rests on the agent reading the similar keys.
- Bad, because a team with one project in several repositories cannot search across them yet.
- Bad, because any agent can close any node; until there is authentication (#55), the record is the only guard.

### Confirmation

- Table tests cover every key rule, accepted and refused.
- Tests show the same key in two scopes making two anchors, and a link across scopes refused.
- Tests show the `supersedes` edge and the retraction record carrying the closing caller's provenance.

## Pros and cons of the options

### Per repository

- Good, because short keys stay unambiguous, and "this repository only" is a filter.
- Bad, because cross-repository search needs a later filter.

### One knowledge base per hub, qualified keys

- Good, because one search sees every repository.
- Bad, because agents type longer keys such as `issue:aphelion-labs/aphelion#7`, and every search mixes in other repositories.

### Org-wide, no repository

- Bad, because `issue:7` of two repositories becomes one node.

### PoC 03's key rule

- Good, because it is the smallest.
- Bad, because `a/./b` and `a/b`, or an absolute path, make separate anchors.

### Checking that the file exists

- Bad, because the hub does not know where each repository is checked out. The MCP server (#7) knows the session's folder and can relativise a path before it calls.

### Only the writer may close

- Bad, because `agent` is whatever the caller says, so the check protects nothing.

### Only a person may close

- Bad, because the hub cannot tell a person from an agent on one machine, and stale decisions would wait for one.

## More information

- ADR 0006, open decisions on scope, key normaliser and who may supersede or retract.
- PoC 03: `~/DEV/aphelion-poc/03-knowledge-graph/internal/kb/write.go` (`normalizeRef`) and `search.go` (`SimilarKeys`), 2026-10-15.
- The 2026-10-15 research sketch used keys such as `issue:gh/org/repo#123` and a `scope` column (`research/2026-10-15-followup/knowledge-base.json`, checked 2026-12-25).
- Change folder: `openspec/changes/3-knowledge-graph-schema-write-link-supersede-retract-and-keyword-search/design.md`, D2, open decisions 4 to 6.
