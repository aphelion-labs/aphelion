---
title: "Knowledge base: a short fixed list of labels beside free #tags, and a word search in steps; search by meaning runs on the user's machine (amends 0006)"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #3, 2026-12-25
---

# 0030 Knowledge base: a short fixed list of labels beside free #tags, and a word search in steps; search by meaning runs on the user's machine (amends 0006)

> Amended by ADR 0055 (2026-12-27, issue #4): no search by meaning is built, and what this record says of it is only the frame for a later attempt. Amended by ADR 0056 (2026-12-27, issue #4): an answer without an asked-for number is filled with partial matches up to 10. The labels, the tags and the steps of the word search stay.

## Context and problem statement

ADR 0006 left open the lists of node kinds and edge types, and it searches with whole words joined to vectors from an outside service, Voyage AI or Cloudflare. It took over PoC 03's retrieval numbers as open decisions. On 2026-12-25 the owner found three things missing: how an agent's own labels are kept apart from aphelion's, a word search that is robust against typos and partial names, and a way to search by meaning that does not send the notes away. Which labels are fixed, how does a search find words, and what comes after it?

## Decision drivers

- aphelion is used for any kind of project (ADR 0033), so a list made for one way of working does not fit.
- A reader must see at once whether a word comes from aphelion or from an agent.
- An agent does not know how a note is worded, and gives up when a search finds nothing.
- An agent must know how good a match is, or it takes a wrong note for the answer.
- No tuned number, because there is nothing yet to tune against.
- The text of the notes stays on the user's machine unless the user decides otherwise.

## Considered options

Labels:

1. PoC 03's eight kinds and ten edge types.
2. The longer list of the 2026-10-15 research sketch.
3. A short fixed list, and free tags in a field of their own.
4. Free labels only.

Word search:

1. Whole words, any of them counts, ranked by BM25 (first version of issue #3).
2. Pieces of three letters (FTS5's trigram index).
3. Letters in the same order, as in a fuzzy finder.
4. Each word in steps: whole word, beginning, one slip, parts; notes with all the words first.

Search by meaning:

1. An outside service, as ADR 0006 says.
2. A small language model on the user's own machine.
3. None.

## Decision outcome

Labels 3 and word search 4 (owner, issue #3, 2026-12-25). Search by meaning, if it comes, on the user's own machine and off until the user turns it on (owner, issue #4, 2026-12-25); the language model of option 2 is not decided (owner, issue #4, 2026-12-27).

### Labels and tags

- Nodes are a *decision*, a *note* or a *thing*. Links are *replaces*, *contradicts*, *about*, *depends on* or *related to*. This list replaces the kinds and edge types that ADR 0006 names as examples.
- **A label is on the list only if aphelion does something with it.** *note* and *related to* stand for everything else.
- **A label without `#` comes from this fixed list. A tag with `#` was made up by an agent.** They are separate fields, they look different wherever aphelion shows them, and each tag records which agent added it. For example, a decision about payments has the label *decision* and the tags `#payments` and `#checkout`.
- A new tag comes back with similar tags in use, so that an agent can reuse one. Nothing is merged.
- The list is in one place in the code, which points to this record. Adding a label means adding what aphelion does with it, and a record that amends this one.
- A trial with 101 notes from seven kinds of projects found no missing label. One candidate, *open question*, has no behaviour yet, so it stays a tag.

### Word search

- Each word is looked up as a whole word (without capital letters, accents and English endings), then as the beginning of a word, then one slip away, then by its parts. The first step that finds it counts, and the answer names every step but the first. Words in no note are named.
- A slip is one letter too many, missing, wrong, or swapped with its neighbour. Digits are never changed. A word of two characters gets no slip, because one slip is half of it; a single character is looked up as it is.
- A slip also counts between two forms of a word: a word of a note counts without its plural, *-ing* or *-ed* ending too, and the typed word without a plural *s*. So `sesion` finds `sessions`, and `sesions` finds `session`. The typed word loses no other ending, because the rest is too often another word: with *-ing* and *-ed* gone too, an unrelated word of six letters found a wrong one in 18% of cases instead of 8% (5% before; design.md of change 3, D5, 2026-12-26).
- The parts of names, paths, and pairs of characters in scripts without spaces are kept in a hidden column of the index.
- Notes with all the words come first. If there are none, the answer says that it holds only partial matches. Without an asked-for number partial matches fill it up to 10 (ADR 0056; before, it stopped after the notes with all the words).
- Several phrasings in one call are merged by the best place in any list. No constant is needed.
- BM25 weighs every field the same. A note's age and use do not count: an old decision is valid until it is replaced.
- 65 common English words are left out of a query.
- An empty or partial answer says what to try next, and what a filter left out.
- 10 results and 5 similar notes unless the call asks for another number. The hub has no maximum; the size of an answer is limited by the agent's tool (#7).
- The similar notes of a write share whole words with it: there each word is looked up whole only, without the beginning, the slip and the parts. Those steps run for every word that no other note holds, so the write of a note of 1,000 words in a project of 104,000 different words took far too long, and they matched wrong words, such as `events` for `even` and `post` for `host` (issue #3, task 4.6, 2026-12-26). Similar names and similar tags use every step, for as many new names and tags as the answer can list, the first ones: each look reads the words of the project, and one call can name thousands of files (review of #87, 2026-12-26).

### Search by meaning (not built: ADR 0055)

- If it comes, it runs on the user's own machine and is off until the user turns it on. An outside service stays possible, only if the user chooses it. This replaces "Embeddings: Voyage AI and Cloudflare Workers AI" in ADR 0006.
- Merging by the best place in any list also takes the place of reciprocal rank fusion there, whose constant (k = 60) did no better in the experiment.

### Consequences

- Good, because three and five labels are few enough to choose right, and anything else fits a tag.
- Good, because typos, partial names, accents and languages without spaces work with SQLite alone.
- Good, because an agent sees which word was not found, and can ask again in other words.
- Good, because by default no text of a note leaves the machine.
- Bad, because a slip in a short word often leads to a different word. The answer names it, and it counts only when the word itself is in no note.
- Bad, because a question in quite different words still finds nothing, unless the agent asks in several wordings.
- Bad, because endings and common words are known for English only.
- Bad, because a second list of all words is kept beside the index.

### Confirmation

- Tests cover a typo, a swap, a typo in the plural, *-ing* and *-ed* form of a word and words that only look like such a form, a beginning, a partial file name, a part of an identifier, an accent, Japanese and Chinese, a number that is close to another, short words, several phrasings, and an empty and a partial answer.
- A test runs the experiment's 43 questions and fails below its result, 38 with a right note among the first 3.
- A test sends every FTS5 operator character and gets no error.
- A test checks that labels are shown without `#` and tags with it, and that each tag names the agent that added it.
- `docs/knowledge.md` explains the rule for `#` with an example.

## Pros and cons of the options

### PoC 03's lists

- Good, because they were tried on this project.
- Bad, because *issue*, *pr* and *symbol* are only useful to some projects, and its six types of link to such a thing all behave the same.

### The research sketch's lists

- Bad, because aphelion does nothing with most of them.

### Free labels only

- Good, because nothing is missing.
- Bad, because aphelion cannot act on a word that every agent spells differently.

### Whole words, any of them

- Good, because it is the smallest.
- Bad, because it found the right note for 30 of the 43 questions, against 38 with the steps, and could not say why something was not found.

### Pieces of three letters

- Good, because it finds the middle of a word.
- Bad, because words that merely share pieces match too, and Chinese or Japanese words are often shorter than three characters.

### Letters in the same order

- Good, because people know it from file pickers, where names are short.
- Bad, because a long note holds almost any short word's letters in order.

### An outside service for meaning

- Good, because its models are larger and need no memory here.
- Bad, because it gets the text of the notes, needs an account, and does not work offline.

### No search by meaning

- Bad, because on 300 public questions the word search found the right post in 44% of cases, and together with a small model in 60%.

## More information

- Experiment and trial: `~/DEV/aphelion-poc/08-knowledge-search/` (`README.md`, `steps.py`, `label_notes.txt`), 2026-12-25. Notes, questions and labels were written by one agent, so the numbers are hints.
- One slip as the usual typing error: F. J. Damerau, "A technique for computer detection and correction of spelling errors", 1964, over 80% of misspellings; read in secondary sources only.
- Elasticsearch, `fuzziness: AUTO`, allows no slip in terms of up to two characters: https://www.elastic.co/guide/en/elasticsearch/reference/current/common-options.html (checked 2026-12-25).
- Scripts without spaces: Unicode UAX #29, section 4, https://www.unicode.org/reports/tr29/, and UAX #14, class SA, https://www.unicode.org/reports/tr14/ (checked 2026-12-25).
- FTS5 `bm25()`, `unicode61`, `remove_diacritics` and `fts5vocab`: https://www.sqlite.org/fts5.html (checked 2026-12-25).
- PoC 03: `~/DEV/aphelion-poc/03-knowledge-graph/internal/kb/` (2026-10-15). Research sketch: `research/2026-10-15-followup/knowledge-base.json`.
- Change folder: `openspec/changes/archive/2026-12-26-3-knowledge-graph-schema-write-link-supersede-retract-and-keyword-search/design.md`, D4 and D5, owner decisions 7 to 10.
