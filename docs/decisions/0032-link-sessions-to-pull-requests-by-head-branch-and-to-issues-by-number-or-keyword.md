---
title: "Sessions are linked to pull requests by head branch, and to issues by the branch's number or GitHub's closing keywords"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #8 and its revision, 2026-12-25
---

# 0032 Sessions are linked to pull requests by head branch, and to issues by the branch's number or GitHub's closing keywords

## Context and problem statement

The hub serves each session with its `cwd` and `branch`, but the feed carries no ticket number (daemon requirement "No message excerpt and no ticket number in the feed"). Issue #8 asks the hub to show which session works each issue and pull request. The first draft read only the branch's leading number, which is how this project names its branches. aphelion is general purpose (ADR 0033): most projects name branches in other ways, some sessions run in folders without git, and a machine can run sessions in several projects that all have an issue 12.

How does the hub know which repository a session is in, which pull request it works, and which issue?

## Decision drivers

- It works with any branch name, and asks nobody to change theirs.
- Nothing is guessed: a link that is shown is one that the branch or the pull request states.
- A session is never joined to issue 12 of a project it is not working in.
- The text of a pull request can be written by anyone.
- Nothing to configure, and no error for a folder that has less.

## Considered options

Repository of a session:

1. The GitHub repository of the session's folder, from its git remote `origin`.
2. One repository named by a flag or environment variable; every session counts as in it.
3. A configuration file that lists repositories, matched by remote as in 1.

Pull request of a session:

1. The one whose head branch, in the same repository, is the session's branch.
2. The one that links the issue the session's branch names.

Issue of a session or pull request:

1. The leading number of the branch and GitHub's closing keywords in the pull request's text, both.
2. The leading number of the branch only.
3. Any number anywhere in the branch name, such as `feat/12-blocked-reason`.
4. GitHub's own list of the issues a pull request closes.

## Decision outcome

Option 1 of each group. The owner decided them on 2026-12-25 (issue #8). Three details were added in the revision and are confirmed by accepting this record: a fork's branch is not the repository's branch of the same name, both ways to an issue count together, and the keywords count only for the default branch, as on GitHub.

- A folder without git, without `origin` or with an `origin` on another host has no repository. Its sessions work no ticket, and that is not an error.
- A session works an open pull request when both are in the same repository and the session's branch is the pull request's head branch, whatever its name. The head branch of a pull request from a fork is in the fork, so a session on the repository's own `main` does not work a pull request that comes from a fork's `main`.
- A branch names issue N when it starts with N's digits followed by `-` or the end of the name. GitHub names a branch this way when it creates one from an issue: the name "defaults to issue number and title".
- The text of a pull request names issue N by one of GitHub's closing keywords, `close`, `closes`, `closed`, `fix`, `fixes`, `fixed`, `resolve`, `resolves` and `resolved`, by GitHub's documented rules: any case, an optional colon, `#N`, a keyword for each issue, and only when the pull request targets the default branch.
- A pull request links every issue that its head branch or its text names. A session works the issue its branch names and the issues of the pull requests it works.
- A link is made only to an open issue of the same repository that the hub holds. Text can produce nothing else, and the text itself is not served.
- The text is read in GitHub's text-only form, which leaves out hidden comments, where templates keep examples.
- When none of this gives an issue, none is shown.

### Consequences

- Good, because a session on `login-timeout` is shown on its pull request, and on issue 12 when that pull request says "fixes #12".
- Good, because it needs only what the feed and GitHub already carry, plus the folder's remote.
- Bad, because a session on a branch without a number shows no issue until its pull request is open.
- Bad, because a branch such as `2026-notes` names issue 2026 if that issue is open.
- Bad, because a link made by hand in GitHub's sidebar is not seen, and a keyword inside a code example counts.
- Bad, because a clone whose `origin` is a fork shows the fork's issues and pull requests, not the original's.
- Bad, because daemons of other machines (#55) will have to send the repository of each session, since the hub cannot read their folders.

### Confirmation

- A table test of the branch rule with `12-show-blocked-reason`, `12`, `feat/12-blocked-reason`, `v2-cleanup` and `12abc`.
- A table test of the keyword rule with all nine keywords, upper case, a colon, several issues, another repository, a hidden comment and another target branch.
- Tests that a folder without git works no ticket and reports nothing, that a folder named `12-…` on branch `main` works no issue, that a fork's `main` is not the repository's `main`, and that a session in another repository with the same issue number is not joined.

## Pros and cons of the options

### Folder remote, configured repository, configuration file

- Folder remote: good, because nothing is set and projects stay apart; bad, because it runs git in session folders and assumes `origin`, the name `git clone` gives.
- Configured repository: good, because it works for forks; bad, because a session in another project is joined to the wrong issue.
- Configuration file: good, because it is explicit; bad, because the daemon has no configuration file, and it still needs the remote to place each session.

### Pull request by head branch, or through the issue

- Head branch: good, because GitHub states it and it works with any name.
- Through the issue: bad, because it needs a number in the branch name, and two pull requests can close one issue.

### Number and keywords

- Good, because both are GitHub's own ways and either is enough.
- Good, because the result can be checked: for 180 open pull requests of two public repositories on 2026-12-25 the keyword rule gave the same issues as GitHub's own list in 176. Of the other four, one had been linked by hand, two named an issue that does not exist, which the hub leaves out, and one had the keyword inside a code example.
- Bad, because the text has to be read by rules that GitHub may change.

### Number only

- Bad, because it works only for projects that put the number first.

### Any number in the name

- Bad, because `v2-cleanup` would name issue 2.

### GitHub's own list

- Good, because it is exactly what GitHub shows.
- Bad, because it is available only through GraphQL, which is sent with `POST`, and the client refuses that (ADR 0031).

## More information

- Issue #8 and the owner's answers of 2026-12-25. Change folder: `openspec/changes/8-tickets-read-only-cache-of-github-issues-and-prs-in-the-hub-with-the-agent-working-each/design.md`, D4 and "Owner decisions".
- The name of a branch created from an issue: "The name of the new branch. Defaults to issue number and title.", input field `name` of `createLinkedBranch`, https://docs.github.com/en/graphql/reference/issues (checked 2026-12-25). The guide "Creating a branch to work on an issue" describes the feature but not the name.
- Closing keywords and their rules: https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/linking-a-pull-request-to-an-issue (checked 2026-12-25).
- `head`, `base` and the text-only form `application/vnd.github.text+json` of the pull request list: https://docs.github.com/en/rest/pulls/pulls#list-pull-requests (checked 2026-12-25).
- `origin` as the default remote name: https://git-scm.com/docs/git-clone (checked 2026-12-25).
