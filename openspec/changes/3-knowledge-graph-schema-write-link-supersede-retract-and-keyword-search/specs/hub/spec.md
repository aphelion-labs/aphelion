## ADDED Requirements

### Requirement: Hub keeps its data in one SQLite database

The hub SHALL keep the data that must outlive the daemon in one SQLite database file, the same file for every feature that stores data (ADR 0006, ADR 0018). The daemon SHALL open it only while the hub is on (requirement "Only the user's own account can reach the hub").

#### Scenario: Data survives a restart

- **WHEN** a client writes a note, and the daemon stops and starts again
- **THEN** a client can get the same note from the hub

#### Scenario: Hub off

- **WHEN** the daemon starts without `XDG_RUNTIME_DIR`
- **THEN** it creates and opens no database file

### Requirement: The database is in the user's data directory

The database file SHALL be `$XDG_DATA_HOME/aphelion/hub.db`, and `~/.local/share/aphelion/hub.db` when that variable is unset, empty or not an absolute path (owner decision, issue #3, 2026-12-25; XDG Base Directory specification).

#### Scenario: First start

- **WHEN** the daemon starts with its hub on, `XDG_DATA_HOME` is unset and no database file exists
- **THEN** it creates `~/.local/share/aphelion/hub.db` and any missing parent directories, and serves knowledge calls on an empty database

#### Scenario: Another data directory

- **WHEN** the daemon starts with `XDG_DATA_HOME` set to `/data/ana`
- **THEN** the database file is `/data/ana/aphelion/hub.db`

### Requirement: Only the user's own account can read the database

The database file and SQLite's files beside it SHALL have mode 0600, and the directory `aphelion` that holds them mode 0700, so that no other account except root can read them (owner decision, issue #3, 2026-12-25; the rule of the hub's socket, ADR 0017). Clients SHALL reach the data only through the hub's socket.

#### Scenario: Private files

- **WHEN** the daemon has created the database and stored a note
- **THEN** the database file and its WAL and shared-memory files have mode 0600, and their directory has mode 0700

#### Scenario: Directory open to others

- **WHEN** the directory `aphelion` already exists with mode 0755 and the daemon starts
- **THEN** its mode is 0700 before the database is opened

### Requirement: The database schema changes by numbered migrations

The hub SHALL bring the database to the schema its version expects before it serves the first call that needs it, by applying numbered migrations in order (owner decision, issue #3, 2026-12-25). A migration SHALL be applied completely or not at all, and SHALL keep the data that is there.

#### Scenario: Older database

- **WHEN** the daemon starts on a database created at an earlier schema version
- **THEN** it applies each missing migration once, in order, keeps every existing row, and then serves knowledge calls

#### Scenario: A migration fails

- **WHEN** a migration fails part way through
- **THEN** the database is left at the schema version it had before that migration, and knowledge is off

### Requirement: A database that cannot be used turns only knowledge off

The daemon SHALL start and keep running, and SHALL serve the sessions as always, when the database cannot be used: it cannot be opened or created, is damaged, is not a database, was written by a newer aphelion, or a migration failed. Only the calls that need the database are off, until the daemon starts again. The daemon SHALL NOT change the data in such a file, and SHALL NOT move or delete it (owner decision, issue #3, 2026-12-25).

#### Scenario: Damaged database

- **WHEN** the daemon starts on a database file with overwritten pages, or on a text file under that name
- **THEN** it starts with knowledge off, `GET /sessions` answers as usual, and the file is unchanged

#### Scenario: Newer database

- **WHEN** the daemon starts on a database that a newer aphelion wrote
- **THEN** it starts with knowledge off, `GET /sessions` answers as usual, and the file keeps its schema version and every row

#### Scenario: Damage found later

- **WHEN** the daemon runs and SQLite reports during a call that the file is damaged
- **THEN** that call and every later call that needs the database are refused, and the sessions are still served

#### Scenario: Directory that cannot be written

- **WHEN** the daemon starts and the user may not write to the place of the database
- **THEN** it starts with knowledge off

### Requirement: A strong message says that knowledge is off

While knowledge is off, the daemon SHALL say so on standard error when it starts, and SHALL refuse every call that needs the database with status 503. Both messages SHALL say in plain words that knowledge is off, name the file, give the reason, and say what the user can do. The answer to a call SHALL also say that nothing was read or saved, and SHALL ask the agent to tell its user (owner decision, issue #3, 2026-12-25).

#### Scenario: Message at the start

- **WHEN** the daemon starts on a damaged database
- **THEN** standard error says that knowledge is off, names the file and the damage, and says to put back a copy or to move the file away

#### Scenario: Message on a call

- **WHEN** an agent searches and then writes while the database is one that a newer aphelion wrote
- **THEN** both calls answer 503 with an `error` that names the file, says to update aphelion or to move the file away, says that nothing was read or saved, and asks to tell the user

### Requirement: Every folder belongs to one project

The hub SHALL give every folder that a call names exactly one project (ADR 0033; owner decision, issue #3, 2026-12-25). A folder in a git repository belongs to the project of that repository, whatever subfolder or worktree it is. A folder without git counts as a repository of its own; "repository" in this spec includes such a folder.

#### Scenario: Subfolder and worktree

- **WHEN** one agent writes a note in a repository's subfolder and another agent searches in a worktree of the same repository
- **THEN** both are in the same project and the search finds the note

#### Scenario: Folder without git

- **WHEN** an agent writes a note in a folder that is not in a git repository
- **THEN** the note is stored, and an agent in the same folder finds it

### Requirement: A repository is a project of its own until it joins one

A repository that nobody has put into a project SHALL be a project of its own, with nothing to set up. That project's name SHALL be the full path of the repository's folder, and the repository's name the name of that folder.

#### Scenario: Nothing set up

- **WHEN** agents write notes in two repositories that nobody has put into a project
- **THEN** each repository is a project of its own, and a search in one does not find the note of the other

### Requirement: A repository is known by where it is

The hub SHALL recognise a repository by the place of its main working folder on this machine, with symbolic links resolved. It SHALL recognise a folder without git by its own place, and SHALL NOT count the folders below it as part of it. It SHALL need no remote address and no git host.

#### Scenario: Below a folder without git

- **WHEN** an agent has written a note in the home folder, which has no git, and another agent searches in a folder below it
- **THEN** the second folder is a project of its own and the answer does not hold the note

#### Scenario: Repository without a remote

- **WHEN** an agent works in a git repository that has no remote
- **THEN** its notes are stored and found as in any other repository

#### Scenario: Two copies of one repository

- **WHEN** a repository is cloned twice on the machine and nobody has put the copies into one project
- **THEN** each copy is a project of its own

### Requirement: A folder cannot claim to belong to another repository

The hub SHALL count a folder as part of a repository only if the folder lies inside a working folder that the repository itself lists. What a file inside the folder says SHALL NOT be enough, because a downloaded folder could otherwise read the knowledge of another repository.

#### Scenario: Folder that points at another repository

- **WHEN** a downloaded folder holds a file `.git` that points to the git directory of the repository `shop-api`, and an agent in that folder searches
- **THEN** the folder is a project of its own and the answer holds nothing of `shop-api`

#### Scenario: Configuration that names another folder

- **WHEN** a downloaded git repository sets `core.worktree` to the folder of `shop-api`, and an agent in it searches
- **THEN** the folder is a project of its own and the answer holds nothing of `shop-api`

### Requirement: One command puts a repository into a project

`aphelion project join <project>`, run in a repository, SHALL put that repository and the notes written in it into the project with that name, and SHALL create the project when there is none (owner decision, issue #3, 2026-12-25). It SHALL print whether it created or joined the project, and the project's repositories with their folders. A value that holds a `/` SHALL be read as a folder and mean the project of that folder.

#### Scenario: Frontend and backend

- **WHEN** the user runs `aphelion project join shop` in `shop-web` and then in `shop-api`
- **THEN** the first command says that it created the project `shop`, and the second that `shop` now holds `shop-web` and `shop-api`
- **AND** an agent in `shop-web` finds a note that an agent wrote in `shop-api` before the command ran

#### Scenario: Unknown folder

- **WHEN** the user runs `aphelion project join /home/ana/shpo` and the hub knows no such folder
- **THEN** the command fails, says so and changes nothing

#### Scenario: No daemon

- **WHEN** the user runs `aphelion project join shop` and no daemon is running
- **THEN** the command fails and says that `aphelion daemon` has to run

### Requirement: A repository's name is unique in its project

When the name of a repository is taken in the project, `join` SHALL change nothing and SHALL explain `--as <name>`: a new name for a different repository, or the taken name for another copy of the same one, such as a second clone or a folder that was moved. Links written in copies of one repository SHALL lead to the same things.

#### Scenario: Name already taken

- **WHEN** the project `shop` holds a repository `app` and the user runs `aphelion project join shop` in a different folder that is also called `app`
- **THEN** the command fails, changes nothing, and names `--as` with both of its uses

#### Scenario: Moved folder

- **WHEN** the repository `shop-api` was moved to another folder and the user runs `aphelion project join shop --as shop-api` there
- **THEN** agents in the new folder find the notes written in the old one, and a new note about `src/main.go` links to the thing that the old notes link to

### Requirement: A repository can leave its project

`aphelion project leave` SHALL make the repository a project of its own again, together with the notes written in it, so that a wrong join can be undone. Neither `join` nor `leave` SHALL change the text, labels, tags, links or history of a note.

#### Scenario: Leaving

- **WHEN** the user runs `aphelion project leave` in `shop-api`
- **THEN** a search in `shop-web` no longer finds the notes written in `shop-api`, and a search in `shop-api` still does

### Requirement: Only the hub knows which repositories form a project

The hub SHALL keep the grouping of repositories in its database. aphelion SHALL NOT write it to a file in a repository and SHALL NOT read it from one, because a downloaded repository could otherwise claim to belong to a project and read its knowledge (owner decision, issue #3, 2026-12-25).

#### Scenario: Nothing written to the repository

- **WHEN** the user has run `aphelion project join shop` in a repository
- **THEN** no file in the repository or in its git directory was added or changed

## MODIFIED Requirements

### Requirement: Hub keeps its state in memory only

The hub SHALL keep session state in memory and SHALL write none of it to disk (ADR 0018). Owner decision, issue #2, 2026-12-24: state stays in memory, and SQLite arrives with the first feature that must keep data. That feature is the knowledge base (issue #3); its database holds no session state (requirement "Hub keeps its data in one SQLite database").

#### Scenario: Daemon restarts

- **WHEN** the daemon listed sessions A and B, stops, and starts again when only B is left
- **THEN** the hub serves B and does not serve A

#### Scenario: Nothing on disk

- **WHEN** the daemon has run with its hub
- **THEN** the only files it wrote are the hub's socket, the hook log, and the hub's database with SQLite's files beside it
- **AND** the database holds no session state
