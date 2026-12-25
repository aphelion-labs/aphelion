Issue: #8

# Proposal

## Why

The hub knows which sessions run on this machine and which branch each is on, but not which issue or pull request that branch belongs to, and nobody can see the project's issues and pull requests without opening GitHub. The TUI's panel (#60) and the MCP tools (#7) need both, joined. GitHub Issues stays the only ticket store (ADR 0004, ADR 0007), so aphelion keeps a read-only copy and adds only what GitHub does not know: which session works each one.

## What Changes

- A new `tickets` capability. The hub polls GitHub for the open issues and open pull requests of the repositories it tracks, with conditional requests (`If-None-Match` and the stored ETag), so an unchanged answer costs nothing against the primary rate limit (ADR 0010).
- For each open pull request it also reads the check runs of its head commit, so the reviewer bot's check `aphelion-review` (ADR 0016) and its conclusion are served with it.
- The GitHub client is read-only by construction: it can send only `GET` requests, and a test proves that every other method is refused before anything leaves the process.
- A session works an issue when its branch name starts with that issue's number, as in `12-show-blocked-reason`, and works a pull request when its branch is that pull request's head branch. Never from a folder name.
- When GitHub answers with a rate limit, polling pauses until the time GitHub gives.
- Two new calls on the hub's existing socket, in the form of ADR 0017: `GET /tickets` and `GET /tickets/watch`.
- The hub requirement "Hub runs inside the daemon with no network" changes: the hub still listens on no network address, and now its only outgoing connections are these read-only requests to GitHub.

Corrections from the owner's comment on the issue (2026-12-25): there is one reviewer bot with one check, `aphelion-review` (ADR 0016), not one check per persona; the hub covers one machine (#2), and several machines are #55; the panel itself is #60.

Five decisions are open. design.md lists each with its options and one recommendation, and the spec names them where they apply: which repositories are tracked (OD 1), which issues and pull requests are kept (OD 2), the poll interval (OD 3), whether the cache survives a restart (OD 4), and which credential the hub uses (OD 5). OD 4 asks the owner to drop the acceptance criterion "The cache survives a hub restart": design.md shows that it costs more than it saves. Branch naming, open in ADR 0010, is not needed: only the leading number is read.

## Capabilities

### New Capabilities

- `tickets`: the hub's read-only copy of the GitHub issues and pull requests of the tracked repositories, joined with the sessions that work on them, and the calls that serve it.

### Modified Capabilities

- `hub`: the requirement "Hub runs inside the daemon with no network" now allows the outgoing read-only requests of `tickets`. It still opens no listening network socket.

## Impact

- Code: a new package `internal/tickets` (the read-only GitHub client, the poller, the cache and the join); `internal/hub` adds the two calls; `internal/daemon` and `cmd/aphelion` start the poller. design.md has the layout.
- Dependencies: `github.com/cli/go-gh/v2`, which the issue names (Blueprint stack, "Tickets" row), for the credential and the HTTP client.
- Network: outgoing HTTPS `GET` requests to `api.github.com`. No new listener.
- Files written: none with the recommended answer to OD 4. If the owner keeps the restart criterion, the cache is stored in the hub's database, which #3 chooses, and the hub requirement "Hub keeps its state in memory only" changes too.
- Out of scope: the TUI panel (#60), the MCP tools (#7), several machines (#55), the hub's database (#3), anything that writes to GitHub.
