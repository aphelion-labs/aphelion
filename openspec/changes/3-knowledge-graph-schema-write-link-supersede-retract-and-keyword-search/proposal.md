Issue: #3

# Proposal

## Why

An agent does not know what other sessions learned and decided, and an agent's own memory stays on one machine (ADR 0006). This change adds the shared knowledge base: agents write short notes and decisions, link them to each other and to what they are about, and find them again by searching. Nothing is deleted, and every entry says who wrote it. It works for any project, with or without git, a git host, tickets or software (ADR 0033).

It is the second of two parts. It builds on #98, merged on 2026-12-26, which brought the hub's database and projects that can span several repositories.

## What Changes

- **Nodes and links.** A node is a *decision*, a *note* or a *thing*; a link *replaces*, *contradicts*, is *about*, *depends on* or is *related to*. This short list is fixed. Beside it, agents add free tags, always shown with `#`: a label without `#` comes from aphelion's list, a tag with `#` was made up by an agent (draft ADR 0030).
- **Names in links.** File paths are tidied, so that two notes about one file meet. Every other name is taken as it is, for example `JIRA-123`, `route: GET /users` or `login flow`. Links carry their repository by themselves (draft ADR 0034).
- **Projects.** Notes belong to the project of their folder, as #98 defines it. The agents of a project find each other's notes, whichever of its repositories they work in, and nobody else's. When a repository joins or leaves a project, its notes come along. A downloaded folder reaches only its own notes, whatever its files say and whatever file, link or id its agent names.
- **History.** Supersede and retract close a node and never delete it. Any agent may do it, on the record (draft ADR 0034). A search shows what is valid now, what was valid at a time, or everything.
- **On every write,** the answer shows similar nodes, similar names and similar tags. Nothing is merged; the writing agent decides.
- **Search.** Notes that hold all the words come first; if there are none, partial matches are returned and named as such. Each word is looked up as a whole word, then as the beginning of a word, then with one typing slip, then by its parts, and the answer says which of these found it. Names such as `getUserById`, file paths, accents, and languages without spaces work. One call can ask in several wordings. An empty or partial answer says what to try next.
- **When the database cannot be used,** the message of #98 also says that knowledge is off. The daemon also starts without `HOME`, where only the database may need it.

The owner decided all questions of the first version on 2026-12-25, and the last one on 2026-12-26. design.md lists each with its options and the answer, and what was decided while working them out, so that the owner can overrule it.

## Capabilities

### New Capabilities

- `knowledge`: the shared knowledge of a project: its nodes, links, labels, tags, provenance and time axes, the operations write, link, tag, supersede, retract, get and neighbors, and the search.

### Modified Capabilities

- `hub`: reading its database never waits for writing, and a request has a largest size. The rest of what the hub needs, the database and projects, is in #98.

## Impact

- Code: a new package for the knowledge base; the hub mounts its handlers on its socket; the database gets its second migration; the function that recognises a repository also says from which folder a file's name is counted; `aphelion project join` prints one more line. design.md has the layout.
- Dependencies: none beyond those of #98. The index uses FTS5, which `modernc.org/sqlite` contains.
- Programs: none. Branch and commit are read from the files of the repository, and no git is started.
- Docs: a new `docs/knowledge.md` that explains labels and `#` tags with an example, and the API; `docs/daemon.md` and `docs/projects.md` for what the database holds and the message; `docs/product/overview.md` and `README.md` for what works.
- Decision records: draft ADRs 0030 and 0034. Both amend ADR 0006. Draft ADR 0028 changes: reads have connections of their own.
- Other tickets: #4 adds search by meaning on the user's own machine right after this. #7 adds the agent tools and limits the size of an answer.
- Out of scope: search by meaning, walking along links, weights of links, GitHub import, hook delivery into sessions, the harness that compares ways to search, an `aphelion kb` command, sharing knowledge between machines (#55).
