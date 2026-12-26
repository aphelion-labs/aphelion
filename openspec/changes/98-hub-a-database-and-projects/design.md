# Design

## Context

See proposal.md for why. The hub (#2) runs inside `aphelion daemon`, keeps session state in memory, and serves plain HTTP on `$XDG_RUNTIME_DIR/aphelion/hub.sock`, which only the user's own account can open (ADR 0017, ADR 0018). Without `XDG_RUNTIME_DIR` the hub is off. There is no database yet: ADR 0018 says it arrives with the first feature that must keep data, and that is this one. ADR 0006 fixes the library, `modernc.org/sqlite`, and that the hub owns the one database.

This change is the first part of what was proposed for #3. The owner split it on 2026-12-25: first the database and projects, which can be used and tested alone, then the knowledge base (#3). ADR 0033, general purpose, applies: no git, git host, ticket system or naming rule is assumed.

## Goals / Non-Goals

**Goals:**

- Data that outlives the daemon, in a place that only the user's account can read, with a way to add tables later.
- A broken database costs the user only what needs it, and the user notices.
- Repositories that belong together are one project, and nothing else gets into it.
- Every acceptance criterion of issue #98 testable through the hub's socket or the command line.

**Non-Goals:**

- Notes, links, labels, tags and search, and their tables: #3.
- Agent tools (#7).
- One project across several machines (#55).

## Owner decisions

All answered on 2026-12-25 (issue #3). The numbers are those of the first proposal for #3; the rest of them are in the design of #3.

| # | Decision | Options | Owner's answer |
|---|---|---|---|
| 1 | Where the database file is | (a) `$XDG_DATA_HOME/aphelion/hub.db`, else `~/.local/share/aphelion/hub.db`; (b) the same under `$XDG_STATE_HOME`; (c) a file in each repository; (d) a required flag | **(a)** |
| 2 | Who may read it | (a) the user's own account only: directory 0700, file 0600; (b) the umask's defaults; (c) a group | **(a)** |
| 3 | How the schema changes | (a) numbered SQL files in the binary, tracked by `PRAGMA user_version`; (b) a migration library; (c) `CREATE … IF NOT EXISTS` only | **(a)** |
| 4 | What one knowledge base covers | (a) one repository; (b) everything on the hub; (c) a project of one or more repositories | **(c)**, grouped with one command in each repository, kept by the hub and never by a file in a repository. A repository that is in no project is a project of its own |
| 11 | A broken or newer database | (a) the daemon refuses to start; (b) only what needs it is off, with a strong message | **(b)** |

## Decisions

### D1. The hub's database (draft ADR 0028)

One SQLite file holds the data of every feature that stores data. The daemon opens it once the hub's socket is up. It applies the missing migrations before the hub serves the first call that needs the data.

One connection does all reads and writes. Only the hub opens the file, so no busy timeout is needed, and each write is free of races without extra locking. The connection turns on foreign keys and the WAL journal.

**When the file cannot be used**, the daemon keeps an "off" state with the reason instead of a database, and every handler that needs data answers 503 from it. In this change these are the two project calls. The reasons: the place cannot be opened or created, `PRAGMA quick_check` finds damage, `user_version` is newer than the binary knows, a migration fails, or a later call gets SQLite's "malformed" or "not a database" error. The damage check and the version check come before anything is written, the journal mode included. It stays off until the daemon starts again. The message, on standard error and in every answer:

```
PROJECTS ARE OFF. The database /home/ana/.local/share/aphelion/hub.db was written by a newer
aphelion (schema 2, this one knows up to 1). Repositories can neither join nor leave a project.
Update aphelion, or move the file away to start with an empty one, then restart the daemon. The
data in the file was not changed.
```

An answer to a call ends with: `Nothing was read or saved. Tell your user.` Checked on 2026-12-25 with `modernc.org/sqlite` v1.60.1: `quick_check` reports overwritten pages, and a text file fails with "file is not a database (26)".

`modernc.org/sqlite` needs the exact `modernc.org/libc` version that it names, or it can fail at run time. Dependabot already moves the two together; `make check` fails when they differ.

### D2. Projects and repositories (draft ADR 0029)

One table is enough: each row is a folder that the hub knows, with its project and its repository name. A project exists as long as a row names it. What a later feature stores for a folder carries the folder's row, as the notes of #3 do. So joining or leaving a project changes one field of one row, and the data comes along unchanged.

**How a folder is recognised.** Replaced on 2026-12-26 after the review of the pull request: aphelion reads the folders itself and starts no git (draft ADR 0029), because step 2 let a `core.worktree` that names a folder above pass, and step 3 needs git 2.36. First planned: the hub follows symbolic links, then asks git with the variables `GIT_DIR` and `GIT_WORK_TREE` removed, as argument lists without a shell:

1. `git -C <folder> rev-parse --show-toplevel` gives the top. No git, or no git program: the folder stands for itself.
2. The call's folder must be the top or below it. If not, the folder stands for itself.
3. `git -C <folder> worktree list --porcelain`: if the top is on the list, the repository is the first entry, its main working folder. If not, the top stands for itself.

Steps 2 and 3 are there because git believes what a folder says. Tried on 2026-12-25 with git 2.53: a folder with a hand-written `.git` file that points at another repository, and one whose git config sets `core.worktree` to it, are both reported as part of that repository. Step 3 stops the first and step 2 the second. A submodule, or a repository whose git directory is kept elsewhere, is not on its own list and is recognised by its own top, which is right.

The remote address is not used. It is missing in many repositories, differs between forks and clones of one project, and is a line in a file of the folder. The price: a second clone and a moved folder have to be joined by the command. `--as <name>` covers both, and also two different folders with the same name.

```
$ cd ~/code/shop-web && aphelion project join shop
Created project shop. It holds 1 repository:
  shop-web   /home/ana/code/shop-web

$ cd ~/code/shop-api && aphelion project join shop
Joined project shop. It now holds 2 repositories:
  shop-api   /home/ana/code/shop-api
  shop-web   /home/ana/code/shop-web
```

Two rows may have the same project and name: then they are copies of one repository.

A folder without git stands only for itself, not for its subfolders. Otherwise one session in the home folder would put every folder below it, downloads included, into the same project.

### D3. API

JSON over the existing socket in the hub's style: plain HTTP, the standard library, no new listener (ADR 0017). Every call takes `folder`. Requests have no size limit, because only the user's own account can connect.

| Call | Takes | Answers |
|---|---|---|
| `POST /projects/join`, `POST /projects/leave` | `folder`, `project`, `as` | the project and its repositories; used by `aphelion project` |

Errors are `{"error": "..."}`: 400 for invalid input, 404 for a folder that the hub does not know, 409 for a name that is taken, and 503 with the message of D1 when the database cannot be used.

### D4. Schema (first migration)

| Table | Holds |
|---|---|
| `repositories` | `id`, `folder` (unique; the main working folder), `project`, `name` |

Nothing else is created here. #3 adds its tables with the second migration.

### D5. Package layout

| Package | Change |
|---|---|
| `internal/hubdb` | new: open the file with its modes, the check, the migration runner, the embedded migrations of every feature, and the "off" state |
| `internal/project` | new: recognise a folder (D2), join, leave, the `/projects/` handlers |
| `internal/hub` | mounts the new handlers beside `/sessions` |
| `internal/daemon`, `cmd/aphelion` | open the database after the socket is up, pass it to the hub, close it on exit; the command `aphelion project` |

## Room for later tickets

- **#3, knowledge.** It adds its tables with the next migration and finds the project of a folder with `internal/project`. The message of D1 then also says that knowledge is off.
- **#7, agent tools.** They must not offer `join` or `leave`: which repositories share knowledge is the user's decision, and an instruction hidden in a downloaded repository could ask for it.
- **#55, several machines.** A repository row gets its machine. `--as` already lets a folder on another machine be a copy of the same repository.

## Decided while working this out

The owner can overrule any of these.

| Decision | Why |
|---|---|
| A repository is recognised by its folder, not by its remote address | see D2; a second clone or a moved folder needs the command once |
| `aphelion project leave` | otherwise a wrong join could not be undone, and it opens knowledge to the wrong agents |

## Designed away or postponed

| Item from the issue or PoC 03 | Here | Why |
|---|---|---|
| Read pool size, busy timeout | none | one connection |

## Numbers

| Number | Source |
|---|---|
| modes 0700 and 0600 | owner, issue #3, 2026-12-25; ADR 0017 |

## Risks / Trade-offs

- [An agent joins a project because a text told it to] → #7 does not offer it; on the command line the agent's own permission prompt applies. Any program of the user can call the hub, so this cannot be enforced here (ADR 0017).
- [A folder is deleted and another repository is made in the same place] → it takes over the row of the old one and with it the project; `aphelion project leave` takes it out.
- [The hub starts git in a folder it does not trust] → only the two commands of D2, which run no hook or helper of the repository.
- [One connection serialises every call] → writes are one short transaction; measure before adding a pool.
- [The binary grows by about 6 MB] → measured in ADR 0018.
- [Somebody runs the daemon in the background and does not see the message at the start] → every call that needs the database repeats it and asks the agent to pass it on. The list of sessions does not show it yet.

## Migration Plan

New data only. The first start with this change creates the database and applies migration 1. A build without it leaves the file unused. A build with an older schema leaves a newer file alone and turns off what needs it (owner decision 11).
