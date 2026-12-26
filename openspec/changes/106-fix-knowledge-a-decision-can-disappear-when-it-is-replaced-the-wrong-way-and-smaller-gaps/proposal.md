Issue: #106

# Proposal

## Why

Gaps in the knowledge base from the last review of #87. Two of them can make a decision disappear from every normal search, and should be fixed before agents get tools for it (#7).

1. After B replaced A, `supersede` with old B and new A is accepted, because only the old node is checked. Both are then closed, a current search shows neither, and nothing can open them again. The same goes for `link` with *replaces*.
2. A replacement whose `valid_from` lies in the future closes the old decision at once and is itself not valid until that date. Until then a current search shows neither. The owner decided on issue #106 (2026-12-26) that the old decision holds until the new one starts, that the coming change is data on the result, and that the hub writes one statement at the top of the answer from that data. The decision rests on an experiment with 276 sessions of Claude agents: told nothing, 0 of 15 busy sessions took the change into account; with fields and a statement, 29 of 30.
3. The constant `foldSlots` names no requirement or design as its source.
4. Two limits of extreme requests are not written down: a write of the largest size can make other writes wait, and one absurdly long word in a search keeps a processor busy for seconds. The owner decided not to build a fix here, and accepted both for now (issue #106, 2026-12-26).

## What Changes

- A node that is not active cannot replace another, by `supersede`, by `link` or in a `write`: 409.
- The current view is the view as of the time of the call. As of any time T, a superseded node counts as expired only from its `valid_to`, the moment the node that replaces it starts. So a decision stays in force until its replacement starts, with nothing to run on that day.
- While such a node is in force, every search result, hidden node and `get` of it holds `replacement`: what replaces it and from when. The coming node holds `replaces`. An answer with either starts with `notice`, written by the hub from that data and never stored, in the wording of the experiment. Titles in it are quoted with every quote, line break and character that a reader cannot see escaped, so that a title can neither end the statement nor hide text in it.
- A node that has not started cannot be superseded: 409 that says to retract it instead. Each node that a retracted plan was to replace is active again, and the answer names it under `reopened`.
- A node whose replacement has not started cannot get a second one: 409 that names the one planned and says to retract it first.
- A *replaces* link is valid from when the new node takes over, and expires when a plan is retracted, so that no answer tells a retracted plan as a replacement that happened.
- A migration reopens the nodes whose planned replacement an earlier version retracted, and gives the *replaces* links these times.
- A generated test runs random sequences of these calls and checks after every step that exactly one decision holds, that exactly what will happen is announced, and that every answer says of replacements what holds.
- `foldSlots` cites design.md of change 3, D11, which records the number and its source.
- `docs/knowledge.md` names the two limits of item 4 in simple words.
- Draft ADR 0045 records the owner's decision.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `knowledge`: "Supersede closes the old node", "Nothing is deleted", "Search shows what is valid now by default", "Hidden nodes are listed with the reason" and "Neighbors lists the links of a node" change; the new requirements "A node in force shows the replacement that has not started", "A coming replacement comes with a statement at the top" and "A replacement that is retracted before it starts leaves the old node in force".

## Impact

- Code: `internal/kb` (`change.go`, `write.go`, `store.go`, `search.go`, `read.go`, `types.go`, `index.go` and their tests), and migration 0003 in `internal/hubdb`.
- Docs: `docs/knowledge.md`, `docs/daemon.md` (the schema number in its example), draft ADR 0045 and the ADR index.
- Not touched: `internal/window` and `internal/tui`, where #10 and #115 are built at the same time.
- Dependencies: none.
