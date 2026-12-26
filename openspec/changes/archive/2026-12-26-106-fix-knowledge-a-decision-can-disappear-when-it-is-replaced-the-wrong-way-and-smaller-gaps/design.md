# Design

## Context

See proposal.md, "Why". The owner decided item 2 on issue #106 (2026-12-26), with notes for the build: what holds before and after the start, the data and the statement, no reminder while an agent edits, and a list of cases to work out here. Items 1 and 3 are built as the issue says; item 4 is not built, only named. Draft ADR 0045 records the decision. Everything here lives in `internal/kb`; `internal/window` and `internal/tui` are not touched.

## Goals / Non-Goals

**Goals:**

- At every moment a current search shows the old decision or its replacement, worked out from the stored times when the search runs.
- An agent that meets either node of a coming change learns what holds until when, in data and in one statement.
- No title written by an agent can end that statement, or hide anything in it.
- No sequence of calls leads to a state in which these do not hold, to a failed call, or to a state that no call can leave.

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
- Current is as of the time of the call. Before, current required status `active`; both rules give the same answer for a node whose replacement started before the call, also when an earlier version stored it. For a replacement that starts later, see D9 for what an earlier version stored.

Rejected: storing `expired_at` as the start of the new node, which would put transaction time in the future; and leaving the old node `active` until the start, which would make its status wrong from that day on with nothing to correct it.

### D3. A node that has not started cannot be superseded

Every call that replaces a node refuses with 409 when that node starts after the call. The error says what to do: retract it, which leaves in force what it was to replace, and then replace that.

The first version of this change allowed it, and reopened the decision that the replaced plan was to replace. The review of #120 found a sequence that breaks it: B, which starts later, replaces A; C, which starts later as well, supersedes B, which reopens A; C is retracted, which reopens B. Now A and B both hold from B's start on, and "B replaces A" cannot be stored again, because that link exists. The generated test (D10) showed that three steps are enough: once C supersedes B, nothing ties A to C, so both hold when C starts.

| | Refuse (chosen) | Close A again when B is reopened (the review's fix) | Let C take over what B was to replace |
|---|---|---|---|
| What an agent has to know | One sentence, which the refusal says when it matters: a plan is retracted, not replaced | That superseding a plan reopens a third decision, which then has to be replaced by hand; and that retracting C brings back a plan and closes that decision again | That C now replaces A too, although nobody said so |
| Of A, B and C, one holds | Always | Not when C starts, unless the agent also supersedes A by C | Yes |
| States of a node | Active, planned, in force until its replacement starts, over, retracted | Also: superseded before it started, and reopened as a plan | Also: superseded before it started, and ended by a link that nobody made |
| Code | One condition; `reopen` runs only for a retract, and `supersede`, `link` and `write` reopen nothing | `reopen` in both directions, along chains of any length | The same, and links with invented provenance |

The price is one more call for a change of plan: retract the plan, then write or supersede. Between the two the old decision is in force, as it was before them.

Why nothing else is needed: only a retract makes a node active again, and only the nodes that the retracted one was to replace. A retracted node never becomes active again, so it never replaces anything twice, and no *replaces* link is ever stored twice. A node with a planned replacement can be neither superseded nor retracted (D4), so it stays tied to that plan until the plan starts or is retracted.

### D4. One planned replacement at a time, and what happens when it is retracted

A node whose replacement has not started is `superseded`, so a second supersede of it, and a retract, are refused with 409 as today. The error names the planned replacement and its start, and says to retract that one first. Several planned replacements would need several statements and a rule for which wins; one at a time needs neither.

When a call retracts a node before its `valid_from`, every node that it was to replace is made `active` again, with empty `valid_to` and `expired_at`. The *replaces* link stays and expires with the call (D11), and the retraction record stays, so what is stored shows what happened. The answer lists those nodes under `reopened` (`Closed.Reopened`). From its start on, retracting a node changes no other node, as before: the old decision was replaced, and a wrong replacement is fixed by a new decision.

A reopened node can be replaced again. The node that superseded a node is therefore the one whose *replaces* link has not expired, of which there is at most one (D11).

The owner confirmed on issue #106 (2026-12-26), for now, that a plan is retracted and not replaced directly (D3). This takes the place of "or replaced itself before its date" in the earlier notes.

### D5. Which nodes carry the data

A node *in force with a replacement that has not started* is `superseded` with `valid_from` ≤ now < `valid_to`, where now is the time of the call, whatever the view. Its replacer is at the other end of its *replaces* link that has not expired (D11). Because of D3 and D4 that node is active until it starts, so what is announced happens unless a later call retracts it, and that call also ends the announcement. For the same reason a node that is hidden as *not yet valid* will hold; a plan that was retracted is hidden as *retracted*.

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
| Replacement retracted before its start | The old node is reopened (D4); no data, no `notice`. |
| Replacement replaced itself before its start | Refused with 409 (D3; confirmed by the owner, for now). It is retracted first, which leaves the old decision in force, and then the other one is planned. |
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

**How a title is kept from ending the statement, and from hiding text in it.** Everything in the statement except the titles comes from the hub: ids are `<label>-<number>`, times are formatted by the hub, and the words are fixed. Each title stands between double quotes, and these characters in it are escaped:

- What Go's `strconv.Quote` escapes: `"` and `\`, every line break and control character, every space but the ASCII one, and every private, unassigned and format character (Unicode category Cf), such as U+200B, U+202E and the tag characters.
- The rest of the characters that Unicode calls default ignorable, which means that they are not shown: Hangul fillers, variation selectors, U+034F and others. `strconv.Quote` keeps them because they count as letters and marks. Unicode derives the property `Default_Ignorable_Code_Point` from Cf, `Other_Default_Ignorable_Code_Point` and `Variation_Selector` ([DerivedCoreProperties.txt](https://www.unicode.org/Public/17.0.0/ucd/DerivedCoreProperties.txt)). Go's `unicode` package holds these tables, so the code has no list of its own and follows Unicode with each version of Go.

So a title cannot close its quotes, cannot start a new line, cannot look as if it did by reordering what is shown, and cannot carry text that only an agent notices. It can still say anything inside its quotes; a reader sees that it is quoted text that an agent wrote, beside the data that says which node it belongs to.

Letters of any language, combining marks and emoji stay as they are. There is no exception for a visible emoji that carries a selector or a joiner: a heart with U+FE0F is shown as the heart followed by `\ufe0f`, and the joiner in some emoji and in Persian words as `\u200d` or `\u200c`. The title can still be read, and an exception would need a list of the characters that may take a selector, which Go does not ship.

**The same titles as JSON.** An answer also holds each title in `title` fields, where only what JSON requires is escaped. That is not the same problem: there a title is a value in a field of its node, like the body beside it, and cannot be taken for words of the hub, while the statement is the one place where the hub itself speaks to the agent. A title that hides text from a person who reads the JSON is a question about everything that agents write, titles, bodies and tags, and it existed before this change; it is not widened here.

### D7. foldSlots

The number and its source, `fts5_hash.c` of SQLite, are already recorded in design.md of change 3, D11, and in its table of numbers. The comment of `foldSlots` now points there.

### D8. The two limits of item 4

Accepted by the owner for now (issue #106, 2026-12-26), as `docs/knowledge.md` describes them, with what was measured in the review of #87. They are looked at again if they show up in real use:

- A write of the largest size (10 MB) can make other writes wait, for up to about a minute. Reading and searching do not wait for it.
- One absurdly long word in a search keeps one processor busy for seconds, and the search cannot be stopped while it does. Searches of others are not affected.

### D9. Databases that an earlier version wrote

The version before this change let a planned replacement be retracted and left the old node `superseded` with `valid_to` at the start of the plan. Read by the rules of D2 and D5, it would be announced as replaced, and would disappear on that day. Migration 0003 makes such a node active again and lets its *replaces* link expire, exactly as the retract now does (D4, D11), and gives every *replaces* link the `valid_from` that it would have now. A migration does it once, so that no call has to know of such rows. It adds no table and keeps every row.

Two other kinds of rows that only that version could write stay as they are, because no rule says what their authors meant:

- A plan that was superseded before it started by a decision that starts no later. The plan never holds, but until its date the old decision is still shown and announced as replaced by it, and from the start of the later decision both hold. After the date only the later decision holds.
- Two decisions that were closed by swapped ids (item 1 of the issue). Neither is in a current search. History shows both, and the decision can be written again.

### D10. A test that makes up the sequences

`TestAnySequenceOfCalls` runs 32 sequences of eight random steps, made from the seeds 1 to 32: write, supersede, link with *replaces*, retract, and a day that passes, on up to five decisions that start between a day before and three days after their write. After every step that changed something it searches as of now and, by setting the clock ahead, on each later day on which a decision starts, and checks:

- Of a decision that has started and its replacements, exactly one is a result, unless one that held was retracted; no decision comes back after a replacement of it held.
- What `replacement`, `replaces` and `notice` say is exactly what the searches of the later days show, and a node is hidden as *not yet valid* exactly when one of them returns it.
- A call succeeds or is refused, and never fails.
- What every answer says about a replacement is what a small model holds: a list of the accepted replacements, each with who, whom, from when, and whether the plan was retracted. That covers `get`, `neighbors`, the results and hidden nodes of the normal search, of `history` and of `as_of`, the answers to write, supersede, link and retract, and the ids that a refusal names.
- At the end of the sequence every plan can be retracted, every replacement can be asked for again without a failure, every decision that holds can be replaced by a write, a supersede or a link, and a decision whose plan was retracted can be retracted itself.

On a failure it leaves out steps for as long as the same thing still fails, and prints for each kind of failure the shortest sequence it found. It finds what both reviews of #120 found: at c6f2d69 `UNIQUE constraint failed: links.src, links.label, links.dst`, and at 52004e9 that the answer to a retract names a retracted plan as what replaced the node. The sizes are test data, explained where they are defined.

### D11. A *replaces* link says itself whether the replacement holds

The second review of #120 found that retracting a reopened node answered with the link of the plan that was retracted before: the link was still there, and its reader took it for a replacement. Every reader of these links could make that mistake, so the link now says it. ADR 0006 gives every link the two times that this needs:

- `valid_from` is when the new node takes over, which is the `valid_to` of the old one. Before, it was the time of the call, so `neighbors` showed a plan like a replacement that had happened.
- `expired_at` is set when the plan is retracted. An `expired_at` before `valid_from` is a plan that never happened. A replacement that did happen keeps its link when the new node is retracted later.

So a node has at most one *replaces* link that has not expired, and every reader asks for that one. Rejected: checking the status of the node in the one place that was wrong, because `neighbors` could still not tell a retracted plan from a replacement, and the next reader could make the same mistake.

Every answer that names a replacement, and whether it was right at 52004e9:

| Answer | At 52004e9 | Now |
|---|---|---|
| `retract` | Wrong: `link` held the retracted plan, with an empty `from` when its repository had left | `retraction` and `reopened` only |
| `neighbors` | Wrong: a plan, a retracted plan and a replacement that happened looked the same | `valid_from` and `expired_at` tell them apart; a link that leads out of the project is left out, as before |
| `supersede`, `link`, `write` | Right about who and whom; `valid_from` of the link was the time of the call | `valid_from` is when the new node takes over |
| `get`, results and hidden nodes of every view (`superseded_by`, `replacement`, `replaces`, `notice`) | Right: they looked at the status and at the latest link | Right, from the link that has not expired |
| The refusals of `supersede`, `link`, `write` and `retract` | Right, from `replacement` and `replaces` | Right |

`superseded_by` of a node whose replacement has not started is on the record from the call on, with `at` the time of the call, as the status `superseded` is; `replacement` beside it says from when. When the other node has left the project, both now have the same note, "the node that replaces it is no longer in the project", because the old words of `superseded_by`, "that replaced it", were wrong for a plan.

## Risks / Trade-offs

- [A reopened node loses the `expired_at` of its first close] → the *replaces* link and the retraction of the replacement keep the times.
- [A planned old node is `superseded` but in force, so it is not offered as similar, not listed as contradicting, and cannot be retracted or replace another] → the 409 names the planned replacement and what to do; the data and the statement say that it holds.
- [Two future decisions cannot be planned one after the other (D3)] → the second is written once the first has started; named in `docs/knowledge.md`.
- [An old decision whose planned replacement left the project disappears on that date, and its project cannot change that] → the statement says so until then; the replacement can be retracted from its own project, which reopens the old decision.
