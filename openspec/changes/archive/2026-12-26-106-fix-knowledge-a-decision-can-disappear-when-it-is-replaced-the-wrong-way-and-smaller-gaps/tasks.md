# Tasks

## 1. A closed node cannot replace

- [x] 1.1 `closeBy` refuses with 409 when the new node is not `active` (D1). Verify: a test where B replaced A, then `supersede` old B new A and `link` A *replaces* B both answer 409, nothing changes, and a current search returns B.

## 2. Times of a supersede

- [x] 2.1 `closeBy` sets `valid_to` to the new node's `valid_from` if that is later than the old one's, else to the time of the call, and refuses with 409 when the old node has not started (D3). Verify: tests for the scenarios "Replacement that starts later" and "Old node that has not started", by supersede, link and write.
- [x] 2.2 A second supersede of a node whose replacement has not started answers 409 with an `error` that names that replacement and its start and says to retract it first; a retract answers the same (D4). Verify: test for "Second replacement planned".

## 3. Views

- [x] 3.1 `viewReason`: as of T, a superseded node counts as expired only from its `valid_to` on; current is as of the time of the call (D2). Verify: tests with the hub's clock before, at and after the start, in the current view and as of 2027-01-10 and 2027-02-01; the existing view, demo and history tests pass unchanged.
- [x] 3.2 A replacement valid from the past changes nothing (D5). Verify: test for "Replacement valid from the past".

## 4. Data and statement

- [x] 4.1 `replacement` on `Result` and `GetResult` for a node in force with a replacement that has not started, from its *replaces* link that has not expired; the note instead of id and title when the replacer's repository left (D5). Verify: tests for "Old decision in a search", "History", "Replacement in a repository that left" and "After the start".
- [x] 4.2 `replaces` on the coming node, in search results, hidden results and `get` (D5). Verify: tests for "Words that only the coming decision holds" and "Reading one node by its id".
- [x] 4.3 `notice`, the first field of `SearchResult` and `GetResult`, one line for each pair in the order of first appearance, titles with `%q`, the date alone at midnight UTC (D6). Verify: tests for every scenario of "A coming replacement comes with a statement at the top", including a title with a quote, a line break, U+202E and U+200B.
- [x] 4.4 Titles in `notice` have every default-ignorable character escaped, by the properties of Go's `unicode` package (D6). Verify: a test over all characters of the property, and titles in several languages that stay as they are.

## 5. A replacement that is retracted before it starts

- [x] 5.1 Retracting a node before its `valid_from` reopens each node that it was to replace: `active`, empty `valid_to` and `expired_at`; `Closed.Reopened` names them (D4). Verify: tests for "Retracted before its start", "Another plan instead" and "Retracted after its start".
- [x] 5.2 The node that superseded a node is the one whose *replaces* link has not expired (`replacedBy`, D11). Verify: test for "Replaced again".
- [x] 5.3 "Nothing is deleted" still holds: every row written stays, with its text and provenance. Verify: the existing test, extended by a reopen.
- [x] 5.4 Migration 0003 reopens a node whose replacement an earlier version retracted before its start, changes no other node, and gives the *replaces* links their times (D9, D11). Verify: a migration test, and by hand a database written by the code of main.
- [x] 5.5 `TestAnySequenceOfCalls` (D10). Verify: it fails at c6f2d69 and at 52004e9 with what the reviews of #120 found, passes now, and fails for each rule of D1 to D5 and D11 that is taken out.
- [x] 5.6 A *replaces* link is valid from the `valid_to` of the old node, and expires when a plan is retracted; every reader takes the link that has not expired (D11). Verify: tests for "Old node retracted after its plan", also with the repository of the plan gone, and "Plan and retracted plan".

## 6. Smaller gaps

- [x] 6.1 The comment of `foldSlots` cites design.md of change 3, D11 (D7). Verify: by reading.
- [x] 6.2 `docs/knowledge.md` names the two limits of item 4 in simple words (D8), and describes the coming replacement: what a search shows before and after the start, `replacement`, `replaces`, `notice`, `reopened`, and the 409s. Verify: by reading.

## 7. Integration

- [x] 7.1 Run `make check` and `openspec validate 106-fix-knowledge-a-decision-can-disappear-when-it-is-replaced-the-wrong-way-and-smaller-gaps --strict`. Verify: both exit 0.

## Workflow follow-up

- Archive the change with `openspec archive` inside this pull request (ADR 0004), then run `openspec validate --all --strict`.
