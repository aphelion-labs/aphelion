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

At start the daemon creates each folder of the hook log, from `aphelion` or `aphelion-<uid>` down, with mode 0700. If one already exists and is a symbolic link, belongs to another user or is open to group or others, the daemon refuses to start and names it, for example `aphelion: hook log directory: /tmp/aphelion-1000 is owned by user 1001, not 1000` (draft ADR 0026). Another user on the machine can create that folder under the shared temp directory first. Remove the folder, with root's help if it is not yours, or set `XDG_RUNTIME_DIR`, which a systemd login does.

## Hooks

The daemon listens on `127.0.0.1:18787` with no authentication and receives Claude Code `http` hooks at `POST /hooks/claude-code` (ADR 0014). It answers every hook with an empty 200, which Claude Code reads as no decision, so a hook never changes what a session does. A request whose `Content-Type` is not `application/json`, which Claude Code always sends, gets a 415 and is not recorded, so a web page cannot post hooks without a CORS preflight. The one hook URL that works is `http://127.0.0.1:18787/hooks/claude-code`: a request whose `Host` is not `127.0.0.1:18787`, `localhost:18787` included, gets a 421 and is not recorded, so a web page whose name is rebound to the loopback address cannot post hooks either (draft ADR 0027). A body over 10 MB (10,485,760 bytes) gets a 413 and is not recorded. Each record keeps only the time, event, session id, tool name and notification type; tool input and prompt text are never stored.

Without hooks the daemon shows what the registry and transcripts support, and a pending `AskUserQuestion` may not show as `waiting: question` (ADR 0008). aphelion does not install hooks yet; to send them, add this to `~/.claude/settings.json`:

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

The daemon also serves the current state of its sessions to other programs on this machine, such as the TUI, the MCP server and the status line (ADR 0017). It listens on the Unix socket `$XDG_RUNTIME_DIR/aphelion/hub.sock`, with mode 0600 in a directory with mode 0700, so no other account except root can connect, and it opens no network socket for it. A socket file left by a daemon that was killed is replaced at start. The hub keeps the state in memory only and writes nothing to disk (ADR 0018).

Without `XDG_RUNTIME_DIR`, for example under `cron`, the hub is off: the daemon logs `hub is off: XDG_RUNTIME_DIR is not set`, opens no socket anywhere else and writes the feed to stdout as usual. A systemd login sets the variable.

The hub speaks plain HTTP and has two calls:

- `GET /sessions` answers with `{"sessions": [...]}`: every session the daemon lists now, each as the last feed event written for it, unchanged. An empty list means there are no sessions; a request made before the daemon's first snapshot waits for it.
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

## Fixed values

These are the owner's answers to the open decisions of issues #1 and #2; the daemon has no flags to change them.

| Value | Setting |
|---|---|
| Event coalescing window | 500 ms |
| Rescan interval | 2 s |
| How long exited sessions stay listed | 2 min |
| Hook address | `127.0.0.1:18787`, no authentication |
| Hub socket | `$XDG_RUNTIME_DIR/aphelion/hub.sock`, off without `XDG_RUNTIME_DIR` (issue #2) |
| Hook log | under `$XDG_RUNTIME_DIR`, never pruned |
| `activity.target` excerpt | 60 runes, for every input that is not a file path |
| Last-message excerpt, ticket number | not in the feed |
| `agent_needs_input` Notification | changes no status; its time is kept under `raw` |
| Liveness | Linux only |
