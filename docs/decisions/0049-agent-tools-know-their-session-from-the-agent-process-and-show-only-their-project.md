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

Where the folder comes from:

1. The folder in which the agent's program started the server.
2. The `cwd` of the session found.

Which sessions are shown:

1. Every session of the hub.
2. Only the sessions of the caller's project.

## Decision outcome

Chosen by the owner on issue #7, 2026-12-26, as recommended: each adapter says how its calls name their session; for Claude Code 1, then 2; for opencode, when its adapter exists, 2. Sessions 2. The folder is option 1, because the model may be able to move the `cwd` of its session.

- For the `pid`, only a session of this machine that has not ended counts: after `/clear` the hub lists the old session as `exited` with the same `pid`.
- `CLAUDE_CODE_SESSION_ID` counts only when the calling program is Claude Code, by the name that it gives itself in MCP (`clientInfo.name`, `claude-code`). Every program started from a shell inside a Claude Code session inherits the variable, so an opencode there would else write as that session (issue #127). The name comes from the program and not from the model, and a process in between does not hide it.
- The session found gives `agent` and `session`; `source` is `agent`.
- Every call is made for the folder in which the agent's program started the server. It is set before the model says anything, and nothing the model does moves it.
- Without a session, reading goes on and a write is refused: it would have no provenance.
- No tool schema holds a folder, a session or an agent.
- The hub answers `GET /sessions?folder=` with the sessions of that folder's project; without `folder` it answers as before. The tool leaves out `raw` (ADR 0009).

Tried with Claude Code 2.1.358 (owner, issue #7, 2026-12-26): the server is a direct child of the `claude` process, its working folder is the session's folder, and `CLAUDE_CODE_SESSION_ID` is the id of the session. After `/clear` the same process saved a note, which was recorded with the session's new id.

### Consequences

- Good, because matching the process follows `/clear`, which changes the session id but not the process, as in #10's window.
- Good, because an agent in a downloaded folder learns nothing of other projects through the tools, also not after a `cd`.
- Bad, because Claude Code does not document that a stdio server is its direct child; if a later version puts a process in between, the environment's id is used, which keeps the id of before `/clear`.
- Bad, because a session that the daemon does not see yet cannot write.
- Bad, because after the user moves a session with `/cd`, the tools stay with the folder where it started, and in a worktree entered later a note's provenance names the branch of the first folder.

### Confirmation

- Tests with a fake session list cover the parent's `pid`, an ended session with the same `pid`, the environment, and no session.
- A test lists the session with another `cwd` than the server's folder and checks that nothing outside the server's project is read or changed.
- A test lets an agent in a downloaded folder send `folder` and a path into another project, and reads nothing of it.
- `/clear` was tried with a real agent before the merge of #7 (issue #7, 2026-12-26).

## Pros and cons of the options

### The parent process

- Good, because it works for any agent whose feed has `pid`, and gives session and agent in one step.
- Bad, because a wrapper or shell between agent and server hides it.

### What each agent documents

- Good, because it is documented.
- Bad, because Claude Code's id stays the one the server started with, and opencode shares one server between the sessions of a folder.

### Arguments on the command line

- Bad, because only sessions that aphelion starts with a known id have them, and #10 rejected `--session-id`.

### MCP roots

- Bad, because roots are deprecated in MCP 2026-07-28, and could not be read during a call in experiment 3 of 2026-12-26.

### The `cwd` of the session found

- Good, because it follows the user's `/cd`.
- Bad, because Claude Code's working folder also follows a `cd` of the agent's, and the feed takes the transcript's folder when the registry has none. In a folder without git, a `cd` into a subfolder alone would change the project.

### Every session of the hub

- Good, because one call shows everything on the machine.
- Bad, because an agent in a downloaded folder would learn the folders, files and activity of every other project.

## More information

- https://code.claude.com/docs/en/env-vars (`CLAUDE_CODE_SESSION_ID` in stdio MCP servers), https://code.claude.com/docs/en/hooks (`cwd` follows Claude), https://opencode.ai/docs/mcp-servers/ (`_meta` session id, servers per folder), https://modelcontextprotocol.io/specification/2026-07-28 (roots deprecated), checked 2026-12-26.
- #10, design D1: the window's agent is the session of this machine with its pane's `pid` that has not ended.
- Change folder: `openspec/changes/archive/2026-12-26-7-mcp-mcp-server-exposing-sessions-ask-and-knowledge-tools-to-agents/design.md`, D6 and D7.
