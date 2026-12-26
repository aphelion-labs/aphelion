---
title: "Knowledge belongs to a project of one or more repositories, grouped by one command and known only to the hub (amends 0006)"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #3, 2026-12-25
---

# 0029 Knowledge belongs to a project of one or more repositories, grouped by one command and known only to the hub (amends 0006)

## Context and problem statement

ADR 0006 left open what one knowledge base covers. ADR 0033 adds that a project may be one folder, one repository or several repositories, and left to issue #3 how repositories are grouped. An agent that builds a frontend should be able to find what its backend offers. At the same time knowledge must not leak to a repository that merely claims to belong. What is a project, who says which repositories form one, and how is a repository recognised?

This is built in issue #98, before the knowledge base (#3). How names in links are treated and who may close a note is in draft ADR 0034, which comes with #3.

## Decision drivers

- Knowledge is shared where work is shared, and nowhere else.
- Nothing has to be set up in a folder, with or without git, a git host or tickets (ADR 0033).
- A downloaded repository is not trusted. Whatever a file in it says must not open the user's knowledge to it.

## Considered options

What knowledge covers:

1. One repository.
2. Everything on the hub.
3. A project of one or more repositories.

Where the grouping is kept:

1. In the hub, by one command in each repository.
2. In a file in each repository.
3. Guessed, for example from the owner of the remote address or a common parent folder.

How a repository is recognised:

1. By the place of its main working folder on the machine.
2. By its remote address.
3. By its first commit.

## Decision outcome

Covers 3 and grouping 1 (owner, issue #3, 2026-12-25). Recognition 1 follows from the drivers and is proposed here.

- A repository, or a folder without git, is a project of its own until the user runs `aphelion project join <project>` in it. What the hub keeps for it, such as its notes, comes along. `aphelion project leave` undoes it.
- The grouping is only in the hub's database. aphelion neither writes it to a repository nor reads it from one.
- A repository is recognised by the path of its main working folder, so all its worktrees and subfolders belong to it. git's answer is checked twice: the folder must lie inside the working folder that git reports, and the repository must list that working folder among its own. Otherwise the folder stands for itself. A folder without git stands for itself only, not for the folders below it.
- A second clone or a moved folder is a new repository until it is joined with `--as <name>`, which says that it is a copy of the one with that name.

### Consequences

- Good, because a frontend's agent can find what a backend's agent wrote, after one command in each.
- Good, because it works in any folder with nothing set up.
- Good, because a downloaded folder cannot name itself into a project.
- Bad, because a second clone and a moved folder need the command once more.
- Bad, because any program of the user can call the hub and join a repository. The agent tools (#7) therefore do not offer it.

### Confirmation

- Tests with real git repositories cover subfolder, worktree, clone, submodule, no remote, no git, and the two false claims below.
- Tests show that two repositories that join one project are one project, and that leaving undoes it.

## Pros and cons of the options

### One repository

- Good, because it needs no command.
- Bad, because a frontend and its backend cannot share what they know.

### Everything on the hub

- Good, because one search sees everything.
- Bad, because every project's agents read every other project's notes, a downloaded one's included.

### A file in each repository

- Good, because a clone would already be grouped.
- Bad, because a downloaded repository could claim to belong to a project and read its knowledge.

### Guessing the group

- Bad, because a wrong guess opens knowledge silently.

### The remote address

- Good, because clones on every machine would be the same repository without a command.
- Bad, because many repositories have none, and forks and mirrors have another.
- Bad, because it is a line in the folder's git configuration, which a downloaded archive can bring along.

### The first commit

- Good, because it needs no remote and survives moving.
- Bad, because every fork has the same one, so a changed copy of a public repository would read the original's knowledge.
- Bad, because a folder without git has none.

## More information

- Scratch test on 2026-12-25 with git 2.53: `git rev-parse` reports a folder as part of another repository when its `.git` is a file that points there, and when its git configuration sets `core.worktree` to it. In the first case that repository's `git worktree list` does not hold the folder; in the second the folder is not inside the reported working folder.
- `git worktree list` and `git rev-parse`: https://git-scm.com/docs/git-worktree, https://git-scm.com/docs/git-rev-parse.
- ADR 0006, open decision on scope; ADR 0033.
- Change folder: `openspec/changes/98-hub-a-database-and-projects/design.md`, D2, owner decision 4.
