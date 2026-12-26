# Tasks

Acceptance criteria (AC) are numbered in the order issue #8 lists them: AC1 the client only reads; AC2 repeat requests send the stored ETag and a `304` leaves the entries unchanged; AC3 a session on a branch with a leading issue number is shown working that issue; AC4 the check runs of a pull request appear with their conclusions, none treated differently; AC5 dropped by the owner on 2026-12-25 (nothing survives a restart); AC6 on a rate limit no request is sent until the reset time. "OD n" is decision n in design.md, "Owner decisions"; "D n" is a decision in design.md.

Tests use an `httptest` server as GitHub, a fake clock, and a fake credential and `origin` lookup (D6). No test needs the network or a real credential.

## 1. Owner decisions

- [x] 1.1 Record the owner's answers of 2026-12-25 to OD 1 to 5 and the general-purpose rule in the spec deltas, design.md and draft ADRs 0031 and 0032; verify that no "Open decision" label is left and that `openspec validate --strict` passes

## 2. Read-only client (D1, draft ADR 0031)

- [x] 2.1 Add `github.com/cli/go-gh/v2` at an exact version; verify go.mod pins it and `make build` passes with `CGO_ENABLED=0`, and record the binary's size before and after in the PR
- [x] 2.2 Add `internal/tickets` with the transport that refuses every method but `GET` before sending, and the go-gh client built on it, with its disk cache off (AC1); verify a test that sends `POST`, `PUT`, `PATCH`, `DELETE` and a go-gh GraphQL query and asserts an error each time and no request at the server, and one that a redirect to another host carries no token
- [x] 2.3 Look up `gh`'s token at each check (OD 5, requirement "The credential is the one gh uses"); verify tests for `no_credential` without any request, for a token that appears between two fetches, and that after a `401` the token is in neither the answer nor the log

## 3. Check (D2, draft ADR 0031)

- [x] 3.1 Find the repository of a folder from `git -C <cwd> remote get-url origin` and go-gh's `repository.Parse`, comparing names without regard to case (requirements "Tickets are an extra" and "The repositories are those of the sessions"); verify tests against real temporary folders without git, without `origin`, with an `origin` on another host, with an SSH and an HTTPS address of one repository in different case, with a folder that no longer exists, and with no `git` on the path
- [x] 3.2 Read the open issues and open pull requests of a repository page by page, following `Link` headers, one request at a time, skipping issue-list entries that are pull requests; verify tests with two pages, a pull request in the issue list, and a counter that fails if two requests are open at once
- [x] 3.3 Read the check runs of each open pull request's head commit, every page (AC4); verify tests with a conclusion `failure`, with a check run `in_progress` and the conclusion `null`, and with a new head commit that replaces the check runs
- [x] 3.4 Keep the ETag, parsed page and next link of each address in memory, send `If-None-Match`, use the kept page on `304`, and swap in the repository's entries only after its last page (AC2); verify tests where every request answers `304` and only `checked_at` changes, where only one page changes, where issue 12 is closed between two checks and disappears, and where a check that fails half-way leaves the entries as they were
- [x] 3.5 Set `checked_at` to the time the repository's check began; verify a test in which the fake clock moves during the check
- [x] 3.6 Drop a repository's entries and pages when the hub serves no session in it; verify a test that the next answer does not hold it and no request is sent for it

## 4. When a check runs and ends (D2, D3, draft ADR 0031)

- [x] 4.1 Run at most one check, let clients that ask meanwhile join it, and cancel it when its last client leaves (requirements "One check at a time" and "GitHub is asked only while a client looks"); verify tests with two fetches at once, a fetch and a follower at once, a client that leaves during the first of three requests, and no request at all when nobody asks
- [x] 4.2 While a client follows, check 60 seconds after the last check ended, with the 60 seconds as a constant that cites OD 3 (requirement "Checks repeat while a client follows"); verify tests with the fake clock for the check at once, for the second check, for a fetch in between that moves it, and for no request in the minutes after the last follower has left
- [x] 4.3 Pause all requests on a rate limit until `retry-after` or the `x-ratelimit-reset` time, the later when both are given, else for one minute, and answer at once meanwhile (AC6, requirements "Checks pause on a rate limit" and "A pause still answers"); verify tests for a primary limit with `403`, a secondary limit with `429` and `retry-after`, both headers at once, a secondary limit with neither, a `403` that is no rate limit, a fetch during the pause that sends no request, and a follower that gets its check at the end of the pause
- [x] 4.4 Answer with the last known entries, their time and the problem when GitHub does not answer or answers with an error (requirements "A failed check still answers" and "A request without an answer ends"); verify tests for a refused connection with and without earlier entries, a server that sends nothing for 10 seconds on the fake clock, a slow page that began in time and is accepted, a `404` for one of two repositories, a `401`, a `500`, and a later check that succeeds

## 5. Links (D4, draft ADR 0032)

- [x] 5.1 Add the branch rule (requirement "A branch names an issue by its leading number"); verify a table test with `12-show-blocked-reason`, `12`, `feat/12-blocked-reason`, `v2-cleanup`, `12abc`, `012-x` and a number too large for an integer
- [x] 5.2 Add the closing-keyword rule on the text-only form of the pull request (requirements "The text of a pull request names issues by closing keywords" and "Closing keywords count where GitHub counts them"); verify a table test with all nine keywords, upper case, a colon, several issues, `fixes octo-org/other#12`, `prefixes #11`, `fixes 12`, `Fixes #13, #14`, `fixes #12abc`, a pull request that targets another branch and one without text, and a test that the list is requested with `Accept: application/vnd.github.text+json`
- [x] 5.3 Link pull requests to the open issues of the same repository that their branch or text names; verify tests for each scenario of "Pull requests link the issues they name", including a number that is a closed issue and one that is a pull request
- [x] 5.4 Join sessions to pull requests by head branch in the same repository, and to issues by their branch or their pull requests (AC3); verify tests for each scenario of the two requirements "Sessions work …", with a fork's `main`, a deleted fork, two sessions on one issue, a session without a branch, and a branch without a number whose pull request says "fixes #12"

## 6. Hub calls (D5)

- [x] 6.1 Serve `GET /tickets` with the fields of requirement "An answer holds the repositories and their tickets"; verify a test against a real hub on a Unix socket that checks every field of a repository, a problem, an issue and a pull request, empty lists that are not `null`, and a fetch before the first snapshot
- [x] 6.2 Serve `GET /tickets/watch` with the whole object after every change, nothing while nothing changes, and the newest object for a slow client (ADR 0017); verify tests for a check that changes only `checked_at`, a label change, a session that starts on a pull request's branch between two checks and gets a line without a request, a session in a new repository that starts a check, and a client that stops reading
- [x] 6.3 Connect the hub's session list to `internal/tickets` in `internal/daemon` and `cmd/aphelion`; verify a `cmd/aphelion` test with a fake GitHub that the daemon serves tickets, listens only on its hook address, sends only `GET`s to the GitHub API, writes only the socket and the hook log (OD 4, requirement "Tickets are never written to disk"), and asks again without an ETag after a restart
- [x] 6.4 Verify a `cmd/aphelion` test with a session in a folder without git and no credential: `/sessions` behaves as before, `/tickets` answers two empty lists, and the log says nothing about tickets (ADR 0033)

## 7. Documentation and checks

- [x] 7.1 Describe the two calls, their fields, the problems and what they need (`git`, an `origin` on `github.com`, a `gh` login) in `docs/daemon.md`, add the values to its table "Fixed values", and update the status in `README.md`; say that aphelion never writes to GitHub and works without all of it; verify each command in the text by running it
- [ ] 7.2 Run `make check` and `go test -race ./...`; verify both pass and CI reports coverage

## Workflow follow-up

- Archive the change in the same pull request with `/aphelion-sdlc:issue-finish 8`.
