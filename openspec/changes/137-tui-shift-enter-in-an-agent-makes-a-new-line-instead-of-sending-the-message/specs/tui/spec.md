## ADDED Requirements

### Requirement: The window passes on keys in their long form

With tmux 3.5a or newer, when the terminal sends `shift-enter` or `ctrl-enter` and the program in the pane with the focus asked for extended keys, that program SHALL receive the key told apart from `enter`, also inside the user's tmux when that tmux passes such keys on. With tmux 3.2a to 3.5 the window SHALL pass no key on in its long form. aphelion's tmux SHALL NOT ask for the kitty keyboard protocol (owner decisions, #112 and #137, 2026-12-28; draft ADR 0059).

#### Scenario: shift-enter in an agent

- **WHEN** the window runs with tmux 3.5a or newer, the agent has the focus and has asked for extended keys, and the terminal sends `shift-enter` in its long form
- **THEN** the agent receives `shift-enter`, not `enter`

#### Scenario: ctrl-enter in an agent

- **WHEN** the window runs with tmux 3.5a or newer, the agent has the focus and has asked for extended keys, and the terminal sends `ctrl-enter` in its long form
- **THEN** the agent receives `ctrl-enter`, not `enter`

#### Scenario: An older tmux

- **WHEN** the window runs with tmux 3.2a to 3.5 and the agent, which asked for extended keys, has the focus
- **THEN** aphelion's tmux asks the terminal for no key in its long form, and the agent receives `shift-enter` and `ctrl-enter` as `enter`

#### Scenario: Inside the user's tmux

- **WHEN** `aphelion tui` runs with tmux 3.5a or newer inside the user's tmux, which has extended keys on and takes its terminal to have them, and the terminal sends `shift-enter` in its long form to an agent that asked for extended keys
- **THEN** the agent receives `shift-enter`, not `enter`

#### Scenario: A terminal that cannot send the key

- **WHEN** the terminal sends `shift-enter` as a plain carriage return, as GNOME Terminal does
- **THEN** the agent receives `enter`, as without aphelion

#### Scenario: No kitty protocol

- **WHEN** the window starts and a terminal shows it
- **THEN** aphelion's tmux sends the terminal no request to turn on the kitty keyboard protocol

### Requirement: Other keys arrive as before

A program that did not ask for extended keys SHALL receive `shift-enter` and `ctrl-enter` as `enter`, and the list SHALL read them as `enter`. `esc`, `enter`, `ctrl-j`, `alt-enter` and every key of aphelion SHALL do in the list, in Neovim and in an agent what they did before aphelion's tmux passed extended keys on, with the oldest tmux that aphelion accepts and with the newest tmux release (ADR 0025; draft ADR 0059).

#### Scenario: shift-enter in the list

- **WHEN** the list has the focus and the terminal sends `shift-enter` in its long form, with tmux 3.2a and with the newest tmux release
- **THEN** the list opens the selected session's code, as `enter` does

#### Scenario: aphelion's keys in an agent that asked

- **WHEN** an agent that asked for extended keys has the focus and the user presses `alt-g`, then `alt-w`
- **THEN** the focus moves to the code and then to the list, as before, and the agent receives neither key

#### Scenario: The agent's own keys

- **WHEN** an agent that asked for extended keys has the focus and the user presses `enter`, `ctrl-j`, `alt-enter` and `esc`
- **THEN** the agent receives each of the four keys as that key

#### Scenario: Neovim's keys

- **WHEN** the user's Neovim has the focus in insert mode and the user presses `ctrl-j`, `enter` and then `esc`
- **THEN** Neovim begins a new line twice and leaves insert mode at once, as before

#### Scenario: The oldest and the newest tmux

- **WHEN** the window runs with tmux 3.2a, and again with the newest tmux release
- **THEN** each scenario of this requirement holds with both
