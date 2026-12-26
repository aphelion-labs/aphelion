# aphelion daemon

`aphelion daemon` watches every Claude Code session on this machine and writes the agent-neutral session feed (`aphelion.session.v0`, ADR 0009) to stdout as NDJSON, one event per line, until you press Ctrl-C or send SIGTERM. Its [hub](#the-hub) serves the same sessions to other programs on this machine. It never wraps, attaches to or types into a terminal, and never writes under the Claude Code directory (ADR 0008).

```sh
make build
./bin/aphelion daemon
```

Log lines and errors go to stderr. If another process already listens on the hook address, the daemon exits at once with status 1 and `aphelion: hook listener: listen tcp 127.0.0.1:18787: bind: address already in use`.

## What it reads

- `~/.claude/sessions/*.json`, the session registry (`$CLAUDE_CONFIG_DIR` replaces `~/.claude` when set). The `*.key` files beside them are secrets and are never opened.
- `~/.claude/projects/<slug>/<sessionId>.jsonl` transcripts, and `<sessionId>/subagents/agent-*.jsonl` to count subagents.
- `/proc/<pid>/stat`, to check that a registry entry's process is live (Linux only for now).
- The hook log, `$XDG_RUNTIME_DIR/aphelion/hooks/claude-code/<sessionId>.jsonl`. The daemon writes it from hooks and never prunes it. Without `XDG_RUNTIME_DIR` it is `aphelion-<uid>/hooks/claude-code/` under the system temp directory.

At start the daemon creates each folder of the hook log, from `aphelion` or `aphelion-<uid>` down, with mode 0700. If one already exists and is a symbolic link, belongs to another user or is open to group or others, the daemon refuses to start and names it, for example `aphelion: hook log directory: /tmp/aphelion-1000 is owned by user 1001, not 1000` (draft ADR 0026). Another user on the machine can create that folder under the shared temp directory first. Remove the folder, with root's help if it is not yours, or set `XDG_RUNTIME_DIR`, which a systemd login does. If the hook log folder is deleted while the daemon runs, hooks fail with a server error until the daemon is restarted (issue #94).

## Hooks

The daemon listens on `127.0.0.1:18787` with no authentication and receives Claude Code `http` hooks at `POST /hooks/claude-code` (ADR 0014). It answers every hook with an empty 200, which Claude Code reads as no decision, so a hook never changes what a session does. A request whose `Content-Type` is not `application/json`, which Claude Code always sends, gets a 415 and is not recorded, so a web page cannot post hooks without a CORS preflight. The one hook URL that works is `http://127.0.0.1:18787/hooks/claude-code`: a request whose `Host` is not `127.0.0.1:18787`, `localhost:18787` included, gets a 421 and is not recorded, so a web page whose name is rebound to the loopback address cannot post hooks either (draft ADR 0027). A body over 10 MB (10,485,760 bytes) gets a 413 and is not recorded. Each record keeps only the time, event, session id, tool name and notification type; tool input and prompt text are never stored.

While the hub is on, the daemon also receives hooks on the Unix socket `$XDG_RUNTIME_DIR/aphelion/hooks.sock`, beside the hub's, with mode 0600 in the same folder of mode 0700, so no other account except root can connect (draft ADR 0035). It serves `POST /hooks/claude-code` there with the same handler, limit and hook log; the `Host` check is left out, because no web page can reach a Unix socket. A socket file left by a daemon that was killed is replaced at start. Without `XDG_RUNTIME_DIR` there is no hook socket, and hooks arrive only on `127.0.0.1:18787`.

`aphelion hook claude-code` is the hook command for that socket. It reads one hook body from stdin and sends it to `hooks.sock`, and to nothing else: no other folder, no TCP address and no proxy. It sends only when `$XDG_RUNTIME_DIR/aphelion/` is a real folder of your own with mode 0700, and never a body over 10 MB. Whatever happens, also without a daemon, it writes nothing and exits 0, so Claude Code reads no decision from it. A hook it does not send is lost, as an `http` hook is while no daemon runs.

Agents started in aphelion's window get these hooks as `command` hooks that run `aphelion hook claude-code`, given with `--settings`, so they need no pasted hooks and no file of yours changes ([tui.md](tui.md)). If you pasted the `http` hooks below as well, each hook of such an agent is recorded twice, which changes no status.

Without hooks the daemon shows what the registry and transcripts support, and a pending `AskUserQuestion` may not show as `waiting: question` (ADR 0008). aphelion does not install hooks yet; to send them from sessions started elsewhere, add this to `~/.claude/settings.json`:

```json
{
  "hooks": {
    "PreToolUse": [{ "matcher": "*", "hooks": [{ "type": "http", "url": "http://127.0.0.1:18787/hooks/claude-code" }] }],
    "PermissionRequest": [{ "matcher": "*", "hooks": [{ "type": "http", "url": "http://127.0.0.1:18787/hooks/claude-code" }] }],
    "Notification": [{ "matcher": "permission_prompt|idle_prompt|agent_needs_input", "hooks": [{ "type": "http", "url": "http://127.0.0.1:18787/hooks/claude-code" }] }],
    "PostToolUse": [{ "matcher": "*", "hooks": [{ "type": "http", "url": "http://127.0.0.1:18787/hooks/claude-code" }] }],
    "PostToolUseFailure": [{ "matcher": "*", "hooks": [{ "type": "http", "url": "http://127.0.0.1:18787/hooks/claude-code" }] }],
    "Stop": [{ "hooks": [{ "type": "http", "url": "http://127.0.0.1:18787/hooks/claude-code" }] }],
    "UserPromptSubmit": [{ "hooks": [{ "type": "http", "url": "http://127.0.0.1:18787/hooks/claude-code" }] }]
  }
}
```

When the daemon is not running, Claude Code's hook requests are refused and the session carries on; those hooks are lost.

A question or permission is over at the next `PostToolUse`, `PostToolUseFailure`, `Stop` or `UserPromptSubmit` hook, or once the registry shows a newer status that is not `waiting`. The daemon sees the registry only when it takes a snapshot, so a `busy` that comes and goes between two snapshots, or before the daemon starts, clears nothing: the session keeps its question or permission until the next of those hooks or statuses.

If the clock is set back during a running turn, a question or permission asked later in that turn shows only if the registry reports it, until the registry's status next changes: its hook looks older than the status that began the turn. Questions and permissions after that change show as usual.

## The feed

The daemon first writes one `snapshot` event per listed session, then one event per meaningful change: `started` for a new session, `updated` for a change, `ended` when a session exits or is no longer listed. A change only to `last_activity_at` or `raw` writes nothing. Every line is one JSON object with these fields (ADR 0009); times are UTC RFC 3339:

| Field | Meaning |
|---|---|
| `schema` | always `aphelion.session.v0` |
| `ts` | when the event was written |
| `machine` | host name |
| `type` | `snapshot`, `started`, `updated` or `ended` |
| `agent` | the adapter, `claude-code` |
| `session_id`, `name`, `kind`, `pid`, `cwd`, `branch` | identity and context; `kind` is `interactive`, `headless` (`claude -p`) or Claude Code's own kind, such as `bg` |
| `status` | `waiting: question`, `waiting: permission`, `waiting: <reason>`, `working`, `idle 60s+`, `idle`, `exited`, or the registry's own status |
| `status_facts` | the observed facts behind `status`, each an object: `text` says the fact in plain words and ends with its source in brackets (`registry`, `transcript`, `hook`, or `source` when the adapter no longer lists the session); `at` is when the source recorded it, left out when it recorded none. For example `{"text": "Asked to use Bash (hook)", "at": "2026-10-17T18:11:24.69Z"}`. Read `at` for the time; `text` holds none. Before issue #72 each fact was a string, so a script that reads them as strings breaks (ADR 0021) |
| `activity` | the latest tool call: `action`, `target`, `at`, `running` |
| `started_at`, `last_activity_at` | session start; the later of the last registry status change and the last transcript record |
| `subagents` | subagent transcripts the session has written |
| `changed` | on `updated` and `ended`, the fields that changed |
| `raw` | Claude Code details: entrypoint, version, file paths, tmux pane |

The daemon stops at once on Ctrl-C or SIGTERM, even when the program reading stdout has stopped reading. If it was then writing a line longer than `PIPE_BUF` (4096 bytes on Linux, pipe(7)), the reader finds only the start of that line, with no newline, so a reader must skip a last line that does not end in a newline. Every earlier line is whole.

Golden examples of the feed are in [testdata/feed/claude-code/](../testdata/feed/claude-code/).

## The hub

The daemon also serves the current state of its sessions to other programs on this machine, such as the TUI, the MCP server and the status line (ADR 0017). It listens on the Unix socket `$XDG_RUNTIME_DIR/aphelion/hub.sock`, with mode 0600 in a directory with mode 0700, so no other account except root can connect, and it opens no network socket for it. A socket file left by a daemon that was killed is replaced at start. The hub keeps the sessions in memory only and writes none of them to disk (ADR 0018); its [database](#the-database) holds only projects and their knowledge.

Without `XDG_RUNTIME_DIR`, for example under `cron`, the hub is off: the daemon logs `hub is off: XDG_RUNTIME_DIR is not set`, opens no socket anywhere else and writes the feed to stdout as usual. A systemd login sets the variable.

The hub speaks plain HTTP. Eight calls under `/kb/` write and search the knowledge that agents share, such as `POST /kb/write` and `GET /kb/search` ([knowledge.md](knowledge.md)). Two calls put a repository into a project and take it out again, `POST /projects/join` and `POST /projects/leave` ([projects.md](projects.md)). Two calls serve the [tickets](#tickets), and two serve the sessions:

- `GET /sessions` answers with `{"sessions": [...]}`: every session the daemon lists now, each as the last feed event written for it, unchanged. An empty list means there are no sessions; a request made before the daemon's first snapshot waits for it. With `folder`, the absolute path of a folder, it holds only the sessions whose `cwd` is in that folder's [project](projects.md); a session whose folder cannot be read, for example because it was deleted, is left out, and a `folder` that cannot be used is answered with 400 and an `error`.
- `GET /sessions/watch` stays open and sends the same object at once and again after every change, one per line. A client that reads slowly gets the newest list next and skips the ones in between.

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" http://hub/sessions
curl -N --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" http://hub/sessions/watch
```

The host name in the URL is ignored. An exited session stays in the list while the daemon lists it, for the same retention window as the feed. As in the feed, a change only to `last_activity_at` or `raw` shows at the next meaningful change.

The daemon updates the hub before it writes to stdout, but if nothing reads stdout the daemon waits for it and the hub stops changing. When you run the daemon in the background only for the hub, send stdout to `/dev/null`:

```sh
./bin/aphelion daemon >/dev/null &
```

### Tickets

For sessions in a repository on GitHub, the hub also serves that repository's open issues and pull requests, the check runs of each pull request, and which session works each one (draft ADR 0031, draft ADR 0032). aphelion never writes to GitHub: its GitHub client refuses every request that is not a `GET` before anything is sent. What it reads stays in memory; nothing is written to disk, so after a restart the first check reads everything again.

The hub asks GitHub only while a client asks:

- `GET /tickets` checks with GitHub, then answers. Clients that ask during a check share it.
- `GET /tickets/watch` stays open. It checks at once and sends the answer, then checks again 60 seconds after each check has ended, for as long as at least one client follows. It sends the whole answer again after every change, a new `checked_at` included. When a session starts, leaves or changes branch it sends the new answer, if it changed, without asking GitHub, unless the session is in a repository the answer does not hold yet; then it checks at once. A client that reads slowly gets the newest answer next.

```sh
curl --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" http://hub/tickets
curl -N --unix-socket "$XDG_RUNTIME_DIR/aphelion/hub.sock" http://hub/tickets/watch
```

When no client asks for tickets, the daemon looks for no repository and no credential, sends nothing to GitHub and logs nothing about it.

Tickets need three things. Without any one of them there are no tickets, no error, and everything else works as before:

- `git` on the path. For each session folder the hub runs `git -C <folder> remote get-url origin`, which only reads the configuration.
- An `origin` on `github.com`. A folder without git, without `origin`, or with an `origin` on another host has no tickets and reports no problem. Two clones of one repository count once.
- A `gh` login: the token `gh` uses for `github.com`, from `GH_TOKEN`, `GITHUB_TOKEN` or `gh auth login`. It is looked up at every check, so signing in works without a restart, and it is sent to no host but `github.com` and its subdomains.

The answer is one JSON object. Times are UTC RFC 3339, lists are never `null`, `repos` is sorted by `repo` and `tickets` by `repo` and `number`:

```json
{
  "repos": [
    {"repo": "github.com/octo-org/octo-repo", "checked_at": "2026-12-25T20:00:00Z", "problem": null}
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

| Field | Meaning |
|---|---|
| `repos` | each GitHub repository the sessions run in |
| `repo` | the repository with its host, such as `github.com/octo-org/octo-repo` |
| `checked_at` | when the repository's last complete check began; `null` before the first |
| `problem` | `null`, or why the last check failed or could not run: `reason`, `text`, and `retry_at` (a time for `rate_limited`, else `null`) |
| `tickets` | every open issue and pull request of those repositories; closed ones are left out |
| `kind` | `issue` or `pull` |
| `number`, `title`, `state`, `labels`, `url`, `updated_at` | as GitHub reports them |
| `draft`, `head_branch` | pull requests only |
| `issues` | pull requests only: the numbers of the open issues it links |
| `check_runs` | pull requests only: the check runs of its head commit, each with `name`, `status` and `conclusion` (`null` while it runs), none treated differently |
| `sessions` | the sessions that work it, each with `session_id`, `agent`, `machine`, `cwd` and `branch` as `/sessions` serves them |

A session works a pull request when it is in the pull request's repository on its head branch, whatever the branch is called; a fork's branch of the same name does not count. A pull request links an issue when its head branch starts with the issue's number followed by `-` or nothing, as in `12-show-blocked-reason`, the name GitHub gives a branch it creates from an issue, or when its text names the issue with one of GitHub's closing keywords, such as `fixes #12`, and it targets the default branch. Only an open issue of the same repository is linked. A session works an issue when its branch names the issue that way or when it works a pull request that links it. No other part of a branch name, and no folder name, counts.

When a check fails, the answer still comes at once, with the entries and `checked_at` of the last complete check and a `problem` on each repository concerned:

| `reason` | When | What the hub does |
|---|---|---|
| `unreachable` | GitHub gave no answer, or began none within 10 seconds | ends the check; every repository not yet read gets the problem |
| `rate_limited` | GitHub refused for a rate limit | sends nothing to GitHub until `retry_at` and answers at once meanwhile; a follower's check runs at `retry_at` |
| `error` | GitHub answered with another status, named in `text`, such as `GitHub answered 404 Not Found` | goes on with the next repository |
| `no_credential` | `gh` has no token for `github.com` | sends nothing |

For example, without a `gh` login:

```json
{"repos":[{"repo":"github.com/octo-org/octo-repo","checked_at":null,"problem":{"reason":"no_credential","text":"gh has no token for github.com","retry_at":null}}],"tickets":[]}
```

A check is never retried; the next fetch, or a follower's next check, is the retry. For each repository it reads, one request at a time and every page, `GET /repos/{owner}/{repo}/issues?state=open&per_page=100`, `GET /repos/{owner}/{repo}/pulls?state=open&per_page=100` and, for each open pull request, `GET /repos/{owner}/{repo}/commits/{head_sha}/check-runs?per_page=100`. A repeated request sends the ETag of GitHub's last answer to it, so a page that has not changed costs a `304`, which GitHub does not count against its rate limit.

## The database

While the hub is on, the daemon keeps the data that must outlive it in one SQLite file, `$XDG_DATA_HOME/aphelion/hub.db`, or `~/.local/share/aphelion/hub.db` when `XDG_DATA_HOME` is unset, empty or not an absolute path. It holds which repositories form a project ([projects.md](projects.md)) and the knowledge base of every project: the decisions, notes and things that agents wrote, their links and tags with who added them, and the index that search uses ([knowledge.md](knowledge.md)). It holds no session state. The folder `aphelion` gets mode 0700 and the file mode 0600, also when they existed with other modes, and SQLite's `hub.db-wal` and `hub.db-shm` beside it get mode 0600 too, so no other account except root can read them (draft ADR 0028). Without `XDG_RUNTIME_DIR` the hub is off and the daemon creates and opens no database.

At start the daemon checks the file before it writes anything to it, then brings its schema up to date. If the file cannot be used, the daemon still starts and serves the sessions and the tickets: only the knowledge and project calls are off, until the daemon starts again. The daemon says so on stderr at start, and every knowledge and project call answers 503 with the same message followed by `Nothing was read or saved. Tell your user.`, which `aphelion project` prints. For example:

```
KNOWLEDGE AND PROJECTS ARE OFF. The database /home/ana/.local/share/aphelion/hub.db was written by a newer aphelion (schema 4, this one knows up to 3). Notes can neither be saved nor searched, and repositories can neither join nor leave a project. Update aphelion, or move the file away to start with an empty one, then restart the daemon. The data in the file was not changed.
```

The message names the file, the reason and what to do:

| The database | What to do, then restart the daemon |
|---|---|
| cannot be opened or created | Make sure that your account can create and write the folder |
| has no place, because neither `HOME` nor `XDG_DATA_HOME` is set to an absolute path | Set `HOME` or `XDG_DATA_HOME` to an absolute path |
| is not an SQLite database | Put back a copy of the file, or move it away to start with an empty one |
| is damaged | Put back a copy of the file, or move it away to start with an empty one |
| was written by a newer aphelion | Update aphelion, or move the file away to start with an empty one |
| could not be updated from one schema to the next | Report this as a bug in aphelion, or move the file away to start with an empty one; the file stays at its schema with its data |
| turned out to be damaged while the daemon ran | Put back a copy of the file, or move it away to start with an empty one |

The daemon never changes the data in a file that it cannot use, and never moves or deletes it.

Without `HOME` the daemon still starts when nothing else needs it, that is when `CLAUDE_CONFIG_DIR` names the Claude Code directory. With an absolute `XDG_DATA_HOME` everything works; without one the database has no place, so knowledge and projects are off and the message says to set `HOME` or `XDG_DATA_HOME`. When `CLAUDE_CONFIG_DIR` is not set either, the daemon cannot find the Claude Code directory and refuses to start.

## Fixed values

These are the owner's answers to the open decisions of issues #1, #2, #3, #8 and #10, and GitHub's own limits; the daemon has no flags to change them.

| Value | Setting |
|---|---|
| Event coalescing window | 500 ms |
| Rescan interval | 2 s |
| How long exited sessions stay listed | 2 min |
| Hook address | `127.0.0.1:18787`, no authentication |
| Hub socket | `$XDG_RUNTIME_DIR/aphelion/hub.sock`, off without `XDG_RUNTIME_DIR` (issue #2) |
| Hook socket | `$XDG_RUNTIME_DIR/aphelion/hooks.sock`, while the hub is on (issue #10) |
| Hub database | `$XDG_DATA_HOME/aphelion/hub.db`, else `~/.local/share/aphelion/hub.db`; folder 0700, files 0600 (issue #3) |
| Knowledge search results, similar nodes on a write | 10 and 5 unless the call asks for another number, with no maximum (issue #3) |
| Hook log | under `$XDG_RUNTIME_DIR`, never pruned |
| `activity.target` excerpt | 60 runes, for every input that is not a file path |
| Last-message excerpt, ticket number | not in the feed |
| `agent_needs_input` Notification | changes no status; its time is kept under `raw` |
| Liveness | Linux only |
| Tickets | open issues and pull requests of the sessions' `origin` repositories, read with `gh`'s token while a client asks, kept in memory only (issue #8) |
| Time between two checks while a client follows | 60 s after the last check ended (issue #8) |
| Request without the beginning of an answer | unreachable after 10 s, after which GitHub itself ends a request |
| Pause after a rate limit whose answer names no time | 1 min, the least GitHub allows |
| Entries per page | 100, GitHub's maximum |
