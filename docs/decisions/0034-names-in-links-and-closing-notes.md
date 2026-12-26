---
title: "Links carry their repository, file paths are tidied and other names kept, and any agent may close a note on the record (amends 0006)"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #3, 2026-12-25
---

# 0034 Links carry their repository, file paths are tidied and other names kept, and any agent may close a note on the record (amends 0006)

## Context and problem statement

ADR 0006 left two questions open beside what one knowledge base covers, which draft ADR 0029 (issue #98) answers with a project of one or more repositories: how names in links are made equal so that `watch.go` and `internal/daemon/watch.go` do not drift apart, and who may supersede or retract another agent's decision. In a project of several repositories, `main.go` and `issue 7` mean something else in each repository.

## Decision drivers

- Links about one thing must meet, and links about different things must not.
- No ticket system, git host or naming rule is assumed (ADR 0033).
- Nothing can be enforced that the hub cannot check: every caller is the user's own account, and `agent` is what the caller says.
- Every row says who wrote it (ADR 0006), and so should every close.

## Considered options

Names in links:

1. PoC 03: drop a leading `./` and `#`.
2. A rule for each sort of name, with issues and pull requests as numbers.
3. Tidy file paths, and take every other name as it is.

A name that is not a file, such as `JIRA-123`, used in two repositories of a project:

1. One thing for each repository.
2. One thing for the whole project.

Who may close a node:

1. Any caller, with the call's provenance recorded.
2. Only a caller with the same `agent` as the writer.
3. Only a person.

## Decision outcome

Names 3 and closing 1 (owner, issue #3, 2026-12-25). A name in two repositories 1 (owner, 2026-12-26).

- Every thing that a link leads to carries its repository, added by the hub. A thing of another repository is reached by its id, or by a file path that leads there.
- This holds for every name and not only for files, because the two mistakes do not cost the same. When names are kept apart wrongly, a search still finds the notes of both repositories, and a write shows the similar name. When they are joined wrongly, an agent gets false information.
- File paths are tidied: relative to the call's folder, cleaned, and then relative to the top of the repository that holds the file. A file outside the project keeps its full path. The file does not have to exist.
- Every other name is stored exactly as given. New names come back with the similar ones that exist, and nothing is merged.
- Any caller may supersede or retract any decision or note of its project. The *replaces* link and the retraction record carry the call's provenance.
- Provenance (this amends ADR 0006): there is no `ticket` field, because a ticket is a thing that a note is about. The caller gives `agent`, `source`, and `session` unless the source is `import`; the hub adds machine, repository, branch and commit.

### Consequences

- Good, because a wrong close is visible and is undone by a new node, like any other fact.
- Good, because `issue 7` of one repository is never taken for `issue 7` of another.
- Bad, because a name meant for the whole project, such as `JIRA-123`, is one thing in each repository that uses it. The answer to the write shows the other one, and a search finds the notes of both.
- Bad, because no rule can join `watch.go` and `internal/daemon/watch.go` when an agent names the wrong folder; that rests on the similar names.
- Bad, because any agent can close any node; until there is authentication (#55), the record is the only guard.

### Confirmation

- Tests show the same file name in two repositories of one project making two things, and a note of one repository found from the other.
- Tests show that a write about `JIRA-123` in one repository lists the thing of that name in the other.
- Tests show the *replaces* link and the retraction record carrying the closing caller's provenance.

## Pros and cons of the options

### A rule for each sort of name

- Good, because it refuses obvious mistakes.
- Bad, because it has to know every ticket system, and an issue such as `JIRA-123` is not a number (ADR 0033).

### One thing for the whole project

- Good, because notes about `JIRA-123` meet on one thing, whichever repository they were written in.
- Bad, because `issue 7` of two repositories becomes one, and an agent reads notes about the wrong issue.

### Only the writer, or only a person, may close

- Bad, because `agent` is whatever the caller says, and the hub cannot tell a person from an agent, so the check protects nothing.

## More information

- ADR 0006, open decisions on the key normaliser and on who may supersede or retract; ADR 0033.
- PoC 03: `~/DEV/aphelion-poc/03-knowledge-graph/internal/kb/write.go` (`normalizeRef`), 2026-10-15.
- Change folder: `openspec/changes/3-knowledge-graph-schema-write-link-supersede-retract-and-keyword-search/design.md`, D3, owner decisions 4 to 6 and 12.
