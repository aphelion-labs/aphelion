# Design

## Context

See proposal.md for why. The issue's description (vectors from Voyage AI or Cloudflare, reciprocal rank fusion, a walk along weighted links) was changed twice by the owner: on 2026-12-25 to a small model on the user's own machine, off until the user turns it on (draft ADR 0030), and on 2026-12-27 to "measure again first, on what agents really ask; 'not worth it now' is a valid result". Already decided if it were built: on the user's machine, off by default, no cgo and one static program (ADR 0002), an outside service only as the user's choice, lists merged by the best place without the constant 60.

The measurement is a throwaway experiment, `~/DEV/aphelion-poc/16-meaning-search/` (README, scripts, results), run on 2026-12-27 on one machine (AMD Ryzen 9 7900X, 24 threads). Word search is main's own code at 0c9ee52, called through a test harness in a copy of the repository; nothing in this repository changed for it. No agent was started and no text was sent to any service.

## Goals / Non-Goals

**Goals:**

- Answer the owner's question with numbers: does a small local model add enough to what agents ask?
- If not, say what the numbers point to instead, and leave the choice to the owner.

**Non-Goals:**

- Building search by meaning, vectors, a merge with a list by meaning, the walk along links, retrieval modes or an evaluation harness (D1, D3).
- Any change to how words are looked up or ranked. D2 changes only where an answer without a count ends.

## Decisions

### D1. No search by meaning now (draft ADR 0055)

**What was measured.** Two sets of questions:

- **A, what agents really asked**: every search call of the runs that count in experiments 09, 11 and 14, with all phrasings of each call, against the notes that run's server held (16, 7 and 18 notes). The right note comes from each experiment's own definition of what counts as right, never from a new judgement: 09 the replaced decision, for calls of the last request (216 calls); 11 the four real decisions of the task (67); 14 the decision the task needed (47). 330 calls; 1,224 calls of 09's earlier requests and 18 of 14 name no right note and are not scored.
- **B, independent**: the 300 public programmer questions of experiment 08 (`mteb/cqadupstack-programmers`, drawn with 08's seed) against 5,000 posts, once as asked, and once with two more phrasings written from the question alone, without seeing the posts.

The model is all-MiniLM-L6-v2 (Apache-2.0, English). A note is embedded as its title and body. "Flat" merges the word list and the model list by the best place; "all-first" puts the nodes that hold all the words of a phrasing first, as main does.

Right note at place 1 / among the first 3 / among the first 10:

| Set | n | Words (main) | Model | Flat | All-first |
|---|---|---|---|---|---|
| A, 09 and 14 | 263 | 172 / 252 / 262 | 181 / 241 / 261 | 192 / 243 / 262 | 188 / 246 / 262 |
| A, 11 | 67 | 17 / 67 / 67 | 64 / 67 / 67 | 54 / 67 / 67 | 52 / 67 / 67 |
| A, all | 330 | 189 / 319 / 329 | 245 / 308 / 328 | 246 / 310 / 329 | 240 / 313 / 329 |
| B, one phrasing | 300 | 96 / 133 / 175 | 125 / 184 / 227 | 121 / 178 / 225 | 119 / 176 / 222 |
| B, three phrasings | 300 | 101 / 137 / 198 | 133 / 197 / 239 | 138 / 191 / 231 | 122 / 174 / 227 |

Against words alone, calls that only the option gets right / only words get right (exact McNemar p):

| | Model @1 | Model @3 | Flat @1 | Flat @3 | All-first @1 | All-first @3 |
|---|---|---|---|---|---|---|
| A, 09 and 14 | 36 / 27 (0.31) | 5 / 16 (0.03) | 37 / 17 (0.009) | 5 / 14 (0.06) | 23 / 7 (0.005) | 5 / 11 (0.2) |
| B, one phrasing | 50 / 21 | 63 / 12 | 29 / 4 | 50 / 5 | 25 / 2 | 48 / 5 |
| B, three phrasings | 54 / 22 | 70 / 10 | 44 / 7 | 58 / 4 | 22 / 1 | 40 / 3 |

Cells of B without a p value are all p < 0.001. In set A only 11 calls miss the first 3 with words alone, so there is little to gain; the model moves the right note from place 2 or 3 to place 1 (all-first 23 against 7), and finds none more among the first 3. Set A's p values are too optimistic, because many calls share one of only 11 right notes.

**What the agent saw.** Main's answer without a count held the right note in 298 of 330 calls, with words alone and with all-first alike: 0 gained, 0 lost. No session lost the decision: in 09, each of the 11 sessions whose last request never showed the right note had seen it in an earlier request; in 14, both such sessions found it, as the experiment's own score says; in 11, none.

**What it costs** (hugot v0.8.6, pure Go, `CGO_ENABLED=0`; 24 threads / 4 threads):

| | all-MiniLM-L6-v2 | paraphrase-multilingual-MiniLM-L12-v2 |
|---|---|---|
| Download | 90.9 MB | 479.4 MB |
| aphelion program | 26.0 to 44.6 MB, still static | the same |
| Memory at the peak | 310 to 320 MiB | 1,662 to 1,670 MiB |
| One phrasing of 5 words | 8 / 13 ms | 16 / 28 ms |
| Writing a note of 156 / 1,471 characters | 19 / 40 ms, 84 / 276 ms | 33 / 82 ms, 84 / 265 ms |
| 1,000 posts of B from scratch | 58 / 185 s | 57 / 217 s |
| Same vectors as the reference in Python | yes | only with a patched tokenizer |

hugot 0.8.6 does not cut a text at the model's length, so the caller would have to. 0.9.1 has the tokenizer fix but links GPU code and is no longer static. The model for many languages was measured on English text only; it did no better than the English one in A, and worse in B.

**Decision.** Not now: in A it adds nothing that the agent would have seen, and it costs 71% more program, a download, a third of a gigabyte of memory and time on every write. B shows where it would pay: many long notes asked about in other words. It is looked at again when the owner or other users notice that agents miss notes (owner decision, 2026-12-27).

**Options considered:**

1. Build it as already decided (all-MiniLM-L6-v2, off until turned on). Rejected for now: no gain on agents' searches, the costs above.
2. Build it for many languages. Rejected: 479 MB, 1.7 GB of memory, a patched tokenizer, no measured gain.
3. An outside service. Rejected: the owner keeps it only as the user's choice, and nothing measured asks for it.
4. Not now, measure again later. Chosen.

### D2. The answer without a count is filled up to 10 (draft ADR 0056)

**Why.** Of the 32 calls in A whose answer missed the right note, 31 had it at place 2 to 4 of word search's own order; the answer stopped after the nodes that hold all the words of a phrasing. 31 of the 32 were calls in two to seven phrasings: one phrasing's full matches end the answer before the best partial match of another. Agents ask in several phrasings because the search tool's description tells them to (`internal/mcp/read.go`, #7), so the rule cuts off what they asked for.

**Options**, measured with words alone on the same calls (right note in the answer / only this cut / only main's cut, p / results on average and at most / bytes of the hub's answer on average and at most):

| Set | Cut | In the answer | Against main | Results | Bytes |
|---|---|---|---|---|---|
| A (330) | main: stop after the full matches | 298 | | 3.9 / 10 | 2,502 / 5,647 |
| | fill: up to 10 | 329 | 31 / 0, p < 0.001 | 7.2 / 10 | 3,808 / 5,821 |
| | each: also every phrasing's first result | 324 | 26 / 0, p < 0.001 | 4.6 / 10 | 2,778 / 5,647 |
| B, one phrasing | main | 161 | | 7.5 / 10 | 9,395 / 16,320 |
| | fill | 175 | 14 / 0, p < 0.001 | 10.0 / 10 | 12,127 / 16,908 |
| | each | 161 | 0 / 0 | 7.5 / 10 | 9,395 / 16,320 |
| B, three phrasings | main | 158 | | 6.2 / 10 | 8,688 / 16,978 |
| | fill | 198 | 40 / 0, p < 0.001 | 10.0 / 10 | 12,816 / 17,973 |
| | each | 172 | 14 / 0, p < 0.001 | 8.4 / 95 | 11,667 / 136,028 |

1. **Keep main's cut.** Good, because answers stay shortest and no session lost a decision. Bad, because the agent needs another call, which it made each time here.
2. **Fill up to 10.** Proposed. Good, because it never loses a note that main shows, finds the most, needs no new number (10 is the owner's default, issue #3, 2026-12-25), and the answer stays within the agent tool's 10,000 bytes on A at most 5,821. Bad, because answers are longer, 1.3 KB on average on A, and the "partial matches do not fill it up" decision of 2026-12-25 is reversed. In B, answers already pass 10,000 bytes with main; the tool cuts them whole and says so (draft ADR 0048).
3. **Each phrasing's first result too.** Good, because it adds little text. Bad, because it has no limit without a new number: up to 95 results and 136 KB in B.

With the fill, the list of hidden nodes, which follows the count rules for results (requirement "Hidden nodes are listed with the reason"), is filled the same way. Its scenarios do not change.

The owner chose the fill on 2026-12-27; it replaces their decision of 2026-12-25 that partial matches do not fill an answer up.

### D3. What of the issue's description is still needed

| Item | Here | Why |
|---|---|---|
| Vectors, the `vec0` table, `VectorIndex` and its in-memory scan | not built | D1 |
| Embedder interface, Voyage and Workers AI, their contract tests, backfill | not built | D1; an outside service only as the user's choice (draft ADR 0030) |
| Reciprocal rank fusion and its k | not built | lists are merged by the best place (draft ADR 0030) |
| Walk along typed, weighted links, hop count, weights, paths per result | not built | a search that hits a replaced decision already lists it as hidden with the decision that replaced it (PoC 03 scene 1, a test since #3), and agents follow links with `neighbors` since #7; nothing measured asks for more |
| Retrieval modes for an evaluation harness | not built | there is one mode; the harness of ADR 0006 waits for a second |
| Search with no model returns words and links | holds | requirement "Search needs no language model and no network", tested since #3 |

The issue's open decisions about the model, the provider, training on note text, credentials, timeouts, batch size and a distance cut-off fall away with D1.

## Numbers

| Number | Source |
|---|---|
| 10 results without a count | owner, issue #3, 2026-12-25 (draft ADR 0030) |
| 10,000 bytes of an agent tool's answer | owner, issue #7, 2026-12-26 (draft ADR 0048) |
| every measured value above | experiment 16, 2026-12-27 |

D2 brings no new number. Search by meaning is looked at again when the owner or other users notice that agents miss notes (owner decision, 2026-12-27); draft ADR 0055 says so.

## Risks / Trade-offs

- [Set A is small: made-up projects of 7 to 18 notes, 11 distinct right notes, mostly Haiku in 09 and 11] → B is an independent check; ADR 0055 says what would bring the question back.
- [B's extra phrasings were written by one agent that knew a word search would read them] → a best case for words, which still gained only 133 to 137.
- [The fill gives an agent more partial matches to read] → they come after every full match, and each says which words it lacks.
- [Larger projects may need meaning more] → looked at again when users notice missed notes (draft ADR 0055).

## Migration Plan

No data changes. A client that relied on a default answer ending after the full matches reads `with_all_words` instead.
