# Tasks

This change builds on #98 and starts when that is merged.

Acceptance criteria (AC) are numbered in the order issue #3 lists them: AC1 a label without `#` is from the fixed list, a tag with `#` was made up by an agent, both separate, and each tag records who added it; AC2 that rule is in the spec, in the ADR about labels and in the user documentation with an example, and the list in the code points to the ADR; AC3 supersede and retract never delete rows, and "as of" returns the fact valid then; AC4 two agents' writes about one file meet on one thing; AC5 a failed write leaves nothing behind; AC6 every write returns similar active nodes and never merges or deletes; AC7 FTS5 operator characters do not error; AC8 default search hides superseded and retracted nodes, history marks them, PoC 03 demo scenes 2 and 3 pass as tests; AC9 every node and link carries provenance; AC10 search works with nothing configured. "D n" is a section of design.md. A requirement is named in quotes. Every test runs under `go test -race ./...`. Tests use general examples, such as a shop with a frontend and a backend; only the PoC 03 demo data is about aphelion.

## 1. Owner decisions

- [x] 1.1 Record the owner's answers of 2026-12-25 and 2026-12-26 in the spec delta, design.md and draft ADRs 0030 and 0034; verify that no "Open decision" label is left and that `openspec validate 3-knowledge-graph-schema-write-link-supersede-retract-and-keyword-search --strict` passes

## 2. Tables (D7, D8)

- [ ] 2.1 Add migration 2 with the tables of D8 to the migration runner of #98; verify tests from an empty database and from one at version 1 whose repositories and projects are all kept
- [ ] 2.2 Let the message of a database that cannot be used say that knowledge is off, as in D7; verify tests for both scenarios of "Knowledge is off while the database cannot be used"

## 3. Writing (knowledge spec; D3, D4, D6; draft ADRs 0030 and 0034)

- [ ] 3.1 Add `internal/kb` with the two fixed lists of labels in one place that points to ADR 0030 (AC2), the ids, the names of D3 and the tags; verify table tests for every scenario of "File paths are tidied", "Every other name is taken as it is", "Things carry their repository" and "Tags are free and record who added them", for unknown labels, and an import-boundary test that the package imports no adapter (ADR 0013)
- [ ] 3.2 Add the index of D5: folding by SQLite's tokenizer, the hidden column and `words`; verify tests for camel case, snake case, paths, each script of D5 and a mix of two scripts, and that no answer holds the hidden column; report in the pull request how large the database is for the notes of task 4.7, compared with their text
- [ ] 3.3 Implement write in one transaction with provenance on every node, link and tag, an injected clock, and branch and commit from the folder; verify tests that two agents' writes about one file meet (AC4), also from a worktree and by a full path, that the same file name in two repositories of a project makes two things, that a folder without git works, that everything a write creates carries its provenance and a call without it is refused (AC9), and that a write that fails at any part leaves nothing (AC5)
- [ ] 3.4 Implement link, tag, supersede and retract; verify tests for a duplicate, an unknown label, a link to itself, a node of another project (404), an *about* link to a file and to a name, a tag added by a second agent with its own provenance (AC1), supersede by both ways, closing a closed node (409, `expired_at` unchanged) and a thing (400), the nodes that depend on a closed one, and the provenance of whoever closed it
- [ ] 3.5 Add the schema test of ADR 0006: write nodes, tags and links, supersede one node and retract another, and check that every row is still there unchanged (AC3)
- [ ] 3.6 Implement get and neighbors; verify tests for each scenario of "Get returns one node with its history" and "Neighbors lists the links of a node", and that an answer shows tags with `#` and labels without (AC1)

## 4. Searching (knowledge spec; D5)

- [ ] 4.1 Implement the steps for one word, with the rules for numbers and short words; verify a table test with every scenario of "Each word is looked up in steps", "A looser step never changes a number", "Very short words are not guessed", "Names and paths are found by their parts" and "Text without spaces between words is found", among them a typo, a partial file name, a part of an identifier, an accent and Japanese; report in the pull request how long an unknown word takes in a project that holds every word of an English dictionary
- [ ] 4.2 Implement the search for one phrasing: common words with a pointer to ADR 0030, notes with all the words first, the words of the answer, `missing`, and what contradicts a result; verify tests for the scenarios of "Notes with all the words come first", "Word order, age and use do not count", "The answer says how each word was found", "Common English words are left out of the query" and "A result shows what contradicts it", and that every query of "No query can break the search" answers without an error (AC7)
- [ ] 4.3 Implement several phrasings, the numbers, `start` and the suggestions; verify tests for every scenario of "One search can ask in several wordings", "Several phrasings are merged by the best place", "The caller decides how many results it gets", "An answer says how to get the rest" and "An answer says what to try next"
- [ ] 4.4 Implement the views, the hidden list and the filters; verify tests for each view's edges (a time equal to `recorded_at`, `expired_at`, `valid_from` and `valid_to`), each hidden reason, and every scenario of "Search returns decisions and notes unless asked for more" and "Search can be narrowed to one thing"
- [ ] 4.5 Add the PoC 03 demo data as a fixture, written through the API with the injected clock: *decision* and *note* as they are, `file:` refs as files, issues as names, `supersedes` as *replaces*, `links_to` as *related to*, no ticket, branch or commit; verify scenes 1 to 4 as tests in the form the spec gives them (AC3, AC8)
- [ ] 4.6 Implement the similar nodes, names and tags of a write; verify tests with PoC 03 scene 5 (the fsnotify note is listed for the inotify note, both unchanged), a closed node not offered, a linked node listed with its link, another number asked for, every scenario of "New things come with similar names" and "New tags come with similar tags", and that no write changes or deletes another row (AC6)
- [ ] 4.7 Add the notes and questions of `~/DEV/aphelion-poc/08-knowledge-search/` as a test that prints how many questions have a right note among the first 3 and fails below 38 of 43, the result of D5; verify it passes
- [ ] 4.8 Test the knowledge base with the projects of #98; verify every scenario of "Every call works inside the project of its folder", with real git repositories for the worktree and the two false claims, and of "Notes come along when their repository joins or leaves a project", and that nodes, links and tags are unchanged by each join and leave

## 5. API and documentation

- [ ] 5.1 Mount the `/kb/` handlers on the hub's socket with their errors; verify tests through a real `internal/hub` on a Unix socket for each call and each status (400, 404, 409, 503), that a search works with nothing configured (AC10), that a note is still there after the daemon starts again, and that the existing `/sessions` and `/projects/` tests still pass
- [ ] 5.2 Add the line about shared notes to the output of `aphelion project join`; verify the `cmd/aphelion` test for the output of D7
- [ ] 5.3 Write `docs/knowledge.md` for users: the labels and what each does, and the rule for tags with an example, such as a decision with the label *decision* and the tags `#payments` and `#checkout`, saying that a label without `#` comes from aphelion's fixed list and a tag with `#` was made up by an agent (AC2); then how a search finds words, and each call with an example, with a link to `docs/projects.md` for what a project is; verify that a test sends each example request and gets the documented answer's shape
- [ ] 5.4 Update `docs/daemon.md` and `docs/projects.md` (what is off when the database cannot be used, and that notes come along), `README.md` (status) and `docs/product/overview.md` (labels and search as built, with ADRs 0030 and 0034); verify the message matches the tests of task 2.2

## 6. Integration

- [ ] 6.1 Run `make check`; verify it passes, and that each named constant points to a requirement or an ADR
- [ ] 6.2 Run `go test -race ./...` and look at the coverage report in CI; verify both pass

## Workflow follow-up

- Archive the change in the same pull request (ADR 0004) and verify `openspec validate --strict` passes after the archive.
