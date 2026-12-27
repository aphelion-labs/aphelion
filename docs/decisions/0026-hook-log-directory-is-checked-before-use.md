---
title: "The hook log directory is checked to be private before the daemon uses it"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #45, 2026-12-25
---

# 0026 The hook log directory is checked to be private before the daemon uses it

## Context and problem statement

The daemon appends one record per hook to `<sessionId>.jsonl` in its hook log directory (ADR 0014). The owner put that directory under `$XDG_RUNTIME_DIR` (issue #1, 2026-11-18). Without that variable the code falls back to `aphelion-<uid>/hooks/claude-code/` under the system temp directory, as PoC 01 did. The temp directory is shared by every user. The review of pull request #27 (issue #45, item 1) showed that another local user can create `<tmp>/aphelion-<uid>/hooks/claude-code` first, with mode 0777, and put in it a symbolic link named after a session id. The daemon then appends hook records to whatever file the link points to that the victim can write. The same user can also plant fake hook logs, which the adapter reads as facts. #10 will start agents that report to the daemon and #11 will install hooks for users, so this must be closed first. How does the daemon keep other users out of its hook log?

## Decision drivers

- No other local user can make the daemon write to a file of their choosing, or feed it facts.
- Sessions keep `waiting: question`, which needs hooks (ADR 0008), on machines without `XDG_RUNTIME_DIR`.
- A restarted daemon finds its hook log, so open facts survive the restart (ADR 0014).
- The hook log is never pruned by the daemon (owner, issue #1), so it belongs somewhere the system clears.
- Little code.

## Considered options

1. Check the folders before use: each folder from `aphelion` (or `aphelion-<uid>`) down to the hook log directory must be a directory, not a link, owned by the daemon's user, with no access for group or others. A missing folder is created with mode 0700. Otherwise the daemon refuses to start and names the folder.
2. Drop the temp fallback: without `XDG_RUNTIME_DIR` the hook receiver is off, as the hub is (ADR 0017).
3. Fall back to a folder in the home directory, for example under `$XDG_STATE_HOME`.
4. Fall back to a new random folder from `mkdtemp` on each start.

## Decision outcome

Chosen option: 1, because it closes the attack and keeps hooks working where `XDG_RUNTIME_DIR` is not set, with one check at start.

- The check runs under `$XDG_RUNTIME_DIR` too, so there is one code path. That directory is the user's with mode 0700 by the XDG Base Directory specification, so the check passes there unless something is wrong.
- Mode 0700 is the mode the XDG Base Directory specification requires of `$XDG_RUNTIME_DIR`, and the mode the code already creates the folders with.
- Once `aphelion-<uid>` is the user's own with mode 0700, nobody else can create, rename or replace anything inside it. The temp directory is sticky, so nobody else can rename or remove `aphelion-<uid>` itself. The user's own programs and root still can, for example a clean-up of the temp directory, and another user can then create it again (issue #94). So the daemon opens the hook log directory once, right after the check, and reads and writes hook logs only through that open directory, never through its path again. Before each use it checks that the open directory is still the user's with no access for group or others. A directory deleted while the daemon runs is then not written to, because no file can be created in it, and whatever takes its place is never used. Hooks are lost until the daemon restarts, which checks the folders again.
- A failed check stops the daemon at start, as a taken hook address already does, instead of turning hooks off quietly.

### Consequences

- Good, because a folder made by another user, a link, or a folder open to others is never written through.
- Good, because hooks keep working without `XDG_RUNTIME_DIR`.
- Bad, because another local user who creates `<tmp>/aphelion-<uid>` first can stop the daemon from starting until the folder is removed or `XDG_RUNTIME_DIR` is set. `docs/daemon.md` says what to do. The same holds for other programs that check their temp folders, such as tmux.
- Bad, because it adds a start-up check of a few folders.

### Confirmation

- Tests for the scenarios of the daemon requirement "Hook log directory is private to the user": a folder owned by another user (where the test can arrange it), a folder open to others holding a planted link whose target stays unchanged, a folder that is a link, and a first start.
- A `cmd/aphelion` test that the daemon exits with an error naming the folder.
- Tests for the scenarios "Folder replaced while the daemon runs" and "Folder opened to others while the daemon runs" (issue #94).

## Pros and cons of the options

### Check the folders before use

- Good, because it closes the attack and keeps hooks everywhere.
- Bad, because another user can block the start (see Consequences).

### No temp fallback

- Good, because it is the least code: the fallback is deleted.
- Good, because it matches the hub, which is off without `XDG_RUNTIME_DIR` (ADR 0017).
- Bad, because sessions on such machines, for example under `cron` or in a container without a login session, lose `waiting: question`, which only hooks report (ADR 0008).

### A folder in the home directory

- Good, because nobody else can write in the user's home.
- Bad, because the log is never pruned, so it would grow across reboots, where the runtime and temp directories are cleared.

### A random folder per start

- Good, because nobody can predict the name.
- Bad, because a restarted daemon cannot find its old log, so open facts are lost (ADR 0014).
- Bad, because Claude Code's hooks post to a fixed URL, so the receiver cannot tell the daemon's future self where the log went.

## More information

- Issue #45, item 1, and the owner's comment of 2026-12-25 (checked 2026-12-25).
- Code on main at c04e9e6: `internal/adapter/claudecode/hooklog.go`, `DefaultHookDir` and `appendHookRecord`.
- XDG Base Directory specification, `$XDG_RUNTIME_DIR`: https://specifications.freedesktop.org/basedir-spec/latest/ (mode 0700, owned by the user).
- Change folder: `openspec/changes/archive/2026-12-25-45-pin-hook-port/design.md`, D1.
- Issue #94, item 1, from the review of pull request #86 (checked 2026-12-26).
