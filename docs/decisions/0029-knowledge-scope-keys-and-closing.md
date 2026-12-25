---
title: "Knowledge belongs to a project of one or more repositories, links carry their repository, and any agent may close a note on the record (amends 0006)"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #3, 2026-12-25
---

# 0029 Knowledge belongs to a project of one or more repositories, links carry their repository, and any agent may close a note on the record (amends 0006)

## Context and problem statement

ADR 0006 left three questions open: what one knowledge base covers, how names in links are made equal so that `watch.go` and `internal/daemon/watch.go` do not drift apart, and who may supersede or retract another agent's decision. ADR 0033 adds that a project may be one folder, one repository or several repositories, and left to issue #3 how repositories are grouped. An agent that builds a frontend should be able to find what its backend offers. At the same time `main.go` and `issue 7` mean something else in each repository, and knowledge must not leak to a repository that merely claims to belong.

## Decision drivers

- Knowledge is shared where work is shared, and nowhere else.
- Nothing has to be set up in a folder, with or without git, a git host or tickets (ADR 0033).
- A downloaded repository is not trusted. Whatever a file in it says must not open the user's knowledge to it.
- Links about one thing must meet, and links about different things must not.
- Nothing can be enforced that the hub cannot check: every caller is the user's own account, and `agent` is what the caller says.
- Every row says who wrote it (ADR 0006), and so should every close.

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

Names in links:

1. PoC 03: drop a leading `./` and `#`.
2. A rule for each sort of name, with issues and pull requests as numbers.
3. Tidy file paths, and take every other name as it is.

Who may close a node:

1. Any caller, with the call's provenance recorded.
2. Only a caller with the same `agent` as the writer.
3. Only a person.

## Decision outcome

Covers 3, grouping 1, names 3 and closing 1 (owner, issue #3, 2026-12-25). Recognition 1 follows from the drivers and is proposed here.

- A repository, or a folder without git, is a project of its own until the user runs `aphelion project join <project>` in it. Its notes come along. `aphelion project leave` undoes it.
- The grouping is only in the hub's database. aphelion neither writes it to a repository nor reads it from one.
- A repository is recognised by the path of its main working folder, so all its worktrees and subfolders belong to it. git's answer is checked twice: the folder must lie inside the working folder that git reports, and the repository must list that working folder among its own. Otherwise the folder stands for itself. A folder without git stands for itself only, not for the folders below it.
- A second clone or a moved folder is a new repository until it is joined with `--as <name>`, which says that it is a copy of the one with that name.
- Every thing that a link leads to carries its repository, added by the hub. A thing of another repository is reached by its id, or by a file path that leads there.
- File paths are tidied: relative to the call's folder, cleaned, and then relative to the top of the repository that holds the file. A file outside the project keeps its full path. The file does not have to exist.
- Every other name is stored exactly as given. New names come back with the similar ones that exist, and nothing is merged.
- Any caller may supersede or retract any decision or note of its project. The *replaces* link and the retraction record carry the call's provenance.
- Provenance (this amends ADR 0006): there is no `ticket` field, because a ticket is a thing that a note is about. The caller gives `agent`, `source`, and `session` unless the source is `import`; the hub adds machine, repository, branch and commit.

### Consequences

- Good, because a frontend's agent finds what a backend's agent wrote, after one command in each.
- Good, because it works in any folder with nothing set up.
- Good, because a downloaded folder cannot name itself into a project.
- Good, because a wrong close is visible and is undone by a new node, like any other fact.
- Bad, because a second clone and a moved folder need the command once more.
- Bad, because a name meant for the whole project, such as `JIRA-123`, is one thing in each repository that uses it. The answer to the write shows the other one, and a search finds the notes of both.
- Bad, because no rule can join `watch.go` and `internal/daemon/watch.go` when an agent names the wrong folder; that rests on the similar names.
- Bad, because any agent can close any node; until there is authentication (#55), the record is the only guard.
- Bad, because any program of the user can call the hub and join a repository. The agent tools (#7) therefore do not offer it.

### Confirmation

- Tests with real git repositories cover subfolder, worktree, clone, submodule, no remote, no git, and the two false claims below.
- Tests show the same file name in two repositories of one project making two things, and a note of one repository found from the other.
- Tests show the *replaces* link and the retraction record carrying the closing caller's provenance.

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

### A rule for each sort of name

- Good, because it refuses obvious mistakes.
- Bad, because it has to know every ticket system, and an issue such as `JIRA-123` is not a number (ADR 0033).

### Only the writer, or only a person, may close

- Bad, because `agent` is whatever the caller says, and the hub cannot tell a person from an agent, so the check protects nothing.

## More information

- Scratch test on 2026-12-25 with git 2.53: `git rev-parse` reports a folder as part of another repository when its `.git` is a file that points there, and when its git configuration sets `core.worktree` to it. In the first case that repository's `git worktree list` does not hold the folder; in the second the folder is not inside the reported working folder.
- `git worktree list` and `git rev-parse`: https://git-scm.com/docs/git-worktree, https://git-scm.com/docs/git-rev-parse.
- ADR 0006, open decisions on scope, key normaliser and who may supersede or retract; ADR 0033.
- PoC 03: `~/DEV/aphelion-poc/03-knowledge-graph/internal/kb/write.go` (`normalizeRef`), 2026-10-15.
- Change folder: `openspec/changes/3-knowledge-graph-schema-write-link-supersede-retract-and-keyword-search/design.md`, D2 and D3, owner decisions 4 to 6.
