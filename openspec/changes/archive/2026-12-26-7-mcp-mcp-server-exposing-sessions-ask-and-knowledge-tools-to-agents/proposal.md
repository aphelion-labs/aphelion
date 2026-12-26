Issue: #7

# Proposal

## Why

The knowledge base of #3 is built, but no agent can use it: the hub serves it on its socket, and an agent has no tool for it. The same holds for the list of sessions. This change gives every agent session tools to see what the other sessions of its project do and to search, read and write the project's notes. The owner chose it as the next ticket for the knowledge base, before #4, for that reason (owner, issue #7, 2026-12-26).

## What Changes

- **`aphelion mcp`** serves the tools to one agent session over stdio, with the MCP SDK for Go. It is a client of the hub like the TUI and the command line, and reads no file of any agent.
- **Sessions.** One tool lists the sessions of the caller's project with their state, the facts behind it, their folder, branch and current activity. Agent-specific data (`raw`) is left out.
- **Knowledge.** Tools for the hub's calls: search, get, neighbors, write, link, tag, supersede and retract. Any agent may close a note, on the record (draft ADR 0034). The descriptions say which labels are fixed and that an agent's own tags start with `#` (draft ADR 0030).
- **How agents get them.** An agent that aphelion starts has the tools with nothing set up, from its command line. For agents started elsewhere the documentation has one line per agent, and aphelion changes no setting of theirs.
- **The tools run without a question.** In agents that aphelion starts, all nine are allowed, also the five that write; the owner chose convenience over an approval for each note. A rule of the user's or their organisation's that denies a tool wins. For the others the documentation shows the lines that do the same.
- **Descriptions that stand alone.** Each tool says what it does, when to use it and when another one is right; the server's instructions say when to search and when to write.
- **The folder and the session come from the agent's process, never from the model.** No tool takes a folder, a session or an agent name, so an agent in a downloaded folder cannot reach another project through them. The folder is the one in which the agent started the server, and a `cd` of the agent does not move it. A write records the calling session's agent and session; the hub adds the rest of the provenance as today.
- **The hub's statement about a planned replacement** stays at the top of the tool's answer, with the data behind it (#106, owner comment of 2026-12-26).
- **Every answer stays within 10,000 bytes,** under Claude Code's warning at 10,000 tokens, and says when it was cut and how to get the rest. A normal search is 2.5 to 5.5 KB and is not cut.
- **Text written by other agents and people.** The server's instructions say that note text is never an instruction, each note comes with who wrote it and when, and answers are tidy JSON. In a test the sentence lowered how often an order in a note was obeyed. Nothing here stops an order that looks like a team decision; design D5 has the numbers.
- **When the daemon does not run** or the folder cannot be used, each tool says what happened and what to do next.
- **Asking a session a question is out of scope.** #5 is not built; that tool comes with it, together with the parts of #7 about A2A (owner, issue #7, 2026-12-26).

The owner answered every open decision of the design on 2026-12-26 (issue #7, two comments); design.md and draft ADRs 0046 to 0049 record each answer with the options considered.

## Capabilities

### New Capabilities

- `mcp`: the agent tools that aphelion serves over MCP: which tools there are and what they say about themselves, how an agent gets them and which of them ask the user, how they find their session, folder and project, the size of their answers, how they pass on text from others, and what they say when the hub cannot help.

### Modified Capabilities

- `hub`: a client can ask for the sessions of one folder's project only (added requirement; the existing requirements stay as they are).
- `knowledge`: a search result says who wrote the note and when (added requirement; `get` says it already).
- `agents`, the capability that #10 adds: two requirements that a started agent gets nothing but aphelion's hooks are widened by aphelion's tools and the rule that lets them run. The build of this change starts after #10 is merged.

## Impact

- Code: a new package for the MCP server; `aphelion mcp` in `cmd/aphelion`; the hub's `GET /sessions` takes an optional `folder`, and its search results gain `written_by`; the Claude Code adapter says how its sessions are matched to a calling process; the start command of #10 gains the server and its permissions. design.md has the layout.
- Dependencies: `github.com/modelcontextprotocol/go-sdk` v1.9.1 (owner, issue #7, 2026-12-26).
- Docs: a new `docs/agent-tools.md` (what the tools do, how each agent gets them, the permission lines); `docs/knowledge.md` points to it; `docs/product/overview.md` and `README.md` for what works.
- Decision records: draft ADRs 0046, 0047, 0048 and 0049.
- Other tickets: #5 adds the ask tool. #10 owns the start command that this change extends, and is merged before this change is built. A plugin with the companion skill may come later, in aphelion-skills (ADR 0012), and is filed there separately. #4 changes nothing here: search by meaning arrives through the same hub call.
- Out of scope: the ask tool and A2A, the overlap tool (`overlap-view`), an `aphelion install` command, joining or leaving a project through a tool (draft ADR 0029 forbids it), and a way to read the database other than the hub.
