# Tasks

Acceptance criteria (AC) are numbered in the order issue #8 lists them: AC1 the client only reads; AC2 repeat polls send the stored ETag and a 304 leaves the cache unchanged; AC3 a session on a numbered branch is shown working that issue; AC4 the reviewer bot's check appears with its conclusion (one check, `aphelion-review`, per the owner's comment of 2026-12-25 and ADR 0016, not one per persona); AC5 the cache survives a restart, subject to OD 4; AC6 polling pauses on a rate limit until the reset time. "OD n" is open decision n in design.md.

## 1. Owner decisions

- [ ] 1.1 Record the owner's answer to each of OD 1 to 5 in the spec delta, design.md and draft ADRs 0031 and 0032, as design.md "Open decisions" says for each answer; verify that no "Open decision" label is left on an answered one, that `openspec validate --strict` passes, and change the tasks below first if an answer differs from the recommendation

## 2. Read-only client (draft ADR 0031)

- [ ] 2.1 Add `github.com/cli/go-gh/v2` at an exact version; verify go.mod pins it and `make build` passes with `CGO_ENABLED=0`, and record the binary's size before and after in the PR
- [ ] 2.2 Add `internal/tickets` with the transport that refuses every method but `GET` before sending, and the client built on it with the credential of OD 5 (AC1); verify a test that sends `POST`, `PUT`, `PATCH`, `DELETE` and a go-gh GraphQL query and asserts an error each time and no request at the `httptest` server
- [ ] 2.3 Find the credential of OD 5 and, without one, log that tickets are off and send nothing; verify tests with and without a credential in the environment, and that `GET /tickets` then answers an empty list while `GET /sessions` is unchanged

## 3. Poller and cache (draft ADR 0031)

- [ ] 3.1 Poll the open issues and open pull requests of one repository page by page, following `Link` headers, one request at a time, skipping issue-list entries that are pull requests (requirement "The cache holds the open issues and pull requests"); verify tests against an `httptest` server with two pages, a pull request in the issue list, and a counter that fails if two requests are open at once
- [ ] 3.2 Store an ETag, parsed page and next link per address, send `If-None-Match`, reuse the stored page on `304` and rebuild the repository's entries after the last page (AC2); verify a test where every page answers `304` and the cache and the watch output are unchanged, a test where only page 2 changes and an issue on it disappears, and a test that each repeat request carried the stored ETag
- [ ] 3.3 Read the check runs of each open pull request's head commit, every page, with ETags, and drop the stored pages of pull requests no longer open (AC4); verify a test where `aphelion-review` has conclusion `failure`, one where a check is `in_progress` with no conclusion, and one where a new head commit replaces the checks
- [ ] 3.4 Pause on a rate limit until `x-ratelimit-reset`, else `retry-after`, else one minute, and serve the cache unchanged meanwhile (AC6); verify tests with a fake clock for a primary limit with `403`, a secondary limit with `429` and `retry-after`, and a secondary limit with neither header, each asserting that no request reaches the server before the time
- [ ] 3.5 On any other failure log it, keep the cache and try at the next poll; verify tests for a refused connection, a `500` and a `401`
- [ ] 3.6 Poll a repository at once when it becomes tracked and then once per the interval of OD 3, named as a constant that cites OD 3's answer; verify a test with a fake clock and that golangci-lint's `mnd` passes

## 4. Join (draft ADR 0032)

- [ ] 4.1 Add the branch rule (requirement "A branch names an issue by its leading number"); verify a table test with `12-show-blocked-reason`, `12`, `feat/12-blocked-reason`, `v2-cleanup` and `12abc`
- [ ] 4.2 Find each session's repository as OD 1 says and track repositories accordingly; verify tests for a folder with a `github.com` remote, one on another host, one without git, and a session that leaves its repository's last place
- [ ] 4.3 Join sessions to the issue their branch names and to the pull request whose head branch is theirs, and link each pull request to the issue its head branch names (AC3); verify tests for a session on `12-show-blocked-reason`, a folder named `12-…` on branch `main`, two sessions on one issue, a session in another repository with the same number, and a Dependabot branch with no link

## 5. Hub calls

- [ ] 5.1 Serve `GET /tickets` at once with the fields of requirement "Clients can fetch the tickets"; verify a test against a real hub on a Unix socket that checks every field of an issue and a pull request, and the empty list before the first poll
- [ ] 5.2 Serve `GET /tickets/watch` with the full list on every change of the cache or the join, nothing while nothing changes, and the newest list for a slow client (ADR 0017); verify tests for a label change, a session that starts on a ticket branch, a `304` poll that sends no line, and a client that stops reading
- [ ] 5.3 Start the poller from `aphelion daemon`; verify a `cmd/aphelion` test with a fake GitHub that the hub serves tickets, listens only on its hook address, sends only `GET`s to the GitHub API (hub requirement "Hub runs inside the daemon with no network"), and that without a credential `/sessions` behaves as before

## 6. Restart (AC5, OD 4)

- [ ] 6.1 With OD 4 (a): verify a test that restarts the daemon and finds the tickets served again after the first poll, and that the only files written are the socket and the hook log. With OD 4 (b): replace this task, before coding, with the storage tasks the answer and #3's database need

## 7. Documentation and checks

- [ ] 7.1 Document in README.md what the tickets cache needs (the credential of OD 5, the repositories of OD 1) and that aphelion never writes to GitHub; verify the README's commands run as written
- [ ] 7.2 Run `make check` and `go test -race ./...`; verify both pass and CI reports coverage

## Workflow follow-up

- Archive the change in the same pull request with `/aphelion-sdlc:issue-finish 8` (ADR 0004).
