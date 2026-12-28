## ADDED Requirements

### Requirement: alt-g between the code and the agent keeps the full screen

When the code or the agent fills the window, `alt-g` between them SHALL keep the full screen: the pane it moves to SHALL fill the window instead. From the list it SHALL bring back the whole window, as `alt-w`, `alt-n` and `ctrl-h` to the list do (owner decision on #112, 2026-12-28; draft ADR 0058). When the full screen ends, the list, the code and the agent SHALL have the sizes they would have had without it.

#### Scenario: Full screen there and back

- **WHEN** a session's code and agent are shown, the code fills the window after `alt-s`, and the user presses `alt-g` twice
- **THEN** after the first press the agent fills the window above the key line and has the focus, and after the second the code fills it and has the focus

#### Scenario: The sizes after full screen

- **WHEN** the terminal is 80 by 24, a session's code and agent are shown, the user presses `alt-s` in the code, then `alt-g`, then `alt-s`
- **THEN** the list, the code and the agent are side by side, the list as wide as before `alt-s`, the code 10 lines high and the agent 11 (draft ADR 0037), and the agent has the focus

#### Scenario: From the list in full screen

- **WHEN** a session's code and agent are shown, the list fills the window after `alt-s`, and the user presses `alt-g`
- **THEN** the list, the code and the agent are side by side and the agent has the focus
