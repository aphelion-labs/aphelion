---
title: "Agents get aphelion's tools from the command that starts them, or from one line of their user; aphelion changes no setting unasked"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #7, 2026-12-26
---

# 0046 Agents get aphelion's tools from the command that starts them, or from one line of their user; aphelion changes no setting unasked

## Context and problem statement

aphelion serves agent tools over MCP with `aphelion mcp` (issue #7). An agent only uses an MCP server that it has been told about, and it asks its user before a tool call as its permission settings say. How does an agent get the tools without the user setting anything up, how does a session that was started elsewhere get them without aphelion changing the user's settings unasked, and which tools ask first (owner, issue #7, 2026-12-26)? #10 starts agents inside aphelion with aphelion's hooks on the command line, and its owner decision OD 5 says "nothing but the hooks" (draft ADR 0036 on #10's branch).

## Decision drivers

- Nothing has to be set up before aphelion is useful (ADR 0033).
- aphelion does not change a user's settings unless the user asked, and loosens nothing that the user or an organisation has set.
- A file in a folder must not decide what reaches the user's knowledge (draft ADR 0029).
- Claude Code first, opencode next (ADR 0009).

## Considered options

How an agent gets the tools:

1. `--mcp-config` on the command line of the sessions that aphelion starts.
2. A plugin in the aphelion-skills marketplace with the server and the companion skill.
3. An `aphelion install` command that registers the server in each agent's user settings.
4. Documentation only: one line per agent that the user types.
5. A `.mcp.json` in the project's folder.

How the start command says which tools ask:

1. `permissions` with `allow` and `ask` in the `--settings` that #10 already passes.
2. `--allowedTools` with the four reading tools.
3. Only `allow`, and nothing for the writing tools.
4. `_meta["anthropic/requiresUserInteraction"]` on the writing tools.

## Decision outcome

Chosen by the owner on issue #7, 2026-12-26: 1 and 4 now for getting the tools, a plugin (2) perhaps later; the tools that only read run without asking, and the tools that write ask first. Permission option 1 is this record's proposal for how the start command says it.

- A Claude Code session that aphelion starts gets `--mcp-config` with the server `aphelion`, beside its hooks. Nothing is written to a file of the user. This widens #10's "nothing but the hooks" (OD 5, draft ADR 0036) by the server and its permissions.
- The JSON of `--settings` also gets `permissions`: `allow` with the full names of `sessions`, `search`, `get` and `neighbors`, and `ask` with those of `write`, `link`, `tag`, `supersede` and `retract`. No wildcard, no other rule and no permission mode.
- Claude Code combines the rules of all settings and the command line and evaluates deny, then ask, then allow. So a rule of the user's or an organisation's that denies a tool wins, and so does one that asks for a reading tool. aphelion reads none of them.
- `ask` holds in every permission mode; `dontAsk` denies instead. Without the rule, a session in `auto`, which is where Claude Code starts in a terminal unless the user set another mode, would let a classifier decide and ask nobody.
- For agents started elsewhere, `docs/agent-tools.md` gives the line for Claude Code (`claude mcp add --scope user aphelion -- aphelion mcp`) and for opencode (`mcp.servers.aphelion`), and the permission lines that do the same. aphelion writes none of them.

Open decision: what aphelion does where an organisation forbids `--mcp-config` (`managed-mcp.json` or `disableSideloadFlags`), because Claude Code then does not start at all. Recommended: nothing now but the documentation, and a setting to start agents without the tools once #82 gives aphelion settings (design.md, D10).

### Consequences

- Good, because sessions started in aphelion have the tools with nothing set up.
- Good, because aphelion never writes into the user's settings or repositories.
- Good, because an agent finds what others decided without a question, and nothing is written or closed without its user.
- Bad, because a session started elsewhere has no tools until its user types one line.
- Bad, because in an agent that aphelion starts, "don't ask again" and a rule of the user's that allows a writing tool have no effect: `ask` comes before `allow`.
- Bad, because a plugin's tools would get longer names in Claude Code (`mcp__plugin_aphelion_aphelion__search`) and need permission lines of their own.

### Confirmation

- A test of the Claude Code start command finds `--mcp-config` with `<aphelion> mcp` and exactly these permissions, and checks that no file of the user is written.
- A test compares the permissions with the tools that the server lists, and the lines in `docs/agent-tools.md` with the start command.
- The owner checks with a real agent, before the merge of #7, that reading does not ask, writing does, and a rule that denies wins.

## Pros and cons of the options

### `--mcp-config` on the start command

- Good, because Claude Code loads it for that session only and asks no approval for it (CLI reference).
- Bad, because it reaches only sessions that aphelion starts, and an organisation can forbid the flag.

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

### `permissions` in `--settings`

- Good, because it can say both `allow` and `ask`, and the flag is there already.

### `--allowedTools`

- Bad, because there is no such flag for `ask`, so the writing tools would be left to the permission mode.

### Only `allow`

- Bad, because in `auto` and `bypassPermissions` the writing tools would ask nobody.

### `requiresUserInteraction`

- Good, because it asks in every mode of every Claude Code session, also those started elsewhere.
- Bad, because no rule of the user's can turn it off, also where aphelion should change nothing.

## More information

- Claude Code: https://code.claude.com/docs/en/cli-reference (`--mcp-config`, `--settings`, `--allowedTools`), https://code.claude.com/docs/en/mcp (scopes, project approval, plugin servers), https://code.claude.com/docs/en/permissions (order of rules, MCP names, settings precedence), https://code.claude.com/docs/en/permission-modes (starting mode, actions no mode approves), https://code.claude.com/docs/en/settings-reference (`permissions.ask`, `allowManagedPermissionRulesOnly`, `disableSideloadFlags`), https://code.claude.com/docs/en/managed-mcp, checked 2026-12-26.
- opencode: https://opencode.ai/docs/mcp-servers/ and https://opencode.ai/docs/permissions/ (every tool is allowed by default), checked 2026-12-26.
- Change folder: `openspec/changes/7-mcp-mcp-server-exposing-sessions-ask-and-knowledge-tools-to-agents/design.md`, D1, P and D10.
