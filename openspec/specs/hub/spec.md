# hub Specification

## Purpose
The hub serves the current state of agent sessions to aphelion's clients: the TUI, the MCP server and the status line. It runs inside the daemon and serves the sessions of that machine (ADR 0009).

## Requirements

### Requirement: Hub runs inside the daemon with no network

The hub SHALL run inside the `aphelion daemon` process with nothing to configure, and SHALL listen on no network socket (Blueprint, "Deployment scenarios": on one machine, "Hub embedded in the daemon, no network, no tokens"). Its only outgoing network connections SHALL be the read-only GitHub requests of capability `tickets`, which it sends only while a client asks for tickets (owner decision, issue #8, 2026-12-25).

#### Scenario: Nothing to set up

- **WHEN** `aphelion daemon` starts with no hub setting while two sessions are live
- **THEN** a local client can fetch both sessions from the hub

#### Scenario: No network listener

- **WHEN** the daemon runs with its hub
- **THEN** the only network address the process listens on is its hook address

#### Scenario: Outgoing requests

- **WHEN** a client asks for tickets while a session runs in a repository on GitHub
- **THEN** every outgoing request the hub sends goes to the GitHub API and is a `GET`

#### Scenario: No client asks for tickets

- **WHEN** the daemon runs with its hub and clients ask only for sessions
- **THEN** the hub sends no outgoing request

#### Scenario: No GitHub

- **WHEN** no session runs in a repository on GitHub, or there is no GitHub credential
- **THEN** the hub serves sessions as before

### Requirement: Only the user's own account can reach the hub

The hub SHALL listen on a Unix socket at `$XDG_RUNTIME_DIR/aphelion/hub.sock`. The socket SHALL have mode 0600 and its directory mode 0700, so that no other account except root can connect (draft ADR 0017; owner decision, issue #2, 2026-12-24).

When `XDG_RUNTIME_DIR` is not set, the daemon SHALL log that the hub is off, SHALL open no socket elsewhere, and SHALL keep writing the feed to stdout (owner decision, issue #2, 2026-12-24).

#### Scenario: Private socket

- **WHEN** the daemon has opened the hub's socket
- **THEN** the socket's mode is 0600 and its directory's mode is 0700

#### Scenario: Socket file left behind

- **WHEN** a killed daemon left its socket file and a new daemon starts
- **THEN** the new daemon replaces the file and local clients can connect

#### Scenario: No runtime directory

- **WHEN** the daemon starts without `XDG_RUNTIME_DIR`
- **THEN** it logs that the hub is off and opens no hub socket
- **AND** it writes the feed to stdout as usual

### Requirement: Hub holds what the daemon lists now

For every session the daemon lists, the hub SHALL hold the last feed event the daemon wrote for it, and SHALL hold nothing for a session the daemon no longer lists. An exited session therefore stays as long as the daemon lists it (daemon requirement "Exited sessions stay listed for a retention window"), and the hub has no time limit of its own. The hub SHALL NOT change, infer or time out a status (ADR 0008).

#### Scenario: Status change

- **WHEN** the daemon writes an `updated` event that moves a session from `working` to `idle`
- **THEN** the hub serves that session as `idle`

#### Scenario: Exited session

- **WHEN** a session exits
- **THEN** the hub serves it as `exited` while the daemon still lists it
- **AND** no longer serves it once the daemon stops listing it

### Requirement: Hub keeps its state in memory only

The hub SHALL keep session state in memory and SHALL write none of it to disk (ADR 0018). Owner decision, issue #2, 2026-12-24: state stays in memory, and SQLite arrives with the first feature that must keep data. That feature is projects (issue #98), the ground for the knowledge base; its database holds no session state (requirement "Hub keeps its data in one SQLite database").

#### Scenario: Daemon restarts

- **WHEN** the daemon listed sessions A and B, stops, and starts again when only B is left
- **THEN** the hub serves B and does not serve A

#### Scenario: Nothing on disk

- **WHEN** the daemon has run with its hub
- **THEN** the only files it wrote are the hub's socket, the hook log, and the hub's database with SQLite's files beside it
- **AND** the database holds no session state

### Requirement: Sessions are served as unchanged feed events

The hub SHALL serve each session as the `aphelion.session.v0` event the daemon wrote for it, with every field and value unchanged (ADR 0009). It SHALL NOT read or change anything under `raw`, and no hub package SHALL import an adapter package (ADR 0013). Owner decision, issue #2, 2026-12-24: every field of the feed is served unchanged on the same machine.

#### Scenario: Golden fixtures

- **WHEN** the hub holds the events of a file in `testdata/feed/claude-code/`
- **THEN** a fetch returns those events with the same fields and values

#### Scenario: Unknown raw content

- **WHEN** an event's `raw` holds keys and nesting the hub has never seen
- **THEN** the hub serves the same `raw`

#### Scenario: Import boundary

- **WHEN** the import-boundary test reads the hub's Go files
- **THEN** none of them imports a package under `internal/adapter/`

### Requirement: Clients can fetch every session

The hub SHALL answer `GET /sessions` with one JSON object whose `sessions` list holds every session it has. A client that asks before the daemon's first snapshot SHALL get its answer after that snapshot, so that an empty list always means that there are no sessions.

#### Scenario: Fetch

- **WHEN** the daemon lists three sessions and a client fetches
- **THEN** the answer's `sessions` holds three events, one per session

#### Scenario: No sessions

- **WHEN** the daemon has taken a snapshot and lists no session
- **THEN** the answer's `sessions` is an empty list

#### Scenario: Before the first snapshot

- **WHEN** a client fetches before the daemon has taken its first snapshot
- **THEN** the answer arrives after that snapshot and holds the sessions it found

### Requirement: Clients can follow changes

The hub SHALL answer `GET /sessions/watch` with a response that stays open and carries one JSON object per line, in the same form as a fetch. The first line SHALL be the current list. After every change the hub SHALL send the full list again, and SHALL send nothing while nothing changes (draft ADR 0017). Owner decision, issue #2, 2026-12-24: the full list after every change, over plain HTTP.

#### Scenario: A change

- **WHEN** a client is following and a session goes from `working` to `waiting: question`
- **THEN** the client receives a new line whose list shows that session as `waiting: question`

#### Scenario: A session leaves the list

- **WHEN** a client is following and the daemon stops listing an exited session
- **THEN** the client receives a new line whose list no longer holds that session

#### Scenario: A change while connecting

- **WHEN** a session changes while a client is connecting
- **THEN** the client's newest line shows the change

### Requirement: A slow client gets the newest list

A following client that reads slowly SHALL get the newest list next and skip the ones in between, and SHALL NOT delay the daemon or another client (draft ADR 0017). The hub keeps no queue for a client, so there is no limit to choose.

#### Scenario: Slow client

- **WHEN** a following client stops reading while the list changes many times, then reads again
- **THEN** the last line it reads is the newest list
- **AND** the daemon and the other clients never waited for it

### Requirement: Hub keeps its data in one SQLite database

The hub SHALL keep the data that must outlive the daemon in one SQLite database file, the same file for every feature that stores data (ADR 0006, ADR 0018). The daemon SHALL open it only while the hub is on (requirement "Only the user's own account can reach the hub").

#### Scenario: Data survives a restart

- **WHEN** the user puts a repository into a project, and the daemon stops and starts again
- **THEN** the repository is still in that project

#### Scenario: Hub off

- **WHEN** the daemon starts without `XDG_RUNTIME_DIR`
- **THEN** it creates and opens no database file

### Requirement: The database is in the user's data directory

The database file SHALL be `$XDG_DATA_HOME/aphelion/hub.db`, and `~/.local/share/aphelion/hub.db` when that variable is unset, empty or not an absolute path (owner decision, issue #3, 2026-12-25; XDG Base Directory specification).

#### Scenario: First start

- **WHEN** the daemon starts with its hub on, `XDG_DATA_HOME` is unset and no database file exists
- **THEN** it creates `~/.local/share/aphelion/hub.db` and any missing parent directories, and serves the calls that need the database on an empty one

#### Scenario: Another data directory

- **WHEN** the daemon starts with `XDG_DATA_HOME` set to `/data/ana`
- **THEN** the database file is `/data/ana/aphelion/hub.db`

### Requirement: Only the user's own account can read the database

The database file and SQLite's files beside it SHALL have mode 0600, and the directory `aphelion` that holds them mode 0700, so that no other account except root can read them (owner decision, issue #3, 2026-12-25; the rule of the hub's socket, ADR 0017). Clients SHALL reach the data only through the hub's socket.

#### Scenario: Private files

- **WHEN** the daemon has created the database and stored that a repository joined a project
- **THEN** the database file and its WAL and shared-memory files have mode 0600, and their directory has mode 0700

#### Scenario: Directory open to others

- **WHEN** the directory `aphelion` already exists with mode 0755 and the daemon starts
- **THEN** its mode is 0700 before the database is opened

### Requirement: The database schema changes by numbered migrations

The hub SHALL bring the database to the schema its version expects before it serves the first call that needs it, by applying numbered migrations in order (owner decision, issue #3, 2026-12-25). A migration SHALL be applied completely or not at all, and SHALL keep the data that is there.

#### Scenario: Older database

- **WHEN** the daemon starts on a database created at an earlier schema version
- **THEN** it applies each missing migration once, in order, keeps every existing row, and then serves the calls that need the database

#### Scenario: A migration fails

- **WHEN** a migration fails part way through
- **THEN** the database is left at the schema version it had before that migration, and the calls that need it are off
- **AND** `GET /sessions` answers as usual, and standard error names the file and says that its update failed

### Requirement: A database that cannot be used turns off only what needs it

The daemon SHALL start and keep running, and SHALL serve the sessions as always, when the database cannot be used: it cannot be opened or created, is damaged, is not a database, was written by a newer aphelion, or a migration failed. Only the calls that need the database are off, until the daemon starts again. The daemon SHALL NOT change the data in such a file, and SHALL NOT move or delete it (owner decision, issue #3, 2026-12-25).

#### Scenario: Damaged database

- **WHEN** the daemon starts on a database file with overwritten pages, or on a text file under that name
- **THEN** it starts with the calls that need the database off, `GET /sessions` answers as usual, and the file is unchanged

#### Scenario: Newer database

- **WHEN** the daemon starts on a database that a newer aphelion wrote
- **THEN** it starts with the calls that need the database off, `GET /sessions` answers as usual, and the file keeps its schema version and every row

#### Scenario: Damage found later

- **WHEN** the daemon runs and SQLite reports during a call that the file is damaged
- **THEN** that call and every later call that needs the database are refused, and the sessions are still served

#### Scenario: Directory that cannot be written

- **WHEN** the daemon starts and the user may not write to the place of the database
- **THEN** it starts with the calls that need the database off

### Requirement: A strong message says what is off

While the database cannot be used, the daemon SHALL say so on standard error when it starts, and SHALL refuse every call that needs the database with status 503. Both messages SHALL say in plain words what is off, name the file, give the reason, and say what the user can do. The answer to a call SHALL also say that nothing was read or saved, and SHALL ask the agent to tell its user (owner decision, issue #3, 2026-12-25).

#### Scenario: Message at the start

- **WHEN** the daemon starts on a damaged database
- **THEN** standard error says that repositories can neither join nor leave a project, names the file and the damage, and says to put back a copy or to move the file away

#### Scenario: Message on a call

- **WHEN** `aphelion project join shop` and then `aphelion project leave` are run while the database is one that a newer aphelion wrote
- **THEN** both calls answer 503 with an `error` that names the file, says to update aphelion or to move the file away, says that nothing was read or saved, and asks to tell the user
- **AND** both commands fail and print that `error`

### Requirement: Every folder belongs to one project

The hub SHALL give every folder that a call names exactly one project (ADR 0033; owner decision, issue #3, 2026-12-25). A folder in a git repository belongs to the project of that repository, whatever subfolder or worktree it is. The one exception is a worktree of a repository with a separate git directory, because git does not record the main folder there. A folder without git counts as a repository of its own; "repository" in this spec includes such a folder.

#### Scenario: Subfolder and worktree

- **WHEN** the user runs `aphelion project join shop` in a subfolder of a repository and then `aphelion project leave` in a worktree of the same repository
- **THEN** the first command puts the whole repository into `shop`, and the second takes it out again

#### Scenario: Folder without git

- **WHEN** the user runs `aphelion project join thesis` in a folder that is not in a git repository
- **THEN** the project `thesis` holds that folder, and `aphelion project leave` there takes it out again

#### Scenario: Separate git directory

- **WHEN** the user runs `aphelion project join shop` in a repository that was made with `git init --separate-git-dir`, and a call names a worktree of it
- **THEN** the worktree is not in `shop`, and all worktrees of that git directory are in one project

### Requirement: A repository is a project of its own until it joins one

A repository that nobody has put into a project SHALL be a project of its own, with nothing to set up. That project's name SHALL be the full path of the repository's folder, and the repository's name the name of that folder. No other repository can join it, because a name that `join` takes holds no `/`.

#### Scenario: Nothing set up

- **WHEN** calls name a folder in each of two repositories that nobody has put into a project
- **THEN** each repository is a project of its own, named by the full path of its folder

### Requirement: A repository is known by where it is

The hub SHALL recognise a repository by the place of its main working folder on this machine, with symbolic links resolved. It SHALL recognise a folder without git by its own place, and SHALL NOT count the folders below it as part of it. It SHALL need no remote address and no git host.

#### Scenario: Below a folder without git

- **WHEN** the user has put the home folder, which has no git, into a project, and a call names a folder below it
- **THEN** the second folder is a project of its own

#### Scenario: Repository without a remote

- **WHEN** the user runs `aphelion project join shop` in a git repository that has no remote
- **THEN** the project `shop` holds it as any other repository

#### Scenario: Two copies of one repository

- **WHEN** a repository is cloned twice on the machine and nobody has put the copies into one project
- **THEN** each copy is a project of its own

### Requirement: A folder cannot claim to belong to another repository

The hub SHALL count a folder as part of a repository only if the folder lies inside a working folder that the repository itself lists. What a file inside the folder says SHALL NOT be enough, because a downloaded folder could otherwise get into the project of another repository and read what is kept for it.

#### Scenario: Folder that points at another repository

- **WHEN** a downloaded folder holds a file `.git` that points to the git directory of the repository `shop-api`, which is in the project `shop`, and a call names that folder
- **THEN** the folder is a project of its own and no part of `shop`

#### Scenario: Configuration that names another folder

- **WHEN** a downloaded git repository sets `core.worktree` to the folder of `shop-api`, which is in the project `shop`, and a call names the downloaded folder
- **THEN** the folder is a project of its own and no part of `shop`

### Requirement: One command puts a repository into a project

`aphelion project join <project>`, run in a repository, SHALL put that repository into the project with that name, and SHALL create the project when there is none (owner decision, issue #3, 2026-12-25). It SHALL print whether it created or joined the project, and the project's repositories with their folders.

#### Scenario: Frontend and backend

- **WHEN** the user runs `aphelion project join shop` in `shop-web` and then in `shop-api`
- **THEN** the first command says that it created the project `shop`, and the second that `shop` now holds `shop-web` and `shop-api`

#### Scenario: No daemon

- **WHEN** the user runs `aphelion project join shop` and no daemon is running
- **THEN** the command fails and says that `aphelion daemon` has to run

### Requirement: A project is only a name

The command and the hub SHALL refuse a project whose name is empty, is `.` or `..`, or holds a `/`, and SHALL show the right form. Otherwise a link in a downloaded folder, or a slip such as `join ..`, could decide which repositories share a project.

#### Scenario: A folder instead of a name

- **WHEN** the user runs `aphelion project join ../shop-web`
- **THEN** the command fails, shows the right form and changes nothing

### Requirement: A repository's name is unique in its project

When the name of a repository is taken in the project, `join` SHALL change nothing and SHALL explain `--as <name>`: a new name for a different repository, or the taken name for another copy of the same one, such as a second clone or a folder that was moved.

#### Scenario: Name already taken

- **WHEN** the project `shop` holds a repository `app` and the user runs `aphelion project join shop` in a different folder that is also called `app`
- **THEN** the command fails, changes nothing, and names `--as` with both of its uses

#### Scenario: Moved folder

- **WHEN** the repository `shop-api` was moved to another folder and the user runs `aphelion project join shop --as shop-api` there
- **THEN** the project `shop` holds the new folder and the old one as copies of `shop-api`

### Requirement: A repository can leave its project

`aphelion project leave` SHALL make the repository a project of its own again, so that a wrong join can be undone.

#### Scenario: Leaving

- **WHEN** `shop-web` and `shop-api` are in the project `shop` and the user runs `aphelion project leave` in `shop-api`
- **THEN** `shop` holds only `shop-web`, and `shop-api` is a project of its own

### Requirement: Only the hub knows which repositories form a project

The hub SHALL keep the grouping of repositories in its database. aphelion SHALL NOT write it to a file in a repository and SHALL NOT read it from one, because a downloaded repository could otherwise claim to belong to a project and read what is kept for it (owner decision, issue #3, 2026-12-25).

#### Scenario: Nothing written to the repository

- **WHEN** the user has run `aphelion project join shop` in a repository
- **THEN** no file in the repository or in its git directory was added or changed

### Requirement: Reading never waits for writing

A call that only reads the hub's database SHALL NOT wait for a call that writes to it, however long that one takes, and SHALL see everything that was written before it began and nothing that is written while it runs (draft ADR 0028). A call that writes SHALL hold up other writes only while it stores what belongs together; what it reads from the disk and looks up for its answer SHALL be done before.

#### Scenario: Search during a write

- **WHEN** a write is going on in one project and a client searches in another one, or in the same one
- **THEN** the search answers before the write ends, and finds what was written before that write

#### Scenario: Read after a write

- **WHEN** a client has the answer to a write and then reads
- **THEN** the read sees what was written

#### Scenario: Write that is refused

- **WHEN** a write is going on, and a client writes a note with a link to a node that does not exist
- **THEN** the hub answers 404 before the first write ends

### Requirement: Requests are limited in size

The hub SHALL answer a request whose body is larger than 10 MB, 10,485,760 bytes, with 413 and an `error` that names the limit, and SHALL store nothing. It is the limit that the owner chose for hook bodies (issue #45, 2026-12-24; daemon requirement "Hook bodies are limited in size"), for the same reason: it protects the daemon's memory, also from an agent in a downloaded folder, which runs as the user and can reach the socket.

#### Scenario: Body over the limit

- **WHEN** a client sends a write, or a request to join a project, of more than 10,485,760 bytes
- **THEN** the hub answers 413 with an `error` that names the limit, and nothing is stored or changed

#### Scenario: Body at the limit

- **WHEN** a client writes a note with a request of exactly 10,485,760 bytes
- **THEN** the note is stored

### Requirement: Clients can fetch the sessions of one project

The hub SHALL answer `GET /sessions?folder=<absolute path>` with the sessions whose `cwd` is in the same project as that folder (requirement "Every folder belongs to one project"; draft ADR 0049), in the same form as a fetch of every session. A `folder` that cannot be used SHALL be answered with 400 and an `error`, as by the knowledge calls; a session whose `cwd` cannot be used SHALL be left out. Without `folder` the answer SHALL hold every session, as before.

#### Scenario: Two repositories of one project

- **WHEN** `shop-web` and `shop-api` are in the project `shop`, the hub lists a session in each and one in `/home/ana/notes`, and a client fetches with the folder of `shop-web`
- **THEN** the answer's `sessions` holds the two sessions of `shop`

#### Scenario: Subfolder and worktree

- **WHEN** a session works in a worktree of `shop-api` and a client fetches with a subfolder of `shop-api`'s main folder
- **THEN** the answer holds that session

#### Scenario: Downloaded folder

- **WHEN** a client fetches with a downloaded folder that is a project of its own and holds a `.git` file pointing to the git directory of `shop-api`
- **THEN** the answer holds only sessions of the downloaded folder

#### Scenario: Folder without git

- **WHEN** a session works in `/home/ana/notes`, which has no git, and a client fetches with that folder
- **THEN** the answer holds that session

#### Scenario: Session in a deleted folder

- **WHEN** the hub lists a session in `shop-api` and an ended one whose folder was deleted, and a client fetches with the folder of `shop-api`
- **THEN** the answer holds the session in `shop-api` and not the other, and is no error

#### Scenario: Folder that cannot be used

- **WHEN** a client fetches with a relative path
- **THEN** the hub answers 400 with an `error` that says so

#### Scenario: Without folder

- **WHEN** a client fetches without `folder`
- **THEN** the answer holds every session, as before
