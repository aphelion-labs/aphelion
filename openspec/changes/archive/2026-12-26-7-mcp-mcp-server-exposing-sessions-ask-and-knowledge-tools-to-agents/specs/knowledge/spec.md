## ADDED Requirements

### Requirement: A search result says who wrote it

Every result of a search, and every node listed as hidden, SHALL hold `written_by` with the `agent` and `session` that wrote the node and `at`, the time the hub recorded it, so that a reader can judge a note by its origin (owner decision, issue #7, 2026-12-26; draft ADR 0048). `session` SHALL be left out when the node was stored without one. `get` answers with the whole provenance as before.

#### Scenario: Result with its origin

- **WHEN** agent `claude-code` wrote `dec-1` in session `s-41` at 2026-12-26T09:14:02Z, agent `codex` replaced it later, and a client searches for it in the view `history`
- **THEN** the result of `dec-1` holds `written_by` with agent `claude-code`, session `s-41` and `at` 2026-12-26T09:14:02Z

#### Scenario: Hidden node

- **WHEN** a current search lists a superseded node under `hidden`
- **THEN** that node holds its `written_by` too

#### Scenario: Imported without a session

- **WHEN** a node was stored by a call from the source `import` that gave no session, and a search returns it
- **THEN** its `written_by` holds the agent and the time, and no `session`
