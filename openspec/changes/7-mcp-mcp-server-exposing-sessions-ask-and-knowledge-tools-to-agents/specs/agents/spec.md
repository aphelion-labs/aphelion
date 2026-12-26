## MODIFIED Requirements

### Requirement: The adapter says how its agent starts

The agent SHALL be the one of the selected session's adapter, Claude Code for every session today and when no session is selected, and SHALL start as that adapter says (ADR 0009, ADR 0013). It SHALL get nothing but aphelion's hooks, aphelion's tools and the rule that lets them run, so the user's own settings decide the rest (owner decisions, issue #10, OD 5, and issue #7, 2026-12-26). When its program is not on `PATH`, the folder question SHALL say so, name the program and start nothing.

#### Scenario: Only hooks and tools

- **WHEN** the user starts an agent
- **THEN** the stand-in for `claude` receives `--settings` with aphelion's hooks and the rule for aphelion's tools, `--mcp-config` with the server `aphelion`, and no other argument

#### Scenario: No agent program

- **WHEN** `claude` is not on `PATH` and the user presses `a` and then `enter`
- **THEN** the question says that `claude` was not found, and no process and no pane was started

### Requirement: The user's agent settings stay as they are

aphelion SHALL NOT create, change or delete any file of the agent's settings, of the user's or of a project's, and SHALL NOT turn off or replace any hook or permission rule of the user's. aphelion's hooks, and the rule that lets its own tools run, SHALL add to the user's own (ADR 0022; owner decision, issue #7, 2026-12-26).

#### Scenario: The user's settings unchanged

- **WHEN** the user's Claude Code settings hold a hook of their own and the user starts an agent
- **THEN** every file under the user's Claude Code folder and the project's `.claude` folder is byte for byte as before, and the agent's `--settings` holds only aphelion's hooks and the rule for aphelion's tools
