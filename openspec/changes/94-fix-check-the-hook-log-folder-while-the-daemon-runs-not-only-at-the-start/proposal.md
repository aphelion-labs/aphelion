Issue: #94

# Proposal

## Why

Two leftovers of the hook log from the review of #86 (issue #94).

1. The daemon checks its hook log folders only when it starts (draft ADR 0026). Without `XDG_RUNTIME_DIR` they are in the shared temporary folder. Something running as the user or as root, such as a clean-up of the temporary folder, can delete them while the daemon runs. Another user can then create them again with a symbolic link inside, and the daemon followed the link when it wrote, because it opened each hook log by its path.
2. An exited session whose project folder cannot be read for a moment dropped off the list, and was reported as `ended` a second time when the folder could be read again within the retention window. The living spec says such a folder hides its own sessions, so the spec allows the second report; the owner asked for it to be fixed (issue #94, 2026-12-26).

## What Changes

- The daemon opens the hook log folder once, right after the start check, and reads and writes hook logs only through that open folder, never through its path again. A folder deleted while the daemon runs is not written to, since no file can be created in it, and whatever takes its place is neither written to nor read from. Hooks are lost until the daemon restarts, and the restart checks the folders again.
- Before each write and each snapshot the daemon checks again that the open folder is the user's with no access for group or others. A hook is then refused with a server error, and a snapshot fails and is skipped, as when the registry cannot be read.
- A project folder that cannot be read keeps listing the exited sessions it listed at the last snapshot, from their transcripts as last read, until their retention window passes. A session that ended is then reported as ended once.
- Draft ADR 0026, still proposed, no longer claims that the check at start stays true while the daemon runs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `daemon`: the new requirement "Hook logs go only through the folder that was checked" says the folder is opened once and checked before each use, with the scenario "Folder replaced while the daemon runs"; the new requirement "An unreadable project folder keeps its sessions" has the scenario "Project folder unreadable for a moment"; "Read errors do not end a session" no longer says that such a folder hides its sessions.

## Impact

- Code: `internal/adapter/claudecode` (`hooklog.go`, `hookhandler.go`, `source.go`) and `cmd/aphelion/main.go`, which passes the open folder to the adapter.
- Docs: `docs/decisions/0026-hook-log-directory-is-checked-before-use.md` (still proposed).
- No new constant, timeout or size; the retention window is the existing one (owner decision 2, issue #1).
- Dependencies: none. `os.Root` is in the Go standard library since Go 1.24.
