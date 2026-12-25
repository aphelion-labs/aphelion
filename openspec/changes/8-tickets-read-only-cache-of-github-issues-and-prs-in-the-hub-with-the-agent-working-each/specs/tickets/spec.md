## Purpose

The hub keeps a read-only copy of the GitHub issues and pull requests of the repositories it tracks, joined with the sessions that work on them, and serves it to aphelion's clients. GitHub Issues stays the only ticket store (ADR 0004, ADR 0007).

## ADDED Requirements

### Requirement: The GitHub client only reads

The hub's GitHub client SHALL send only `GET` requests. A request with any other method SHALL be refused with an error before anything is sent, whichever code builds it (issue #8: "The GitHub client is read-only by construction").

#### Scenario: Other methods are refused

- **WHEN** code in the hub asks the GitHub client to send a `POST`, `PUT`, `PATCH`, `DELETE` or GraphQL request
- **THEN** the client returns an error
- **AND** the test server behind it receives no request

#### Scenario: A poll only reads

- **WHEN** the hub polls a repository with issues, pull requests and check runs
- **THEN** every request the test server receives is a `GET`

### Requirement: Tracked repositories

The hub SHALL poll only the repositories it tracks, and only on `github.com`. Which repositories it tracks, and how the repository of a session is known, is Open decision 1. A session whose repository is not known SHALL work no ticket.

#### Scenario: Session in an unknown repository

- **WHEN** a session's branch is `12-show-blocked-reason` and its repository is not known
- **THEN** no ticket lists that session

#### Scenario: Repository outside github.com

- **WHEN** a repository's remote is on a host other than `github.com`
- **THEN** the hub sends no request for it

### Requirement: The cache holds the open issues and pull requests

For each tracked repository the cache SHALL hold every open issue and every open pull request, each once, with what GitHub reports for it. Whether it also holds closed ones, and from how far back, is Open decision 2.

#### Scenario: An open issue

- **WHEN** a tracked repository has open issue 12 with the labels `type:feat` and `status:in-progress`
- **THEN** the cache holds issue 12 with its title, state, both labels, address and update time

#### Scenario: A pull request is not also an issue

- **WHEN** a tracked repository has open pull request 19, which GitHub's issue list also returns
- **THEN** the cache holds 19 once, as a pull request, with its head branch and whether it is a draft

#### Scenario: More than one page

- **WHEN** GitHub returns a repository's open issues on several pages
- **THEN** the cache holds the issues of every page

### Requirement: Repeat polls are conditional

Every request after the first to the same address SHALL carry, in `If-None-Match`, the ETag of the last answer to it. A `304 Not Modified` SHALL leave the cache unchanged, because GitHub does not count it against the primary rate limit when the request is authorized (ADR 0010; GitHub REST API best practices).

#### Scenario: Nothing changed on GitHub

- **WHEN** the hub polls again and GitHub answers every request with `304`
- **THEN** every request carried the ETag stored from the previous answer to the same address
- **AND** the cache is unchanged and a following client receives no new line

#### Scenario: One page changed

- **WHEN** GitHub answers the first page of open issues with `200` and a new ETag
- **THEN** the cache holds the new page's issues and the next poll sends the new ETag

### Requirement: Polls run one request at a time, once per poll interval

The hub SHALL poll a repository at once when it becomes tracked, and then once per poll interval. It SHALL send its requests to GitHub one at a time, never in parallel, as GitHub's guidance on secondary rate limits asks. The poll interval is Open decision 3.

#### Scenario: A repository becomes tracked

- **WHEN** a repository becomes tracked
- **THEN** the hub polls it without waiting for a poll interval

#### Scenario: Serial requests

- **WHEN** a poll needs several requests
- **THEN** the test server never has two of them open at once

### Requirement: Pull requests carry their check runs

For each open pull request the cache SHALL hold the check runs of its head commit, each with its name, status and conclusion, as GitHub reports them. The reviewer bot's check `aphelion-review` (ADR 0016) SHALL be served like any other check run.

#### Scenario: The reviewer bot failed a pull request

- **WHEN** the head commit of open pull request 19 has the check run `aphelion-review` with status `completed` and conclusion `failure`
- **THEN** pull request 19 is served with that check run, its status `completed` and its conclusion `failure`

#### Scenario: A check still running

- **WHEN** a check run of the head commit has status `in_progress`
- **THEN** it is served with status `in_progress` and no conclusion

#### Scenario: A new head commit

- **WHEN** a commit is pushed to the head branch of an open pull request
- **THEN** after the next poll the pull request carries the check runs of the new head commit only

### Requirement: A branch names an issue by its leading number

A branch SHALL name issue N when its name starts with the decimal digits of N followed by `-` or by the end of the name (issue #8: "from the branch's numeric prefix, never from a directory name"). No other part of a branch or folder name SHALL be read.

#### Scenario: Branch names

- **WHEN** the branches are `12-show-blocked-reason`, `12`, `feat/12-blocked-reason`, `v2-cleanup` and `12abc`
- **THEN** the first two name issue 12 and the others name no issue

### Requirement: A pull request links the issue its branch names

A pull request SHALL be served with a link to the issue its head branch names, when that issue is in the same repository and in the cache, and with no link otherwise.

#### Scenario: Linked

- **WHEN** open pull request 19 has the head branch `12-show-blocked-reason` and issue 12 is in the cache
- **THEN** pull request 19 is served as linked to issue 12

#### Scenario: Not linked

- **WHEN** an open pull request has the head branch `dependabot/github_actions/actions-4dc8d3151e`
- **THEN** it is served with no linked issue

### Requirement: Sessions work the issue their branch names

An issue SHALL be served with every session the hub serves whose branch names that issue and whose repository is the issue's, each with its `session_id`, `agent`, `machine`, `cwd` and `branch` as the hub serves them (ADR 0009). The list SHALL follow the hub's session list.

#### Scenario: A session on a ticket branch

- **WHEN** a session in a tracked repository is on the branch `12-show-blocked-reason` and issue 12 is in the cache
- **THEN** issue 12 is served with that session

#### Scenario: A folder name is not read

- **WHEN** a session's folder is `.worktrees/12-show-blocked-reason` and its branch is `main`
- **THEN** issue 12 is not served with that session

#### Scenario: The session leaves

- **WHEN** the hub stops serving a session that worked issue 12
- **THEN** issue 12 is no longer served with it, and a following client receives a new line

### Requirement: Sessions work the pull request of their branch

A pull request SHALL be served with every session the hub serves whose branch is the pull request's head branch and whose repository is the pull request's, with the same fields as for an issue.

#### Scenario: A session on a pull request's branch

- **WHEN** a session in a tracked repository is on the branch `12-show-blocked-reason` and that is the head branch of open pull request 19
- **THEN** pull request 19 is served with that session

### Requirement: Polling pauses on a rate limit

When GitHub answers `403` or `429` for a rate limit, the hub SHALL send no request to GitHub until the time GitHub gives: the `x-ratelimit-reset` time when `x-ratelimit-remaining` is `0`, else the seconds in `retry-after`, else one minute, the least GitHub's documentation allows. The cache SHALL be served unchanged meanwhile.

#### Scenario: Primary rate limit

- **WHEN** GitHub answers `403` with `x-ratelimit-remaining: 0` and an `x-ratelimit-reset` ten minutes ahead
- **THEN** the hub sends no request to GitHub until that time, and then polls again
- **AND** clients are served the cache as it was

#### Scenario: Secondary rate limit with a wait

- **WHEN** GitHub answers `429` with `retry-after: 90`
- **THEN** the hub sends no request to GitHub for 90 seconds

#### Scenario: Secondary rate limit without a wait

- **WHEN** GitHub answers `403` for a secondary rate limit with neither `retry-after` nor `x-ratelimit-remaining: 0`
- **THEN** the hub sends no request to GitHub for one minute

### Requirement: Other failures keep the cache

When a request fails for any other reason, such as no network, a server error or a refused credential, the hub SHALL log the failure, SHALL keep the cache as it was, and SHALL try again at the next poll.

#### Scenario: GitHub is unreachable

- **WHEN** a poll's request fails because the network is down
- **THEN** the hub logs it, clients are served the cache as it was, and the next poll tries again

### Requirement: The credential

The hub SHALL read GitHub with the credential of Open decision 5. When it finds none, the daemon SHALL log that tickets are off, the hub SHALL send no request to GitHub and serve an empty ticket list, and it SHALL serve sessions as before.

#### Scenario: No credential

- **WHEN** the daemon starts and no credential is found
- **THEN** it logs that tickets are off, sends no request to GitHub, and `GET /tickets` answers with an empty `tickets` list
- **AND** `GET /sessions` answers as before

### Requirement: What a restart keeps

Whether the cache survives a restart of the daemon is Open decision 4. Until the owner answers, the hub SHALL write no ticket data to disk (hub requirement "Hub keeps its state in memory only"), and after a restart it SHALL fill the cache again with its first poll.

#### Scenario: Restart

- **WHEN** the daemon has served tickets, stops and starts again
- **THEN** it serves the tickets again after its first poll
- **AND** the only files it wrote are the hub's socket and the hook log

### Requirement: Clients can fetch the tickets

The hub SHALL answer `GET /tickets` on its socket at once with one JSON object whose `tickets` list holds every issue and pull request in the cache. Before the first poll has finished the list SHALL be empty.

#### Scenario: Fields

- **WHEN** a client fetches while the cache holds issue 12 and pull request 19
- **THEN** each entry has `repo` (`owner/name`), `kind` (`issue` or `pull`), `number`, `title`, `state`, `labels`, `url` and `updated_at`, and `sessions`
- **AND** the pull request also has `draft`, `head_branch`, `issue` (the linked issue's number, or `null`) and `checks`, each check with `name`, `status` and `conclusion`

#### Scenario: Before the first poll

- **WHEN** a client fetches before the first poll has finished
- **THEN** the answer arrives at once and its `tickets` list is empty

### Requirement: Clients can follow the tickets

The hub SHALL answer `GET /tickets/watch` with a response that stays open and carries one JSON object per line, in the same form as a fetch. The first line SHALL be the current list. After every change to the cache or to the sessions that work its entries the hub SHALL send the full list again, SHALL send nothing while nothing changes, and SHALL give a slow client the newest list (ADR 0017).

#### Scenario: A label changes

- **WHEN** a client is following and the next poll finds that issue 12 gained the label `status:blocked`
- **THEN** the client receives a new line whose list shows issue 12 with that label

#### Scenario: A session starts on a ticket branch

- **WHEN** a client is following and a session on the branch `12-show-blocked-reason` appears in a tracked repository
- **THEN** the client receives a new line whose list shows issue 12 with that session

#### Scenario: Slow client

- **WHEN** a following client stops reading while the list changes many times, then reads again
- **THEN** the last line it reads is the newest list
