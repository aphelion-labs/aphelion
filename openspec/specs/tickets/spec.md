# tickets Specification

## Purpose
For sessions that work in a repository on GitHub, the hub shows the open issues and pull requests of that repository and which session works each one. It asks GitHub when a client looks, never writes to it, and says with every answer when it last checked. Tickets are an extra: everything else in aphelion works without them (ADR 0007, ADR 0033).

In this spec a *check* is one pass in which the hub asks GitHub for the current state of the repositories of its sessions. The results that build and test services report on a commit are always called *check runs*, as GitHub calls them.

## Requirements

### Requirement: The GitHub client only reads

The hub's GitHub client SHALL send only `GET` requests. A request with any other method SHALL be refused with an error before anything is sent, whichever code builds it and whatever the credential would allow (owner decision, issue #8, 2026-12-25).

#### Scenario: Other methods are refused

- **WHEN** code in the hub asks the GitHub client to send a `POST`, `PUT`, `PATCH`, `DELETE` or GraphQL request
- **THEN** the client returns an error
- **AND** the test server behind it receives no request

#### Scenario: A check only reads

- **WHEN** the hub checks a repository with issues, pull requests and check runs
- **THEN** every request the test server receives is a `GET`

### Requirement: Tickets are an extra

A session whose folder has no git repository, no remote `origin`, or an `origin` that is not on `github.com` SHALL work no ticket, and the hub SHALL NOT report that as a problem. The daemon SHALL NOT look for a repository or a credential, and SHALL log nothing about tickets, until a client asks for tickets (ADR 0033; owner decision, issue #8, 2026-12-25).

#### Scenario: A folder without git

- **WHEN** the only session runs in a folder without git and a client fetches the tickets
- **THEN** the answer has an empty `repos` list and an empty `tickets` list
- **AND** no request is sent to GitHub, and `GET /sessions` answers as before

#### Scenario: A repository that is not on GitHub

- **WHEN** a session's folder has an `origin` on a host other than `github.com`, or no `origin`
- **THEN** no request is sent for it and the answer reports no problem

#### Scenario: Nobody asks for tickets

- **WHEN** the daemon runs without a credential and with a session in a folder without git, and no client asks for tickets
- **THEN** the daemon's log says nothing about tickets, git or GitHub

### Requirement: The repositories are those of the sessions

The hub SHALL check the `github.com` repositories of the folders that its sessions run in, each once, and no other. The repository of a folder is the one its git remote `origin` names (owner decision, issue #8, 2026-12-25). Owner and repository names SHALL be compared without regard to case, as GitHub does.

#### Scenario: Two folders of one repository

- **WHEN** two sessions run in two clones whose `origin` is `git@github.com:octo-org/octo-repo.git` and `https://github.com/Octo-Org/octo-repo`
- **THEN** a check asks GitHub for that repository once, and the answer holds each of its entries once

#### Scenario: Two repositories

- **WHEN** two sessions run in folders of two different `github.com` repositories
- **THEN** the answer holds the entries of both, each with its own `repo`

#### Scenario: The last session of a repository leaves

- **WHEN** the hub no longer serves any session in a repository
- **THEN** the next answer holds nothing of that repository and no request is sent for it

### Requirement: GitHub is asked only while a client looks

The hub SHALL send requests to GitHub only while at least one client waits for a fetch or follows the tickets (owner decision, issue #8, 2026-12-25). When the last such client leaves during a check, the hub SHALL send no further request of that check.

#### Scenario: Nobody has asked

- **WHEN** the daemon starts, lists sessions in a repository on GitHub, and no client asks for tickets
- **THEN** no request is sent to GitHub

#### Scenario: Nobody follows any more

- **WHEN** the only following client disconnects and several minutes pass
- **THEN** no request is sent to GitHub in that time

#### Scenario: The client leaves during a check

- **WHEN** a check needs three requests and the only waiting client disconnects during the first
- **THEN** the second and the third request are not sent

### Requirement: One check at a time

Clients that ask while a check is running SHALL share its result, and the hub SHALL NOT start a second one beside it (owner decision, issue #8, 2026-12-25). Within a check the hub SHALL send its requests one at a time, as GitHub asks for avoiding its secondary rate limits (GitHub, "Best practices for using the REST API", "Avoid concurrent requests").

#### Scenario: Two clients at once

- **WHEN** a client fetches the tickets and a second client fetches or follows them before the first has its answer
- **THEN** GitHub receives the requests of one check
- **AND** both clients receive the result of that check

#### Scenario: Serial requests

- **WHEN** a check needs several requests
- **THEN** the test server never has two of them open at once

### Requirement: A check reads the open issues and pull requests

After a check the hub SHALL hold every open issue and every open pull request of each repository, each once, with what GitHub reports for it, and nothing that is closed (owner decision, issue #8, 2026-12-25).

#### Scenario: An open issue

- **WHEN** a repository has open issue 12 with the labels `bug` and `help wanted`
- **THEN** the answer holds issue 12 with its title, state, both labels, address and update time

#### Scenario: A pull request is not also an issue

- **WHEN** a repository has open pull request 19, which GitHub's issue list also returns
- **THEN** the answer holds 19 once, as a pull request, with its head branch and whether it is a draft

#### Scenario: More than one page

- **WHEN** GitHub returns a repository's open issues on several pages
- **THEN** the answer holds the issues of every page

#### Scenario: An entry closed between two checks

- **WHEN** issue 12 was open at one check and is closed on GitHub before the next one
- **THEN** the answer of the next check does not hold issue 12

### Requirement: Repeat requests are conditional

The hub SHALL keep GitHub's last answer to each request and its ETag in memory, and SHALL send that ETag in `If-None-Match` when it asks for the same address again. After a `304 Not Modified` it SHALL use the kept answer, which GitHub has then just confirmed. GitHub does not count an authorized request that it answers with `304` against the primary rate limit (GitHub, "Best practices for using the REST API", "Use conditional requests").

#### Scenario: Nothing changed on GitHub

- **WHEN** the hub checks again and GitHub answers every request with `304`
- **THEN** every request carried the ETag of the previous answer to the same address
- **AND** the entries are unchanged and `checked_at` is the time of the new check

#### Scenario: One page changed

- **WHEN** GitHub answers the first page of open issues with `200` and a new ETag, and everything else with `304`
- **THEN** the answer holds the new first page and the kept other pages
- **AND** the next check sends the new ETag for the first page

### Requirement: Every answer says when it was checked

For each repository the answer SHALL carry `checked_at`, the time its last complete check began, or `null` when there was none, so that nothing in the answer is older than it says. Only a complete check SHALL change it. When a check failed or was not possible, `problem` SHALL say why, and otherwise it SHALL be `null` (owner decision, issue #8, 2026-12-25).

#### Scenario: A check succeeds

- **WHEN** a client fetches and the check of the repository succeeds
- **THEN** `checked_at` is the time that check began and `problem` is `null`

#### Scenario: A session changes between two checks

- **WHEN** a client follows and a session starts on the branch of a pull request 30 seconds after the last check
- **THEN** the client receives a new line with that session and the unchanged `checked_at`

### Requirement: A failed check still answers

When GitHub cannot be reached, or answers with an error, the hub SHALL answer as soon as it knows, without trying again, with the entries of the last complete check if there was one. Each repository concerned SHALL carry a `problem`: reason `unreachable` when no answer came, or `error` with the status GitHub gave (owner decision, issue #8, 2026-12-25).

#### Scenario: Unreachable, with earlier entries

- **WHEN** a check succeeded at 10:00, the network is down at 10:05 and a client fetches
- **THEN** the answer holds the entries of 10:00, `checked_at` 10:00 and the problem `unreachable`
- **AND** the hub tried one request

#### Scenario: Unreachable, without earlier entries

- **WHEN** the network is down and a client fetches for the first time
- **THEN** the answer holds the repository with `checked_at` `null` and the problem `unreachable`, and no entries

#### Scenario: One of two repositories fails

- **WHEN** GitHub answers `404` for one repository and `200` for the other
- **THEN** the first carries the problem `error`, whose text names the status `404`
- **AND** the second carries its new entries, the new `checked_at` and no problem

#### Scenario: GitHub is back

- **WHEN** a check failed and a later one succeeds
- **THEN** the answer holds the new entries, the new `checked_at` and no problem

### Requirement: A request without an answer ends

A request that GitHub has not begun to answer after 10 seconds SHALL count as unreachable, because GitHub itself ends a request that takes it longer (GitHub, "Troubleshooting the REST API", "Timeouts"). When GitHub is unreachable, the hub SHALL send no further request in that check.

#### Scenario: GitHub does not answer

- **WHEN** GitHub accepts a request and has sent nothing after 10 seconds
- **THEN** the client receives its answer then, with the problem `unreachable`

#### Scenario: The rest of the check is not tried

- **WHEN** a check covers two repositories and GitHub does not answer the first request
- **THEN** the hub sends no second request, and both repositories carry the problem `unreachable`

### Requirement: Checks pause on a rate limit

When GitHub answers `403` or `429` for a rate limit, the hub SHALL send no request to GitHub until the time GitHub gives: the seconds in `retry-after`, or the `x-ratelimit-reset` time when `x-ratelimit-remaining` is `0`, and the later one when it gives both. When it gives neither, the pause SHALL be one minute, the least GitHub allows (GitHub, "Rate limits for the REST API", "Exceeding the rate limit").

#### Scenario: Primary rate limit

- **WHEN** GitHub answers `403` with `x-ratelimit-remaining: 0` and an `x-ratelimit-reset` ten minutes ahead
- **THEN** the hub sends no request to GitHub until that time

#### Scenario: Secondary rate limit with a wait

- **WHEN** GitHub answers `429` with `retry-after: 90`
- **THEN** the hub sends no request to GitHub for 90 seconds

#### Scenario: Secondary rate limit without a wait

- **WHEN** GitHub answers `403` for a secondary rate limit with neither `retry-after` nor `x-ratelimit-remaining: 0`
- **THEN** the hub sends no request to GitHub for one minute

### Requirement: A pause still answers

While requests are paused, the hub SHALL answer at once with the entries of the last complete checks, and with the problem `rate_limited` and the time the pause ends for every repository (owner decision, issue #8, 2026-12-25). When a follower's check falls due during the pause, it SHALL run when the pause ends.

#### Scenario: A fetch during the pause

- **WHEN** a client fetches during a pause that began after a complete check
- **THEN** the answer comes without a request to GitHub, with the entries and the `checked_at` of that check, and the problem `rate_limited` with the time the pause ends

#### Scenario: The pause ends while a client follows

- **WHEN** a client follows during a pause and the pause ends after the next check was due
- **THEN** the hub checks at the end of the pause and the client receives a line without the problem

### Requirement: The credential is the one gh uses

The hub SHALL read GitHub with the token that `gh` uses for `github.com`, looked up at each check (owner decision, issue #8, 2026-12-25). Without one it SHALL send no request to GitHub, and SHALL answer with the problem `no_credential` for each repository. The token SHALL be sent to no host other than `github.com` and its subdomains, and SHALL NOT appear in an answer or a log.

#### Scenario: No credential

- **WHEN** a session runs in a repository on GitHub, `gh` has no token for `github.com` and a client fetches the tickets
- **THEN** the answer holds the repository with the problem `no_credential` and no entries, and no request is sent to GitHub
- **AND** `GET /sessions` answers as before

#### Scenario: Signing in while the daemon runs

- **WHEN** a client was told `no_credential`, a token becomes available to `gh`, and the client fetches again
- **THEN** the hub checks with that token, without a restart of the daemon

#### Scenario: The token stays with GitHub

- **WHEN** GitHub refuses the token with `401`, or redirects a request to a host outside `github.com`
- **THEN** the token is in neither the answer nor the daemon's log, and the other host does not receive it

### Requirement: Tickets are never written to disk

The hub SHALL keep what it learned from GitHub in memory only, and SHALL write none of it to disk. After a restart of the daemon the first check SHALL fill it again (owner decision, issue #8, 2026-12-25). The hub's database holds none of it (requirement "Hub keeps its data in one SQLite database").

#### Scenario: Restart

- **WHEN** the daemon has served tickets, stops and starts again, and a client fetches
- **THEN** the hub checks with GitHub without an ETag and serves the tickets
- **AND** the only files it wrote are the hub's socket, the hook log, and the hub's database with SQLite's files beside it
- **AND** the database holds nothing the hub learned from GitHub

### Requirement: Pull requests carry their check runs

For each open pull request the hub SHALL hold the check runs of its head commit, each with its name, status and conclusion as GitHub reports them, and SHALL treat no check run differently because of its name.

#### Scenario: A failed check run

- **WHEN** the head commit of open pull request 19 has a check run `build` with status `completed` and conclusion `failure`
- **THEN** pull request 19 is served with that check run, its status `completed` and its conclusion `failure`

#### Scenario: A check run still in progress

- **WHEN** a check run of the head commit has status `in_progress`
- **THEN** it is served with status `in_progress` and the conclusion `null`

#### Scenario: A new head commit

- **WHEN** a commit is pushed to the head branch of an open pull request
- **THEN** after the next check the pull request carries the check runs of the new head commit only

### Requirement: A branch names an issue by its leading number

A branch SHALL name issue N when its name starts with the decimal digits of N followed by `-` or by the end of the name. GitHub names a branch this way when it creates one from an issue: "Defaults to issue number and title" (GitHub GraphQL reference, `CreateLinkedBranchInput.name`). No other part of a branch name, and no folder name, SHALL be read as an issue.

#### Scenario: Branch names

- **WHEN** the branches are `12-show-blocked-reason`, `12`, `feat/12-blocked-reason`, `v2-cleanup` and `12abc`
- **THEN** the first two name issue 12 and the others name no issue

### Requirement: The text of a pull request names issues by closing keywords

The text of a pull request SHALL name issue N when it holds one of GitHub's closing keywords, `close`, `closes`, `closed`, `fix`, `fixes`, `fixed`, `resolve`, `resolves` or `resolved`, as a whole word in any case, with or without a colon after it, followed by `#N`. Each issue SHALL need its own keyword (GitHub, "Linking a pull request to an issue").

#### Scenario: The forms GitHub documents

- **WHEN** a pull request's text holds `Closes #10`, `CLOSES: #11` and `Resolves #12, resolves #13`
- **THEN** it names the issues 10, 11, 12 and 13

#### Scenario: Only the documented form counts

- **WHEN** a pull request's text holds `see #10`, `prefixes #11`, `fixes 12` and `Fixes #13, #14`
- **THEN** it names issue 13 only

#### Scenario: Another repository

- **WHEN** the text of a pull request in `octo-org/octo-repo` holds `fixes octo-org/other#12`
- **THEN** it names no issue

### Requirement: Closing keywords count where GitHub counts them

A closing keyword SHALL count only when the pull request targets the default branch of its repository, as on GitHub (GitHub, "Linking a pull request to an issue"). The hub SHALL read the text as GitHub shows it, without hidden comments.

#### Scenario: A hidden comment

- **WHEN** the text of a pull request holds `<!-- for example: closes #12 -->` and no other keyword
- **THEN** it names no issue

#### Scenario: Another target branch

- **WHEN** a pull request with the text `fixes #12` targets a branch that is not the default branch
- **THEN** its text names no issue

### Requirement: Pull requests link the issues they name

A pull request SHALL be served with a link to every issue that its head branch names by its leading number or its text names by a closing keyword, when that issue is an open issue of the same repository, and with no other link. The text of a pull request can be written by anyone, so it SHALL produce nothing but such a link.

#### Scenario: Linked by the branch

- **WHEN** open pull request 19 has the head branch `12-show-blocked-reason`, no closing keyword in its text, and issue 12 is open
- **THEN** pull request 19 is served as linked to issue 12

#### Scenario: Linked by the text

- **WHEN** open pull request 19 has the head branch `login-timeout`, its text says `fixes #12`, and issue 12 is open
- **THEN** pull request 19 is served as linked to issue 12

#### Scenario: Named by both

- **WHEN** the head branch is `12-login-timeout`, the text says `closes #12, closes #15`, and both issues are open
- **THEN** the pull request is served as linked to the issues 12 and 15, each once

#### Scenario: Not linked

- **WHEN** an open pull request has the head branch `login-timeout` and no closing keyword in its text
- **THEN** it is served with no linked issue

#### Scenario: Not an open issue

- **WHEN** a pull request's text says `fixes #12` and 12 is a closed issue, another pull request or no entry at all
- **THEN** it is served with no linked issue

### Requirement: Sessions work the pull request of their branch

A pull request SHALL be served with every session the hub serves that runs in the pull request's repository on its head branch, whatever the branch is called, each with its `session_id`, `agent`, `machine`, `cwd` and `branch` as the hub serves them (ADR 0009). A branch of a fork SHALL NOT be taken for the branch of the same name in the repository.

#### Scenario: Any branch name

- **WHEN** a session in `octo-org/octo-repo` is on the branch `login-timeout`, the head branch of its open pull request 19
- **THEN** pull request 19 is served with that session

#### Scenario: The same branch name in a fork

- **WHEN** open pull request 20 comes from the branch `main` of a fork and a session in the repository is on its own `main`
- **THEN** pull request 20 is served without that session

### Requirement: Sessions work the issue of their branch or pull request

An issue SHALL be served with every session the hub serves that runs in the issue's repository and whose branch names the issue by its leading number, or that works a pull request linked to it, each once and with the same fields as for a pull request. When neither gives an issue, no issue SHALL be shown for the session. The list SHALL follow the hub's session list.

#### Scenario: By the leading number

- **WHEN** a session is on the branch `12-show-blocked-reason`, no pull request exists for it, and issue 12 is open
- **THEN** issue 12 is served with that session

#### Scenario: A branch without a number

- **WHEN** a session is on the branch `login-timeout`, the head branch of a pull request whose text says `fixes #12`, and issue 12 is open
- **THEN** issue 12 and the pull request are both served with that session

#### Scenario: No issue

- **WHEN** a session is on the branch `login-timeout` and no pull request has that head branch
- **THEN** no entry is served with that session

#### Scenario: A folder name is not read

- **WHEN** a session's folder is `worktrees/12-show-blocked-reason` and its branch is `main`
- **THEN** issue 12 is not served with that session

#### Scenario: The same number in another repository

- **WHEN** a session in `octo-org/octo-repo` is on the branch `12-login` and `octo-org/other` also has an open issue 12
- **THEN** only issue 12 of `octo-org/octo-repo` is served with that session

#### Scenario: The session leaves

- **WHEN** the hub stops serving a session that worked issue 12 while a client follows
- **THEN** the client receives a new line in which issue 12 is without it

### Requirement: An answer holds the repositories and their tickets

An answer SHALL be one JSON object. Its `repos` list SHALL hold each repository of the sessions, and its `tickets` list every open issue and pull request the hub holds for them. A repository SHALL be named with its host, so that the data does not claim that GitHub is the only one (ADR 0033).

#### Scenario: Fields

- **WHEN** a client fetches while a repository has open issue 12 and open pull request 19
- **THEN** each entry of `repos` has `repo` (such as `github.com/octo-org/octo-repo`), `checked_at` and `problem`, which is `null` or has `reason`, `text` and `retry_at` (a time for `rate_limited`, else `null`)
- **AND** each entry of `tickets` has `repo`, `kind` (`issue` or `pull`), `number`, `title`, `state`, `labels`, `url`, `updated_at` and `sessions`
- **AND** the pull request also has `draft`, `head_branch`, `issues` (the numbers of its linked issues) and `check_runs`, each with `name`, `status` and `conclusion`

### Requirement: Clients can fetch the tickets

The hub SHALL answer `GET /tickets` on its socket once the check that the request started or joined has ended (owner decision, issue #8, 2026-12-25). When there is nothing to check, or a pause or a missing credential prevents it, the answer SHALL come at once. A client that asks before the daemon's first snapshot SHALL get its answer after it, as for sessions.

#### Scenario: A label changed on GitHub

- **WHEN** issue 12 gained the label `bug` on GitHub since the last check, no client follows, and a client fetches
- **THEN** the answer shows issue 12 with that label

#### Scenario: Before the first snapshot

- **WHEN** a client fetches before the daemon has taken its first snapshot
- **THEN** the answer arrives after that snapshot and a check of the repositories of its sessions

### Requirement: Clients can follow the tickets

The hub SHALL answer `GET /tickets/watch` with a response that stays open and carries one JSON object per line, in the same form as a fetch. The first line SHALL come as a fetch would. After every change of the answer, its `checked_at` and `problem` included, the hub SHALL send the whole object again, and SHALL send nothing while nothing changes (ADR 0017).

#### Scenario: A label changes

- **WHEN** a client follows and issue 12 gains the label `bug` on GitHub
- **THEN** after the next check the client receives a line that shows issue 12 with that label

#### Scenario: A session starts on a pull request's branch

- **WHEN** a client follows and a session appears in the repository on the head branch of pull request 19
- **THEN** the client receives a new line that shows pull request 19 with that session, without waiting for a check

#### Scenario: Nothing changes

- **WHEN** a client follows, no check ends and no session changes its folder or branch
- **THEN** the client receives no line

### Requirement: Checks repeat while a client follows

The hub SHALL check with GitHub at once when a client begins to follow. While at least one client follows, it SHALL check again 60 seconds after the last check ended (owner decision, issue #8, 2026-12-25), and at once when a session appears in a repository that the answer does not hold yet.

#### Scenario: At once

- **WHEN** a client begins to follow 30 seconds after the last check
- **THEN** the hub checks without waiting, and the first line carries the time of that check

#### Scenario: Every 60 seconds

- **WHEN** a client follows and GitHub's state does not change
- **THEN** the hub checks 60 seconds after the last check ended, and the client receives a line that differs only in `checked_at`

#### Scenario: A session starts in another repository

- **WHEN** a client follows and a session appears in a `github.com` repository that no other session is in
- **THEN** the hub checks at once and the client receives a line that holds that repository

### Requirement: A slow client gets the newest tickets

A following client that reads slowly SHALL get the newest object next and skip the ones in between, and SHALL NOT delay a check, the daemon or another client (ADR 0017).

#### Scenario: Slow client

- **WHEN** a following client stops reading while the answer changes many times, then reads again
- **THEN** the last line it reads is the newest answer
- **AND** the daemon, the checks and the other clients never waited for it
