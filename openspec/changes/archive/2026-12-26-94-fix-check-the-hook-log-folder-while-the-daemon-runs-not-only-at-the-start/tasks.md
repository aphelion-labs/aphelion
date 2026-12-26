# Tasks

## 1. Hook log folder while the daemon runs

- [x] 1.1 `PrepareHookDir` checks the folders and returns the hook log folder opened as an `os.Root`; the hook receiver and the snapshot read and write only through it. Verify: `TestHookDirReplacedWhileRunning` deletes the folders after the start, makes them again open to others with a link named after a session, and shows that the hook is refused, the link's target is unchanged and the record it holds is not read (acceptance criterion 1); it fails when the write goes through the path.
- [x] 1.2 Check the open folder before each write and each snapshot. Verify: `TestHookDirOpenedWhileRunning`: a folder opened to others while the daemon runs refuses the hook and fails the snapshot with an error naming it.

## 2. A session ends once

- [x] 2.1 An unreadable project folder keeps listing the exited sessions it listed at the last snapshot until their window passes. Verify: `TestSnapshotReadErrorIsNoExit` case "project of an exited session" writes no event while the folder is unreadable or after (acceptance criterion 2), and `TestSnapshotUnreadableProjectKeepsExited` shows the session stays listed with its facts and drops after the window; both fail without the change.

## 3. Documentation

- [x] 3.1 Correct draft ADR 0026, keeping its status `proposed`. Verify: it no longer says the check at start stays true while the daemon runs.

## 4. Integration

- [x] 4.1 Run `make check`. Verify: it exits 0.

## Workflow follow-up

- Archive the change with `openspec archive` inside this pull request (ADR 0004).
