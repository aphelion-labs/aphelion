---
title: "A search answer without a count is filled with partial matches up to 10 (amends 0030)"
status: proposed
date: 2026-12-27
deciders: product owner
consulted: Claude, propose run for issue #4, 2026-12-27
---

# 0056 A search answer without a count is filled with partial matches up to 10 (amends 0030)

## Context and problem statement

Draft ADR 0030 said that an answer without an asked-for number holds at most 10 results and stops after the nodes that hold all the words, so that partial matches do not fill it up (owner, issue #3, 2026-12-25). Since #7, agents ask in several phrasings in one call, as the search tool's description tells them. The measurement for #4 found that in 32 of 330 agents' searches the answer missed the right note, and in 31 of them word search had it at place 2 to 4 of its own order: one phrasing's full matches ended the answer before the best partial match of another. No session lost the decision; each found it in another call. Where should an answer without a count end?

## Decision drivers

- An agent sees what it asked for in one call.
- Answers stay within the agent tool's 10,000 bytes (owner, issue #7, 2026-12-26; draft ADR 0048).
- No new number (ADR 0001).

## Considered options

1. Keep the cut after the full matches.
2. Fill with partial matches up to 10.
3. Also hold the first result of each phrasing's own list.

## Decision outcome

Chosen option: 2, because on agents' searches it put the right note in the answer in 329 of 330 calls instead of 298, lost none (31 against 0, p < 0.001), and needs no number beyond the default of 10.

- Without a count, an answer holds the nodes that hold all the words of a phrasing first, then partial matches, up to 10 or every node that matches. The list of hidden nodes follows the same rule.
- `with_all_words` still says how many hold all the words, and `next_start` where the rest starts.

### Consequences

- Good, because partial matches of the other phrasings of a call are seen without another call.
- Bad, because answers grow: on agents' searches from 2,502 to 3,808 bytes on average, at most 5,821.
- Bad, because a client that read the end of a default answer as the end of the full matches must read `with_all_words` instead.

### Confirmation

- Tests of the knowledge requirement "The caller decides how many results it gets, and partial matches fill the default": 2 full and 30 partial matches give 10; 1 and 3 give 4; a partial match of a second phrasing follows the full matches of the first.
- The experiment test of draft ADR 0030 keeps 38 or more of 43 among the first 3.

## Pros and cons of the options

### Keep the cut after the full matches

- Good, because answers are shortest (3.9 results on average on agents' searches).
- Bad, because the right note was missing in 32 of 330 answers, 31 of them in calls with several phrasings.

### Fill up to 10

- Good, because it finds the most: 329 of 330 on agents' searches; on 300 public questions 175 instead of 161 with one phrasing and 198 instead of 158 with three.
- Bad, because on public posts answers reach 17,973 bytes; main's already reach 16,978, and the agent tool cuts them whole and says so (draft ADR 0048).

### Each phrasing's first result too

- Good, because it adds little text on agents' searches (2,778 bytes on average) and finds 324 of 330.
- Bad, because without a new number it has no upper limit: on public posts with three phrasings up to 95 results and 136,028 bytes.

## More information

- Experiment: `~/DEV/aphelion-poc/16-meaning-search/README.md`, "Added on 2026-12-27", word search of main at 0c9ee52; bytes as the hub encodes its answer.
- Tables in `openspec/changes/archive/*-4-knowledge-search-by-meaning-*/design.md`, D2.
