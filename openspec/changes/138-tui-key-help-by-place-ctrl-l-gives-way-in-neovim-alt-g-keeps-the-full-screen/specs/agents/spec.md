## MODIFIED Requirements

### Requirement: alt-g switches between the code and the agent

`alt-g` SHALL move the focus from the code to the agent below it, from the agent to the code above it, and from the list to the agent beside it, in every mode of Neovim and also while Neovim does not answer. When no agent is on screen, or no code is above the agent that has the focus, it SHALL do nothing (owner decision, issue #10, 2026-12-26, OD 6). When the code or the agent fills the window, `alt-g` between them SHALL keep the full screen: the pane it moves to SHALL fill the window instead. From the list it SHALL bring back the whole window, as `alt-w`, `alt-n` and `ctrl-h` to the list do (owner decision on #112, 2026-12-28; draft ADR 0058). When the full screen ends, the list, the code and the agent SHALL have the sizes they would have had without it.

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

#### Scenario: Full screen there and back

- **WHEN** a session's code and agent are shown, the code fills the window after `alt-s`, and the user presses `alt-g` twice
- **THEN** after the first press the agent fills the window above the key line and has the focus, and after the second the code fills it and has the focus

#### Scenario: The sizes after full screen

- **WHEN** the terminal is 80 by 24, a session's code and agent are shown, the user presses `alt-s` in the code, then `alt-g`, then `alt-s`
- **THEN** the list, the code and the agent are side by side, the list as wide as before `alt-s`, the code 10 lines high and the agent 11 (draft ADR 0037), and the agent has the focus

#### Scenario: From the list in full screen

- **WHEN** a session's code and agent are shown, the list fills the window after `alt-s`, and the user presses `alt-g`
- **THEN** the list, the code and the agent are side by side and the agent has the focus
