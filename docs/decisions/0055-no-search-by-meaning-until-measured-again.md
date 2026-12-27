---
title: "Search by meaning is not built now: on agents' own searches a small model found nothing more (amends 0006 and 0030)"
status: proposed
date: 2026-12-27
deciders: product owner
consulted: Claude, propose run for issue #4, 2026-12-27
---

# 0055 Search by meaning is not built now: on agents' own searches a small model found nothing more (amends 0006 and 0030)

## Context and problem statement

ADR 0006 planned vectors from an outside service, merged with the word search and followed by a walk along weighted links. Draft ADR 0030 moved search by meaning to a small model on the user's own machine, off until the user turns it on, to be built in #4. Its reason was a test on 300 public programmer questions: the word search found the right post among the first 3 in 44% of cases, and with all-MiniLM-L6-v2 in 60%. Since then agents search on their own, with several phrasings in one call (#7), and the word search finds slips, beginnings and endings (#3, #106). On 2026-12-27 the owner asked to measure again, on what agents really ask, before anything is designed. Is a model worth building now?

## Decision drivers

- What agents really ask, not questions written for a test (owner, issue #4, 2026-12-27).
- One static program without cgo (ADR 0002); nothing needs a network (ADR 0033).
- Each write and search stays fast, and memory stays small on a laptop.
- No number without a source or a measurement (ADR 0001).

## Considered options

1. Build it as decided in draft ADR 0030, with all-MiniLM-L6-v2.
2. Build it with a model for many languages.
3. An outside service.
4. Not now; measure again later.

## Decision outcome

Chosen option: 4, because on 330 searches that agents made, a model found no right note among the first 3 that the word search did not, and added nothing to the answers the agents saw, while it costs 18.6 MB of program, a download and about 320 MiB of memory.

- Search stays as #3 built it: words only, with SQLite alone. The requirement "Search needs no language model and no network" stands.
- Not built: vectors, an embedder, network embedders, backfill, reciprocal rank fusion, the walk along weighted links, retrieval modes. A search that hits a replaced decision already lists it as hidden with its replacement, and agents follow links with `neighbors`.
- What draft ADR 0030 decided for search by meaning (on the user's machine, off until turned on, an outside service only as the user's choice, lists merged by the best place) stays the frame for a later attempt.
- Open decision: what brings the question back, for example a project with many long notes, a measured rate of searches that find nothing, or a request from users; and who measures it.

### Consequences

- Good, because the program, its memory and the time of a write stay as they are, and no model is downloaded or kept.
- Good, because there is nothing to turn on, check or remove.
- Bad, because a question in quite different words than a long note still finds it only if the agent asks in other words. On public posts a model found 37 to 60 more of 300 among the first 3.
- Bad, because notes in other languages get no help across languages.

### Confirmation

- The hub's test of "Search needs no language model and no network" passes, and the program has no model dependency (`go.mod`).

## Pros and cons of the options

### Build it with all-MiniLM-L6-v2

- Good, because it moves the right note from place 2 or 3 to place 1 more often: 23 calls against 7 (p = 0.005) on the agents' searches of experiments 09 and 14, with full matches first.
- Bad, because among the first 3 it found none more there (5 against 11 calls, p = 0.2), and alone it found fewer (5 against 16, p = 0.03).
- Bad, because the program grows from 26.0 to 44.6 MB, the model is a 91 MB download, memory peaks at about 320 MiB, and a note costs 19 to 276 ms to write (24 and 4 threads). hugot 0.8.6 does not cut a text at the model's length, and 0.9.1 is no longer a static program.

### A model for many languages

- Bad, because it is a 479 MB download and takes 1.7 GB of memory, its tokenizer needed a patch to give the reference vectors, and it did no better on agents' searches.

### An outside service

- Bad, because it gets the text of the notes, needs an account and a network, and nothing measured asks for it. The owner keeps it only as the user's choice (draft ADR 0030).

## More information

- Experiment: `~/DEV/aphelion-poc/16-meaning-search/README.md`, 2026-12-27: 330 search calls of experiments 09, 11 and 14, scored by each experiment's own definition of the right note, and 300 public questions of experiment 08 against 5,000 posts. Main's word search at 0c9ee52 through a test harness. Costs on an AMD Ryzen 9 7900X. Tables in `openspec/changes/archive/*-4-knowledge-search-by-meaning-*/design.md`, D1.
- Limits: the agents' projects are made up and small (7 to 18 notes, 11 distinct right notes), many calls share a right note, so the p values are too optimistic; the model for many languages was tested on English only.
- Model: all-MiniLM-L6-v2, Apache-2.0, https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2. Runtime: github.com/knights-analytics/hugot v0.8.6 (checked 2026-12-27).
