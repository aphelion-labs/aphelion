# Design

## Context

See proposal.md for why. The hub runs inside `aphelion daemon`, serves one machine, keeps session state in memory and answers local clients on a Unix socket with the full list at once and after every change (ADR 0017, ADR 0018). Each session event carries `cwd` and `branch` but no ticket number (daemon requirement "No message excerpt and no ticket number in the feed"), so the join has to happen in the hub. Nothing in aphelion reads GitHub yet, and the daemon has no configuration file.

GitHub facts this design relies on, from the REST API documentation (checked 2026-12-25; links in the draft ADRs):

- A conditional request (`If-None-Match` with a stored ETag) that gets `304 Not Modified` does not count against the primary rate limit when it is authorized. Unauthenticated requests get 60 an hour and their 304s count.
- The issue list also returns pull requests, marked with a `pull_request` key, but without their head branch or head commit; the pull request list has both.
- Primary rate limit: `403` or `429` with `x-ratelimit-remaining: 0`; retry after `x-ratelimit-reset`. Secondary rate limit: retry after `retry-after` seconds when present, else after the reset time when `x-ratelimit-remaining` is 0, else after at least one minute. Requests should be sent one at a time.

On 2026-12-25 `aphelion-labs/aphelion` had 28 open issues and no open pull request.

## Goals / Non-Goals

**Goals:**

- Serve open issues and pull requests with their labels, the reviewer bot's check and the sessions that work them, without anybody opening GitHub.
- A client that can only read, provably.
- No number that somebody has to choose, beyond the open decisions below.

**Non-Goals:**

- The panel (#60), the MCP tools (#7) and several machines (#55).
- Choosing the hub's database. #3 does that; this change needs none with the recommended answer to OD 4.
- Comments, reviews, assignees, milestones and commit statuses. No acceptance criterion asks for them, and each would add requests.
- GitHub Enterprise Server hosts.

## Decisions

### D1. A transport that refuses everything but GET (draft ADR 0031)

The client is go-gh's HTTP client (issue #8, Blueprint stack) built with a `RoundTripper` of ours that returns an error for every method other than `GET` before calling the real transport. go-gh's GraphQL client sends `POST`, so it is refused too. Only `internal/tickets` builds the client.

| | Transport that refuses | Lint rule only | Wrapper type with only a Get method |
|---|---|---|---|
| Stops a write added later | yes, at run time, whatever code builds the request | only calls the rule knows | no, the inner client is still reachable |
| Test for the acceptance criterion | send every other method, assert an error and an empty test server | a lint fixture | a test that cannot see other callers |

### D2. Poll whole lists, page by page, with an ETag per page (draft ADR 0031)

A poll of one repository sends, one at a time:

1. `GET /repos/{owner}/{repo}/issues?state=open`, every page, following `Link: rel="next"`. Entries with `pull_request` are skipped.
2. `GET /repos/{owner}/{repo}/pulls?state=open`, every page.
3. For each open pull request, `GET /repos/{owner}/{repo}/commits/{head_sha}/check-runs`, every page.

The hub stores, for each address, the last ETag, the parsed page and its next link. On `304` it reuses the stored page and its next link; on `200` it stores the new ones. After the last page the repository's entries are rebuilt from all its pages, so an issue that was closed disappears even when only a later page changed. Stored pages of a pull request that is no longer open are dropped.

No `per_page` parameter is sent, so GitHub's default page size applies and there is no number to choose. With every unchanged page answered by a free `304`, a larger page would only save requests that cost nothing against the primary limit.

Rejected: `since=<newest updated_at>` on the issue list. It needs `state=all` to see closes, so the first fill would read every closed issue, and the pull request list has no `since`. Rejected: GraphQL for linked issues and checks in one query. It is a `POST`, which D1 refuses, and GraphQL has no ETags.

### D3. The join reads only branch names (draft ADR 0032)

- A branch names issue N when it starts with N's digits followed by `-` or its end. This is all of the naming rule that aphelion needs, so the open decision on branch naming in ADR 0010 (repeated in the issue) needs no answer here: the slug and any other form are free, and a branch in another form names no issue.
- A pull request links the issue its head branch names. GitHub's own "closing issues" link is GraphQL only (D2), and `Closes #N` in a body is free text that the PR template asks for but nothing checks.
- A session works the issue its branch names and the pull request whose head branch is its branch, in the same repository. The folder name is never read (issue #8).
- The join runs in the hub each time the session list or the cache changes, and its result is part of the served list, so `/tickets/watch` sends a new line when a session starts or leaves.

### D4. Two calls on the existing socket (ADR 0017)

`GET /tickets` and `GET /tickets/watch` copy the form of `/sessions` and `/sessions/watch`: one JSON object, the full list on every change, newest-only for a slow client. The sessions in a ticket are copied from the hub's session list, so a client needs one call, not two. `GET /tickets` answers at once and does not wait for GitHub: a poll can be paused for a rate limit for up to an hour, which is too long to hold a client.

### D5. Package layout

- `internal/tickets`: the read-only client (D1), the poller and its stored pages (D2), the branch rule and the join (D3), the ticket types and their JSON. It imports neither `internal/adapter` (ADR 0013) nor `internal/hub`.
- `internal/hub`: the two calls. It gives the poller the current session list and gets back the joined list.
- `internal/daemon` and `cmd/aphelion`: find the credential (OD 5), start the poller, log "tickets are off" without one.

## Designed away

| Would-be number or choice | Why none is needed |
|---|---|
| Page size | GitHub's default (D2) |
| Retries and backoff after an error | The next poll is the retry ("Other failures keep the cache") |
| Wait after a rate limit | GitHub's headers, and GitHub's one-minute floor when it sends none |
| Requests in flight | One, as GitHub asks |
| Queue per client | None, as for sessions (ADR 0017) |
| Branch naming (ADR 0010 open decision) | Only the leading number is read (D3) |

## Open decisions

Each needs the owner's answer before its value is used (ADR 0001). Spec and tasks are written so that an answer only fills in a value or, for OD 4 (b), adds work that tasks.md names.

| # | Decision | Options | Recommendation |
|---|---|---|---|
| 1 | Which repositories are tracked, and how a session's repository is known | (a) the GitHub repository of each session's folder, from its git remote `origin` (git's name for the repository a clone came from), tracked while the hub serves a session in it; (b) one repository named by a flag or environment variable of `aphelion daemon`, and every session counts as in it; (c) a configuration file that lists repositories, with each session matched by its remote as in (a) | (a). Nothing to configure, which the hub requirement asks, and a session in another project on the same machine cannot be joined to the wrong issue 12, which (b) allows. A fork whose `origin` is the fork tracks the fork; that is the known cost. For #55 the daemon would then have to send each session's repository, since a hub on another machine cannot read the folder |
| 2 | Which issues and pull requests are kept | (a) open ones only; a closed one leaves at the next poll; (b) also those closed in the last N days, N to choose; (c) all, ever | (a). It needs no number, it is what agents work on, and the first fill costs a page per 30 open entries. (b) adds a number and makes the first fill read closed history; (c) grows with the project's age |
| 3 | Poll interval | (a) 60 seconds, as the Blueprint stack and the fallback poller of ADR 0010 used; (b) longer, such as 5 minutes; (c) poll only while a client follows `/tickets/watch`, at (a) | (a). Unchanged answers are free `304`s, so a short interval costs nothing against the 5,000 requests an hour, and a label change shows within a minute. (c) leaves the MCP tools with stale data |
| 4 | Whether the cache survives a restart (the issue's acceptance criterion) | (a) no: drop the criterion; the cache stays in memory and the first poll after a start fills it; (b) yes: store pages and ETags in the hub's database of #3 | (a). For this repository today the first poll is 2 requests (one page each of issues and pull requests) plus one per open pull request, out of 5,000 an hour. (b) makes #8 wait for #3, adds tables and a migration, and serves a list that may be stale until that same first poll. ADR 0018's rule applies: a stored list is wrong until the first poll replaces it |
| 5 | Which credential, and its scope | (a) the token `gh` uses for `github.com`, found by go-gh (`GH_TOKEN`, `GITHUB_TOKEN`, then `gh auth login`'s stored token); (b) a separate read-only fine-grained token in an aphelion environment variable, its name to choose; (c) none, unauthenticated | (a). Nothing to configure, and agents in this project already use `gh`. Its scope is whatever the user gave `gh`, often more than reading; D1 keeps aphelion from writing whatever the token allows. (b) limits the token itself, at the cost of a setup step and a token to rotate. (c) allows 60 requests an hour and counts `304`s, so at (a) of OD 3 it runs out within the hour |

Answers that change the spec: OD 1 names the source in the requirement "Tracked repositories" and adds a scenario for it. OD 2 (b) or (c) adds closed entries to "The cache holds the open issues and pull requests". OD 3 names the interval in "Polls run one request at a time, once per poll interval". OD 4 (a) removes the label from "What a restart keeps"; (b) replaces that requirement and modifies the hub requirement "Hub keeps its state in memory only". OD 5 names the credential in "The credential".

## Risks / Trade-offs

- [go-gh brings its own dependencies, such as a keyring library for `gh`'s stored token] → pin it at an exact version, and check in the PR that the binary stays static with `CGO_ENABLED=0` (ADR 0002) and how much larger it gets.
- [With OD 5 (a) the token can write, so a bug that bypasses D1 could write] → D1 sits at the transport, under every request go-gh builds, and its test sends every other method.
- [GitHub advises a growing wait when secondary rate limits repeat] → aphelion waits one minute each time, the least GitHub allows. A poll sends a few requests a minute, one at a time, all `GET`s, which secondary limits rarely touch. A growth factor would be a number for the owner.
- [A repository with thousands of open issues needs one request per page every poll] → the `304`s are free against the primary limit; secondary limits count them, which matters only for very large repositories. Accepted for this project.
- [Issue titles and labels are text anyone can write] → the hub serves them unchanged, like session fields; the TUI already cleans every string it draws.
- [OD 1 (a) runs `git` in session folders] → `git -C <cwd> remote get-url origin`, once per folder, with no shell. A folder without git or without an `origin` on `github.com` has no repository.

## Migration Plan

None. Without a credential the daemon behaves as today, and `/sessions` does not change.
