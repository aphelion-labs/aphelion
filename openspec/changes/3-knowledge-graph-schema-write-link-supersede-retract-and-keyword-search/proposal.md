Issue: #3

# Proposal

## Why

An agent does not know what other sessions learned and decided, and an agent's own memory stays on one machine (ADR 0006). This change adds the shared knowledge base: agents write short notes and decisions, link them to each other and to what they are about, and find them again by searching. Nothing is deleted, and every entry says who wrote it. It works for any project, with or without git, a git host, tickets or software (ADR 0033).

It is also the first feature that must keep data, so it brings the hub's database (ADR 0018).

## What Changes

- **Database.** The hub gets one SQLite file that only the user's account can read. If the file is damaged or was written by a newer aphelion, the daemon keeps running and only knowledge is off, with a strong message that names the file, at the start and on every knowledge call (draft ADR 0028).
- **Projects.** Knowledge belongs to a project. A project can span several repositories, such as a frontend and its backend: the user runs `aphelion project join <name>` once in each. Without that, a repository or a plain folder is a project of its own. Only the hub knows the grouping, so that a downloaded repository cannot claim to belong to a project and read its knowledge (draft ADR 0029).
- **Nodes and links.** A node is a *decision*, a *note* or a *thing*; a link *replaces*, *contradicts*, is *about*, *depends on* or is *related to*. This short list is fixed. Beside it, agents add free tags, always shown with `#`: a label without `#` comes from aphelion's list, a tag with `#` was made up by an agent (draft ADR 0030).
- **Names in links.** File paths are tidied, so that two notes about one file meet. Every other name is taken as it is, for example `JIRA-123`, `route: GET /users` or `login flow`. Links carry their repository by themselves.
- **History.** Supersede and retract close a node and never delete it. A search shows what is valid now, what was valid at a time, or everything.
- **On every write,** the answer shows similar nodes, similar names and similar tags. Nothing is merged; the writing agent decides.
- **Search.** Notes that hold all the words come first; if there are none, partial matches are returned and named as such. Each word is looked up as a whole word, then as the beginning of a word, then with one typing slip, then by its parts, and the answer says which of these found it. Names such as `getUserById`, file paths, accents, and languages without spaces work. One call can ask in several wordings. An empty or partial answer says what to try next.
- **Hub.** Its requirement "Hub keeps its state in memory only" changes: session state stays in memory, and the database file joins the files the daemon writes.

The owner decided all questions of the first version on 2026-12-25. design.md lists each with its options and the answer, and what was decided while working them out, so that the owner can overrule it.

## Capabilities

### New Capabilities

- `knowledge`: the shared knowledge of a project: its nodes, links, labels, tags, provenance and time axes, the operations write, link, tag, supersede, retract, get and neighbors, and the search.

### Modified Capabilities

- `hub`: the hub keeps one SQLite database, survives one that cannot be used, and knows which repositories form a project (ADDED). "Hub keeps its state in memory only" now names the database among the files the daemon writes (MODIFIED).

## Impact

- Code: new packages for the database, for projects and for the knowledge base; the hub mounts their handlers on its socket; `cmd/aphelion` gets `aphelion project join` and `aphelion project leave`. design.md has the layout.
- Dependencies: only `modernc.org/sqlite` (ADR 0006), pure Go with FTS5, and its exact `modernc.org/libc` version. The binary grows by about 6 MB (ADR 0018, measured 2026-12-24).
- Programs: the hub runs `git`, when it is installed, to find out which repository a folder belongs to.
- Files written: `~/.local/share/aphelion/hub.db`, or the same under `$XDG_DATA_HOME`, and SQLite's two files beside it.
- Docs: a new `docs/knowledge.md` that explains labels and `#` tags with an example, projects, and the API; `docs/daemon.md` for the database; `docs/product/overview.md` and `README.md` for what works.
- Decision records: draft ADRs 0028 to 0030. 0029 and 0030 amend ADR 0006.
- Other tickets: #4 adds search by meaning on the user's own machine right after this. #7 adds the agent tools and limits the size of an answer.
- Out of scope: search by meaning, walking along links, weights of links, GitHub import, hook delivery into sessions, the harness that compares ways to search, an `aphelion kb` command, sharing knowledge between machines (#55).
