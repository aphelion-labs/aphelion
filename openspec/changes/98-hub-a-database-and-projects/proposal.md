Issue: #98

# Proposal

## Why

aphelion will keep knowledge that agents share (ADR 0006, issue #3). For that it needs a place that survives a restart, and it must know which folders belong together: a frontend and its backend should share what they know, and a downloaded repository should not get at it. This change builds that ground: the hub's database (ADR 0018), and projects that can span several repositories. It works in any folder, with or without git or a git host (ADR 0033).

It is the first of two parts. The owner split the change for #3 on 2026-12-25, so that each part can be reviewed properly. Notes, links and search follow in #3.

## What Changes

- **Database.** The hub gets one SQLite file that only the user's account can read. If the file is damaged, was written by a newer aphelion or cannot be updated, the daemon and the list of sessions keep running. Only what needs the database is off, in this change the project commands, with a strong message that names the file, at the start and on every such call (draft ADR 0028).
- **Projects.** Every folder belongs to a project. A project can span several repositories, such as a frontend and its backend: the user runs `aphelion project join <name>` once in each. Without that, a repository or a plain folder is a project of its own. `aphelion project leave` undoes a wrong join. Only the hub knows the grouping, so that a downloaded repository cannot claim to belong to a project (draft ADR 0029).
- **Hub.** Its requirement "Hub keeps its state in memory only" changes: session state stays in memory, and the database file joins the files the daemon writes.

The owner decided all questions on 2026-12-25 (issue #3). design.md lists each with its options and the answer, and what was decided while working them out, so that the owner can overrule it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `hub`: the hub keeps one SQLite database, survives one that cannot be used, and knows which repositories form a project (ADDED). "Hub keeps its state in memory only" now names the database among the files the daemon writes (MODIFIED).
- `tickets`: "Tickets are never written to disk" names the database among the files the daemon writes, and says it holds nothing from GitHub (MODIFIED).

## Impact

- Code: new packages for the database and for projects; the hub mounts the project handlers on its socket; `cmd/aphelion` gets `aphelion project join` and `aphelion project leave`. design.md has the layout.
- Dependencies: only `modernc.org/sqlite` (ADR 0006), pure Go, and its exact `modernc.org/libc` version. The binary grows by about 6 MB (ADR 0018, measured 2026-12-24).
- Programs: none. The hub reads the folders itself to find out which repository a folder belongs to, and starts no `git` for it (draft ADR 0029).
- Files written: `~/.local/share/aphelion/hub.db`, or the same under `$XDG_DATA_HOME`, and SQLite's two files beside it.
- Docs: a new `docs/projects.md` that explains projects, the two commands and their calls; `docs/daemon.md` for the database; `docs/product/overview.md` and `README.md` for what works.
- Decision records: draft ADRs 0028 and 0029. 0029 amends ADR 0006.
- Other tickets: #3 builds on this and adds its tables with the next migration. #7, the agent tools, must not offer `join` or `leave`.
- Out of scope: notes, links, labels, tags and search (#3), and one project across several machines (#55).
