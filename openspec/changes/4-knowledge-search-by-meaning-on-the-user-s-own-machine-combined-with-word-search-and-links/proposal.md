Issue: #4

# Proposal

## Why

Issue #4 was to add search by meaning: a small language model on the user's own machine, merged with the word search of #3. Since #7, agents search on their own, with several phrasings in one call, and the word search finds slips, beginnings and endings. The owner asked on 2026-12-27 to measure again, on what agents really ask, whether a model still adds enough to be worth it (issue #4, owner's notes of that day).

It does not, now. On 330 searches that agents made in three earlier experiments, the word search on main puts the right note among the first 3 in 319. A small model, alone or merged in either way, finds none more there; alone it finds fewer (5 against 16 calls, p = 0.03). It only moves the right note from place 2 or 3 to place 1. It would cost 18.6 MB of program (26.0 to 44.6 MB), a 91 MB download, about 320 MiB of memory, and 19 to 276 ms for each note written. A model for many languages costs 479 MB and 1.7 GB of memory, and its tokenizer needed a patch. Where a model does help is the 300 public programmer posts: 5,000 long posts, asked about in other words, 133 to 176 of 300 among the first 3. Team notes are not like that today. Experiment: `~/DEV/aphelion-poc/16-meaning-search/README.md`, 2026-12-27; design.md has the tables.

The same measurement found what did hide notes from agents: the cut of an answer without a count. In 32 of the 330 calls the right note was not in the answer that the agent saw, and in 31 of them, word search had it at place 2 to 4 of its own order. The answer stopped after the notes that hold all the words of a phrasing; 31 of the 32 were calls in several phrasings, where one phrasing's full match cut off the others. No session lost the decision because of it: each found it in another call. The cut is a word-search rule of #3 that the owner decided on 2026-12-25, so changing it is the owner's choice.

## What Changes

- **No search by meaning now.** No model, no vectors, no outside service, no merge with a list by meaning, and no walk along links. The rest of the issue's description is not built either: retrieval modes, backfill, network embedders and their contract tests. Search stays as #3 built it: words only, with SQLite alone (draft ADR 0055). When to measure again is an open decision for the owner.
- **The walk along links is not needed for what the issue wanted from it.** A search that hits a replaced decision already lists it as hidden, with the decision that replaced it (requirement "Hidden nodes are listed with the reason", PoC 03 scene 1), and agents follow links themselves with `neighbors` since #7.
- **An answer without a count is filled with partial matches, up to 10** (draft ADR 0056, proposed instead). Notes that hold all the words of a phrasing still come first. On the agents' searches, the right note is then in the answer in 329 of 330 calls instead of 298 (31 more, none fewer, p < 0.001). The answer grows from 2,502 to 3,808 bytes on average, at most 5,821, within the 10,000 bytes of an agent tool's answer (draft ADR 0048). **BREAKING** for a client that read the end of a default answer as the end of the full matches; `with_all_words`, the count of full matches, still says it.

The owner decides between three ways (design.md, D2): this fill, leaving the cut as it is, or another cut. If the owner keeps the cut as it is, this change shrinks to the two draft ADRs, and the issue can be closed without code.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `knowledge`: the requirement "The caller decides how many results it gets" is replaced by one under a new name, in which an answer without a count is filled with partial matches up to 10; "An answer says how to get the rest" says from which place the rest starts accordingly.

## Impact

- Code: the cut of the default answer in `internal/kb/search.go`, and its tests. Nothing else.
- Dependencies, programs, downloads: none. Search by meaning would have added `github.com/knights-analytics/hugot` and a model.
- Agent tools: none. The tool passes the hub's answer on and cuts it whole to its budget (draft ADR 0048).
- Docs: `docs/knowledge.md` (the default answer), `docs/product/overview.md` (search by meaning no longer "comes next").
- Decision records: draft ADR 0055 (no search by meaning now, amends 0006 and 0030), draft ADR 0056 (the default answer is filled, amends 0030).
- Issue #4's acceptance criteria: the first two hold already on main and get no new code (tasks.md, group 1); the others belong to search by meaning and are not built.
