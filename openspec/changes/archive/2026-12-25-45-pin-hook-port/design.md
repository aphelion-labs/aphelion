# Design

## Context

See proposal.md for why and for the table that maps each item of issue #45 to a requirement. The line numbers in the issue are from 13a0111; on main today the code is:

- Item 1: `DefaultHookDir` falls back to `<tmp>/aphelion-<uid>/hooks/claude-code`, and `appendHookRecord` calls `os.MkdirAll` and `os.OpenFile(O_APPEND|O_CREATE)` without checking who owns the folders or whether the log is a link (`internal/adapter/claudecode/hooklog.go:38`, `:66`). `/tmp` is shared and sticky, so another user can create `aphelion-<uid>` first and own it.
- Item 2: `Snapshot` returns an error, and so skips the whole snapshot, when one `processLive` call fails or one project folder fails with an error other than `fs.ErrPermission` (`source.go:134`, `:170`).
- Item 3: `hookHandler.ServeHTTP` checks the content type and the body, never `Host` (`hookhandler.go:31`).
- Item 4: `clearedAt` keeps the maximum `statusUpdatedAt` seen (`status.go:107`). Hook times come from the daemon's clock and registry times from Claude Code's, both the wall clock. After the clock steps back, every new hook is older than that maximum, so `hookFactsOf` drops new questions and permissions until the clock catches up (`hooklog.go:153`).
- Item 5: `Run` abandons a blocked write on interrupt (`internal/daemon/daemon.go:97`). A pipe write of more than `PIPE_BUF` bytes is not atomic (pipe(7)), so the reader can be left with part of the last line.
- Item 6: `processLive` reads only the start time, field 22, so a zombie whose start time still matches is live (`liveness_linux.go:39`).
- Item 7: `exited` finds the old session's entry only in `seenLive`, not on disk, so `exitedStatus` says "Entry for process N was removed" while the file is still there under the new session id (`source.go:242`, `status.go:129`). Claude Code changes the session id of a live process, for example on `/clear`.
- `cmd/aphelion/main.go:140` already stops on SIGTERM; no test covers it. No test covers the 500 answer of `hookhandler.go:47`.

## Goals / Non-Goals

**Goals:**

- Close the symlink attack before #10 and #11 make the hook path used.
- Each item fixed with a regression test, or kept with the reason written in `docs/daemon.md` once the owner accepts it (acceptance criterion 1).
- No new number that nobody decided. The only new numbers are the owner's 10 MB and facts of Linux (`PIPE_BUF`, the `/proc` state letters).

**Non-Goals:**

- Authentication of hooks. The owner decided the receiver has none (issue #1, 2026-12-23); the `Host` check is not authentication.
- Installing hooks (#11). This change only states which URL the receiver accepts.
- Less logging when an error lasts. A lasting read error is logged on every rescan today and still will be; nobody asked for less.
- The pin of the hook address, done in #56.

## Decisions

### D1. The hook log directory is checked before use (item 1, draft ADR 0026)

At start the daemon creates each folder from `aphelion` (or `aphelion-<uid>`) down to `hooks/claude-code` with mode 0700. If a folder already exists, it must be a directory, not a link, owned by the daemon's user, with no group or other permission bits. If not, the daemon exits with an error that names the folder and says what is wrong, as it already does when the hook address is taken. The same check runs under `$XDG_RUNTIME_DIR`, so there is one path through the code.

Rejected: dropping the temp fallback, as the hub does without `XDG_RUNTIME_DIR` (ADR 0017), because sessions there would lose `waiting: question` (ADR 0008 needs hooks for it). A folder in the home directory, because the log is never pruned and would outlive reboots. A random temp folder, because a restarted daemon would not find its log (ADR 0014). ADR 0026 has the full comparison.

### D2. The listener checks `Host` (item 3, draft ADR 0027)

The check sits in the daemon's hook listener, not in the Claude Code handler, because the listener serves every adapter's route (ADR 0014). `Host` must equal the listener's address exactly. In tests that address is the one the test listens on. `localhost:18787` is refused, so #11 must write `http://127.0.0.1:18787/hooks/claude-code`.

Rejected: also accepting `localhost`, rejecting any request with an `Origin` header, and a shared secret. ADR 0027 has the comparison.

### D3. A read error is kept to the sessions behind it (item 2)

The issue says item 2 needs a spec change, and the MODIFIED "Read errors do not end a session" carries it. A failed `processLive` no longer fails the snapshot: the entry keeps the liveness it had at the last snapshot (live if it was listed live, otherwise not listed). A project folder that fails for any reason is skipped like one without permission. An unreadable registry or projects directory still skips the whole snapshot, because then nothing can be judged.

Rejected: treating an unreadable process as live, because a stale entry for a dead process would then read live for as long as the error lasts; and as not live, because that reports a live session as ended, which the requirement exists to prevent.

### D4. Zombie and dead processes are not live (item 6)

`processLive` also reads field 3, the state, which it already parses past. `Z` and `X` mean not running (proc(5)). The existing requirement says the `pid` must be running, so this follows from it; the MODIFIED requirement only names the field.

### D5. An entry that names another session says so (item 7)

When the old session's process has a registry entry on disk that now names another session, its registry fact reads `Entry for process <pid> now names another session (registry)`. The wording follows ADR 0021 (useful words first, source last).

### D6. The body limit is read before decoding (owner decision, 2026-12-24)

The handler wraps the body in `http.MaxBytesReader` at the limit and answers 413 when it is passed. The limit is one named constant that cites the owner's comment on #45.

## Open decisions

All three were answered by the owner on 2026-12-25 (issue #45): OD 1 (a), OD 2 (a), OD 3 (b). The options are kept below for the record.

### OD 1. A clock that steps back (item 4)

| Option | What it does | Cost |
|---|---|---|
| (a) | `clearedAt` takes the last non-waiting status seen, not the maximum. A question asked after the next registry change reads right again. A turn that was already running when the clock stepped can still have its question hidden until the registry changes; `docs/daemon.md` says so | One line and a test |
| (b) | Keep the code, accept the limit and document it: for up to the size of the step, hook-only questions read `working`. Permissions still show from the registry | Documentation only |
| (c) | Order facts by when the daemon saw them, not by time | Breaks "Permission approved before a slow tool ends": a hook that arrives between the registry change and the next snapshot would be cleared |

Recommendation: (a). It is as small as (b), and it removes the common case, a new prompt after the step. The delta spec is written for (a); for (b) the MODIFIED "Waiting facts are cleared by later observations" and its scenario "Clock stepped back" are dropped.

Decided: (a), owner, 2026-12-25. Fix the common case, document the rest.

### OD 2. A cut last line on exit (item 5)

| Option | What it does | Cost |
|---|---|---|
| (a) | Accept and document: the daemon exits at once; only a last line longer than `PIPE_BUF` can be cut, and only when the reader had stopped reading | None. A reader must skip a last line without a newline, as the daemon's own parsers do for transcripts |
| (b) | Wait for the blocked write to finish, with a time limit | A new timeout, which nobody has decided (ADR 0001), and a stop that takes that long when the reader has stalled |
| (c) | Wait for the blocked write with no limit | A stalled reader keeps the daemon from stopping; only SIGKILL ends it |

Recommendation: (a). No bytes already written can be taken back, so every fix trades a cut line for a slow or blocked stop, and the reader has stopped reading anyway. The delta spec is written for (a) as the ADDED "A stalled reader does not hold the daemon at exit". For (b) or (c) that requirement changes, and (b) needs the owner to give the time limit.

Decided: (a), owner, 2026-12-25. Accept and document it.

### OD 3. What 10 MB means

The owner's comment says "10 MB". (a) 10,000,000 bytes, the SI reading. (b) 10,485,760 bytes (10 × 2^20), the usual reading in Go code such as `10 << 20`. The two differ by about 5 %, which does not matter for the owner's reason (about 20 times the largest real event).

Recommendation: (b), because the limit sits next to `http.MaxBytesReader` and Go code writes such sizes as shifts. Either is fine; the code names the choice.

Decided: (b), owner, 2026-12-25. The limit is 10,485,760 bytes (`10 << 20`).

## Risks / Trade-offs

- [Another local user creates `<tmp>/aphelion-<uid>` first, and the daemon then refuses to start] → The error names the folder, and `docs/daemon.md` says to remove it or set `XDG_RUNTIME_DIR`. Refusing to start is safer than writing hooks through another user's folder.
- [A user's existing hook configuration uses `localhost`] → No hooks are installed for users yet (#11 is open), so nobody is broken today. `docs/daemon.md` gives the one URL that works.
- [Keeping the last liveness (D3) shows a session as live after it ended, when its PID is reused at once by a process whose `stat` this user cannot read, for example another user's under `hidepid=1`] → The error is logged on every rescan, and the session ends on the first snapshot that can read the `stat` or finds no process.
- [Four specs are written at once (#79, #45, #3, #8)] → If another change modifies the same daemon requirements, the later archive must merge the scenarios by hand (ADR 0004).
