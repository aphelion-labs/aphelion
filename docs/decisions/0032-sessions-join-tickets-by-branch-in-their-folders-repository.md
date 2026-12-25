---
title: "Sessions are joined to issues and pull requests by branch name, in the repository of the session's folder"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #8, 2026-12-25
---

# 0032 Sessions are joined to issues and pull requests by branch name, in the repository of the session's folder

## Context and problem statement

The hub serves each session with its `cwd` and `branch`, but the feed carries no ticket number (daemon requirement "No message excerpt and no ticket number in the feed"). Issue #8 asks the hub to show which session works each issue, "from the branch's numeric prefix, never from a directory name". ADR 0010 leaves branch and worktree naming open. A machine can run sessions in more than one project, and two projects can both have an issue 12. Which branch names count, how is a pull request linked to its issue, and how does the hub know which repository a session is in?

## Decision drivers

- Never read a folder name (issue #8).
- A session must not be joined to issue 12 of a project it is not working in.
- No setting where none is needed: the hub runs "with nothing to configure" (hub requirement "Hub runs inside the daemon with no network").
- Leave ADR 0010's naming decision as open as possible.

## Considered options

Branch rule:

1. The leading decimal digits, followed by `-` or the end of the name.
2. The full form `<issue>-<slug>` of the Blueprint and this repository's CLAUDE.md.
3. Any number anywhere in the name, such as `feat/12-blocked-reason`.

Pull request to issue:

1. The issue its head branch names, by the same rule.
2. `Closes #N` in the pull request's body.
3. GitHub's "closing issues" link.

Repository of a session (open decision 1):

1. The GitHub repository of the session's folder, from its git remote `origin`, tracked while a session is in it.
2. One repository named by a flag or environment variable; every session counts as in it.
3. A configuration file that lists repositories, matched by remote as in 1.

## Decision outcome

Branch rule 1 and pull-request link 1. The repository is open decision 1; the recommendation is option 1.

- Only the leading number is read, so ADR 0010's naming decision stays open for everything after it. A branch in another form names no issue.
- The head branch is a field GitHub sets and the same rule reads it. A body is free text that nothing checks, and the closing-issues link is GraphQL only, which ADR 0031 rules out.
- A session works the issue its branch names and the pull request whose head branch is its branch, both in the session's repository.
- Recommendation for open decision 1: option 1. It needs no setting and keeps projects apart. Its costs: a fork whose `origin` is the fork tracks the fork, and when sessions of other machines arrive (#55), their daemons must send each session's repository, since the hub cannot read their folders.

### Consequences

- Good, because the join needs only what the feed and GitHub already carry, plus the session folder's remote.
- Good, because a Dependabot or release branch simply names no issue.
- Bad, because a branch such as `2026-notes` names issue 2026 if that issue exists.
- Bad, because a pull request whose branch does not start with its issue's number shows no link, even when its body says `Closes #N`.

### Confirmation

- A table test of the branch rule with `12-show-blocked-reason`, `12`, `feat/12-blocked-reason`, `v2-cleanup` and `12abc`.
- Tests that a folder named `12-…` on branch `main` works no issue, and that a session in another repository with the same issue number is not joined.

## Pros and cons of the options

### Leading number

- Good, because it is all the join needs and decides nothing else about names.
- Bad, because a date-like prefix can match an issue.

### Full `<issue>-<slug>` form

- Bad, because it answers ADR 0010's open naming decision for every team, for no gain in the join.

### Any number in the name

- Bad, because `v2-cleanup` would name issue 2.

### `Closes #N` in the body

- Bad, because it is free text, can name several issues, and the TUI would show links nobody can check.

### Closing-issues link

- Bad, because it needs GraphQL (ADR 0031).

### Folder remote, configured repository, configuration file

- Folder remote: good, because nothing is set and projects stay apart; bad, because it reads git in session folders and assumes `origin`.
- Configured repository: good, because it is one value and works for forks; bad, because a session in another project is joined to the wrong issue.
- Configuration file: good, because it is explicit; bad, because the daemon has no configuration file today, and it still needs the remote to place each session.

## More information

- Issue #8 and the owner's comment of 2026-12-25. Change folder: `openspec/changes/8-tickets-read-only-cache-of-github-issues-and-prs-in-the-hub-with-the-agent-working-each/design.md`, D3 and open decision 1.
- `origin` as the default remote name: https://git-scm.com/docs/git-clone (checked 2026-12-25).
