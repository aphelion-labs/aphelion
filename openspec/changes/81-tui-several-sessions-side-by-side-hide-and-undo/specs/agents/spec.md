## MODIFIED Requirements

### Requirement: alt-n goes to the next agent that waits

`alt-n` SHALL work in the list, in Neovim in every mode and in an agent (ADR 0022). It SHALL take the sessions whose status begins with `waiting`, in the list's order, starting after the selected session and wrapping round, and select and show the one it goes to (side-by-side requirement "alt-n replaces the session used last"): for a session with an agent of the window, its code and agent, with the focus in the agent. In full screen it SHALL first bring back the whole window.

#### Scenario: Twice

- **WHEN** sessions A and B, both with an agent of the window, wait in that order in the list, the selected session is above A, the focus is in Neovim in insert mode, and the user presses `alt-n` twice
- **THEN** after the first press A's agent has the focus, and after the second B's agent has the focus

#### Scenario: From an agent

- **WHEN** A is selected and its agent has the focus, and session B, above A in the list and with an agent of the window, waits
- **THEN** `alt-n` moves the focus to B's agent

#### Scenario: From full screen

- **WHEN** the code of session A fills the window, session B, with an agent of the window, waits, and the user presses `alt-n`
- **THEN** the list, B's code and B's agent are on screen, and B's agent has the focus

### Requirement: In an agent every other key is the agent's

With the focus in an agent, every key SHALL go to the agent except aphelion's `alt` keys: `alt-g`, `alt-n`, `alt-s`, `alt-w`, `alt-x` and `alt-z`. In Neovim and in an agent aphelion SHALL NOT take `ctrl-j` or `ctrl-k` (owner decision, issue #10, 2026-12-26, OD 6; ADR 0044, which changes these two keys of ADR 0022; `alt-x` and `alt-z`: ADR 0022, issue #81).

#### Scenario: The ctrl keys

- **WHEN** the agent has the focus and the user presses `ctrl-h`, `ctrl-j`, `ctrl-k` and `ctrl-l`
- **THEN** the agent receives all four and the focus stays in the agent

#### Scenario: Neovim keeps ctrl-j and ctrl-k

- **WHEN** the user's Neovim configuration maps `ctrl-j` in normal mode and the user presses it with an agent on screen
- **THEN** the user's own mapping runs and the focus stays in the code

#### Scenario: ctrl-v reaches the agent

- **WHEN** the agent has the focus and the user presses `ctrl-v`
- **THEN** the agent receives it, and what is on screen does not change

### Requirement: alt-g switches between the code and the agent

`alt-g` SHALL move the focus from the code to the agent below it, from the agent to the code above it, and from the list to the agent of the session used last (requirement "alt-g stays in its column"), in every mode of Neovim and also while Neovim does not answer. When no agent is on screen, or no code is above the agent that has the focus, it SHALL do nothing (owner decision, issue #10, 2026-12-26, OD 6; from the list: owner decision, issue #81, 2026-12-28, OD 7).

#### Scenario: There and back

- **WHEN** a session's code and agent are shown, Neovim is in insert mode and the user presses `alt-g` twice
- **THEN** after the first press the agent has the focus, after the second the code has it, and Neovim is still in insert mode

#### Scenario: From the list

- **WHEN** a session's code and agent are shown, the list has the focus and the user presses `alt-g`
- **THEN** the agent has the focus

#### Scenario: A Neovim that hangs

- **WHEN** a session's code and agent are shown, its Neovim runs a loop that reads no key and has the focus, and the user presses `alt-g`
- **THEN** the agent has the focus

#### Scenario: No agent

- **WHEN** the code of a session started elsewhere has the focus and the user presses `alt-g`
- **THEN** the focus stays in the code

#### Scenario: No code

- **WHEN** the Neovim of a session has ended, its agent has the focus and the user presses `alt-g`
- **THEN** the focus stays in the agent and the agent receives no key

## ADDED Requirements

### Requirement: Each session on screen keeps its agent below its code

Every session on screen that has an agent of the window SHALL show that agent below its own code, in its own column and as wide as its code, also while other sessions are on screen; no agent pane SHALL be shared between sessions or follow the focus (owner decision, issue #81, 2026-12-28, which amends ADR 0022; draft ADR 0061). Each column SHALL share its height between its code and its agent as the requirement "The agent stands below its code" says.

#### Scenario: Two sessions with agents

- **WHEN** the window is 160 by 40 and sessions A and B, each with an agent of the window, are on screen
- **THEN** A's agent stands below A's code and B's agent below B's code, each column's code 18 lines high and its agent 19, each below its title line

#### Scenario: The focus moves

- **WHEN** sessions A and B, each with an agent of the window, are on screen, A's agent has the focus, and the user moves the focus to B's code
- **THEN** A's agent still stands below A's code and shows A's agent, and B's agent stands below B's code

### Requirement: Each agent's title names its own session

With several sessions on screen, each agent's title bar SHALL name its own session and say what its session does, as the requirements "The agent's title names its session" and "The agent's title says what its session does" say, whichever area has the focus, after `enter`, `ctrl-v`, `alt-n`, `alt-x` or `alt-z` changed what is on screen, and after its process got a new session (owner decision, issue #81, 2026-12-28, which replaces the issue's criterion of one agent pane that follows the focus).

#### Scenario: Two titles

- **WHEN** sessions `review-53`, `working`, and `9-tui-list`, `waiting: question`, each with an agent of the window, are on screen and the list has the focus
- **THEN** the agent below `review-53`'s code names `review-53` and `working`, and the agent below `9-tui-list`'s code names `9-tui-list` and shows `question` as a yellow badge

#### Scenario: After alt-n and alt-z

- **WHEN** sessions A and B, each with an agent of the window, are on screen, B was used last, session C with an agent of the window waits, and the user presses `alt-n` and then `alt-z`
- **THEN** after `alt-n` the agent in B's former column names C, and after `alt-z` it names B again, while A's agent names A throughout

#### Scenario: After /clear

- **WHEN** sessions A and B, each with an agent of the window, are on screen and A's agent gets the new session D with the same process
- **THEN** the agent below A's former code names D, and B's agent still names B

### Requirement: alt-g stays in its column

With several sessions on screen, `alt-g` SHALL move the focus only between the code and the agent of the session whose column has the focus, and do nothing in a column without an agent. From the list it SHALL go to the agent of the session used last (side-by-side requirement "The session used last"), or, when it shows none, of the one used before it that shows one, so that `alt-w` and then `alt-g` lead back (owner decision, issue #81, 2026-12-28; draft ADR 0061, OD 7).

#### Scenario: In the right column

- **WHEN** sessions A and B, each with an agent of the window, are on screen in that order, B's code has the focus and the user presses `alt-g`
- **THEN** B's agent has the focus

#### Scenario: From the list

- **WHEN** sessions A and B, each with an agent of the window, are on screen in that order, B was used last, the list has the focus and the user presses `alt-g`
- **THEN** B's agent has the focus

#### Scenario: Back with alt-w and alt-g

- **WHEN** sessions A, B and C, each with an agent of the window, are on screen in that order, B's agent has the focus, and the user presses `alt-w` and then `alt-g`
- **THEN** after `alt-w` the list has the focus, and after `alt-g` B's agent has it again

#### Scenario: The session used last shows no agent

- **WHEN** sessions A and B are on screen in that order, A with an agent of the window and B started elsewhere, the focus was in A's agent and then in B's code, and the user presses `alt-w` and then `alt-g`
- **THEN** A's agent has the focus

#### Scenario: A column without an agent

- **WHEN** sessions A and B are on screen, B was started elsewhere, B's code has the focus and the user presses `alt-g`
- **THEN** the focus stays in B's code

### Requirement: In a narrow title the state keeps its icon

Where the agent's title bar has no room for everything, whole items SHALL leave it, one after the other: the folder; the word `Agent`; the state's word, whose icon SHALL stay on the ground it had, yellow while the session waits. Then the name SHALL be shortened at the right with `…`, and leave where not one character of it fits. The agent's icon and the state's SHALL never leave, and nothing SHALL be cut inside the state (owner, issue #81, 2026-12-29; draft ADR 0061).

#### Scenario: The word Agent leaves first

- **WHEN** an agent's title has room for its icon, the session's name and the state with its word, but not for `Agent` too
- **THEN** it shows the agent's icon without `Agent`, the whole name, and the state's icon and word

#### Scenario: Two agents side by side

- **WHEN** the agents of sessions A and B are on screen side by side, A waits on a question and B on a permission, and each title has room for the two icons and the session's name, but not for the state's word
- **THEN** each title shows the agent's icon, the whole name and the icon of its state on a yellow badge, and no part of a word that left

#### Scenario: Narrower still

- **WHEN** the window is then made so narrow that a title has no room for the whole name between the two icons
- **THEN** the title shows the start of the name with `…` and the state's icon after it, and once the window is wide again `Agent`, the whole name and the state's word

#### Scenario: Not one character of the name

- **WHEN** an agent's title has less room than the two icons, one character of the name and `…` need
- **THEN** it shows the agent's icon and the state's, and no name

#### Scenario: A name with tmux's signs

- **WHEN** the agent of a session named `a#b,c}d#{x}#[fg=red]` is shown in a title too narrow for the name
- **THEN** the title shows the start of exactly that text with `…`, and no colour changes with it
