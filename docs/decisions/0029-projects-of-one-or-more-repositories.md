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

Who says which repository a folder is in:

1. aphelion reads the folders itself.
2. git, with checks of its answer.

## Decision outcome

Covers 3 and grouping 1 (owner, issue #3, 2026-12-25). Recognition 1 and reading the folders follow from the drivers.

- A repository, or a folder without git, is a project of its own until the user runs `aphelion project join <project>` in it. What the hub keeps for it, such as its notes, comes along. `aphelion project leave` undoes it.
- The grouping is only in the hub's database. aphelion neither writes it to a repository nor reads it from one.
- A repository is recognised by the path of its main working folder, so all its worktrees and subfolders belong to it. A folder without git stands for itself only, not for the folders below it.
- A project is only a name. A name that is empty, `.` or `..`, or holds a `/`, is refused. `join` does not take a folder that stands for its project: a download can bring a link to a repository of the user, and `join ..` would make a project called `..` in which unrelated repositories meet.
- aphelion finds the repository by reading, and starts no git for it (only the tickets ask git, for the remote `origin`: ADR 0032). It looks from the call's folder upwards and stops at the first folder that holds anything called `.git`, or that is a bare repository. It never looks above that folder, whatever state the `.git` is in: empty, broken, unreadable or a link to nothing. Otherwise a download whose `.git` aphelion does not understand would get into the repository around it.
- The folder where the search stops stands for itself, with its subfolders, unless it is a worktree: then its `.git` file names an entry in the `worktrees` of a repository's git directory, that entry names the folder back, and the entry lies outside the folder. Then the main working folder of that repository counts. No other setting is read, `core.worktree` and `commondir` included, with one exception: for a worktree of a submodule, `core.worktree` in the submodule's git directory says where the submodule is, and counts only if the `.git` there names that git directory.
- If the `.git` where the search stops belongs to another account, the call's folder stands for itself alone. git refuses it too, because in a shared folder such as `/tmp` anybody could put one above the user's folders.
- At most 1 MiB is read of a file, git's own limit for a `.git` file (`max_file_size` in its `setup.c`), and only of a regular file, not through a link. A download could otherwise stop the call with a pipe, fill the memory, or make the hub open and close its own database, which drops SQLite's locks. A `.git` that is a link to a git directory still counts.
- A path or name that is not valid UTF-8, or holds U+FFFD, is refused by the command and by the hub. JSON puts U+FFFD in place of a bad byte, so such a name could arrive as the name of another folder.
- The command and the daemon's log show U+FFFD in place of each control character and each bidirectional formatting character, as the TUI does (requirement "Text from sessions cannot control the terminal"), because a download chooses the names of its folders.
- After `leave` a repository is alone in its project. That project is named by the path of the repository's folder, and no name that `join` takes holds a `/`, so nobody else can get into it.
- A second clone or a moved folder is a new repository until it is joined with `--as <name>`, which says that it is a copy of the one with that name.

### Consequences

- Good, because a frontend's agent can find what a backend's agent wrote, after one command in each.
- Good, because it works in any folder with nothing set up.
- Good, because a downloaded folder cannot name itself into a project.
- Bad, because a second clone and a moved folder need the command once more.
- Bad, because git does not record which folder uses a separate git directory (`git init --separate-git-dir`). Its worktrees belong together, under the git directory, but not to that folder. No safe rule can join them: a download's `.git` file looks the same.
- Bad, because git's list of exceptions for other accounts, `safe.directory`, is not read. In such a repository every folder stands for itself.
- Bad, because git skips an empty `.git` folder and aphelion does not: a folder with one stands for itself, although git sees it in the repository around it.
- Bad, because any program of the user can call the hub and join a repository. The agent tools (#7) therefore do not offer it.

Accepted limits:

- A downloaded folder without a `.git` of its own, inside one of the user's repositories, is a part of that repository, as git sees it too. The user keeps downloads outside.
- A folder that is put exactly where a repository of a project was takes over its place. The user runs `leave` before moving or deleting a repository.
- A download that is put exactly where a repository still lists a deleted worktree counts as that worktree.
- `git worktree repair`, run by the user in a download, can make a repository list the download as its worktree.
- A download that is itself called `.git` makes the folder around it stand for itself with its subfolders, so plain folders beside it count as one repository.
- Whoever goes through a link in a download into another repository is in that repository, and `join` and `leave` there act on it.
- A hard link to the hub's database would be opened as a file of the folder. It takes a program that runs as the user, or an unpacker that lets a link out of its folder.

### Confirmation

- Tests with real git repositories cover subfolder, worktree, clone, submodule, no remote and no git.
- A table test fills a downloaded folder with every trick we know, from `core.worktree` to forged lists of worktrees. In each case it stands for nothing outside itself, and `join` and `leave` in it change no other repository.
- A test compares aphelion with `git rev-parse --show-toplevel` and `git worktree list` on many layouts. On honest ones both agree. On strange ones aphelion may only be stricter.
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

### Reading the folders

- Good, because nothing that a folder configures can decide or run, and there is no version of git to support.
- Bad, because aphelion has to know git's layout of worktrees. It is documented in gitrepository-layout.

### Asking git

- Good, because git knows every layout.
- Bad, because git believes the folder: each setting that moves the working folder needs a check of its own. The first version checked two and missed a `core.worktree` that names a folder above.
- Bad, because `git worktree list -z` needs git 2.36, and without `-z` a folder name with a newline can forge an entry.

## More information

- Tests on 2026-12-26 with git 2.53: `git rev-parse --show-toplevel` reports a folder above a download as its working folder when the download's configuration names it in `core.worktree`, and `git worktree list` waits for ever when a `gitdir` file is a pipe.
- git's layout: https://git-scm.com/docs/gitrepository-layout, https://git-scm.com/docs/git-worktree. The limit and the check of the account: https://github.com/git/git/blob/v2.53.0/setup.c.
- ADR 0006, open decision on scope; ADR 0033.
- Change folder: `openspec/changes/archive/2026-12-26-98-hub-a-database-and-projects/design.md`, D2, owner decision 4.
