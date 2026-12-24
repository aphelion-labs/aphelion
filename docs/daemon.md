# aphelion daemon

`aphelion daemon` watches every Claude Code session on this machine and writes the agent-neutral session feed (`aphelion.session.v0`, ADR 0009) to stdout as NDJSON, one event per line, until you press Ctrl-C or send SIGTERM. It never wraps, attaches to or types into a terminal, and never writes under the Claude Code directory (ADR 0008).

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

## Hooks

The daemon listens on `127.0.0.1:18787` with no authentication and receives Claude Code `http` hooks at `POST /hooks/claude-code` (ADR 0014). It answers every hook with an empty 200, which Claude Code reads as no decision, so a hook never changes what a session does. A request whose `Content-Type` is not `application/json`, which Claude Code always sends, gets a 415 and is not recorded, so a web page cannot post hooks without a CORS preflight. Each record keeps only the time, event, session id, tool name and notification type; tool input and prompt text are never stored.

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
| `status_facts` | the observed facts behind `status`, each naming its source (registry, transcript or hook) |
| `activity` | the latest tool call: `action`, `target`, `at`, `running` |
| `started_at`, `last_activity_at` | session start; the later of the last registry status change and the last transcript record |
| `subagents` | subagent transcripts the session has written |
| `changed` | on `updated` and `ended`, the fields that changed |
| `raw` | Claude Code details: entrypoint, version, file paths, tmux pane |

Golden examples of the feed are in [testdata/feed/claude-code/](../testdata/feed/claude-code/).

## Fixed values

These are the owner's answers to issue #1's open decisions; the daemon has no flags to change them.

| Value | Setting |
|---|---|
| Event coalescing window | 500 ms |
| Rescan interval | 2 s |
| How long exited sessions stay listed | 2 min |
| Hook address | `127.0.0.1:18787`, no authentication |
| Hook log | under `$XDG_RUNTIME_DIR`, never pruned |
| `activity.target` excerpt | 60 runes, for every input that is not a file path |
| Last-message excerpt, ticket number | not in the feed |
| `agent_needs_input` Notification | changes no status; its time is kept under `raw` |
| Liveness | Linux only |
