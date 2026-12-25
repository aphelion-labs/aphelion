---
title: "The hub reads GitHub with a GET-only client and polls whole lists with an ETag per page"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #8, 2026-12-25
---

# 0031 The hub reads GitHub with a GET-only client and polls whole lists with an ETag per page

## Context and problem statement

Issue #8 asks the hub for a read-only copy of the project's open issues and pull requests, with the reviewer bot's check (ADR 0016), polled with `cli/go-gh` and conditional requests (Blueprint stack, "Tickets" row; ADR 0010). GitHub Issues stays the only ticket store and nothing in aphelion writes to it (ADR 0004, ADR 0007). The credential the hub uses may be allowed to write (open decision 5 below). How is "read-only" made a property of the code rather than of care, and how does the hub poll so that unchanged data costs nothing and a closed issue still disappears?

## Decision drivers

- An acceptance criterion: a test or lint proves that the client issues only read requests.
- An acceptance criterion: repeat polls send the stored ETag, and a `304` leaves the cache unchanged.
- An acceptance criterion: on a rate-limit response, polling pauses until the reset time.
- No number that somebody has to choose (ADR 0001).

## Considered options

Read-only:

1. A `RoundTripper` under go-gh's HTTP client that returns an error for every method but `GET` before anything is sent.
2. A lint rule that forbids calls to write methods.
3. A wrapper type that exposes only a `Get` method.

Polling:

1. Whole open lists (`issues?state=open`, `pulls?state=open`) and each open pull request's check runs, page by page, with an ETag per page, at GitHub's default page size.
2. The issue list with `state=all&since=<newest update>`.
3. One GraphQL query for issues, pull requests, linked issues and checks.

## Decision outcome

Read-only option 1 and polling option 1.

- The transport refuses before sending, whoever builds the request, including go-gh's GraphQL client, which sends `POST`. A test sends every other method and checks that the test server received nothing.
- Each page's ETag, parsed content and next link are stored. A `304` reuses them; a `200` replaces them. After the last page the repository's entries are rebuilt from all pages, so a close on any page is seen.
- Requests go one at a time, as GitHub asks for avoiding secondary rate limits. No `per_page` is sent.
- On a rate limit the hub sends nothing until `x-ratelimit-reset` when `x-ratelimit-remaining` is 0, else for `retry-after` seconds, else for one minute, the least GitHub's documentation allows. Any other failure keeps the cache and the next poll is the retry.
- Open decision 2: which issues and pull requests are kept. Recommendation: open ones only, which needs no number.
- Open decision 3: the poll interval. Recommendation: 60 seconds, as the Blueprint stack and ADR 0010's fallback poller used.
- Open decision 4: whether the cache survives a restart. Recommendation: no; drop the acceptance criterion and keep the cache in memory, as ADR 0018 does for sessions.
- Open decision 5: the credential. Recommendation: the token `gh` already uses, found by go-gh.

### Consequences

- Good, because a write cannot leave the process even if later code asks for one.
- Good, because an unchanged page is a free `304`, and a closed issue still disappears at the next poll.
- Good, because the only waits come from GitHub's headers and documentation.
- Bad, because every page is requested every poll; a project with thousands of open issues sends many `304`s, which secondary limits still count.
- Bad, because GraphQL, and with it GitHub's own "closing issues" link, is not available; ADR 0032 links pull requests to issues by branch instead.
- Bad, because a repeated secondary limit waits one minute each time, where GitHub advises a growing wait; a growth factor would be a number for the owner.

### Confirmation

- A test sends `POST`, `PUT`, `PATCH`, `DELETE` and a GraphQL query through the client and asserts an error and an empty test server.
- Tests against a test server assert the `If-None-Match` header on repeat requests, an unchanged cache after `304`s, one request open at a time, and no request before the rate-limit time.

## Pros and cons of the options

### Transport that refuses

- Good, because it sits under every request the library builds.
- Bad, because it is checked at run time, not at compile time; the test covers that.

### Lint rule

- Bad, because it knows only the calls it lists; `Do` with a method string passes it.

### Wrapper with only Get

- Bad, because the go-gh client inside remains reachable from the same package.

### Whole lists with an ETag per page

- Good, because unchanged pages are free and closes are seen.
- Bad, because the number of requests grows with the number of open entries.

### `since` on the issue list

- Good, because one request covers all changes.
- Bad, because seeing closes needs `state=all`, so the first fill reads every closed issue, and the pull request list has no `since`.

### GraphQL

- Good, because one query returns linked issues and checks.
- Bad, because it is a `POST`, which the read-only transport refuses, and it has no ETags.

## More information

- Issue #8 and the owner's comment of 2026-12-25. Change folder: `openspec/changes/8-tickets-read-only-cache-of-github-issues-and-prs-in-the-hub-with-the-agent-working-each/design.md`, D1 and D2.
- Conditional requests and the primary rate limit: https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api#use-conditional-requests (checked 2026-12-25).
- Rate-limit responses and waits: https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api#exceeding-the-rate-limit (checked 2026-12-25).
- Pagination: https://docs.github.com/en/rest/using-the-rest-api/using-pagination-in-the-rest-api (checked 2026-12-25).
