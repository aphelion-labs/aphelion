---
title: "Agent tool answers stay under a measured size budget, are cut whole and say so, and keep text written by others as data"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #7, 2026-12-26
---

# 0048 Agent tool answers stay under a measured size budget, are cut whole and say so, and keep text written by others as data

## Context and problem statement

The hub has no largest answer: the caller chooses how many results it gets, and a body has no largest size (draft ADR 0030). The limit belongs to the agent tools (issue #3, owner decision 8). Notes, tags and session activity are written by other agents and people, and an agent in a downloaded folder can write into its own project. How large may an answer be, how is it cut, and what keeps text in it from acting as an instruction (owner, issue #7, 2026-12-26)?

## Decision drivers

- No number without a source or a measurement (ADR 0001).
- The agent gets the answer, not a file path and not a warning for its user.
- A cut answer is still valid and says how to get the rest.
- A text cannot leave its place in the answer or hide words from a reader.

## Considered options

Budget:

1. 50,000 characters, Claude Code's documented cap.
2. Under Claude Code's 10,000-token warning, in characters measured with Anthropic's token-counting endpoint.
3. Each agent's own limit, read from its settings at run time.
4. No budget.

Text from others:

1. Say it in the instructions and descriptions.
2. JSON, with every character that a reader cannot see escaped as in the hub's `notice`, and 1.
3. 2, and each body wrapped in markers with a random value.
4. Drop text that looks like an instruction.

## Decision outcome

Recommended, for the owner to decide: budget 2 and text 2.

- Open decision: the number of characters. It is measured once with Anthropic's token-counting endpoint on made-up answers of the sizes measured on 2026-12-26 and on a body of the hardest text to count, and recorded here with the text used and the date before it is used.
- Whole results, links or similar nodes are left out from the end. `notice`, `words`, `next` and the counts are kept. `cut` says how many were left out and which `start` gets the next ones.
- A body that alone does not fit is cut at a character boundary with `body_cut`, and `get` takes `body_start` for the rest.
- Every text stays inside its JSON string; characters that a reader cannot see appear as escapes, by the rule of the hub's `notice`. Only `notice` and `next` are aphelion's words to the agent.

### Consequences

- Good, because answers at the default numbers (0.5 to 5.5 KB measured) are never cut, and a large count comes in pages.
- Good, because a text cannot pose as another field or hide characters.
- Bad, because the measurement sends made-up text to an outside service once.
- Bad, because no rule makes a model ignore an instruction in a note: the agent's permission prompts and the record of who wrote it remain the last guard.

### Confirmation

- Tests check that every golden answer, and a search for 50 results in a project of 200 notes, is valid JSON within the budget, and that a long body read in parts is whole.
- Tests send a body that tries to end its string, and titles with invisible characters.

## Pros and cons of the options

### 50,000 characters

- Good, because the source is documented.
- Bad, because the user may see Claude Code's 10,000-token warning on a large answer.

### Under the 10,000-token warning, measured

- Good, because neither a warning nor a file, and the number has a measurement.
- Bad, because it needs one call to an outside service.

### Each agent's own limit

- Bad, because counting tokens offline is not possible, and it needs each agent's settings.

### No budget

- Bad, because a long body or a large count gives the agent a file path instead of an answer.

### Markers with a random value

- Bad, because the agent must be taught them, and JSON already gives each text its own field.

### Dropping text that looks like an instruction

- Bad, because it needs a judge of what an instruction is, and real notes would be lost.

## More information

- Claude Code output limits: https://code.claude.com/docs/en/mcp, "MCP output limits and warnings", checked 2026-12-26: a warning above 10,000 tokens; a file instead of the answer above 25,000 tokens (`MAX_MCP_OUTPUT_TOKENS`) or 50,000 characters.
- opencode `tool_output.max_bytes` 51,200: https://opencode.ai/docs/config/, checked 2026-12-26; not said whether it applies to MCP tools.
- Experiment 2, sizes of real answers, 2026-12-26: change folder `openspec/changes/7-mcp-mcp-server-exposing-sessions-ask-and-knowledge-tools-to-agents/design.md`, "What was tried and read", D4 and D5.
- The `notice` rule: knowledge requirement "A coming replacement comes with a statement at the top"; draft ADR 0045.
