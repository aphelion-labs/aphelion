# Tasks

This change builds on #98, which is merged.

Acceptance criteria (AC) are numbered in the order issue #3 lists them: AC1 a label without `#` is from the fixed list, a tag with `#` was made up by an agent, both separate, and each tag records who added it; AC2 that rule is in the spec, in the ADR about labels and in the user documentation with an example, and the list in the code points to the ADR; AC3 supersede and retract never delete rows, and "as of" returns the fact valid then; AC4 two agents' writes about one file meet on one thing; AC5 a failed write leaves nothing behind; AC6 every write returns similar active nodes and never merges or deletes; AC7 FTS5 operator characters do not error; AC8 default search hides superseded and retracted nodes, history marks them, PoC 03 demo scenes 2 and 3 pass as tests; AC9 every node and link carries provenance; AC10 search works with nothing configured. "D n" is a section of design.md. A requirement is named in quotes. Every test runs under `go test -race ./...`. Tests use general examples, such as a shop with a frontend and a backend; only the PoC 03 demo data is about aphelion.

## 1. Owner decisions

- [x] 1.1 Record the owner's answers of 2026-12-25 and 2026-12-26 in the spec delta, design.md and draft ADRs 0030 and 0034; verify that no "Open decision" label is left and that `openspec validate 3-knowledge-graph-schema-write-link-supersede-retract-and-keyword-search --strict` passes

## 2. Database and folders (D3, D7, D8, D10)

- [x] 2.1 Add `internal/hubdb/migrations/0002_knowledge.sql` with the tables of D8; verify tests from an empty database and from one at version 1 whose rows in `repositories` are all kept
- [x] 2.2 Let the message in `internal/hubdb/off.go` also name knowledge, as in D7; verify tests for both scenarios of "Knowledge is off while the database cannot be used", and that the existing tests of the message still cover every reason
- [x] 2.3 Let the daemon start without `HOME` when nothing else needs it (`defaultDaemonEnv` in `cmd/aphelion/main.go`; hub requirement "A database that cannot be used turns off only what needs it"); verify `cmd/aphelion` tests with `HOME` unset and `CLAUDE_CONFIG_DIR` set: with `XDG_DATA_HOME` a project can be joined, and without it the daemon starts, answers `GET /sessions`, and the message says to set `HOME` or `XDG_DATA_HOME`
- [x] 2.4 Let `project.Recognise` also return the folder where its search stopped, and add the project of a folder, with a row added by the first write only; verify tests for a main folder, a subfolder, a worktree, a submodule, a bare repository, a separate git directory and a folder without git, that `join` and `leave` keep the row's `id`, and that all tests of #98 still pass
- [x] 2.5 Read branch and commit as in D10; verify tests with real git repositories for a branch, a new branch without a commit, a detached `HEAD`, a packed branch, a worktree, a submodule, a separate git directory and the `reftable` format (both empty), and that a downloaded folder gets neither another repository's branch or commit nor a line of any other file: by a `.git` file or link that names it, a `HEAD` that names a path outside, a linked `refs` folder, and a pipe

## 3. Writing (knowledge spec; D3, D4, D6; draft ADRs 0030 and 0034)

- [x] 3.1 Add `internal/kb` with the two fixed lists of labels in one place that points to ADR 0030 (AC2), the ids, the names of D3 with the recognition of 2.4, and the tags; verify table tests for every scenario of "File paths are tidied", "A file's repository is found like a folder's", "A name that could stand for another one is refused", "Every other name is taken as it is", "Things carry their repository" and "Tags are free and record who added them", for unknown labels, and an import-boundary test that the package imports no adapter (ADR 0013)
- [x] 3.2 Add the index of D5: folding by SQLite's tokenizer, the hidden column and `words`; verify tests for camel case, snake case, paths, each script of D5 and a mix of two scripts, and that no answer holds the hidden column; report in the pull request how large the database is for the notes of task 4.7, compared with their text
- [x] 3.3 Implement write in one transaction with provenance on every node, link and tag, an injected clock, and the branch and commit of 2.5; verify tests that two agents' writes about one file meet (AC4), also from a worktree and by a full path, that the same file name in two repositories of a project makes two things, that a folder without git works, that everything a write creates carries its provenance and a call without it is refused (AC9), and that a write that fails at any part leaves nothing (AC5)
- [x] 3.4 Implement link, tag, supersede and retract; verify tests for a duplicate, an unknown label, a link to itself, a node of another project (404), an *about* link to a file and to a name, a tag added by a second agent with its own provenance (AC1), supersede by both ways, closing a closed node (409, `expired_at` unchanged) and a thing (400), the nodes that depend on a closed one, and the provenance of whoever closed it
- [x] 3.5 Add the schema test of ADR 0006: write nodes, tags and links, supersede one node and retract another, and check that every row is still there unchanged (AC3)
- [x] 3.6 Implement get and neighbors; verify tests for each scenario of "Get returns one node with its history" and "Neighbors lists the links of a node", and that an answer shows tags with `#` and labels without (AC1)

## 4. Searching (knowledge spec; D5)

- [x] 4.1 Implement the steps for one word, with the rules for numbers and short words; verify a table test with every scenario of "Each word is looked up in steps", "A looser step never changes a number", "Very short words are not guessed", "Names and paths are found by their parts" and "Text without spaces between words is found", among them a typo, a partial file name, a part of an identifier, an accent and Japanese; report in the pull request how long an unknown word takes in a project that holds every word of an English dictionary
- [x] 4.2 Implement the search for one phrasing: common words with a pointer to ADR 0030, notes with all the words first, the words of the answer, `missing`, and what contradicts a result; verify tests for the scenarios of "Notes with all the words come first", "Word order, age and use do not count", "The answer says how each word was found", "Common English words are left out of the query" and "A result shows what contradicts it", and that every query of "No query can break the search" answers without an error (AC7)
- [x] 4.3 Implement several phrasings, the numbers, `start` and the suggestions; verify tests for every scenario of "One search can ask in several wordings", "Several phrasings are merged by the best place", "The caller decides how many results it gets", "An answer says how to get the rest" and "An answer says what to try next"
- [x] 4.4 Implement the views, the hidden list and the filters; verify tests for each view's edges (a time equal to `recorded_at`, `expired_at`, `valid_from` and `valid_to`), each hidden reason, and every scenario of "Search returns decisions and notes unless asked for more" and "Search can be narrowed to one thing"
- [x] 4.5 Add the PoC 03 demo data as a fixture, written through the API with the injected clock: *decision* and *note* as they are, `file:` refs as files, issues as names, `supersedes` as *replaces*, `links_to` as *related to*, no ticket, branch or commit; verify scenes 1 to 4 as tests in the form the spec gives them (AC3, AC8)
- [x] 4.6 Implement the similar nodes, names and tags of a write; verify tests with PoC 03 scene 5 (the fsnotify note is listed for the inotify note, both unchanged), a closed node not offered, a linked node listed with its link, another number asked for, every scenario of "New things come with similar names" and "New tags come with similar tags", and that no write changes or deletes another row (AC6)
- [x] 4.7 Add the notes and questions of `~/DEV/aphelion-poc/08-knowledge-search/` as a test that prints how many questions have a right note among the first 3 and fails below 38 of 43, the result of D5; verify it passes
- [x] 4.8 Test the knowledge base with the projects of #98; verify every scenario of "Every call works inside the project of its folder", "Notes come along when their repository joins or leaves a project" and "A link that leads out of the project is not shown", with real git repositories, and that nodes, links and tags are unchanged by each join and leave
- [x] 4.9 Test every knowledge call from a downloaded folder; verify every scenario of "A downloaded folder reaches only its own notes", and with the folders of `internal/project/download_test.go` that no answer holds a node, name, tag, number, branch or commit of the other project, and that no row of it changed

## 5. API and documentation

- [x] 5.1 Mount the `/kb/` handlers on the hub's socket with their errors; verify tests through a real `internal/hub` on a Unix socket for each call and each status (400, 404, 409, 503), that a search works with nothing configured (AC10), that a note is still there after the daemon starts again, and that the existing `/sessions`, `/tickets` and `/projects/` tests still pass
- [x] 5.2 Add the line about shared notes to the output of `aphelion project join`; verify the `cmd/aphelion` test for the output of D7 and the examples in `docs/projects.md`
- [x] 5.3 Write `docs/knowledge.md` for users: the labels and what each does, and the rule for tags with an example, such as a decision with the label *decision* and the tags `#payments` and `#checkout`, saying that a label without `#` comes from aphelion's fixed list and a tag with `#` was made up by an agent (AC2); then how a search finds words, and each call with an example, with a link to `docs/projects.md` for what a project is; verify that a test sends each example request and gets the documented answer's shape
- [x] 5.4 Update `docs/daemon.md` (what the database holds, the message, and starting without `HOME`) and `docs/projects.md` (that knowledge is built, and that notes come along), `README.md` (status) and `docs/product/overview.md` (labels and search as built, with ADRs 0030 and 0034); verify the message matches the tests of task 2.2

## 6. Integration

- [x] 6.1 Run `make check`; verify it passes, and that each named constant points to a requirement or an ADR
- [x] 6.2 Run `go test -race ./...` and look at the coverage report in CI; verify both pass

## 7. After the review of pull request #87 (2026-12-26)

- [x] 7.1 Let no character make a call fail (D5); verify tests that send each kind of special character, inside, before and after a word and alone, in every field and query, and pasted program output
- [x] 7.2 Count a slip between the forms of a word (D5); verify every scenario of "A slip counts between the forms of a word" and the experiment of task 4.7 before and after
- [x] 7.3 Refuse a link to an id that the write is about to give, and take the names of things that left the project out of the index and the words, in both directions, for `join` and `leave` (D5); verify the scenarios "Id that the write is about to give" and "Name of a thing that left"
- [x] 7.4 Say in the answer to a read nothing about saving, and "1 node"; verify tests for each reading call and each suggestion
- [x] 7.5 Let reading never wait for writing, keep in the write transaction only what belongs together, stop the work of a caller that leaves, and limit the size of a request (D7, D11); verify every scenario of the hub requirements "Reading never waits for writing" and "Requests are limited in size" and of "A caller that leaves stops its work" with tests that do not depend on the speed of the machine, and put measurements with 1,000, 3,000 and 10,000 files into D11
- [x] 7.6 Make the tests of `internal/kb` faster without testing less; report the time before and after in the pull request

## Workflow follow-up

- Archive the change in the same pull request (ADR 0004) and verify `openspec validate --strict` passes after the archive.
