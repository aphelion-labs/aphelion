## MODIFIED Requirements

### Requirement: Keys

`j` and the down arrow SHALL select the next session, `k` and the up arrow the previous one, `enter` SHALL open the selected session's code, `ctrl-l` SHALL move to the code, `alt-s` SHALL show the list full screen and back, `?` SHALL show the key help, and `q` and `ctrl+c` SHALL quit; the requirements below say how, and what changes while the key help is shown. The list SHALL answer to no other key but `alt-w`, `a`, `alt-g`, `alt-n` and, in the key help, `esc`.

#### Scenario: Other keys do nothing

- **WHEN** the list is open and the user presses `g`, `G` or `/`
- **THEN** the screen does not change (owner decision, #9, 2026-12-25; keys added since: #79 `enter`, `ctrl-l` and `alt-s` (ADR 0022), #111 `alt-w`, #10 `a`, `alt-g` and `alt-n`, #138 `esc` in the key help)

#### Scenario: Leave

- **WHEN** the list is open, the code of no session was opened, no agent was started, and the user presses `q`
- **THEN** the program exits with status 0 and the terminal leaves the alternate screen

#### Scenario: q in the key help

- **WHEN** the key help is shown, the code of no session was opened, no agent was started, and the user presses `q`
- **THEN** the help closes, the list is shown and the program keeps running

#### Scenario: Selection at the end

- **WHEN** the last session is selected and the user presses `j`
- **THEN** the last session stays selected

### Requirement: The key help lists every active key

The key help SHALL list every key of the window, each in the group of the place where it works and with what it does there, whatever screen of the list it was opened from, and no key that is only planned (issue #138; owner decision on #112, 2026-12-28). The groups, their order, their keys and the texts SHALL be those of the scenario "The groups, their keys and texts".

#### Scenario: The groups, their keys and texts

- **WHEN** the key help is shown
- **THEN** the groups follow in this order, each under its heading, with these keys in this order and these texts, which are the picture's that the owner chose for the window's look where the picture has the key (`moonfly/07-key-help.png` of issue #125):

| Group | Keys | Text |
|---|---|---|
| `Everywhere` | `alt-w` | to the list, from anywhere |
| | `alt-g` | to the agent; from the agent, to the code |
| | `alt-n` | to the next session that waits |
| | `alt-s` | this area over the whole window, and back |
| `In the list` | `j` `↓` | next session |
| | `k` `↑` | previous session |
| | `enter` | open its code |
| | `a` | start a new agent in a folder |
| | `ctrl-l` | from the list to the code |
| | `?` | this help; `esc`, `q` or `?` closes it |
| | `q` `ctrl+c` | quit |
| `In your code (normal mode)` | `ctrl-h` | to the split on the left; from the leftmost, to the list |
| | `ctrl-l` | to the split on the right; from the rightmost, Neovim's own |

#### Scenario: Help is complete

- **WHEN** a session's code and agent are shown and the user presses `?` in the list
- **THEN** the help shows the rule, then `Everywhere` with `alt-w`, `alt-g`, `alt-n` and `alt-s`, `In the list` with `j`, `↓`, `k`, `↑`, `enter`, `a`, `ctrl-l`, `?`, `q` and `ctrl+c`, and `In your code (normal mode)` with `ctrl-h` and `ctrl-l`, each with its text, and no other key

#### Scenario: Help with an empty list

- **WHEN** the hub lists no session and the user presses `?`
- **THEN** the help shows the same groups, keys and texts as with sessions

#### Scenario: Every key of the table

- **WHEN** a key is added to the window's one table of keys and has no group or text of the help
- **THEN** a test fails

### Requirement: ctrl-l moves from the list to the code

In the list, `ctrl-l` SHALL move the focus to the code when code is beside the list, also with an agent below it, to the agent when only an agent is, and do nothing otherwise; `ctrl-h` SHALL do nothing (ADR 0022). `ctrl-l` SHALL do so on every screen of the list: also while no daemon runs or the hub lists no session, from the key help, which it closes, and from the quit question, which it closes, so that the user can save what the question named.

#### Scenario: From the list to the code

- **WHEN** the code of a session is open, the list has the focus and the user presses `ctrl-l`
- **THEN** the code has the focus

#### Scenario: Code and agent on screen

- **WHEN** a session's code and agent are shown, the agent had the focus before the list, and the user presses `ctrl-l` in the list
- **THEN** the code has the focus

#### Scenario: Only an agent on screen

- **WHEN** the Neovim of the shown session has ended, its agent runs beside the list and the user presses `ctrl-l` in the list
- **THEN** the agent has the focus

#### Scenario: Without a daemon

- **WHEN** code is beside the list, the list has the focus, the daemon has stopped and the user presses `ctrl-l`
- **THEN** the code has the focus

#### Scenario: From the key help

- **WHEN** a session's code is open, the key help is shown and the user presses `ctrl-l`
- **THEN** the help closes, the list and the code are side by side, and the code has the focus

#### Scenario: From the quit question

- **WHEN** the quit question is shown and the user presses `ctrl-l`
- **THEN** the question closes, everything keeps running and the code has the focus

#### Scenario: No code open

- **WHEN** no code and no agent is shown and the user presses `ctrl-l` in the list
- **THEN** the screen does not change

### Requirement: ctrl-h and ctrl-l in Neovim go through its splits first

In Neovim's normal mode, `ctrl-h` SHALL move to Neovim's split on the left, and from the leftmost split to the list; `ctrl-l` SHALL move to the split on the right (ADR 0022), and from the rightmost do what the requirement "ctrl-l in Neovim's rightmost split works as without aphelion" says. aphelion SHALL add these two keys to the Neovims it starts, in normal mode only, after the user's configuration has loaded. In every other mode they keep their meaning in the user's Neovim.

#### Scenario: Neovim's splits first

- **WHEN** the session's Neovim has two splits side by side, the cursor is in the right one in normal mode and the user presses `ctrl-h` twice
- **THEN** the first press moves to the left split and the second moves the focus to the list

#### Scenario: Insert mode

- **WHEN** the session's Neovim is in insert mode and the user presses `ctrl-h`
- **THEN** the focus stays in Neovim and Neovim handles the key as it would without aphelion

#### Scenario: A split on the right

- **WHEN** the session's Neovim has two splits side by side, the cursor is in the left one in normal mode, and the user's configuration maps `ctrl-l` in normal mode
- **THEN** `ctrl-l` moves the cursor to the right split and the user's mapping does not run

### Requirement: alt-s is full screen and back

`alt-s` SHALL show the pane with the focus over the whole window, except the key line, and `alt-s` again SHALL bring back the window as it was. It SHALL work in the list, in Neovim in every mode and in an agent (ADR 0022). Moving the focus to another pane SHALL bring back the whole window, except `alt-g` between the code and the agent, which keeps the full screen (agents requirement "alt-g between the code and the agent keeps the full screen"; owner decision on #112, 2026-12-28).

#### Scenario: Full screen and back

- **WHEN** the code has the focus, Neovim is in insert mode and the user presses `alt-s` twice
- **THEN** after the first press the code fills the window above the key line, and after the second the list and the code are side by side as before

#### Scenario: Leaving full screen by moving

- **WHEN** the code fills the window and the user presses `ctrl-h` in Neovim's leftmost split in normal mode
- **THEN** the list and the code are side by side and the list has the focus

#### Scenario: The agent in full screen

- **WHEN** an agent has the focus and the user presses `alt-s`
- **THEN** the agent fills the window above the key line and receives no key

#### Scenario: Switching in full screen

- **WHEN** a session's code and agent are shown, the code fills the window and the user presses `alt-g`
- **THEN** the agent fills the window above the key line and has the focus

### Requirement: One line shows aphelion's keys

The window's last line SHALL always show the keys that aphelion claims in the pane with the focus, each with what it does, and SHALL change when the focus moves (ADR 0022). The line SHALL stay in full screen, SHALL tell keys and words apart (window-look spec), and SHALL be cut at the right with `…` when the window is narrower than it (requirement "Rows fit the terminal"). While a question or the key help is shown, it SHALL show only their keys instead (draft ADRs 0054 and 0058).

#### Scenario: In full screen

- **WHEN** the code fills the window after `alt-s`
- **THEN** the last line still shows the keys

#### Scenario: A question

- **WHEN** the quit question is shown
- **THEN** the last line names `y` and `any other key` and none of the list's keys

#### Scenario: The key help

- **WHEN** the key help is shown
- **THEN** the last line reads `esc q ? close` and names none of the list's other keys

## ADDED Requirements

### Requirement: The key help starts with the rule of its groups

The key help's first line SHALL be the rule that the groups teach: "`alt` with a letter is aphelion's and works everywhere; every other key belongs to the area you are in." Then the groups SHALL follow (owner decision on #112, 2026-12-28; draft ADR 0058).

#### Scenario: The rule above the groups

- **WHEN** the terminal is 180 by 48 and the user presses `?`
- **THEN** the help's first line is the rule, and `Everywhere` is the first heading below it

### Requirement: The key help explains what a session does

Under the heading `What a session does`, the key help SHALL show each state of ADR 0053's table with its icon and its word, in its colour, and the picture's text (`moonfly/07-key-help.png` of issue #125): `wants your permission`, `wants your answer`, `is at work`, `a word of the agent's own` for a status aphelion does not know, `idle for more than a minute`, `has finished its turn`, `has ended`, and `only its code is still here` for open code.

#### Scenario: Every state

- **WHEN** the terminal is 180 by 48 and the user presses `?`
- **THEN** `What a session does` stands above every state of ADR 0053's table, a status aphelion does not know and open code among them, each with its icon, its word and its text

### Requirement: The key help tells headings, keys and texts apart

In the key help, headings SHALL be bold in the strong text, key names bold in blue and texts in the normal text, on the details' surface (window-look requirement "Each colour has one meaning").

#### Scenario: A heading, a key and its text

- **WHEN** the key help is shown in colour
- **THEN** `Everywhere` is bold in the strong text, `alt-w` bold in blue and `to the list, from anywhere` in the normal text, all on the details' surface

### Requirement: ctrl-l in Neovim's rightmost split works as without aphelion

In Neovim's normal mode, `ctrl-l` in the rightmost split SHALL do what it does in that Neovim without aphelion: the user's own normal-mode mapping of `ctrl-l` where the user's configuration made one, and otherwise Neovim's own `ctrl-l`, which redraws the screen and, by Neovim's default mapping, clears the search highlighting (owner decision on #112, 2026-12-28; draft ADR 0058).

#### Scenario: One split clears the search highlighting

- **WHEN** the session's Neovim has one split, the user's configuration does not map `ctrl-l`, a search has highlighted its matches, and the user presses `ctrl-l` in normal mode
- **THEN** the matches are no longer highlighted, the focus stays in the code and the panes do not change

#### Scenario: The user's own mapping

- **WHEN** the user's configuration maps `ctrl-l` in normal mode to a command of its own, the session's Neovim has one split, and the user presses `ctrl-l` in normal mode
- **THEN** that command runs and the focus stays in the code

### Requirement: The key help fills the window

While the key help is shown, the list's pane SHALL fill the window above the key line, also while code and an agent are open, so that no text of the help is cut at 80 columns and wider (issue #138; owner decision on #112, 2026-12-28). The panes beside the list SHALL keep running, and their programs SHALL receive no key while the help is shown.

#### Scenario: Over code and agent at 80x24

- **WHEN** the terminal is 80 by 24, a session's code and agent are shown, and the user presses `?` in the list
- **THEN** the help fills the 22 rows between the list's title bar and the key line across all 80 columns, every key and its text is shown whole, and no line ends in `…`

### Requirement: Closing the key help brings back the window as it was

Closing the help with `esc`, `q` or `?` SHALL bring back the window as it was before the help: the same panes with the same sizes, and the list over the whole window if it filled it before (issue #138). Whatever else ends the full screen of the list's pane or moves the focus out of the list SHALL close the help.

#### Scenario: Back as before

- **WHEN** the terminal is 80 by 24, a session's code and agent are shown, and the user presses `?` and then `esc`
- **THEN** the list, the code and the agent are side by side as before, the list as wide as before, the code 10 lines high and the agent 11 (draft ADR 0037), and the list has the focus

#### Scenario: The list was in full screen

- **WHEN** code is shown, the list fills the window after `alt-s`, and the user presses `?` and then `?`
- **THEN** the list still fills the window and shows the sessions

#### Scenario: Leaving with alt-g

- **WHEN** a session's code and agent are shown, the key help is shown and the user presses `alt-g`
- **THEN** the help is closed, the list, the code and the agent are side by side, and the agent has the focus

### Requirement: The key help takes the list's keys

While the key help is shown, `esc`, `q` and `?` SHALL close it and do nothing else, so `q` SHALL NOT quit, and every other key of the list but `ctrl-l` and `ctrl+c`, `j`, `k`, the arrows, `enter` and `a` among them, SHALL do nothing (issue #138; owner decision on #112, 2026-12-28; draft ADR 0058).

#### Scenario: esc closes

- **WHEN** the key help is shown and the user presses `esc`
- **THEN** the list is shown with the same session selected, and nothing else changes

#### Scenario: The list's keys do nothing

- **WHEN** the key help is shown and the user presses `j`, `enter` and `a`
- **THEN** the help is still shown, no code was opened, no question is asked, and after `?` the same session is selected as before

### Requirement: The window's own keys still work from the key help

While the key help is shown, `ctrl-l` SHALL close it and move the focus as the requirement "ctrl-l moves from the list to the code" says, `ctrl+c` SHALL quit as in the list, and the window's `alt` keys SHALL do what they do everywhere; those that move the focus or end the full screen close the help (requirement "Closing the key help brings back the window as it was").

#### Scenario: alt-n

- **WHEN** the key help is shown, session B with an agent of the window waits, and the user presses `alt-n`
- **THEN** the help is closed and B's agent has the focus

#### Scenario: ctrl+c quits

- **WHEN** the key help is shown, the code of no session was opened, no agent was started, and the user presses `ctrl+c`
- **THEN** the program exits with status 0

### Requirement: The states stand beside the keys where there is room

The states SHALL stand to the right of the keys where both fit side by side with no text wrapped, and otherwise below the keys (issue #138).

#### Scenario: Beside the keys

- **WHEN** the terminal is 180 by 48 and the user presses `?`
- **THEN** `What a session does` and its states stand to the right of the keys, with the empty rows between the groups

#### Scenario: Below the keys

- **WHEN** the terminal is 100 by 40 and the user presses `?`
- **THEN** `What a session does` and its states stand below the keys, with the empty rows between the groups

### Requirement: The key help leaves out empty rows first, then the states, then the rule

Short of rows, the help SHALL leave out the empty rows where that makes everything fit (window-look requirement "Short of rows, the parts stay apart longest"), otherwise the states, whole, and then the rule, each time keeping the empty rows that then fit (issue #138; owner's comment on #138, 2026-12-28; draft ADR 0058).

#### Scenario: Without the empty rows

- **WHEN** the terminal is 80 by 30 and the user presses `?`
- **THEN** the rule, every key and every state are shown, and no row between them is empty

#### Scenario: At 80x24

- **WHEN** the terminal is 80 by 24 and the user presses `?`
- **THEN** the rule and every key are shown with the empty rows between the groups, and no state is shown

#### Scenario: Without the rule

- **WHEN** the terminal is 80 by 19 and the user presses `?`
- **THEN** every key is shown whole, the rule and the states are not, and no row ends in `…`

### Requirement: A key help cut by the height ends with a sign

No key SHALL be left out for the states, the rule or the empty rows. Where even the keys do not fit without them, the help SHALL show the rows of keys that fit and end the last one with `…` (requirement "Details cut by the height end with a sign").

#### Scenario: A very short terminal

- **WHEN** the terminal is 80 by 12 and the user presses `?`
- **THEN** the help shows no rule, no empty row and no state, its last row ends in `…`, and no line is wider than 80 columns
