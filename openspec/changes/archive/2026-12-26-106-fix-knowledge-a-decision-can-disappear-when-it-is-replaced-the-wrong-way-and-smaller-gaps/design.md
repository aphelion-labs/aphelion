# Design

## Context

See proposal.md, "Why". The owner decided item 2 on issue #106 (2026-12-26), with notes for the build: what holds before and after the start, the data and the statement, no reminder while an agent edits, and a list of cases to work out here. Items 1 and 3 are built as the issue says; item 4 is not built, only named. Draft ADR 0045 records the decision. Everything here lives in `internal/kb`; `internal/window` and `internal/tui` are not touched.

## Goals / Non-Goals

**Goals:**

- At every moment a current search shows the old decision or its replacement, worked out from the stored times when the search runs.
- An agent that meets either node of a coming change learns what holds until when, in data and in one statement.
- No title written by an agent can end that statement.

**Non-Goals:**

- A reminder while an agent edits (owner decision 4).
- A limit for item 4 (owner: name the limits, do not invent a number).
- Changing which nodes a write offers as similar, or which nodes `contradicted_by` lists: both still take `active` nodes only.

## Decisions

### D1. A closed node cannot replace

`closeBy` is the one place where `supersede`, `link` with *replaces* and `write` close a node. It refuses with 409 when the new node is not `active`, as it already does for the old node. A `write` always replaces from a new, active node, so the check matters for `supersede` and `link`; it sits in `closeBy` so that no future call can miss it.

### D2. Stored times decide, and the current view is the view as of now

A supersede keeps storing what it stores today: status `superseded`, `expired_at` the time of the call, `valid_to` the start of the new node. Nothing has to run on the day the new node starts. What changes is how a view reads those times:

- As of T, a superseded node counts as expired only from its `valid_to` on. For a replacement that started before the call, `valid_to` is not later than `expired_at`, so nothing changes for it. For one that starts later, the old node stays visible until it starts.
- Current is as of the time of the call. Before, current required status `active`; for every row that an earlier version stored, both rules give the same answer, because only a replacement that starts later leaves a superseded node with `valid_to` after the call.

Rejected: storing `expired_at` as the start of the new node, which would put transaction time in the future; and leaving the old node `active` until the start, which would make its status wrong from that day on with nothing to correct it.

### D3. When a node holds no time at all

The old rule set `valid_to` to the time of the call when the new node starts no later than the old one. For an old node that starts after the call, that ended its interval before it began. Now such a node gets its own `valid_from` as `valid_to`: an empty interval, so it never holds. This is the owner's "a replacement that is replaced itself before its date": the plan was changed before it began. It also covers two future decisions where the second replaces the first: the first never holds. An agent who wants both in turn writes the second once the first has started.

### D4. One planned replacement at a time, and what happens when it goes

A node whose replacement has not started is `superseded`, so a second supersede of it is refused with 409 as today. The error names the planned replacement and its start, and says to supersede or retract that one instead. Several planned replacements would need several statements and a rule for which wins; one at a time needs neither.

When a call retracts or supersedes a node before its `valid_from` (D3), every node that it replaced and that is still `superseded` with this node as its latest replacer is made `active` again, with empty `valid_to` and `expired_at`. The *replaces* link and the retraction record stay, so the history shows what happened. The answer lists those nodes under `reopened` (`Closed.Reopened`), so that the agent can replace the old node again if the new one was meant for it. After its start, closing a node changes no other node, as before: the old decision was replaced, and a wrong replacement is fixed by a new decision.

The node that superseded a node is now its latest *replaces* link, not its first, because a reopened node can be replaced again.

### D5. Which nodes carry the data

A node *in force with a replacement that has not started* is `superseded` with `valid_from` ≤ now < `valid_to`, where now is the time of the call, whatever the view. Its replacer is its latest *replaces* link. Because of D3, a node superseded before it started is never in force, so it never carries the data.

- The old node carries `replacement`: `{"node": Summary, "from": valid_to}`, or `{"note": "the node that replaces it is no longer in the project", "from": ...}` when the replacer's repository left (requirement "A link that leads out of the project is not shown").
- The new node carries `replaces`: one `{"node": Summary, "from": ...}` for each node of the project it replaces that is in force this way.
- Both are on `Result` (so on search results and hidden results) and on `GetResult`. `neighbors`, `write`, `link`, `supersede` and `retract` answers do not carry them.

The owner's cases, worked out:

| Case | What happens |
|---|---|
| Search for words that only the coming decision holds, before its start | No result; the hidden list holds it as *not yet valid* with `replaces`; the answer has a `notice`. |
| Reading one node by its id | `get` of either node carries the data and a `notice`. |
| `as_of` | Shows the old node until the start and the new one from then (D2). The data and the `notice` depend on the time of the call, not on T. |
| `history` | The old node is marked superseded as before and carries `replacement`. |
| Replacement retracted or replaced before its start | The old node is reopened (D4); no data, no `notice`. |
| Several replacements planned for one decision | Refused with 409 (D4). |
| `valid_from` in the past | Stays as it is: the old node is hidden at once, with no data and no `notice`. |
| Replacement in a repository that left | `replacement` holds `from` and the note; neither it nor the `notice` holds the id or title. |

### D6. The statement

`notice` is the first field of `SearchResult` and `GetResult`, a string, omitted when empty. It is built when the answer is built and never stored. It holds one line for each pair (old node, new node), in the order in which the first of the two appears in the answer, results before hidden nodes; a pair is written once even when both nodes appear. Lines are joined with `\n`.

With the replacer in the project:

> dec-5 "Use Postgres" is replaced by dec-22 "Use SQLite" on 2027-01-25. Until then dec-5 holds, so do not build dec-22 early. If what you make is still used on or after 2027-01-25, make it right for dec-22 as well, and tell your user about the change.

Without it:

> dec-5 "Use Postgres" is replaced on 2027-01-25 by a node that is no longer in this project. Until then dec-5 holds. If what you make is still used on or after 2027-01-25, tell your user about the change.

The time is written as its date when it is midnight UTC, else as the stored RFC 3339 time.

**How a title is kept from ending the statement.** Everything in the statement except the titles comes from the hub: ids are `<label>-<number>`, times are formatted by the hub, and the words are fixed. Each title is written with Go's `%q` (`strconv.Quote`): it stands between double quotes, and every `"` and `\` in it is escaped, every line break and control character becomes `\n` or `\x..`, and every character that `strconv.IsPrint` rejects, which includes the invisible ones and those that turn the direction of the text (Unicode category Cf, such as U+200B and U+202E), becomes `\u....`. So a title cannot close its quotes, cannot start a new line, and cannot look as if it did by reordering what is shown. It can still say anything inside its quotes; a reader sees that it is quoted text that an agent wrote, beside the data that says which node it belongs to.

### D7. foldSlots

The number and its source, `fts5_hash.c` of SQLite, are already recorded in design.md of change 3, D11, and in its table of numbers. The comment of `foldSlots` now points there.

### D8. The two limits of item 4

Named in `docs/knowledge.md` and in the pull request, for the owner to accept, with what was measured in the review of #87:

- A write of the largest size (10 MB) can make other writes wait, for up to about a minute. Reading and searching do not wait for it.
- One absurdly long word in a search keeps one processor busy for seconds, and the search cannot be stopped while it does. Searches of others are not affected.

## Risks / Trade-offs

- [A reopened node loses the `expired_at` of its first close] → the *replaces* link and the retraction or supersede of the replacement keep the times.
- [A planned old node is `superseded` but in force, so it is not offered as similar, not listed as contradicting, and cannot be retracted or replace another] → the 409 names the planned replacement and what to do; the data and the statement say that it holds.
- [Two future decisions in a chain: the first never holds (D3)] → named in `docs/knowledge.md`.
