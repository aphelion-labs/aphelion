# Tasks

## 1. A closed node cannot replace

- [x] 1.1 `closeBy` refuses with 409 when the new node is not `active` (D1). Verify: a test where B replaced A, then `supersede` old B new A and `link` A *replaces* B both answer 409, nothing changes, and a current search returns B.

## 2. Times of a supersede

- [x] 2.1 `closeBy` sets `valid_to` to the old node's own `valid_from` if it starts after the call, else to the new node's `valid_from` if that is later than the old one's, else to the time of the call (D3). Verify: tests for the scenarios "Replacement that starts later" and "Old node that has not started".
- [x] 2.2 A second supersede of a node whose replacement has not started answers 409 with an `error` that names that replacement and its start and says to supersede or retract it instead (D4). Verify: test for "Second replacement planned".

## 3. Views

- [x] 3.1 `viewReason`: as of T, a superseded node counts as expired only from its `valid_to` on; current is as of the time of the call (D2). Verify: tests with the hub's clock before, at and after the start, in the current view and as of 2027-01-10 and 2027-02-01; the existing view, demo and history tests pass unchanged.
- [x] 3.2 A replacement valid from the past changes nothing (D5). Verify: test for "Replacement valid from the past".

## 4. Data and statement

- [x] 4.1 `replacement` on `Result` and `GetResult` for a node in force with a replacement that has not started, from its latest *replaces* link; the note instead of id and title when the replacer's repository left (D5). Verify: tests for "Old decision in a search", "History", "Replacement in a repository that left" and "After the start".
- [x] 4.2 `replaces` on the coming node, in search results, hidden results and `get` (D5). Verify: tests for "Words that only the coming decision holds" and "Reading one node by its id".
- [x] 4.3 `notice`, the first field of `SearchResult` and `GetResult`, one line for each pair in the order of first appearance, titles with `%q`, the date alone at midnight UTC (D6). Verify: tests for every scenario of "A coming replacement comes with a statement at the top", including a title with a quote, a line break, U+202E and U+200B.

## 5. A replacement that ends before it starts

- [x] 5.1 Retracting or superseding a node before its `valid_from` reopens each node whose latest replacer it is and that is still `superseded`: `active`, empty `valid_to` and `expired_at`; `Closed.Reopened` names them (D4). Verify: tests for "Retracted before its start", "Replaced before its start" and "Retracted after its start", also through a `write` with a *replaces* link.
- [x] 5.2 The node that superseded a node is its latest *replaces* link (`replacedBy`). Verify: test for "Replaced again".
- [x] 5.3 "Nothing is deleted" still holds: every row written stays, with its text and provenance. Verify: the existing test, extended by a reopen.

## 6. Smaller gaps

- [x] 6.1 The comment of `foldSlots` cites design.md of change 3, D11 (D7). Verify: by reading.
- [x] 6.2 `docs/knowledge.md` names the two limits of item 4 in simple words (D8), and describes the coming replacement: what a search shows before and after the start, `replacement`, `replaces`, `notice`, `reopened`, and the 409s. Verify: by reading.

## 7. Integration

- [x] 7.1 Run `make check` and `openspec validate 106-fix-knowledge-a-decision-can-disappear-when-it-is-replaced-the-wrong-way-and-smaller-gaps --strict`. Verify: both exit 0.

## Workflow follow-up

- Archive the change with `openspec archive` inside this pull request (ADR 0004), then run `openspec validate --all --strict`.
