## MODIFIED Requirements

### Requirement: Each state has an icon beside its word

Each session's row SHALL begin with an icon of its state and show its state as a word, and the details SHALL show the same icon before the name. An icon SHALL never stand without its word (owner, issue #125; critique problem 5), except that of the state in the title of an agent without room for the word (agents requirement "In a narrow title the state keeps its icon"). Each of the states of draft ADR 0053's table SHALL have an icon of its own. The marks `!` and `? ` SHALL no longer be drawn.

#### Scenario: States without colour

- **WHEN** `NO_COLOR` is set and the hub serves sessions with statuses `waiting: permission`, `working`, `idle` and `compacting`
- **THEN** each row starts with a different icon and shows its word, and none shows `!` or `? `

#### Scenario: A status aphelion does not know

- **WHEN** the hub serves a session with status `compacting`
- **THEN** its row shows the icon of a status aphelion does not know and the word `compacting`, unchanged
