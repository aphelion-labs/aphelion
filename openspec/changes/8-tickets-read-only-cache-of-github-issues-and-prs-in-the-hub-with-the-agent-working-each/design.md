# Design

## Context

See proposal.md for why. The hub runs inside `aphelion daemon`, serves one machine, keeps session state in memory and answers local clients on a Unix socket with the full list at once and after every change (ADR 0017, ADR 0018). Each session event carries `cwd` and, in a git repository, `branch`, but no ticket number (daemon requirement "No message excerpt and no ticket number in the feed"), so the join has to happen in the hub. Nothing in aphelion reads GitHub yet, and the daemon has no configuration file.

GitHub facts this design relies on (documentation checked 2026-12-25; links in the draft ADRs):

- A conditional request (`If-None-Match` with a stored ETag) that gets `304 Not Modified` does not count against the primary rate limit when it is authorized. The limit is 5,000 requests an hour with a token.
- The issue list also returns pull requests, marked with a `pull_request` key, but without their head branch or head commit. The pull request list has both, and also the text, the target branch, the repository's default branch and the repository the head branch is in.
- Primary rate limit: `403` or `429` with `x-ratelimit-remaining: 0`; retry after `x-ratelimit-reset`. Secondary rate limit: retry after `retry-after` seconds when present, else after the reset time when `x-ratelimit-remaining` is 0, else after at least one minute. Requests should be sent one at a time.
- GitHub ends an API request that takes it more than 10 seconds.
- A page holds 30 entries by default and at most 100.
- The name of a branch that GitHub creates from an issue "defaults to issue number and title".

## Goals / Non-Goals

**Goals:**

- Serve open issues and pull requests with their labels, check runs and the sessions that work them, without anybody opening GitHub.
- Never show something as current that is not.
- Work with any branch name, and be silent where a project has no GitHub.
- A client that can only read, provably.

**Non-Goals:**

- The panel (#60), the MCP tools (#7) and several machines (#55).
- The hub's database. #3 decides about it; this change does not use it.
- Comments, reviews, assignees, milestones and commit statuses. No acceptance criterion asks for them, and each would add requests.
- Hosts other than `github.com`. The answer names the host in `repo`, so another one can be added without changing its form (ADR 0033).

## Owner decisions

Answered on 2026-12-25 (issue #8).

| # | Decision | Options | Answer and why |
|---|---|---|---|
| 1 | Which repositories | (a) those of the folders the sessions run in, from each folder's git remote `origin`; (b) one repository named by a flag or environment variable; (c) a configuration file that lists repositories | **(a).** Nothing to configure, and a session in another project on the same machine cannot be joined to the wrong issue 12, which (b) allows |
| 2 | Which issues and pull requests | (a) open ones only; (b) also those closed in the last N days; (c) all, ever | **(a).** It needs no number, and it is what people and agents work on |
| 3 | When GitHub is asked | (a) every 60 seconds in the background; (b) in the background, less often; (c) only while a client looks: a fetch checks first, and a follower gets a check at once and then every 60 seconds | **(c).** The owner does not want a copy that is kept up to date in the background, because it can be out of date. Every answer says when it was checked, and with no client nothing is sent |
| 4 | Whether anything survives a restart | (a) no, memory only; (b) yes, stored in the hub's database | **(a).** A stored list is wrong until the first check replaces it. This drops the issue's acceptance criterion "The cache survives a hub restart" |
| 5 | Which credential | (a) the token `gh` already uses, with every request that is not a read refused; (b) a separate read-only token in an environment variable; (c) none | **(a).** Nothing to configure. The token may be allowed to write, so D1 stops writes in aphelion. (c) allows 60 requests an hour |

The owner also decided that aphelion must not depend on how a project names branches or works (ADR 0033). D4 and D5 follow from it.

## Decisions

### D1. A transport that refuses everything but GET (draft ADR 0031)

The client is go-gh's HTTP client (`api.NewHTTPClient`) built with a `RoundTripper` of ours as its `Transport`. It returns an error for every method other than `GET` before calling the real transport. go-gh's GraphQL client sends `POST`, so it is refused too. Only `internal/tickets` builds the client. go-gh adds the token only to requests for `github.com` and its subdomains when `Host` is `github.com`. Its response cache on disk stays off (`EnableCache` is false by default), because nothing may be written, and `LogIgnoreEnv` is set, so that `GH_DEBUG` cannot fill the daemon's log.

| | Transport that refuses | Lint rule only | Wrapper type with only a Get method |
|---|---|---|---|
| Stops a write added later | yes, at run time, whatever code builds the request | only calls the rule knows | no, the inner client is still reachable |
| Test for the acceptance criterion | send every other method, assert an error and an empty test server | a lint fixture | a test that cannot see other callers |

### D2. One check, from request to answer (draft ADR 0031)

1. A client calls `GET /tickets`, or starts to follow. If the daemon has not taken its first snapshot, the call waits for it, as `/sessions` does.
2. If a check is running, the call joins it and waits for its end. If a rate-limit pause is on, it is answered at once with what is held and the problem `rate_limited`. Otherwise a check starts.
3. The check runs `git -C <cwd> remote get-url origin` once for each distinct session folder, as an argument list without a shell, and reads the address with go-gh's `repository.Parse`. Any failure, such as no `git`, no repository or no `origin`, means that the folder has no repository; so does a host other than `github.com`. No repository left: the check ends with an empty answer.
4. It asks go-gh for the token (`auth.TokenForHost`: `GH_TOKEN`, `GITHUB_TOKEN`, then what `gh auth login` stored). None: every repository gets the problem `no_credential`, and the check ends.
5. For each repository it reads, one request at a time, each with the ETag of the last answer to the same address:
   1. `GET /repos/{owner}/{repo}/issues?state=open&per_page=100`, every page, following `Link: rel="next"`. Entries with `pull_request` are skipped.
   2. `GET /repos/{owner}/{repo}/pulls?state=open&per_page=100`, every page, with `Accept: application/vnd.github.text+json` (D4).
   3. For each open pull request, `GET /repos/{owner}/{repo}/commits/{head_sha}/check-runs?per_page=100`, every page.
6. `304`: the kept page and its next link are used. `200`: they are replaced. After the repository's last page its entries are built anew from its pages and swapped in as a whole, so an entry that was closed is gone and a check that fails half-way changes nothing. `checked_at` becomes the time this repository's first request was sent, and pages that were not used are dropped.
7. The entries are joined with the hub's current sessions (D4), and every waiting client gets the result.

A kept page is used only after a `304` in the same check, so it is never served as if it had been checked. What is held between checks is served only with its old `checked_at`. A redirect, which GitHub sends for a renamed repository, is followed.

What starts and stops a check:

- A check lives as long as somebody wants it. Its context is cancelled when the last waiting or following client has gone.
- While at least one client follows, a timer starts the next check 60 seconds after the last one ended, however that one was started. When the timer fires during a pause, the check runs at the pause's end. With no follower there is no timer.
- While a client follows, a change of the hub's session list only repeats step 7, and step 3 for a folder not seen in the last check. Only if that finds a repository the answer does not hold does a check start at once.

`per_page=100` is GitHub's maximum. Somebody now waits for the answer, and a page of 100 needs a third of the requests of the default 30.

Measured on 2026-12-25 from the owner's machine with a public repository: a page of 100 open issues took about 80 ms, and its `304` about 35 ms. This project, with 30 open issues and 4 open pull requests, needs 6 requests for a check.

Rejected: `since=<newest updated_at>` on the issue list. It needs `state=all` to see closes, so the first check would read every closed issue, and the pull request list has no `since`. Rejected: GraphQL for linked issues and check runs in one query. It is a `POST`, which D1 refuses, and it has no ETags. Rejected: answering at once with what is held and checking afterwards. A caller that asks once, such as an MCP tool, would get the old state.

### D3. When a check does not succeed (draft ADR 0031)

| What happens | `reason` | What the hub does |
|---|---|---|
| No answer: no network, connection refused, or nothing begun after 10 seconds | `unreachable` | ends the whole check; every repository not yet read gets the problem |
| `403` or `429` for a rate limit | `rate_limited`, with `retry_at` | ends the whole check and pauses all requests until `retry_at`; the problem is on every repository until the next check |
| Any other status that is not `200` or `304`, such as `401`, `404` or `500` | `error`, with the status in `text` | ends the check of this repository and goes on with the next |
| `gh` has no token | `no_credential` | sends nothing |

- Every answer is a normal `200` of the hub: it is about the hub's state, not about GitHub's.
- A `403` is a rate limit when it has `retry-after` or `x-ratelimit-remaining: 0`, or when GitHub's error message names a rate limit. Any other `403` is `error`.
- The 10 seconds run until GitHub's answer begins, not until a long page has arrived, so a slow line does not fail. They cover connecting too, so one timer cancels the request.
- There is no retry within a check. The next fetch or the next check of a follower is the retry.
- Nothing is logged: the client that asked has the reason, and nobody else needs it (ADR 0033).

### D4. Which session works what (draft ADR 0032)

- **Pull request.** A session works an open pull request when it is in the same repository and its `branch` is the pull request's `head.ref`, and `head.repo` is that repository (the same `full_name` as `base.repo`). The last part matters because many forks open pull requests from their own `main`: 6 of the 100 newest open pull requests of one public repository did on 2026-12-25. Without it, every session on `main` would be shown on them. `head.repo` is `null` when the fork was deleted.
- **Issue, by number.** A branch names issue N when it starts with N's digits followed by `-` or its end. This is the name GitHub gives a branch created from an issue, so it is not a convention of ours.
- **Issue, by text.** GitHub's nine closing keywords in the pull request's text, by GitHub's rules: whole word, any case, optional colon, then `#N`, once for each issue, and only when `base.ref` is the repository's default branch. `(?i)\b(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?):?\s+#([0-9]+)\b` matches exactly these.
- **Both count.** A pull request links every issue that either way names. A session works the issue its branch names and the issues of the pull requests it works.
- **Only what is there.** A link needs an open issue of the same repository with that number in the same answer. So a number that is a pull request, a closed issue or nothing gives no link, and text written by a stranger can do nothing else.
- **Text as GitHub shows it.** The pull request list is asked for `body_text`, GitHub's text-only form. It leaves out HTML comments, where templates keep examples such as `<!-- closes #123 -->`, and it turns a full link to an issue of the same repository into `#N`.

The text rule was compared with the links GitHub itself records (GraphQL `closingIssuesReferences`) for 180 open pull requests of two public repositories on 2026-12-25: 176 were the same. One had been linked by hand in GitHub's sidebar, which the REST API does not show. In three the text named an issue GitHub did not link: two numbers that do not exist, which "only what is there" removes, and one keyword inside a code example.

### D5. The answer (ADR 0017, ADR 0033)

```json
{
  "repos": [
    {"repo": "github.com/octo-org/octo-repo", "checked_at": "2026-12-25T20:00:00Z", "problem": null},
    {"repo": "github.com/octo-org/other", "checked_at": null,
     "problem": {"reason": "error", "text": "GitHub answered 404 Not Found", "retry_at": null}}
  ],
  "tickets": [
    {"repo": "github.com/octo-org/octo-repo", "kind": "issue", "number": 12, "title": "Login times out",
     "state": "open", "labels": ["bug"], "url": "https://github.com/octo-org/octo-repo/issues/12",
     "updated_at": "2026-12-25T18:00:00Z", "sessions": []},
    {"repo": "github.com/octo-org/octo-repo", "kind": "pull", "number": 19, "title": "Raise the login timeout",
     "state": "open", "labels": [], "url": "https://github.com/octo-org/octo-repo/pull/19",
     "updated_at": "2026-12-25T19:00:00Z", "draft": false, "head_branch": "login-timeout", "issues": [12],
     "check_runs": [{"name": "build", "status": "completed", "conclusion": "failure"}],
     "sessions": [{"session_id": "…", "agent": "claude-code", "machine": "…", "cwd": "…", "branch": "login-timeout"}]}
  ]
}
```

- Times are UTC RFC 3339, as in the feed. Lists are never `null`. `repos` and `tickets` are sorted by `repo` and `number`, so the same state always gives the same bytes and the hub can compare a new answer with the last one to see whether a line is due.
- `repo` begins with the host, so that the data does not claim that GitHub is the only one (ADR 0033).
- `/tickets/watch` sends a line after every successful check, since `checked_at` is new. A follower needs it to know that what it shows is current. A check that fails for the same reason as the one before changes nothing and sends no line.
- The sessions in an entry are copied from the hub's session list, so a client needs one call, not two.

### D6. Package layout

- `internal/tickets`: the read-only client (D1), the check with its kept pages, pause and timer (D2, D3), the rules and the join (D4), the types of the answer (D5). It imports neither `internal/adapter` (ADR 0013) nor `internal/hub`. The clock, GitHub's address, the token lookup and the `origin` lookup can be replaced in tests.
- `internal/hub`: the two calls. It passes on the current session list and tells the package which clients wait or follow. The newest-only delivery is the one `/sessions/watch` already has.
- `internal/daemon` and `cmd/aphelion`: connect the two. They look for nothing at start and log nothing about tickets.

## Designed away

| Would-be number or choice | Why none is needed |
|---|---|
| How old an answer may be before it is checked again | Every fetch checks (OD 3) |
| Retries and backoff after an error | The next request of a client is the retry (D3) |
| Wait after a rate limit | GitHub's headers, and GitHub's one-minute floor when it sends none |
| Requests in flight | One, as GitHub asks |
| Queue per client | None, as for sessions (ADR 0017) |
| How branches must be named | Any name works for pull requests (D4) |

The numbers that remain, each named in code with its source: 60 seconds between checks (owner, OD 3), 10 seconds without an answer (GitHub's own limit), one minute after a secondary rate limit without a time (GitHub's least), 100 entries a page (GitHub's most).

## Risks / Trade-offs

- [A repository with very many open pull requests] → one request each for its check runs, so a check of 1,000 of them takes more than half a minute at 35 ms a request, and may meet GitHub's secondary limit of 900 points a minute. The first check of it uses about a fifth of the hourly limit; later ones are mostly free `304`s. The hub stays correct: the client waits longer, or is told `rate_limited`. The issue asks for the check runs of every pull request; reading them only for pull requests that a session works would be the remedy, and is the owner's choice.
- [A client that calls `GET /tickets` in a tight loop] → each call is a check, but there is never more than one at a time, and unchanged answers are free.
- [go-gh brings its own dependencies] → pin it at an exact version, check in the PR that the binary stays static with `CGO_ENABLED=0` (ADR 0002), and record how much larger it gets.
- [The token can write, so a bug that bypasses D1 could write] → D1 sits at the transport, under every request go-gh builds, and its test sends every other method.
- [GitHub advises a growing wait when secondary rate limits repeat] → aphelion waits one minute each time, the least GitHub allows, and only asks again if somebody still looks. A growth factor would be a number for the owner.
- [A fork whose `origin` is the fork] → its own issues and pull requests are shown, not those of the original repository. Known cost of OD 1 (a).
- [An `origin` that uses an SSH alias, such as `git@work:octo-org/octo-repo`] → the host is not `github.com`, so there are no tickets and no error.
- [A branch such as `2026-notes`] → names issue 2026 if that is an open issue of the repository.
- [A closing keyword inside a code example] → counts, because the text-only form keeps code (1 of 180 above). It can only link an open issue of the same repository.
- [Entries that move to another page during a check] → one can be missed or old until the next check. Every page is asked for each time, so the next check corrects it.
- [Issue titles and labels are text anyone can write] → the hub serves them unchanged, like session fields; the TUI already cleans every string it draws.
- [Running `git` in session folders] → `remote get-url` only reads configuration, and git itself refuses a repository owned by another user.
- [When daemons of other machines connect (#55)] → each has to send the repository of its sessions, since a hub cannot read a folder on another machine.

## Migration Plan

None. Until a client asks for tickets the daemon behaves as today, and `/sessions` does not change.
