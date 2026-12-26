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
2. Under Claude Code's 10,000-token warning, measured.
3. Each agent's own limit, read from its settings at run time.
4. No budget.

Text from others:

1. Say it in the instructions and descriptions.
2. JSON, with every character that a reader cannot see escaped, and 1.
3. 2, and each body wrapped in markers with a random value.
4. Drop text that looks like an instruction.

## Decision outcome

Budget, chosen by the owner on issue #7, 2026-12-26: 2, **10,000 bytes, the rest in parts**. How an answer is cut is this record's proposal.

- The source is Claude Code's documented warning above 10,000 tokens and a measurement: with Claude Code 2.1.358 and 8,000 characters of each kind of text, the same for `claude-opus-5-6` and `claude-haiku-5-5`, 10,000 bytes are

  | Text | Bytes per token | Tokens |
  |---|---|---|
  | English | 3.72 | 2,686 |
  | notes as JSON | 2.53 | 3,946 |
  | Chinese | 2.84 | 3,526 |
  | hexadecimal | 1.53 | 6,522 |
  | a rare script (Ethiopic) | 1.39 | 7,199 |
  | emoji | 1.38 | 7,259 |
  | random base64 | 1.05 | 9,510 |

- Bytes, not characters, because a character of a rare script or an emoji takes several tokens. They are counted in the answer as the agent receives it, escapes included, for errors too, and the answer is sent once, as text.
- Whole sessions, results, links, tags and similar nodes are left out from the end of a list, and a search is asked again for as many results as fit, so that `notice` and `next_start` fit what is in the answer. `cut` says how much was left out and which call gets it. `search`, `sessions` and `neighbors` take `start`.
- A text that does not fit alone is cut between two characters, never inside one, and `get` takes `body_start`, a byte of the stored body, for the rest.

Open decision: text from others. The owner doubts that option 2 is robust and has asked for the scenarios. Recommended: 2. Every text stays inside its JSON string; the characters that the hub's `notice` escapes because a reader cannot see them appear as JSON escapes, so the value stays the stored one. Only `notice`, `next` and `cut` are aphelion's words to the agent.

### Consequences

- Good, because answers at the default numbers (0.5 to 5.5 KB measured) are never cut, and a large count comes in pages.
- Good, because a text cannot pose as another field or hide characters.
- Good, because the number needed no outside service.
- Bad, because an answer in English could be more than three times as large before the warning, so a long note in English comes in more parts than it had to.
- Bad, because the measurement holds for the models and the version it was made with.
- Bad, because no rule makes a model ignore an instruction in a note: the permission prompts (draft ADR 0046) and the record of who wrote it remain the last guard.

### Confirmation

- Tests check that every golden answer, a search for 50 results in a project of 200 notes, 40 sessions, and an answer with a very long title are valid JSON of at most 10,000 bytes, and that a long body in several scripts read in parts is the stored one.
- Tests send a body that tries to end its string, and titles with invisible characters.

## Pros and cons of the options

### 50,000 characters

- Good, because the source is documented.
- Bad, because the user may see Claude Code's 10,000-token warning on a large answer.

### Under the 10,000-token warning, measured

- Good, because neither a warning nor a file, and the number has a measurement.
- Bad, because the worst text decides the number for every text.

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
- The measurement: owner's comment on issue #7, 2026-12-26, a real session with a stub server in a throwaway folder, tokens from the usage that Claude Code reports.
- opencode `tool_output.max_bytes` 51,200: https://opencode.ai/docs/config/, checked 2026-12-26; not said whether it applies to MCP tools.
- Experiment 2, sizes of real answers, 2026-12-26: change folder `openspec/changes/7-mcp-mcp-server-exposing-sessions-ask-and-knowledge-tools-to-agents/design.md`, "What was tried and read", D4 and D5.
- The `notice` rule: knowledge requirement "A coming replacement comes with a statement at the top"; draft ADR 0045.
