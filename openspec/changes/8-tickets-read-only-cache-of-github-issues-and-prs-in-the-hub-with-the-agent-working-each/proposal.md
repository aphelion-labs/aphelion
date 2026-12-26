Issue: #8

# Proposal

## Why

The hub knows which sessions run on this machine and which branch each is on. For a project on GitHub it does not know which issue or pull request that branch belongs to, and nobody can see the project's issues and pull requests without opening GitHub. The TUI's panel (#60) and the MCP tools (#7) need both, joined.

GitHub stays the only place that holds them (ADR 0007). A second copy that is kept up to date in the background can be out of date without anyone noticing, so aphelion keeps none: it asks GitHub when somebody looks and says when it last did (owner, 2026-12-25).

aphelion is general purpose (ADR 0033). A folder without git, a repository that is not on GitHub and a machine without a GitHub login are normal. Tickets are an extra where they exist, and no way of naming branches is required.

## What Changes

- A new `tickets` capability with two calls on the hub's existing socket, in the form of ADR 0017. `GET /tickets` checks with GitHub and then answers. `GET /tickets/watch` checks at once and then every 60 seconds, only while at least one client follows. With no client, no request goes to GitHub.
- The answer holds the open issues and pull requests of the GitHub repositories that the sessions run in, the check runs of each pull request, and which session works each one. For each repository it says when it was last checked.
- A repeat check sends the ETag of GitHub's last answer, so unchanged data is a free `304`. Clients that ask at the same time share one check.
- When GitHub cannot be reached, there is no credential or a rate limit pauses the checks, the answer still comes, with the last known entries, their time and the reason.
- A session works a pull request when its branch is that pull request's head branch, whatever its name. The issue comes from the branch's leading number, which is how GitHub names a branch it creates from an issue, or from GitHub's closing keywords in the pull request's text, such as "fixes #12". When neither gives one, none is shown.
- The GitHub client uses the token `gh` already has and can send only `GET`. A test proves that every other method is refused before anything leaves the process.
- The hub requirement "Hub runs inside the daemon with no network" changes: the hub still listens on no network address, and its only outgoing connections are these requests, sent only while a client asks for tickets.

The owner answered the five open decisions on 2026-12-25. design.md, "Owner decisions", keeps the options and the answers. Two acceptance criteria of the issue change with them:

- "The cache survives a hub restart" is dropped: nothing is stored on disk, and the first check after a restart reads everything again.
- "Per-persona bot check runs appear with their conclusions" becomes "the check runs of each pull request appear with their conclusions", without special treatment for any of them.

## Capabilities

### New Capabilities

- `tickets`: the open GitHub issues and pull requests of the repositories that sessions run in, joined with the sessions that work on them, read from GitHub while a client looks.

### Modified Capabilities

- `hub`: the requirement "Hub runs inside the daemon with no network" now allows the outgoing read-only requests of `tickets`. It still opens no listening network socket.

## Impact

- Code: a new package `internal/tickets` (the read-only GitHub client, the check, the kept answers and the join); `internal/hub` adds the two calls; `internal/daemon` connects them. design.md has the layout.
- Dependencies: `github.com/cli/go-gh/v2`, which the issue names (Blueprint stack, "Tickets" row), for the credential, the HTTP client and reading a repository's address.
- Programs: `git` is run in session folders when a client asks for tickets. Without `git` there are no tickets and everything else works.
- Network: outgoing HTTPS `GET` requests to `api.github.com`, only while a client asks. No new listener.
- Files written: none. The hub's database is not used; #3 decides about it.
- Out of scope: the TUI panel (#60), the MCP tools (#7), several machines (#55), the hub's database (#3), hosts other than `github.com`, anything that writes to GitHub.
