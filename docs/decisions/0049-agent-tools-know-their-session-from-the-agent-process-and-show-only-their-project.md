---
title: "Agent tools know their session, agent and folder from the agent's process, never from the model, and show only their project's sessions"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #7, 2026-12-26
---

# 0049 Agent tools know their session, agent and folder from the agent's process, never from the model, and show only their project's sessions

## Context and problem statement

Every knowledge call names its folder, and a write names its agent and session; the hub checks none of them (ADR 0017; issue #3, D10). An agent that could name a folder could reach another project. The owner decided that a tool takes the folder from where the session runs and never from the agent, and asked how a write knows its session and agent (issue #7, 2026-12-26). The session list of the hub also shows folders, files and activity of every session. How does the server learn who calls it, and which sessions does it show?

## Decision drivers

- The model cannot choose its folder, session or agent.
- Agent-specific knowledge stays in the agent's adapter (ADR 0013).
- The boundary of the knowledge base holds for sessions too (draft ADR 0029).
- A write records the session that made it, also after the session's id changed.

## Considered options

How the session is found:

1. The server's parent process, matched with the `pid` of a session in the hub's list.
2. What each agent documents: Claude Code's `CLAUDE_CODE_SESSION_ID` in the server's environment; opencode's `ai.opencode/sessionID` in each call's `_meta`.
3. Arguments on the server's command line.
4. MCP roots.

Which sessions are shown:

1. Every session of the hub.
2. Only the sessions of the caller's project.

## Decision outcome

Recommended, for the owner to decide: each adapter says how its calls name their session; for Claude Code 1, then 2; for opencode, when its adapter exists, 2. Sessions 2.

- The session found gives the folder (its `cwd` in the feed) and the agent; `source` is `agent`.
- Without a session, a read uses the folder the server was started in, which the agent's program chooses and the model does not, and a write is refused: it would have no provenance.
- No tool schema holds a folder, a session or an agent.
- The hub answers `GET /sessions?folder=` with the sessions of that folder's project; without `folder` it answers as before. The tool leaves out `raw` (ADR 0009).

### Consequences

- Good, because matching the process follows `/clear`, which changes the session id but not the process, as in #10's window.
- Good, because an agent in a downloaded folder learns nothing of other projects through the tools.
- Bad, because Claude Code does not document that a stdio server is its direct child; if it is started through a shell, the environment's id is used, which keeps the id of before `/clear`.
- Bad, because a session that the daemon does not see yet cannot write.

### Confirmation

- Tests with a fake session list cover the parent's `pid`, a changed id, the environment, and no session.
- A test lets an agent in a downloaded folder send `folder` and a path into another project, and reads nothing of it.
- The owner checks with a real agent that the parent process is Claude Code.

## Pros and cons of the options

### The parent process

- Good, because it works for any agent whose feed has `pid`, and gives everything in one step.
- Bad, because a wrapper or shell between agent and server hides it.

### What each agent documents

- Good, because it is documented.
- Bad, because Claude Code's id stays the one the server started with, and opencode shares one server between the sessions of a folder.

### Arguments on the command line

- Bad, because only sessions that aphelion starts with a known id have them, and #10 rejected `--session-id`.

### MCP roots

- Bad, because roots are deprecated in MCP 2026-07-28, and could not be read during a call in experiment 3 of 2026-12-26.

### Every session of the hub

- Good, because one call shows everything on the machine.
- Bad, because an agent in a downloaded folder would learn the folders, files and activity of every other project.

## More information

- https://code.claude.com/docs/en/env-vars (`CLAUDE_CODE_SESSION_ID` in stdio MCP servers), https://opencode.ai/docs/mcp-servers/ (`_meta` session id, servers per folder), https://modelcontextprotocol.io/specification/2026-07-28 (roots deprecated), checked 2026-12-26.
- #10, design D1 on its branch: the window's agent is the session with its pane's `pid`.
- Change folder: `openspec/changes/7-mcp-mcp-server-exposing-sessions-ask-and-knowledge-tools-to-agents/design.md`, D6 and D7.
