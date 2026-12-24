# Claude Code adapter test inputs

Trimmed from the shapes PoC 01 recorded on Claude Code 2.1.302, with personal paths replaced by `/home/dev/work/...` and every id, key and timestamp made up. Times are on 2026-10-17 around 18:11 UTC.

- `claude/` stands in for `~/.claude`: `sessions/<pid>.json` registry entries, each beside a `<pid>.<hex>.key` file that is not a real secret and must never be opened, and `projects/<slug>/<sessionId>.jsonl` transcripts.
- `hooks/<sessionId>.jsonl` are hook logs in the five-field record format (UTC time, event, session id, tool name, notification type).
- `proc/<pid>/stat` is a fake `/proc` root for liveness: field 22 matches the entry's `procStart` unless noted.

| pid | session | what it covers |
|---|---|---|
| 4266 | `5b0f2c1e` perm-demo | interactive (`cli`/`interactive`); registry `waiting` / `permission prompt`; `Bash` tool_use with no result; unknown record types; a record with missing fields; hooks `PermissionRequest` for `Bash` and a `permission_prompt` Notification |
| 4270 | `7c3e9a40` question-demo | `AskUserQuestion` with no result; hooks `PreToolUse` and `PermissionRequest` for it, then `permission_prompt` |
| 4301 | `2e8d4b17` worker-a | `claude -p` (`sdk-cli`/`interactive`), `busy`; a line that is not JSON; a truncated last line (the `Grep` result); two subagent transcripts beside their `.meta.json` files |
| 4377 | `9a4f1c63` audit | background (`cli`/`bg`), `idle`; hooks `Stop`, then `idle_prompt` and `agent_needs_input`; an unparseable hook line |
| 4388 | `3d6b8e21` (no name) | `idle`, no registry name, transcript title from `ai-title`; the transcript sits under another project folder than the cwd's slug; an `idle_prompt` before the last turn |
| 4290 | `6f2a9d14` input-demo | registry `waiting` / `input needed`; `PermissionRequest` cleared by `PostToolUseFailure`; a half-written last hook line |
| 4455 | `8b1e4f72` (no name) | registry entry without `status`, `name` and `cwd`; transcript found by session id |
| 4410 | `1c7d3e95` crashed | stale entry: no `/proc/4410` |
| 4420 | `4e9b2a68` reused | reused PID: `/proc/4420/stat` field 22 differs from `procStart` |
| 4499 | | half-written registry file |
| | `a5c8e2f1` | transcript with no registry entry (unregistered session) |
