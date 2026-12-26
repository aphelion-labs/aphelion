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

What happens when a planned decision B, which is to replace A, is itself to be replaced by C before it starts:

1. The call is refused. The agent retracts B, which leaves A in force, and then replaces A by C.
2. The call is accepted and A is in force again. When C is retracted later, B is a plan again and closes A again.
3. The call is accepted and C takes over what B was to replace.

## Decision outcome

What a search returns: 3. How an agent learns: 4 (owner, issue #106, 2026-12-26). When a plan is to be replaced: 1 (proposed after the review of pull request #120, and confirmed by the owner for now, issue #106, 2026-12-26).

- Until the new decision starts, a search returns the old one, and from that moment the new one. This follows from the stored times at the moment of the search.
- The coming change is data on the result: what replaces it (id, title, label, repository) and from when.
- One statement stands at the top of the answer, written by the hub from that data and never stored: what holds until when, and what follows for the work. The wording of the experiment is the starting point: "dec-5 is replaced by dec-22 on 2027-01-25. Until then dec-5 holds, so do not build dec-22 early. If what you make is still used on or after 2027-01-25, make it right for dec-22 as well, and tell your user about the change."
- No reminder while an agent edits. It is not built now.
- Without a planned replacement an answer looks as it did before.

- A decision that has not started cannot be replaced. The call is refused with 409, and the error says what to do: retract the plan, which leaves the old decision in force, and then replace that one. A decision has at most one planned replacement at a time, which is changed the same way.

**Why a plan is retracted and not replaced.** The first version of pull request #120 accepted the call and put A in force again (option 2 without closing A again). Its review found that A and B could then both be in force with no call to tie them together again, and a generated test found that A and C both hold as soon as C starts. Closing A again when C is retracted repairs the first case and not the second, and makes one call change two other decisions, forwards and backwards along a chain. With option 1 such states cannot arise: a plan ends in two ways, it starts or it is retracted, and only a retract puts another decision in force again. An agent has to know one sentence, and the refusal tells it that sentence when it matters. The price is one more call for a change of plan; between the two calls the old decision is in force, as it was before them.

**A *replaces* link says whether the replacement holds.** It is valid from when the new decision takes over, and it expires when a plan is retracted. A retracted plan stays on the record this way and is never told as a replacement that happened.

How it is built is in the change folder of issue #106, design.md, D3, D4 and D11 for these rules. Titles in the statement are quoted, with every character escaped that could end the statement or that a reader cannot see.

### Consequences

- Good, because the answer is right at every moment without a job on the day of the change.
- Good, because an agent that meets either decision learns what to build now and what to prepare for.
- Good, because of a decision and its replacements exactly one is in force at every moment, unless somebody retracted the one that was, and what is announced happens unless somebody retracts the plan.
- Bad, because a change of plan takes two calls.
- Bad, because the old decision is `superseded` while it is still in force, so the calls that look only at `active` nodes (similar nodes, contradictions, retract, a second supersede) treat it as closed until the start.
- Bad, because a title stays text that an agent wrote: quoted, it cannot end the statement, but it can still say anything inside its quotes.

### Confirmation

- Tests with the hub's clock before, at and after the start show the old decision, then the new one, in the current view and as of a time.
- Tests show the data and the statement in search results, hidden nodes and `get`, none after the start, none for a replacement that was retracted before its start, and a title with a quote, a line break and invisible characters escaped in the statement.
- A generated test runs random sequences of writes, supersedes, *replaces* links, retracts and passing days, and checks after every step that exactly one decision is in force, that what is announced is what happens, that every answer says of replacements what holds, and that no call fails or leaves something that no call can change.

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

### A plan that is to be replaced: refused

- Good, because the rule is one sentence and one condition in the code, and no state follows from it that has to be repaired.
- Bad, because a change of plan takes two calls.

### A plan that is to be replaced: the old decision in force again

- Good, because one call changes the plan.
- Bad, because nothing ties C to A: both are in force when C starts, unless the agent also replaces A by C.
- Bad, because a retract of C has to bring back B and close A again, along chains of any length.

### A plan that is to be replaced: C takes over

- Good, because one call changes the plan and exactly one decision stays in force.
- Bad, because the hub would store that C replaces A, which no agent said, with a provenance that it has to make up.

## More information

- Experiment, reported on issue #106: 276 sessions of Claude agents (Haiku, Sonnet, Opus). Saying nothing: 0 of 15 busy sessions took the change into account. One plain line: 25 of 30. Fields plus a statement at the top: 29 of 30. The difference between the forms can be chance; every form is better than nothing. Being busy made no difference. Building the new decision too early happened once in 255. Not shown: sessions much beyond 70,000 tokens, and agents other than Claude.
- ADR 0006 (two time axes; nothing is deleted).
- Change folder: `openspec/changes/archive/2026-12-26-106-fix-knowledge-a-decision-can-disappear-when-it-is-replaced-the-wrong-way-and-smaller-gaps/design.md`.
