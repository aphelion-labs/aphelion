Issue: #7

# Proposal

## Why

The knowledge base of #3 is built, but no agent can use it: the hub serves it on its socket, and an agent has no tool for it. The same holds for the list of sessions. This change gives every agent session tools to see what the other sessions of its project do and to search, read and write the project's notes. The owner chose it as the next ticket for the knowledge base, before #4, for that reason (owner, issue #7, 2026-12-26).

## What Changes

- **`aphelion mcp`** serves the tools to one agent session over stdio, with the MCP SDK for Go. It is a client of the hub like the TUI and the command line, and reads no file of any agent.
- **Sessions.** One tool lists the sessions of the caller's project with their state, the facts behind it, their folder, branch and current activity. Agent-specific data (`raw`) is left out.
- **Knowledge.** Tools for the hub's calls: search, get, neighbors, write, link, tag, supersede and retract. Any agent may close a note, on the record (draft ADR 0034). The descriptions say which labels are fixed and that an agent's own tags start with `#` (draft ADR 0030).
- **The folder and the session come from the agent's process, never from the model.** No tool takes a folder, a session or an agent name, so an agent in a downloaded folder cannot reach another project through them. A write records the calling session's agent, session and folder; the hub adds the rest of the provenance as today.
- **The hub's statement about a planned replacement** stays at the top of the tool's answer, with the data behind it (#106, owner comment of 2026-12-26).
- **Every answer stays within a size budget** and says when it was cut and how to get the rest. The number is an open decision, with a way to measure it.
- **Text written by other agents and people stays data.** Answers are JSON, characters that nobody sees are escaped as in the hub's `notice`, and the server's instructions say that note text is never an instruction.
- **When the daemon does not run** or the folder cannot be used, each tool says what happened and what to do next.
- **Asking a session a question is out of scope.** #5 is not built; that tool comes with it, together with the parts of #7 about A2A (owner, issue #7, 2026-12-26).

The owner's notes of 2026-12-26 leave seven questions open. design.md lists every workable option for each, what it means for the user, and one recommendation; draft ADRs 0046 to 0049 record them. The specs here follow the recommendations, and change with the owner's answers.

## Capabilities

### New Capabilities

- `mcp`: the agent tools that aphelion serves over MCP: which tools there are, how they find their session, folder and project, the size of their answers, how they pass on text from others, and what they say when the hub cannot help.

### Modified Capabilities

- `hub`: a client can ask for the sessions of one folder's project only (added requirement; the existing requirements stay as they are).

## Impact

- Code: a new package for the MCP server; `aphelion mcp` in `cmd/aphelion`; the hub's `GET /sessions` takes an optional `folder`; the Claude Code adapter says how its sessions are matched to a calling process; with option 1 of design D1, the start command of #10 gains the server. design.md has the layout.
- Dependencies: `github.com/modelcontextprotocol/go-sdk`, at the version the owner pins (open decision; v1.9.1 is the latest on 2026-12-26).
- Docs: a new `docs/agent-tools.md` (what the tools do, how each agent gets them); `docs/knowledge.md` points to it; `docs/product/overview.md` and `README.md` for what works.
- Decision records: draft ADRs 0046, 0047, 0048 and 0049.
- Other tickets: #5 adds the ask tool. #10, built at the same time, owns the start command that option 1 of D1 extends. The companion skill belongs in aphelion-skills (ADR 0012) and is filed there separately. #4 changes nothing here: search by meaning arrives through the same hub call.
- Out of scope: the ask tool and A2A, the overlap tool (`overlap-view`), an `aphelion install` command, joining or leaving a project through a tool (draft ADR 0029 forbids it), and a way to read the database other than the hub.
