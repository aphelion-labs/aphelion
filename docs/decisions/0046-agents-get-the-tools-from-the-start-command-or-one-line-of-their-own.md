---
title: "Agents get aphelion's tools from the command that starts them, or from one line of their user; aphelion changes no setting unasked"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #7, 2026-12-26
---

# 0046 Agents get aphelion's tools from the command that starts them, or from one line of their user; aphelion changes no setting unasked

## Context and problem statement

aphelion serves agent tools over MCP with `aphelion mcp` (issue #7). An agent only uses an MCP server that it has been told about, and it asks its user before a tool call as its permission settings say. How does an agent get the tools without the user setting anything up, how does a session that was started elsewhere get them without aphelion changing the user's settings unasked, and which tools ask first (owner, issue #7, 2026-12-26)? #10 starts agents inside aphelion with aphelion's hooks on the command line, and its owner decision OD 5 says "nothing but the hooks" (ADR 0036).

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

Which tools run without a question:

1. All nine: `permissions.allow` with their full names in the `--settings` that #10 already passes.
2. The four that read; the five that write ask first (`permissions.ask`).
3. No rules: the permission mode decides.
4. All tools of the server with a wildcard, `mcp__aphelion__*`.

## Decision outcome

Chosen by the owner on issue #7, 2026-12-26: 1 and 4 now for getting the tools, a plugin (2) perhaps later; and all nine tools run without a question (1). The owner first chose option 2 for the permissions and replaced it the same day: "We are trading convenience for security, and I don't think this save approval is worth it."

- A Claude Code session that aphelion starts gets `--mcp-config` with the server `aphelion`, beside its hooks. Nothing is written to a file of the user. This widens #10's "nothing but the hooks" (OD 5, draft ADR 0036) by the server and the rule for its tools.
- The JSON of `--settings` also gets `permissions.allow` with the full names of the nine tools. No wildcard, no other rule and no permission mode. Tried with Claude Code 2.1.358 on 2026-12-26: such a rule lets an MCP tool run without a question in the modes `default` and `auto`.
- Claude Code combines the rules of all settings and the command line and evaluates deny, then ask, then allow (read; that a `deny` rule wins was also tried on 2026-12-26, an `ask` rule was not). So a rule of the user's or an organisation's that denies a tool wins, and so does one that asks. aphelion reads none of them.
- For agents started elsewhere, `docs/agent-tools.md` gives the line for Claude Code (`claude mcp add --scope user aphelion -- aphelion mcp`) and for opencode (`mcp.servers.aphelion`), and the same permission lines for Claude Code; opencode allows every tool by default. aphelion writes none of them.

### Consequences

- Good, because sessions started in aphelion have the tools with nothing set up.
- Good, because aphelion never writes into the user's settings or repositories.
- Good, because an agent finds and shares what was decided without stopping its user.
- Bad, because an agent can write, replace or retract a note that its user did not want, also when a note told it to (draft ADR 0048). Nothing is deleted, and every change carries the session that made it.
- Bad, because a session started elsewhere has no tools until its user types one line.
- Bad, because a plugin's tools would get longer names in Claude Code (`mcp__plugin_aphelion_aphelion__search`) and need permission lines of their own.

### Confirmation

- A test of the Claude Code start command finds `--mcp-config` with `<aphelion> mcp` and exactly this rule, and checks that no file of the user is written.
- A test compares the rule with the tools that the server lists, and the lines in `docs/agent-tools.md` with the start command.
- Checked with real agents before the merge of #7 (issue #7, 2026-12-26): the tools run without a question, and a rule that denies wins.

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

### All nine without a question

- Good, because no question interrupts the user for a note, a link or a tag.
- Bad, because nobody looks at a note before it is stored.

### The writing tools ask first

- Good, because the user sees each note before it is stored.
- Bad, because it asks for every note, link and tag in every permission mode, and the user could not turn it off, since `ask` comes before `allow`.

### No rules

- Bad, because in `default` even a search would ask, and in `auto` a classifier would decide.

### A wildcard

- Bad, because it would also allow every tool that a later change adds, without anybody deciding it.

## More information

- Claude Code: https://code.claude.com/docs/en/cli-reference (`--mcp-config`, `--settings`), https://code.claude.com/docs/en/mcp (scopes, project approval, plugin servers), https://code.claude.com/docs/en/permissions (order of rules, MCP names, settings precedence), https://code.claude.com/docs/en/settings-reference (`permissions.allow`, `permissions.ask`, `allowManagedPermissionRulesOnly`), checked 2026-12-26.
- opencode: https://opencode.ai/docs/mcp-servers/ and https://opencode.ai/docs/permissions/ (every tool is allowed by default), checked 2026-12-26.
- Change folder: `openspec/changes/archive/2026-12-26-7-mcp-mcp-server-exposing-sessions-ask-and-knowledge-tools-to-agents/design.md`, D1 and P.
