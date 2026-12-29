## MODIFIED Requirements

### Requirement: Keys

`j` and the down arrow SHALL select the next session, `k` and the up arrow the previous one, `enter` SHALL open the selected session's code, `ctrl-v` open it beside another, `ctrl-l` move to the code, `alt-s` show the list full screen and back, `?` show the key help, and `q` and `ctrl+c` quit; the requirements below say how, and what changes while the key help is shown. The list SHALL answer to no other key but `alt-w`, `a`, `d`, `alt-g`, `alt-n`, `alt-z` and, in the key help, `esc`.

#### Scenario: Other keys do nothing

- **WHEN** the list is open and the user presses `g`, `G` or `/`
- **THEN** the screen does not change (owner decision, #9, 2026-12-25; keys added since: #79 `enter`, `ctrl-l` and `alt-s` (ADR 0022), #111 `alt-w`, #10 `a`, `alt-g` and `alt-n`, #138 `esc` in the key help, #80 `d` (capability `changes`), #81 `ctrl-v` and `alt-z` (capability `side-by-side`))

#### Scenario: Leave

- **WHEN** the list is open, the code of no session was opened, no agent was started, and the user presses `q`
- **THEN** the program exits with status 0 and the terminal leaves the alternate screen

#### Scenario: q in the key help

- **WHEN** the key help is shown, the code of no session was opened, no agent was started, and the user presses `q`
- **THEN** the help closes, the list is shown and the program keeps running

#### Scenario: Selection at the end

- **WHEN** the last session is selected and the user presses `j`
- **THEN** the last session stays selected

#### Scenario: alt-x in the list

- **WHEN** the list has the focus, sessions A and B are on screen, and the user presses `alt-x`
- **THEN** A and B are still on screen and the list has the focus

### Requirement: The key help lists every active key

The key help SHALL list every key of the window, each in the group of the place where it works and with what it does there, whatever screen of the list it was opened from, and no key that is only planned (issue #138; owner decision on #112, 2026-12-28). The groups, their order, their keys and the texts SHALL be those of the scenario "The groups, their keys and texts".

#### Scenario: The groups, their keys and texts

- **WHEN** the key help is shown
- **THEN** the groups follow in this order, each under its heading, with these keys in this order and these texts, which are the picture's that the owner chose for the window's look where the picture has the key (`moonfly/07-key-help.png` of issue #125), and, for `ctrl-v`, `alt-x` and `alt-z` and the changed texts of `alt-g`, `ctrl-h` and `ctrl-l`, issue #81 (owner, 2026-12-28; draft ADR 0061, OD 6 and OD 7):

| Group | Keys | Text |
|---|---|---|
| `Everywhere` | `alt-w` | to the list, from anywhere |
| | `alt-g` | to the agent; from the list, the one used last; back to the code |
| | `alt-n` | to the next session that waits |
| | `alt-s` | this area over the whole window, and back |
| | `alt-x` | hide the code or the agent you are in |
| | `alt-z` | undo the latest alt-n or alt-x |
| `In the list` | `j` `↓` | next session |
| | `k` `↑` | previous session |
| | `enter` | open its code |
| | `ctrl-v` | open its code beside the session used last |
| | `a` | start a new agent in a folder |
| | `d` | show what changed in its folder |
| | `ctrl-l` | from the list to the code |
| | `?` | this help; `esc`, `q` or `?` closes it |
| | `q` `ctrl+c` | quit |
| `In your code (normal mode)` | `ctrl-h` | to the split on the left, then the session there, then the list |
| | `ctrl-l` | to the split on the right, then the session there, or Neovim's own |

#### Scenario: Help is complete

- **WHEN** a session's code and agent are shown and the user presses `?` in the list
- **THEN** the help shows the rule, then `Everywhere` with `alt-w`, `alt-g`, `alt-n`, `alt-s`, `alt-x` and `alt-z`, `In the list` with `j`, `↓`, `k`, `↑`, `enter`, `ctrl-v`, `a`, `d`, `ctrl-l`, `?`, `q` and `ctrl+c`, and `In your code (normal mode)` with `ctrl-h` and `ctrl-l`, each with its text, and no other key

#### Scenario: Help with an empty list

- **WHEN** the hub lists no session and the user presses `?`
- **THEN** the help shows the same groups, keys and texts as with sessions

#### Scenario: Every key of the table

- **WHEN** a key is added to the window's one table of keys and has no group or text of the help
- **THEN** a test fails

### Requirement: The list stands beside the code

While the code or the agent of a session is shown, the window SHALL show the list's pane on the left and the sessions on screen on its right. The list's pane SHALL be as wide as its rows on screen need, their marks, the longest name and the widest status, and one space, but at most a third of the window's width, rounded down; past that, the names SHALL give way first. The sessions on screen SHALL take the rest. Owner decision, issue #79, 2026-12-25 (OD 1): the third is the owner's choice.

#### Scenario: 120 by 36

- **WHEN** the window is 120 by 36, the code of a session is open and the widest row of the list needs 41 columns
- **THEN** the list's pane is 40 columns wide, the longest name ends in `…`, every status is whole, and the code takes the other 79 columns beside the line between the panes

#### Scenario: 200 by 50

- **WHEN** the window is 200 by 50, the code of a session is open and the widest row of the list needs 41 columns
- **THEN** the list's pane is 42 columns wide, no name is cut, and the code takes the other 157 columns beside the line between the panes

#### Scenario: A long name

- **WHEN** the window is 120 by 36, the code of a session is open and one session's name makes its row need 70 columns
- **THEN** the list's pane is 40 columns wide and that name ends in `…`

#### Scenario: A long name on a wide window

- **WHEN** the window is 200 by 50, the code of a session is open and one session's name makes its row need 70 columns
- **THEN** the list's pane is 66 columns wide and that name ends in `…`

#### Scenario: Two sessions keep the list's width

- **WHEN** the window is 120 by 36, the widest row of the list needs 41 columns, and sessions A and B are on screen
- **THEN** the list's pane is 40 columns wide, and A and B share the other 80 columns, the lines between the panes included

### Requirement: Enter opens the session's code in its own Neovim

`enter` in the list SHALL show the code of the selected session in the user's own Neovim, with the user's own configuration, in the place of the session used last, or beside the list when no session is on screen (side-by-side requirement "The session used last"), and SHALL move the focus there. When that session's Neovim already runs, `enter` SHALL show it and start no other. The Neovim of the session that was in that place before SHALL keep running out of sight.

#### Scenario: First open

- **WHEN** the code of no session is open and the user presses `enter` on session A
- **THEN** a Neovim whose working folder is A's `cwd` is shown beside the list and has the focus

#### Scenario: The user's own setup

- **WHEN** the user's Neovim configuration sets a global variable and the user opens a session's code
- **THEN** that Neovim has the variable set

#### Scenario: Open again

- **WHEN** session A's Neovim runs out of sight and the user presses `enter` on A
- **THEN** A's Neovim is shown and the number of Neovim processes of the window does not change

### Requirement: ctrl-h and ctrl-l in Neovim go through its splits first

In Neovim's normal mode, `ctrl-h` SHALL move to the split on the left, from the leftmost split to the session on screen on the left, else to the list; `ctrl-l` SHALL move to the split on the right (ADR 0022), from the rightmost to the session on the right (draft ADR 0061, OD 6), else as the requirement "ctrl-l in Neovim's rightmost split works as without aphelion" says. aphelion SHALL add these two keys to the Neovims it starts, in normal mode only, after the user's configuration has loaded.

#### Scenario: Neovim's splits first

- **WHEN** the session's Neovim has two splits side by side, the cursor is in the right one in normal mode and the user presses `ctrl-h` twice
- **THEN** the first press moves to the left split and the second moves the focus to the list

#### Scenario: Insert mode

- **WHEN** the session's Neovim is in insert mode and the user presses `ctrl-h`
- **THEN** the focus stays in Neovim and Neovim handles the key as it would without aphelion

#### Scenario: A split on the right

- **WHEN** the session's Neovim has two splits side by side, the cursor is in the left one in normal mode, and the user's configuration maps `ctrl-l` in normal mode
- **THEN** `ctrl-l` moves the cursor to the right split and the user's mapping does not run

#### Scenario: From one session to the other

- **WHEN** sessions A and B are on screen in that order, each Neovim has one split, B's code has the focus in normal mode, and the user presses `ctrl-h` twice
- **THEN** after the first press A's code has the focus, and after the second the list has it

#### Scenario: To the session on the right

- **WHEN** sessions A and B are on screen in that order, A's Neovim has two splits side by side, its cursor is in the left one in normal mode, and the user presses `ctrl-l` twice
- **THEN** the first press moves to A's right split and the second moves the focus to B's code

#### Scenario: A session beside with only its agent

- **WHEN** sessions A and B are on screen in that order, B's Neovim has ended while its agent runs, A's code has the focus in its only split in normal mode, and the user presses `ctrl-l`
- **THEN** B's agent has the focus

### Requirement: ctrl-l in Neovim's rightmost split works as without aphelion

In Neovim's normal mode, `ctrl-l` in the rightmost split of the rightmost session on screen SHALL do what it does in that Neovim without aphelion: the user's own normal-mode mapping of `ctrl-l` where the user's configuration made one, and otherwise Neovim's own `ctrl-l`, which redraws the screen and, by Neovim's default mapping, clears the search highlighting (owner decisions on #112 and on #81, 2026-12-28; draft ADRs 0058 and 0061, OD 6).

#### Scenario: One split clears the search highlighting

- **WHEN** the session's Neovim has one split, the user's configuration does not map `ctrl-l`, a search has highlighted its matches, and the user presses `ctrl-l` in normal mode
- **THEN** the matches are no longer highlighted, the focus stays in the code and the panes do not change

#### Scenario: The user's own mapping

- **WHEN** the user's configuration maps `ctrl-l` in normal mode to a command of its own, the session's Neovim has one split, and the user presses `ctrl-l` in normal mode
- **THEN** that command runs and the focus stays in the code

#### Scenario: The rightmost session

- **WHEN** sessions A and B are on screen in that order, the user's configuration does not map `ctrl-l`, B's code has the focus in its only split in normal mode, and the user presses `ctrl-l`
- **THEN** the focus stays in B's code and the panes do not change

### Requirement: The key line names the keys of the pane with the focus

The key line SHALL name the keys that do something in the pane with the focus, in one fixed order, each as its key and a word, the `alt` keys together at the end after `alt:`; the key help keeps the full words (issue #10; ADR 0044). When the window is too narrow, whole items SHALL leave, the least important first, and no word SHALL be cut; the `alt` keys that do something there and `?` SHALL stay (draft ADR 0058). A key that does nothing there SHALL be left out (issue #125; draft ADR 0054).

#### Scenario: The order in the list

- **WHEN** the list has the focus and the window is made narrower
- **THEN** the items stand in the order `enter open`, `a new`, `d changes`, `ctrl-v beside`, `ctrl-l code`, `? keys`, `q quit` and the `alt` keys, and leave in the order `ctrl-l code`, `ctrl-v beside`, `q quit`, `d changes`, `a new`, `enter open` (owner, 2026-12-28; design.md of change 80, OD 5; `ctrl-v beside`: change 81)

#### Scenario: Focus in the list

- **WHEN** the list has the focus, a session's code and agent are shown, no step for `alt-z` is left, and the window is 120 columns wide
- **THEN** the last line of the window reads `enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: g agent n next s full`

#### Scenario: 80 columns

- **WHEN** the list has the focus, a session's code and agent are shown, no step for `alt-z` is left, and the window is 80 columns wide
- **THEN** the last line reads `enter open · a new · d changes · ? keys · q quit · alt: g agent n next s full`, whole, with tmux's space before it

#### Scenario: Focus in the list beside code

- **WHEN** the list has the focus, the code of a session started elsewhere is shown, no step for `alt-z` is left, and the window is 120 columns wide
- **THEN** the last line reads `enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: n next s full`

#### Scenario: A narrow window

- **WHEN** the list has the focus, a session's code and agent are shown, no step for `alt-z` is left, and the window is 60 columns wide
- **THEN** the last line reads `enter open · a new · ? keys · alt: g agent n next s full`

#### Scenario: The list alone

- **WHEN** no code and no agent is shown, no step for `alt-z` is left, and the window is 80 columns wide
- **THEN** the last line reads `enter open · a new · d changes · ? keys · q quit · alt: n next`, without `ctrl-l`, `ctrl-v` and `alt-g`, which do nothing there

#### Scenario: No session in the list

- **WHEN** the list has no row, because no daemon runs or the hub lists no session, no step for `alt-z` is left, and the window is 80 columns wide
- **THEN** the last line reads `a new · ? keys · q quit · alt: n next`, without `enter` and `d`, which need a selected row; it names them again once a session is listed

#### Scenario: Focus in the code

- **WHEN** the code has the focus, an agent is shown below it, no step for `alt-z` is left, and the window is 80 columns wide
- **THEN** the last line reads `ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide`

#### Scenario: Focus in the code without an agent

- **WHEN** the code of a session started elsewhere has the focus, no step for `alt-z` is left, and the window is 80 columns wide
- **THEN** the last line reads `ctrl-h ctrl-l splits, list · alt: w list n next s full x hide`

#### Scenario: The code in a narrow window

- **WHEN** the code has the focus, an agent is shown below it, no step for `alt-z` is left, and the window is 50 columns wide
- **THEN** the last line reads `alt: w list g agent n next s full x hide`, because `ctrl-h ctrl-l splits, list` leaves before the `alt` keys

#### Scenario: Focus in an agent

- **WHEN** an agent has the focus, its code is shown above it and no step for `alt-z` is left
- **THEN** the last line reads `alt: w list g code n next s full x hide`

#### Scenario: No word is cut

- **WHEN** the window is made narrower one column at a time, from 120 columns down to the width of the items that always stay
- **THEN** at every width each item of the last line is whole, and the line is not wider than the window

### Requirement: The details say how a waiting session is answered

For a session that waits, the details SHALL say how the user answers it (issue #125): `alt-g answer it` when `alt-g` in the list goes to its agent (agents requirement "alt-g stays in its column"), `enter show it, then alt-g answer it` when it has another agent of the window, on screen or not, and `Answer it in the terminal it runs in.` when the window did not start it. They SHALL follow each move of the focus without news from the hub.

#### Scenario: The key that answers

- **WHEN** session A, whose agent of the window is shown below its code, was used last, reads `waiting: question` and is selected
- **THEN** the details show `alt-g answer it` below A's latest activity, with `alt-g` in blue

#### Scenario: Another agent beside it

- **WHEN** sessions A and B, each with an agent of the window that waits, are on screen side by side, A was used last, and B is selected
- **THEN** the details show `enter show it, then alt-g answer it`, because `alt-g` would go to A's agent, and those keys lead to B's (issue #81)

#### Scenario: The focus moved since

- **WHEN** the user then goes to B's code and with `alt-w` back to the list, and the hub sends nothing
- **THEN** the details of B show `alt-g answer it`, and those of A `enter show it, then alt-g answer it`

#### Scenario: Started elsewhere

- **WHEN** a session that the window did not start reads `waiting: permission` and is selected
- **THEN** the details say `Answer it in the terminal it runs in.` below its latest activity

#### Scenario: Not waiting

- **WHEN** the selected session reads `working`
- **THEN** the details say nothing about how to answer it

### Requirement: The code's title names its session

The code's title bar SHALL show the code's icon, `Code`, the name of the session whose code it is, cleaned as the requirement "Text from sessions cannot control the terminal" says, and, where there is room, the icon of the folder and the session's folder in cyan (window-look requirement "Each area has a title bar"). The folder SHALL leave first, then the word `Code`, whose icon stays; then the name SHALL be cut at the right with `…`. When the session gets another name, the bar SHALL show it.

#### Scenario: Title

- **WHEN** the code of session `9-tui-list` in the folder `~/src/aphelion` is open and the bar has room
- **THEN** the code's title bar shows `Code`, `9-tui-list` and `~/src/aphelion`

#### Scenario: A session is renamed

- **WHEN** the code of session `9-tui-list` is open and the hub sends a list in which that session is called `tui-done`
- **THEN** the code's title bar shows `tui-done` with no key pressed

#### Scenario: A narrow bar

- **WHEN** the code's title bar has room for `Code` and the name but not for the folder
- **THEN** it shows `Code` and the whole name, and no folder

#### Scenario: A narrower bar

- **WHEN** the code's title bar has room for the code's icon and the name but not for `Code` too
- **THEN** it shows the icon and the whole name, and in a still narrower bar the icon and the start of the name with `…` (issue #81, as the agent's title: agents requirement "In a narrow title the state keeps its icon")

### Requirement: An editor the user ends leaves its place

When the user ends a Neovim on screen, say with `:q`, its pane SHALL close, and the session's agent of the window, when on screen and running, SHALL take its place in its column; otherwise the column SHALL close as the side-by-side requirement "After alt-x the rest of the window closes the gap" says, the list taking the whole window when no session is left. A later `enter` on that session SHALL start a new Neovim for it. A Neovim that ends out of sight SHALL be started again in the same way.

#### Scenario: :q

- **WHEN** session A's code is on screen, A has no agent of the window, and the user runs `:q` in its only window
- **THEN** the list takes the whole window and has the focus, and `enter` on A starts a new Neovim

#### Scenario: :q above an agent

- **WHEN** session A's code and running agent are on screen and the user runs `:q` in its only window
- **THEN** the agent takes the whole height beside the list, and `enter` on A starts a new Neovim above it

#### Scenario: :q in one of two sessions

- **WHEN** sessions A and B are on screen in that order, B has no agent of the window, and the user runs `:q` in B's only window
- **THEN** A takes the whole width beside the list, and A's code has the focus

### Requirement: The key help leaves out empty rows first, then the states, then the rule

Short of rows, the help SHALL leave out empty rows first: the one at its top, then those between the rule, the groups and the states, the lowest first, so that the parts stay apart longest from the top down (window-look requirement "Short of rows, the parts stay apart longest"). Where that is not enough it SHALL leave out the states, whole, and then the rule, each time keeping the empty rows that then fit (owner, #138 and #80, 2026-12-28; draft ADR 0058).

#### Scenario: The empty row at the top goes first

- **WHEN** the terminal is 80 by 37 and the user presses `?`
- **THEN** the help begins with the rule in its first row, every key and every state are shown, and an empty row stands between the rule, each group and the states

#### Scenario: Without the empty rows

- **WHEN** the terminal is 80 by 33 and the user presses `?`
- **THEN** the rule, every key and every state are shown, and no row between them is empty

#### Scenario: At 80x24

- **WHEN** the terminal is 80 by 24 and the user presses `?`
- **THEN** the rule stands in the help's first row and every key is shown, no row between them is empty, no state is shown, and the last key stands in the help's last row

#### Scenario: Without the rule

- **WHEN** the terminal is 80 by 22 and the user presses `?`
- **THEN** every key is shown whole, the rule and the states are not, and no row ends in `…`
