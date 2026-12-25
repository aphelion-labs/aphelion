Issue: #45

# Proposal

## Why

The second review of the daemon (pull request #27) found seven faults that did not block it. The worst is a symlink attack on the hook log: without `XDG_RUNTIME_DIR` the daemon writes into a folder under the shared temp directory that another local user can create first. This must be fixed before #10 starts agents that report to the daemon and before #11 installs hooks for users. The owner also decided on 2026-12-24 that a hook body gets a size limit of 10 MB.

## What Changes

Each item of the issue, the requirement that covers it, and what this change does:

| # | Item | Covered by | Change |
|---|---|---|---|
| 1 | Unsafe temp directory | Nothing today | ADDED "Hook log directory is private to the user": the daemon uses the hook log directory only when it is a real directory owned by the user with no access for others, and otherwise refuses to start (draft ADR 0026) |
| 2 | One unreadable item stops the feed | "Read errors do not end a session" says to skip the whole snapshot | MODIFIED: an unreadable process or project folder affects only the sessions behind it; an unreadable registry or projects directory still skips the snapshot |
| 3 | DNS rebinding | Nothing today | ADDED "Hooks are accepted only at the receiver's own address": a request whose `Host` is not the listener's address is refused (draft ADR 0027) |
| 4 | Clock steps back | "Waiting facts are cleared by later observations" | MODIFIED: the clearing registry status is the newest one seen, not the one with the latest time, and the remaining case is documented. Open decision OD 1 in design.md |
| 5 | Cut line on interrupt | "Daemon command writes the feed to stdout", scenario "Interrupt" | ADDED "A stalled reader does not hold the daemon at exit": the limit is accepted and documented: only a last line longer than `PIPE_BUF` that a stalled reader blocks may be cut. Open decision OD 2 in design.md |
| 6 | Unreaped process | "Liveness is checked against the recorded process start" says the pid must be running | MODIFIED: a zombie or dead process is not live |
| 7 | Wrong exit fact | "Every status carries its facts" | MODIFIED: when a registry entry now names another session, the old session's fact says so instead of saying the entry was removed |
| - | Hook body size (owner, 2026-12-24) | Nothing today | ADDED "Hook bodies are limited in size": a body over 10 MB is refused with 413 and not recorded. Open decision OD 3: whether 10 MB means 10,000,000 or 10,485,760 bytes |
| - | Acceptance criterion 2 | SIGTERM: nothing today, `main.go` already handles it. 500 answer: code only. Ending once: "Exited sessions stay listed for a retention window" | ADDED "Termination stops the daemon like an interrupt"; MODIFIED "Hook receiver never makes a decision" with a scenario for the 500 answer when the hook log cannot be written. The test that an exited session ends only once needs no spec change |

The pin of the hook address (comment of 2026-12-23) was done in #56 and is not part of this change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `daemon`: five ADDED requirements ("Hook log directory is private to the user", "Hooks are accepted only at the receiver's own address", "Hook bodies are limited in size", "Termination stops the daemon like an interrupt", "A stalled reader does not hold the daemon at exit") and five MODIFIED requirements ("Liveness is checked against the recorded process start", "Hook receiver never makes a decision", "Waiting facts are cleared by later observations", "Every status carries its facts", "Read errors do not end a session").

## Impact

- Code: `internal/adapter/claudecode` (`hooklog.go`, `hookhandler.go`, `liveness_linux.go`, `source.go`, `status.go`), `internal/daemon/daemon.go` (the `Host` check sits at the listener, which serves every adapter's route), `cmd/aphelion/main.go` (start-up check of the hook log directory).
- Behaviour users see: the daemon refuses to start when the hook log directory is not private; a hook whose URL names `localhost` instead of `127.0.0.1` is refused, which #11 must follow when it installs hooks.
- Docs: `docs/daemon.md` gains the hook log directory check, the `Host` rule, the body limit and the two documented limits (items 4 and 5).
- Golden feed fixtures: none holds the fact text item 7 replaces, so none changes unless a new fixture is added for it.
- ADRs: draft 0026 (hook log directory) and draft 0027 (`Host` check). No dependency is added.
