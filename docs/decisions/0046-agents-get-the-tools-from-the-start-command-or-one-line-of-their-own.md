---
title: "Agents get aphelion's tools from the command that starts them, or from one line of their user; aphelion changes no setting unasked"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #7, 2026-12-26
---

# 0046 Agents get aphelion's tools from the command that starts them, or from one line of their user; aphelion changes no setting unasked

## Context and problem statement

aphelion serves agent tools over MCP with `aphelion mcp` (issue #7). An agent only uses an MCP server that it has been told about. The owner asked how an agent gets the tools without the user setting anything up, and how a session that was started elsewhere gets them without aphelion changing the user's settings unasked (issue #7, 2026-12-26). #10 starts agents inside aphelion with aphelion's hooks on the command line, and its owner decision OD 5 says "nothing but the hooks" (draft ADR 0036 on #10's branch).

## Decision drivers

- Nothing has to be set up before aphelion is useful (ADR 0033).
- aphelion does not change a user's settings unless the user asked.
- A file in a folder must not decide what reaches the user's knowledge (draft ADR 0029).
- Claude Code first, opencode next (ADR 0009).

## Considered options

1. `--mcp-config` on the command line of the sessions that aphelion starts.
2. A plugin in the aphelion-skills marketplace with the server and the companion skill.
3. An `aphelion install` command that registers the server in each agent's user settings.
4. Documentation only: one line per agent that the user types.
5. A `.mcp.json` in the project's folder.

## Decision outcome

Recommended, for the owner to decide: 1 and 4 now, 2 together with the companion skill in aphelion-skills.

- A Claude Code session that aphelion starts gets `--mcp-config` with the server `aphelion`, beside its hooks. Nothing is written to a file of the user. This widens #10's "nothing but the hooks" by one server, which the owner decides.
- `docs/agent-tools.md` gives the line for Claude Code (`claude mcp add --scope user aphelion -- aphelion mcp`) and for opencode (`mcp.servers.aphelion`).
- The plugin is filed in aphelion-skills (ADR 0012).
- aphelion pre-allows no tool: the user's permission settings decide.

### Consequences

- Good, because sessions started in aphelion have the tools with nothing set up.
- Good, because aphelion never writes into the user's settings or repositories.
- Bad, because a session started elsewhere has no tools until its user types one line or installs the plugin.
- Bad, because the plugin's tools get longer names in Claude Code (`mcp__plugin_aphelion_aphelion__search`) than a server registered by hand.

### Confirmation

- A test of the Claude Code start command finds `--mcp-config` with `<aphelion> mcp` and checks that no file of the user is written.
- The commands in `docs/agent-tools.md` are run in a test against a hub in a temporary folder.

## Pros and cons of the options

### `--mcp-config` on the start command

- Good, because Claude Code loads it for that session only and asks no approval for it (CLI reference).
- Bad, because it reaches only sessions that aphelion starts.

### A plugin

- Good, because one install gives every Claude Code session the tools, and it can carry the skill.
- Bad, because it is Claude Code only, and lives in another repository.

### `aphelion install`

- Good, because one command covers every agent found.
- Bad, because it edits files that the agents own, whose format changes with them.

### Documentation only

- Good, because it needs no code and works for every agent.
- Bad, because the user has to read it.

### `.mcp.json` in the project

- Bad, because it writes into the user's repository, Claude Code asks for approval of it, and a downloaded folder can bring one.

## More information

- Claude Code: https://code.claude.com/docs/en/cli-reference (`--mcp-config`, `--strict-mcp-config`), https://code.claude.com/docs/en/mcp (scopes, project approval, plugin servers), checked 2026-12-26.
- opencode: https://opencode.ai/docs/mcp-servers/, checked 2026-12-26.
- Change folder: `openspec/changes/7-mcp-mcp-server-exposing-sessions-ask-and-knowledge-tools-to-agents/design.md`, D1.
