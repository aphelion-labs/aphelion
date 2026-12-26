## MODIFIED Requirements

### Requirement: Read errors do not end a session

When the registry directory or the projects directory exists but cannot be read, the daemon SHALL log the error and skip that snapshot, so that no session is reported as ended because of it. When one process's `/proc/<pid>/stat` or one project folder exists but cannot be read, the daemon SHALL log the error and change only the sessions behind it: that session keeps the liveness it had at the last snapshot, and that folder hides only its own sessions. The sessions that folder listed at the last snapshot SHALL stay listed, from their transcripts as last read, until their retention window passes, so that a session that ended is reported as ended once (issue #94).

#### Scenario: Unreadable process

- **WHEN** a live session's `/proc/<pid>/stat` exists but cannot be read
- **THEN** the session stays listed as live and no `ended` event is written for it

#### Scenario: Unreadable process does not stop the feed

- **WHEN** one live session's `/proc/<pid>/stat` stays unreadable for many snapshots and another session's status changes
- **THEN** the daemon writes the event for the other session

#### Scenario: Unreadable process never seen live

- **WHEN** a registry entry first appears while its `/proc/<pid>/stat` exists but cannot be read
- **THEN** the session is not listed until its process can be read

#### Scenario: Project folder of another user

- **WHEN** the user has no permission to read a project folder
- **THEN** the sessions of every other folder are still reported

#### Scenario: Project folder with a lasting read error

- **WHEN** a project folder fails to read with an error other than a permission error, on every snapshot
- **THEN** the sessions of every other folder are still reported and their changes are written

#### Scenario: Project folder unreadable for a moment

- **WHEN** a session listed as `exited` has its transcript in a project folder that cannot be read for one snapshot and can be read again within the retention window
- **THEN** the session stays listed as `exited` with the same facts and no second `ended` event is written for it

### Requirement: Hook log directory is private to the user

The daemon SHALL keep hook logs only in folders that are real directories, not symbolic links, owned by the user it runs as, with no access for group or others (mode 0700, as the XDG Base Directory specification requires of `$XDG_RUNTIME_DIR`). This holds for each folder from `aphelion`, or `aphelion-<uid>` under the system temp directory, down to the hook log one. A missing folder SHALL be created so; one in any other form SHALL make the daemon refuse to start, naming it (draft ADR 0026). After that check the daemon SHALL open the hook log folder once and read and write hook logs only through it, never through its path again, and before each use SHALL check that it is still the user's with no access for group or others. A folder deleted while the daemon runs is then not written to, and whatever takes its place is neither written to nor read from (issue #94).

#### Scenario: Folder made by another user

- **WHEN** `XDG_RUNTIME_DIR` is not set and `<tmp>/aphelion-<uid>` already exists, owned by another user
- **THEN** the daemon exits with an error that names that folder
- **AND** it writes nothing into it

#### Scenario: Folder open to others with a planted link

- **WHEN** `<tmp>/aphelion-<uid>/hooks/claude-code` exists with mode 0777 and holds a symbolic link named after a session id
- **THEN** the daemon exits with an error that names that folder
- **AND** the link's target is unchanged

#### Scenario: Folder is a symbolic link

- **WHEN** `<tmp>/aphelion-<uid>` is a symbolic link to a directory the user owns
- **THEN** the daemon exits with an error that names that folder

#### Scenario: First start

- **WHEN** no hook log folder exists yet
- **THEN** the daemon creates each folder with mode 0700 and starts

#### Scenario: Folder replaced while the daemon runs

- **WHEN** the daemon runs, `<tmp>/aphelion-<uid>` is deleted, and another user creates `<tmp>/aphelion-<uid>/hooks/claude-code` again with mode 0777 and a symbolic link in it named after a session id
- **THEN** a hook for that session is answered with a server error
- **AND** the link's target is unchanged and nothing it holds is read as a hook record

#### Scenario: Folder opened to others while the daemon runs

- **WHEN** the daemon runs and the hook log folder's mode changes to 0777
- **THEN** a hook is answered with a server error and nothing is recorded
- **AND** each snapshot fails with an error that names the folder, and is skipped
