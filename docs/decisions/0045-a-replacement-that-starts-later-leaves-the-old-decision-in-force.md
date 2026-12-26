---
title: "A replacement that starts later leaves the old decision in force until then, and the answer says so at the top"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, apply run for issue #106, 2026-12-26
---

# 0045 A replacement that starts later leaves the old decision in force until then, and the answer says so at the top

## Context and problem statement

A decision can be replaced by one whose `valid_from` lies in the future, for example a rule that changes at the start of next month. Until now the supersede closed the old decision at once, and the new one was not valid until its date, so a normal search showed neither (issue #106). ADR 0006 gives every node two time axes, but does not say what holds between the call and the start, nor how an agent learns that a change is coming. Agents read the knowledge base while they work; a change they do not hear about is built against, and one they hear about too early may be built before its time.

## Decision drivers

- At every moment a normal search shows the old decision or its replacement.
- Nothing may have to run on the day the new decision starts, and no agent has to remember it.
- What an agent is told must change what it does, measured and not assumed.
- Text that agents wrote must not be able to speak for the hub.

## Considered options

What a search returns before the start:

1. Neither node, as before.
2. The new node at once.
3. The old node until the start, then the new one, from the stored times at the moment of the search.

How an agent learns of the coming change:

1. Not at all; it sees the old decision only.
2. One plain line in the answer.
3. Data on the result: what replaces it and from when.
4. Data on the result and one statement at the top of the answer, written by the hub from that data.
5. Also a reminder while the agent edits a file that the decision is about.

## Decision outcome

What a search returns: 3. How an agent learns: 4 (owner, issue #106, 2026-12-26).

- Until the new decision starts, a search returns the old one, and from that moment the new one. This follows from the stored times at the moment of the search.
- The coming change is data on the result: what replaces it (id, title, label, repository) and from when.
- One statement stands at the top of the answer, written by the hub from that data and never stored: what holds until when, and what follows for the work. The wording of the experiment is the starting point: "dec-5 is replaced by dec-22 on 2027-01-25. Until then dec-5 holds, so do not build dec-22 early. If what you make is still used on or after 2027-01-25, make it right for dec-22 as well, and tell your user about the change."
- No reminder while an agent edits. It is not built now.
- Without a planned replacement an answer looks as it did before.

How it is built is in the change folder of issue #106, design.md: a replacement that is retracted or replaced before its start leaves the old decision in force, a decision has at most one planned replacement at a time, and titles in the statement are quoted so that they cannot end it.

### Consequences

- Good, because the answer is right at every moment without a job on the day of the change.
- Good, because an agent that meets either decision learns what to build now and what to prepare for.
- Bad, because the old decision is `superseded` while it is still in force, so the calls that look only at `active` nodes (similar nodes, contradictions, retract, a second supersede) treat it as closed until the start.
- Bad, because a title stays text that an agent wrote: quoted, it cannot end the statement, but it can still say anything inside its quotes.

### Confirmation

- Tests with the hub's clock before, at and after the start show the old decision, then the new one, in the current view and as of a time.
- Tests show the data and the statement in search results, hidden nodes and `get`, none after the start, none for a replacement that was retracted or replaced before its start, and a title with a quote and a line break escaped in the statement.

## Pros and cons of the options

### Neither node before the start

- Bad, because a valid decision disappears from every normal search for as long as the wait lasts.

### The new node at once

- Bad, because agents would build what does not hold yet; the old decision is what the project runs on until the date.

### Saying nothing

- Bad, because in the experiment 0 of 15 busy sessions took the change into account.

### One plain line, or data alone

- Good, because one plain line already worked in 25 of 30 sessions.
- Bad, because a line without data cannot be read by a tool, and data without a line is easy to overlook.

### A reminder while editing

- Good, because it reaches the agent at the moment it builds.
- Bad, because it needs hooks that read the edits, and the experiment did not test it.

## More information

- Experiment, reported on issue #106: 276 sessions of Claude agents (Haiku, Sonnet, Opus). Saying nothing: 0 of 15 busy sessions took the change into account. One plain line: 25 of 30. Fields plus a statement at the top: 29 of 30. The difference between the forms can be chance; every form is better than nothing. Being busy made no difference. Building the new decision too early happened once in 255. Not shown: sessions much beyond 70,000 tokens, and agents other than Claude.
- ADR 0006 (two time axes; nothing is deleted).
- Change folder: `openspec/changes/archive/2026-12-26-106-fix-knowledge-a-decision-can-disappear-when-it-is-replaced-the-wrong-way-and-smaller-gaps/design.md`.
