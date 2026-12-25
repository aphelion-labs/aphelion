---
title: "Knowledge base v1: PoC 03's kinds and edge types, and keyword search with no tuned weights"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #3, 2026-12-25
---

# 0030 Knowledge base v1: PoC 03's kinds and edge types, and keyword search with no tuned weights

## Context and problem statement

ADR 0006 left open the final lists of node kinds and edge types (the 2026-10-15 research sketch was longer than PoC 03's) and PoC 03's retrieval numbers: BM25 column weights 3, 1 and 0.5, five similar notes on write, ten search results. PoC 03 also used numbers ADR 0006 does not name: word caps of 32 and 24 on queries, six shared terms, a candidate pool of `max(3k, 30)`, a default edge weight of 1, a list of English stop words, and a 5,000 ms busy timeout. Issue #3 brings keyword search only; vectors, fusion, hop expansion and the eval harness come later. Which types and numbers does keyword search need, and which can wait for measurement?

## Decision drivers

- No number without a source (ADR 0001), and later additions justified by measurement (ADR 0006).
- Every type in the schema should have a writer.
- A write answer lands in the writing agent's context.
- Query text must never break FTS5.

## Considered options

Kinds and edge types:

1. PoC 03's lists.
2. The research sketch's longer lists.
3. PoC 03's lists plus `duplicates`.

Result counts:

1. PoC 03's: ten search results unless the call asks, five similar nodes on write.
2. One number for both.
3. No default; every call gives a count.

Stop words:

1. None.
2. PoC 03's list of about 70 English function words, plus one-letter words.
3. None, and a minimum BM25 score.

## Decision outcome

Proposed: lists 1, counts 1 and stop words 2. Each is open decision 7, 8 and 9 of the change folder for #3 until the owner answers. The counts are provisional until the eval harness measures recall.

- Kinds `note`, `decision` and `entity` are authored; `file`, `symbol`, `issue`, `pr` and `session` are anchors. Edge types are `touches_file`, `about_symbol`, `relates_issue`, `relates_pr`, `decided_in`, `supersedes`, `contradicts`, `depends_on`, `mentions` and `links_to`. The hub checks them in code rather than with SQL `CHECK` constraints, which SQLite cannot change without rebuilding the table.
- Designed away, with nothing chosen in their place:
  - BM25 column weights: FTS5's default of 1 for every column, until the eval harness can compare.
  - Word caps on queries: none. On 2026-12-25 `modernc.org/sqlite` v1.60.1 (SQLite 3.53.4) answered an OR of 20,000 quoted words without error.
  - Shared-terms cap and PoC 03's suffix stemmer: every shared word is listed as written.
  - Candidate pool: search reads matches in rank order until it has enough; the pool only fed fusion.
  - Busy timeout and read pool: one connection, and only the hub opens the file (ADR 0028).
  - A gate that refuses a write until the agent resolves a strong duplicate: ADR 0006 lets the writing agent decide, and "strong" needs a threshold with no source.
- Postponed: edge weights and the default weight of `link`, and the vectors table, to `knowledge-hybrid-search`, their first reader; an `aphelion kb` command, to its own ticket if wanted.

### Consequences

- Good, because the only numbers left are two counts and a word list, each with an owner answer behind it.
- Good, because a later ticket adds a type or a weight in a migration when it has a writer or a reader.
- Bad, because ranking ignores where a word appears until the eval harness exists.
- Bad, because the stop words are English only.
- Bad, because a duplicate is recorded as `supersedes` or `links_to`, not as its own type.

### Confirmation

- A test sends every FTS5 operator character and gets no error.
- Tests check the default and asked-for result counts, and that a write's similar list never exceeds its count.
- Review checks that each named constant cites this record or the owner's answer.

## Pros and cons of the options

### PoC 03's lists

- Good, because every type has a writer in this ticket: refs or `link`.

### The research sketch's lists

- Bad, because `agent`, `question`, `digest`, `draft`, `implements`, `resolves`, `blocks`, `derived_from`, `relates_to` and `authored_in` have no writer yet.

### Adding `duplicates`

- Good, because the duplicate report invites the agent to record one.
- Bad, because `supersedes` already says the newer node replaces the older, and `links_to` covers the rest.

### One count for both, or no default

- Bad, because one number makes either the write answer long or the search short, and no default moves the choice to every client.

### No stop words

- Bad, because with OR a word such as "the" matches every node, so results and the similar list are padded with nodes that share only such words.

### A minimum score

- Bad, because it needs a cut-off with no source.

## More information

- PoC 03: `~/DEV/aphelion-poc/03-knowledge-graph/internal/kb/store.go`, `search.go` and `text.go` (2026-10-15).
- 2026-10-15 research sketch: `research/2026-10-15-followup/knowledge-base.json`, `nodes` and `edges` (checked 2026-12-25).
- FTS5 `bm25()` weights and the trigram tokenizer: https://www.sqlite.org/fts5.html (checked 2026-12-25).
- Change folder: `openspec/changes/3-knowledge-graph-schema-write-link-supersede-retract-and-keyword-search/design.md`, D3, open decisions 7 to 9, "Designed away or postponed".
