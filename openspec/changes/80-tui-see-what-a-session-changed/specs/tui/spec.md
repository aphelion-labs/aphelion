## MODIFIED Requirements

### Requirement: Keys

`j` and the down arrow SHALL select the next session, `k` and the up arrow the previous one, `enter` SHALL open the selected session's code, `ctrl-l` SHALL move to the code, `alt-s` SHALL show the list full screen and back, `?` SHALL show the key help, and `q` and `ctrl+c` SHALL quit; the requirements below say how, and what changes while the key help is shown. The list SHALL answer to no other key but `alt-w`, `a`, `d`, `alt-g`, `alt-n` and, in the key help, `esc`.

#### Scenario: Other keys do nothing

- **WHEN** the list is open and the user presses `g`, `G` or `/`
- **THEN** the screen does not change (owner decision, #9, 2026-12-25; keys added since: #79 `enter`, `ctrl-l` and `alt-s` (ADR 0022), #111 `alt-w`, #10 `a`, `alt-g` and `alt-n`, #138 `esc` in the key help, #80 `d` (capability `changes`))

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
| | `d` | show what changed in its folder |
| | `ctrl-l` | from the list to the code |
| | `?` | this help; `esc`, `q` or `?` closes it |
| | `q` `ctrl+c` | quit |
| `In your code (normal mode)` | `ctrl-h` | to the split on the left; from the leftmost, to the list |
| | `ctrl-l` | to the split on the right; from the rightmost, Neovim's own |

#### Scenario: Help is complete

- **WHEN** a session's code and agent are shown and the user presses `?` in the list
- **THEN** the help shows the rule, then `Everywhere` with `alt-w`, `alt-g`, `alt-n` and `alt-s`, `In the list` with `j`, `↓`, `k`, `↑`, `enter`, `a`, `d`, `ctrl-l`, `?`, `q` and `ctrl+c`, and `In your code (normal mode)` with `ctrl-h` and `ctrl-l`, each with its text, and no other key

#### Scenario: Help with an empty list

- **WHEN** the hub lists no session and the user presses `?`
- **THEN** the help shows the same groups, keys and texts as with sessions

#### Scenario: Every key of the table

- **WHEN** a key is added to the window's one table of keys and has no group or text of the help
- **THEN** a test fails

### Requirement: One line shows aphelion's keys

The window's last line SHALL always show as many of aphelion's keys in the pane with the focus as fit, each with what it does, and SHALL change when the focus moves (ADR 0022; owner, #80). It SHALL stay in full screen and tell keys and words apart (window-look spec). Only when the items that always stay do not fit SHALL it be cut at the right with `…` ("Rows fit the terminal"). While a question or the key help is shown, it SHALL show only their keys (draft ADRs 0054 and 0058).

#### Scenario: In full screen

- **WHEN** the code fills the window after `alt-s`
- **THEN** the last line still shows the keys

#### Scenario: A question

- **WHEN** the quit question is shown
- **THEN** the last line names `y` and `any other key` and none of the list's keys

#### Scenario: The key help

- **WHEN** the key help is shown
- **THEN** the last line reads `esc q ? close` and names none of the list's other keys

#### Scenario: Too narrow for the keys that stay

- **WHEN** the list has the focus, a session's code and agent are shown, and the window is 30 columns wide
- **THEN** the last line begins with `? keys · alt: g agent`, ends in `…`, and is not wider than the window

### Requirement: The key line names the keys of the pane with the focus

The key line SHALL name the keys that do something in the pane with the focus, in one fixed order, each as its key and a word, the `alt` keys together at the end after `alt:`; the key help keeps the full words (issue #10; ADR 0044). When the window is too narrow, whole items SHALL leave, the least important first, and no word SHALL be cut; the `alt` keys that do something there and `?` SHALL stay (draft ADR 0058). A key that does nothing there SHALL be left out (issue #125; draft ADR 0054).

#### Scenario: The order in the list

- **WHEN** the list has the focus and the window is made narrower
- **THEN** the items stand in the order `enter open`, `a new`, `d changes`, `ctrl-l code`, `? keys`, `q quit` and the `alt` keys, and leave in the order `ctrl-l code`, `q quit`, `d changes`, `a new`, `enter open` (owner, 2026-12-28; design.md of change 80, OD 5)

#### Scenario: Focus in the list

- **WHEN** the list has the focus, a session's code and agent are shown, and the window is 120 columns wide
- **THEN** the last line of the window reads `enter open · a new · d changes · ctrl-l code · ? keys · q quit · alt: g agent n next s full`

#### Scenario: 80 columns

- **WHEN** the list has the focus, a session's code and agent are shown, and the window is 80 columns wide
- **THEN** the last line reads `enter open · a new · d changes · ? keys · q quit · alt: g agent n next s full`, whole, with tmux's space before it

#### Scenario: Focus in the list beside code

- **WHEN** the list has the focus, the code of a session started elsewhere is shown, and the window is 120 columns wide
- **THEN** the last line reads `enter open · a new · d changes · ctrl-l code · ? keys · q quit · alt: n next s full`

#### Scenario: A narrow window

- **WHEN** the list has the focus, a session's code and agent are shown, and the window is 60 columns wide
- **THEN** the last line reads `enter open · a new · ? keys · alt: g agent n next s full`

#### Scenario: The list alone

- **WHEN** no code and no agent is shown and the window is 80 columns wide
- **THEN** the last line reads `enter open · a new · d changes · ? keys · q quit · alt: n next`, without `ctrl-l` and `alt-g`, which do nothing there

#### Scenario: No session in the list

- **WHEN** the list has no row, because no daemon runs or the hub lists no session, and the window is 80 columns wide
- **THEN** the last line reads `a new · ? keys · q quit · alt: n next`, without `enter` and `d`, which need a selected row; it names them again once a session is listed

#### Scenario: Focus in the code

- **WHEN** the code has the focus, an agent is shown below it, and the window is 80 columns wide
- **THEN** the last line reads `ctrl-h ctrl-l splits, list · alt: w list g agent n next s full`

#### Scenario: Focus in the code without an agent

- **WHEN** the code of a session started elsewhere has the focus and the window is 80 columns wide
- **THEN** the last line reads `ctrl-h ctrl-l splits, list · alt: w list n next s full`

#### Scenario: The code in a narrow window

- **WHEN** the code has the focus, an agent is shown below it, and the window is 50 columns wide
- **THEN** the last line reads `alt: w list g agent n next s full`, because `ctrl-h ctrl-l splits, list` leaves before the `alt` keys

#### Scenario: Focus in an agent

- **WHEN** an agent has the focus and its code is shown above it
- **THEN** the last line reads `alt: w list g code n next s full`

#### Scenario: No word is cut

- **WHEN** the window is made narrower one column at a time, from 120 columns down to the width of the items that always stay
- **THEN** at every width each item of the last line is whole, and the line is not wider than the window

### Requirement: The key help leaves out empty rows first, then the states, then the rule

Short of rows, the help SHALL leave out empty rows first: the one at its top, then those between the rule, the groups and the states, the lowest first, so that the parts stay apart longest from the top down (window-look requirement "Short of rows, the parts stay apart longest"). Where that is not enough it SHALL leave out the states, whole, and then the rule, each time keeping the empty rows that then fit (owner, #138 and #80, 2026-12-28; draft ADR 0058).

#### Scenario: The empty row at the top goes first

- **WHEN** the terminal is 80 by 34 and the user presses `?`
- **THEN** the help begins with the rule in its first row, every key and every state are shown, and an empty row stands between the rule, each group and the states

#### Scenario: Without the empty rows

- **WHEN** the terminal is 80 by 30 and the user presses `?`
- **THEN** the rule, every key and every state are shown, and no row between them is empty

#### Scenario: At 80x24

- **WHEN** the terminal is 80 by 24 and the user presses `?`
- **THEN** the rule stands in the help's first row and every key is shown, an empty row stands above each group, no state is shown, and the last key stands in the help's last row

#### Scenario: Without the rule

- **WHEN** the terminal is 80 by 19 and the user presses `?`
- **THEN** every key is shown whole, the rule and the states are not, and no row ends in `…`
