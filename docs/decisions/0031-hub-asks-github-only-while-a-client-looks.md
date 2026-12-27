---
title: "The hub asks GitHub only while a client looks, with a client that can only read"
status: accepted
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #8 and its revision, 2026-12-25
---

# 0031 The hub asks GitHub only while a client looks, with a client that can only read

## Context and problem statement

Issue #8 asks the hub to show the open issues and pull requests of a project on GitHub, with their check runs and the sessions that work them. aphelion has no ticket store of its own and never writes to GitHub (ADR 0007). The first draft kept a copy that a background poll refreshed every minute. The owner did not want that: such a copy can be out of date, and nobody who reads it can tell.

When does the hub ask GitHub, what does it answer when GitHub cannot be asked, with which credential, and how is "only reads" made a property of the code rather than of care?

## Decision drivers

- Nothing is shown as current that is not (owner, 2026-12-25).
- No request to GitHub that nobody needs.
- Nothing to configure, and no problem reported where a project has no GitHub (ADR 0033).
- A test proves that the client issues only read requests.
- No number without a source.

## Considered options

When GitHub is asked:

1. While a client looks: a fetch checks first and then answers; a follower gets a check at once and then every 60 seconds.
2. In the background, every 60 seconds or less often, whether or not anybody looks.
3. At once with what is held, and a check afterwards.

What is kept:

1. GitHub's last answers and their ETags, in memory.
2. The same, in the hub's database, so that they survive a restart.
3. Nothing.

Credential:

1. The token `gh` already uses.
2. A separate read-only token in an environment variable.
3. None.

Only reads:

1. A `RoundTripper` under go-gh's HTTP client that returns an error for every method but `GET` before anything is sent.
2. A lint rule that forbids calls to write methods.
3. A wrapper type that exposes only a `Get` method.

What a check reads:

1. The whole open lists (`issues?state=open`, `pulls?state=open`) and each open pull request's check runs, page by page, with an ETag for each page.
2. The issue list with `state=all&since=<newest update>`.
3. One GraphQL query for issues, pull requests, linked issues and check runs.

## Decision outcome

Option 1 of each group. The owner decided the first three groups on 2026-12-25 (issue #8), and that open issues and pull requests are shown and closed ones are not.

- `GET /tickets` checks with GitHub and then answers. `GET /tickets/watch` checks at once and then 60 seconds after each check, while at least one client follows, and at once when a session appears in a repository that the answer does not hold yet. With no client, nothing is sent, and a running check stops when its last client leaves.
- Clients that ask while a check runs share it. There is never more than one check, and within it one request at a time, as GitHub asks for avoiding secondary rate limits.
- Each repository in the answer carries the time its last complete check began. When the hub cannot check, it answers at once with the last known entries, that time and the reason: `unreachable`, `error`, `rate_limited` or `no_credential`.
- Every request is conditional. A `304` means that GitHub has just confirmed the kept page, and it is free. After the last page the entries are built anew from all pages, so a closed entry on any page is gone.
- On a rate limit the hub sends nothing until the time in GitHub's headers, or for one minute, the least GitHub allows, when they hold none. A request GitHub has not begun to answer after 10 seconds counts as unreachable, because GitHub itself ends a request that takes it longer. Pages hold 100 entries, GitHub's maximum, because somebody waits for them.
- The transport refuses before sending, whoever builds the request, including go-gh's GraphQL client, which sends `POST`. So a token that may write cannot be used to write.
- The token is looked up at each check, so signing in with `gh` works without a restart of the daemon.

### Consequences

- Good, because an answer is either just checked or says that it is not, and why.
- Good, because a machine where nobody looks at tickets sends nothing, and one without GitHub notices nothing.
- Good, because a write cannot leave the process even if later code asks for one.
- Good, because the hub writes no file and needs no database for this.
- Bad, because a client waits for GitHub: about 35 ms for each unchanged page and 80 ms for a full one, measured on 2026-12-25, and up to 10 seconds when GitHub does not answer.
- Bad, because each open pull request costs one request in every check. A repository with a thousand of them makes a client wait for more than half a minute and may meet a secondary rate limit.
- Bad, because GraphQL, and with it GitHub's own list of linked issues, is not available; ADR 0032 links them by GitHub's documented rules instead.
- Bad, because a repeated secondary limit waits one minute each time, where GitHub advises a growing wait; a growth factor would be a number for the owner.

### Confirmation

- A test sends `POST`, `PUT`, `PATCH`, `DELETE` and a GraphQL query through the client and asserts an error and an empty test server.
- Tests with a fake clock and a test server assert no request without a client, one check for two clients, 60 seconds between the checks of a follower, and no request before the end of a rate-limit pause.
- Tests assert the `If-None-Match` header on repeat requests, an unchanged answer apart from its time after `304`s, and the old time and a reason when the server is gone.

## Pros and cons of the options

### Ask while a client looks

- Good, because the answer is as current as GitHub's own.
- Bad, because the client waits for it.

### Poll in the background

- Good, because a client gets its answer at once.
- Bad, because that answer can be a minute old or, when polling fails, much older.
- Bad, because it asks GitHub all day on machines where nobody looks.

### Answer first, check afterwards

- Good, because a client that follows sees something at once.
- Bad, because a client that asks once, such as an MCP tool, gets the old state.

### Memory, database, nothing

- Memory: good, because repeat checks are free; bad, because the first check after a restart reads everything.
- Database: bad, because a stored list is wrong until the first check replaces it, and it needs tables and a migration.
- Nothing: bad, because every check would count in full, and an unreachable GitHub would leave nothing to show.

### Credential

- `gh`'s token: good, because nothing has to be set up; bad, because it may be allowed to write, which the transport prevents.
- Separate token: good, because the token itself is limited; bad, because it has to be created, set and renewed.
- None: bad, because GitHub then allows 60 requests an hour and private repositories cannot be read.

### Transport that refuses, lint rule, wrapper with only Get

- Transport: good, because it sits under every request the library builds; bad, because it works at run time, which the test covers.
- Lint rule: bad, because it knows only the calls it lists; `Do` with a method string passes it.
- Wrapper: bad, because the go-gh client inside remains reachable from the same package.

### Whole lists, `since`, GraphQL

- Whole lists with an ETag for each page: good, because unchanged pages are free and closed entries disappear; bad, because the number of requests grows with the number of open entries.
- `since`: bad, because seeing closed entries needs `state=all`, so the first check reads every closed issue, and the pull request list has no `since`.
- GraphQL: good, because one query returns everything; bad, because it is a `POST`, which the transport refuses, and it has no ETags.

## More information

- Issue #8 and the owner's answers of 2026-12-25. Change folder: `openspec/changes/archive/2026-12-26-8-tickets-read-only-cache-of-github-issues-and-prs-in-the-hub-with-the-agent-working-each/design.md`, D1 to D3 and "Owner decisions".
- Conditional requests, and one request at a time: https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api (checked 2026-12-25).
- Rate limits, their responses and waits: https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api (checked 2026-12-25). It does not say whether a `304` counts against the secondary limits.
- GitHub's 10 seconds: https://docs.github.com/en/rest/using-the-rest-api/troubleshooting-the-rest-api#timeouts (checked 2026-12-25).
- Pagination and `per_page`: https://docs.github.com/en/rest/using-the-rest-api/using-pagination-in-the-rest-api (checked 2026-12-25).
- go-gh v2.17.1, `pkg/api/http_client.go` and `pkg/auth/auth.go`: the token goes only to the configured host and its subdomains, and is found in `GH_TOKEN`, `GITHUB_TOKEN`, `gh`'s configuration or its keyring (read 2026-12-25).
