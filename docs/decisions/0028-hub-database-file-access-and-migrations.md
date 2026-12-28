---
title: "The hub's database: one private SQLite file, changed by numbered migrations; one that cannot be used turns off only what needs it"
status: accepted
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #3, 2026-12-25
---

# 0028 The hub's database: one private SQLite file, changed by numbered migrations; one that cannot be used turns off only what needs it

## Context and problem statement

ADR 0006 gives the hub one SQLite database through `modernc.org/sqlite`, and ADR 0018 says it arrives with the first feature that must keep data. That feature is projects, issue #98, the ground for the knowledge base, issue #3. Where does the file live, who can read it, how does its schema grow, and what does the daemon do when it cannot use the file?

## Decision drivers

- The hub runs inside the daemon on one machine and serves every folder and repository there (ADR 0017).
- The database holds paths, and with the knowledge base also commands and decisions; only the user's own account reads session state today (ADR 0017).
- Later features add tables without a redesign, and without a new dependency (ADR 0002).
- The list of sessions needs no database (ADR 0018) and should not suffer from a broken one.
- A user must notice that something is off. An agent that silently finds nothing believes that there is nothing.

## Considered options

Location:

1. `$XDG_DATA_HOME/aphelion/hub.db`, `~/.local/share/aphelion/hub.db` when the variable is unset.
2. `$XDG_STATE_HOME/aphelion/hub.db`, `~/.local/state/aphelion/hub.db` when unset.
3. A file inside each repository.
4. No default; a required flag.

Access:

1. The user's own account only: directory 0700, file 0600, and only the hub opens the file.
2. The umask's defaults.
3. Readable by a group.

Schema changes:

1. Numbered SQL migrations embedded in the binary and tracked by `PRAGMA user_version`.
2. A migration library such as `pressly/goose` or `golang-migrate`.
3. `CREATE … IF NOT EXISTS` only, as PoC 03.

A database that cannot be used (damaged, not a database, written by a newer aphelion, failed migration, no access):

1. The daemon refuses to start and names the file.
2. The daemon runs, only what needs the database is off, and a strong message says so at the start and on every call that needs it.
3. The daemon moves the file aside and starts an empty one.

## Decision outcome

Location 1, access 1, migrations 1 and unusable database 2 (owner, issue #3, 2026-12-25).

- The XDG Base Directory specification names `$XDG_DATA_HOME` for user data files and `$XDG_STATE_HOME` for state that is "not important or portable enough" to belong there, such as logs and history. Projects and decisions are data. When `XDG_DATA_HOME` is unset or not an absolute path, the specification's own default applies, so there is nothing to configure.
- The directory has mode 0700 and the file 0600, the rule ADR 0017 set for the hub's socket. SQLite's unix VFS gives the WAL and shared-memory files the database file's mode. Clients never open the file; they use the hub's API.
- The daemon opens the database only while the hub is on. Without `XDG_RUNTIME_DIR` the hub is off and no database is written.
- Migrations are numbered SQL files embedded with `embed`. At open, each missing one is applied in order in its own transaction, and `user_version` is set to it.
- The data in a file that cannot be used is never changed, and the file is never moved or deleted. The message says in plain words what is off, names the file and the reason, and says what to do. On a call it also says that nothing was read or saved and asks the agent to tell its user. What needs the database stays off until the daemon starts again: with #98 the project commands, with #3 also the knowledge base.
- The daemon checks the file with `PRAGMA quick_check` when it opens it, and also turns off what needs it when SQLite reports damage later.
- One connection does every write, with foreign keys and the WAL journal on, so that writes need no locks of their own. Calls that only read have connections of their own, which cannot write: in WAL mode readers and the one writer do not wait for each other, and a read sees everything that was written before it began. They are opened when a call needs one, so there is no pool size to choose. Only the hub opens the file, so no other process holds a lock, and there is no busy timeout to choose. (Changed on 2026-12-26. One connection served everything at first, until a measurement: a write about 3,000 files held up every other call for 14 s, #87.)
- A write does nothing in its transaction but store what belongs together. Reading the disk and looking up what its answer needs come before it.
- `modernc.org/sqlite` and the `modernc.org/libc` version it requires are updated together; `make check` fails when they differ.

### Consequences

- Good, because there is nothing to configure, and nobody else on the machine can read the data.
- Good, because a later feature adds its tables as the next migration, with no dependency.
- Good, because one connection for writes makes them race-free without locks of their own, and no write holds up a read.
- Good, because a broken file costs the user what is stored in it and not the list of sessions.
- Bad, because the binary grows by about 6 MB (ADR 0018).
- Bad, because somebody who runs the daemon in the background learns of a broken file only when a call needs the database.
- Bad, because the check at the start reads the whole file.
- Bad, because a write still waits for the write before it. The largest one that a request can hold, 10 MB of short names, takes about a minute (design.md of change 3, D11).
- Bad, because the number of reads at the same time has no limit, and each takes memory for its connection.

### Confirmation

- Tests check the modes of the directory, the file and its WAL and shared-memory files.
- Tests migrate from an empty database and from each earlier version, and leave the version unchanged after a failed migration.
- Tests start the daemon with a damaged file, a text file and a newer database, and check the message, the answer 503, the sessions, and that the data in the file is unchanged.
- A test checks that a daemon without `XDG_RUNTIME_DIR` creates no database.
- Tests hold a write open and check that every read answers, that a read sees each write before it and none after, that the reading connections cannot write, and that closing and damage found by a read work.
- `make check` compares the libc version with the one `modernc.org/sqlite` requires.

## Pros and cons of the options

### `$XDG_DATA_HOME`

- Good, because it is what the XDG specification names for user data, with a default when unset.

### `$XDG_STATE_HOME`

- Good, because it also survives restarts.
- Bad, because the specification reserves it for data less important than the user's own.

### A file inside each repository

- Good, because the knowledge sits beside the code.
- Bad, because a project can span several repositories, a file in a worktree disappears with it, and a downloaded repository could bring its own.

### A required flag

- Bad, because it adds the hub's only setting.

### Access: umask defaults or a group

- Bad, because other accounts, or a group, could read paths, commands and decisions that the socket keeps from them.

### A migration library

- Good, because it adds down-migrations and a command line.
- Bad, because it is a dependency for what a short loop over embedded files does.

### `CREATE … IF NOT EXISTS` only

- Bad, because it cannot change a table that exists.

### Refusing to start

- Good, because nobody can overlook it.
- Bad, because the list of sessions, which needs no database, is lost too.

### Moving the file aside

- Good, because everything works again at once.
- Bad, because everything that was stored seems to be gone, and an older aphelion would do this to a file that is in perfect order.

## More information

- XDG Base Directory specification, `$XDG_DATA_HOME` and `$XDG_STATE_HOME`: https://specifications.freedesktop.org/basedir/latest/ (checked 2026-12-25).
- SQLite `PRAGMA user_version` and `quick_check`: https://www.sqlite.org/pragma.html; WAL: https://www.sqlite.org/wal.html (checked 2026-12-25).
- SQLite's unix VFS, `findCreateFileMode`, gives journal and WAL files the database file's permissions (SQLite source `os_unix.c`, checked 2026-12-25).
- Scratch test on 2026-12-25 with `modernc.org/sqlite` v1.60.1 (SQLite 3.53.4): the WAL and shared-memory files of a 0600 file have mode 0600; `quick_check` reports a file with overwritten pages; a text file fails with "file is not a database (26)".
- The earlier store record kept in issue #55, "Kept from the first proposal", proposed numbered migrations with `user_version` and the libc check.
- Change folder: `openspec/changes/archive/2026-12-26-98-hub-a-database-and-projects/design.md`, D1 and D4, owner decisions 1 to 3 and 11.
