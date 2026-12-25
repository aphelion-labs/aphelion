---
title: "aphelion is general purpose; how this project is built is not part of the product"
status: accepted
date: 2026-12-25
deciders: product owner
consulted: Claude, session of 2026-12-25
---

# 0033 aphelion is general purpose; how this project is built is not part of the product

## Context and problem statement

This project is built in a strict way: specs and decision records in the repository, a GitHub issue for every change, branch names that start with the issue's number, and a review before every merge. Parts of that way of working found their way into what the software does. On 2026-12-25 the owner said: "The aphelion software is not to be strictly used with enterprise SDD setups with tickets, ADRs, acceptance criteria. etc. It is supposed to be a general purpose IDE and collaboration tool."

Found so far: the product overview assumed one repository and GitHub Issues as the ticket system; ADR 0015 said that work starts from a ticket; the draft for #3 gave every note a ticket field and allowed only numbers as issue names; the draft for #8 matched a session to an issue only by this project's way of naming branches.

What may aphelion assume about the people and projects that use it?

## Decision drivers

- People use aphelion for any kind of project, alone or in a team.
- Nothing has to be set up before it is useful.
- A project that does have tickets, a git host or conventions gets more out of it.

## Considered options

1. General purpose: assume a folder and an agent, and add more where a project offers more.
2. Built for one workflow: specs, tickets and one branch per ticket.
3. General purpose, with this project's workflow as the default that users can switch off.

## Decision outcome

Chosen option: 1, because the owner decided it. Option 3 would still make everyone else start from our conventions.

- aphelion works in any folder with an agent in it. It needs no git, no git host, no tickets, no specs, no branch names and no roles.
- A project is one folder, one repository or several repositories that belong together, such as a frontend and its backend (owner, 2026-12-25). How repositories are grouped into a project is decided with #3. Until then every repository stands on its own.
- What a project has is an extra. A git repository adds branches and changes; a project on GitHub adds its issues and pull requests; a branch that can be linked to an issue adds that link.
- A missing extra is not an error. aphelion leaves out what it cannot know and says nothing about it, unless the user asked for exactly that.
- No feature requires a field, a name or an order of work that only exists in one workflow. Agents and people may use their own names, for example for tickets of another system.
- aphelion does not decide how a team plans or approves its work.
- An extra may support one service first, as GitHub is today, but its name and data do not claim that it is the only one.

### Which records are about this project only

These say how aphelion is built. They are not product features, and a spec does not cite them as a reason for what the software does:

- 0001 (decision records and constants), 0003 (license), 0004 (specs and tickets), 0010 (agent loop), 0011 and 0016 (reviewer bot), 0012 (repository layout and checks);
- in 0005, the pre-push hook and the guard hook. Its overlap view, and that aphelion locks nothing, are product decisions.

The rule of 0001 about unexplained numbers still applies to the code of the product.

### What this changes

- ADR 0015: "Work starts from a ticket" is removed. That a question never changes files or starts work stays, because it protects the asked person's machine and plan in any workflow.
- ADR 0007: "ticket" in the list of sessions is an extra, as above. That aphelion keeps no ticket store stays.
- ADR 0022: where it says a session's worktree, a session without git has its folder instead.
- ADR 0005: the overlap view compares with the default branch of the repository, whatever its name. `main` there is this project's.
- The drafts for #3 and #8 are corrected in their own pull requests.

### Consequences

- Good, because aphelion is useful in the first minute, in any folder.
- Good, because agents that write specs have a rule to follow instead of copying this project's habits.
- Bad, because every feature needs an answer for a project that has less, and a test for it.

### Confirmation

- The spec of a feature that uses an extra has a scenario for a project without it.
- The reviewer bot applies this record like every accepted ADR.
- Tests of the daemon, the hub and the TUI include a session in a folder without git.

## Pros and cons of the options

### General purpose

- Good, because it matches what the owner wants to build.
- Bad, because some views are emptier in a project without the extras.

### Built for one workflow

- Good, because every feature could rely on tickets and branch names.
- Bad, because people who work differently could not use it.

### General purpose with our workflow as the default

- Good, because it would fit this project without any setting.
- Bad, because a default that has to be switched off is still an assumption.

## More information

- Owner's statement, 2026-12-25, in the session that led to #90.
- ADR 0004, 0005, 0007, 0010, 0015, 0016, 0022.
