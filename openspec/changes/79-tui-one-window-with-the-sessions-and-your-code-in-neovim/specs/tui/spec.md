## ADDED Requirements

### Requirement: The window needs tmux and Neovim

Before it starts anything, `aphelion tui` SHALL check that `tmux` and `nvim` are on `PATH` and are at least the versions that draft ADR 0025 gives (owner decision, issue #79, 2026-12-25, OD 3). When one of them is missing or older, it SHALL name each such program and the version it needs, say that the window needs it, exit with a status other than 0, and start nothing. `aphelion daemon` and every command other than `tui` SHALL need neither program (ADR 0022).

#### Scenario: No tmux

- **WHEN** `nvim` is on `PATH`, `tmux` is not, and the user runs `aphelion tui`
- **THEN** it says that the window needs tmux and names the version it needs, exits with a status other than 0, and no tmux server and no Neovim runs

#### Scenario: Neither program

- **WHEN** neither `tmux` nor `nvim` is on `PATH` and the user runs `aphelion tui`
- **THEN** the message names both tmux and Neovim

#### Scenario: Too old

- **WHEN** the `tmux` on `PATH` reports a version older than the one draft ADR 0025 gives
- **THEN** `aphelion tui` names tmux, the version it found and the version it needs, and starts nothing

#### Scenario: The daemon needs neither

- **WHEN** neither `tmux` nor `nvim` is on `PATH` and the user runs `aphelion daemon`
- **THEN** the daemon starts, serves the hub's socket and writes the feed as usual

### Requirement: The window runs on a tmux server of aphelion's own

The window SHALL run on a tmux server of aphelion's own, reached only through its socket in the folder of the requirement "The sockets are in a folder only the user can read", with no prefix key and none of tmux's default key bindings (ADR 0022). aphelion SHALL NOT contact the user's tmux server, also when `aphelion tui` runs inside the user's tmux, and the window SHALL work the same inside and outside it.

#### Scenario: Inside the user's tmux

- **WHEN** the test starts a tmux server of its own as the user's, sets `TMUX` to it, and runs `aphelion tui` in one of its panes, opens a session's code and quits
- **THEN** the window works as outside tmux
- **AND** the user's server has the same sessions, windows, panes, options and buffers as before, and no client of aphelion's attached to it

#### Scenario: No prefix key

- **WHEN** the window is open
- **THEN** its tmux server has no prefix key and binds no key other than the keys of the requirements of this window

### Requirement: The sockets are in a folder only the user can read

The socket of the window's tmux server and the socket of each Neovim the window starts SHALL be in `$XDG_RUNTIME_DIR/aphelion/`, the folder of the hub's socket, which has mode 0700 (hub requirement "Only the user's own account can reach the hub"). When the folder does not exist, `aphelion tui` SHALL create it with mode 0700. When it belongs to another account or another account can read, write or enter it, `aphelion tui` SHALL name the folder, say so and start no window.

#### Scenario: Both sockets in the private folder

- **WHEN** the window is open with the code of one session
- **THEN** the tmux server's socket and that session's Neovim socket are in `$XDG_RUNTIME_DIR/aphelion/`, and the folder's mode is 0700

#### Scenario: Folder open to others

- **WHEN** `$XDG_RUNTIME_DIR/aphelion/` exists with mode 0755 and the user runs `aphelion tui`
- **THEN** it names the folder, says that other accounts can read it, and starts no window

### Requirement: Socket names never come from sessions

No socket's name or path SHALL be made from text that a session sends, such as its `session_id` or `name` (draft ADR 0023).

#### Scenario: A session id that is a path

- **WHEN** the hub serves a session whose `session_id` is `../../x` and the user opens its code
- **THEN** no file is created outside `$XDG_RUNTIME_DIR/aphelion/`

### Requirement: The user's tmux and Neovim configuration stays as it is

aphelion SHALL NOT read the user's tmux configuration into its own server and SHALL NOT change any file of the user's tmux or Neovim configuration. What Neovim needs from aphelion SHALL be given on Neovim's command line (ADR 0022).

#### Scenario: Files unchanged

- **WHEN** the user's tmux configuration and Neovim configuration exist, and the user opens two sessions' code, switches between them and quits
- **THEN** every file under the user's tmux and Neovim configuration folders and `~/.tmux.conf` has the same content and modification time as before

#### Scenario: The user's tmux keys are not read

- **WHEN** the user's `~/.tmux.conf` binds a key and the window is open
- **THEN** aphelion's tmux server does not bind that key

### Requirement: The list's pane is its terminal

Every requirement of the session list that names the terminal, the screen or their size SHALL apply to the list's pane in the window, with the pane's width and height.

#### Scenario: Lines fit the pane

- **WHEN** the window is 120 by 36 and the code of a session is open beside the list
- **THEN** no line of the list is wider than the list's pane

### Requirement: The list stands beside the code

While the code of a session is open, the window SHALL show the list's pane on the left and the code on its right. The list's pane SHALL be as wide as its rows on screen need, their marks, the longest name and the widest status, and one space, but at most a third of the window's width, rounded down; past that, the names SHALL give way first. The code SHALL take the rest. Owner decision, issue #79, 2026-12-25 (OD 1): the third is the owner's choice.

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

### Requirement: Without code the list takes the whole window

While no code is open, the list's pane SHALL take the whole window above the key line (owner decision, issue #79, 2026-12-25, OD 1 of design.md).

#### Scenario: No code open

- **WHEN** the window opens for the first time
- **THEN** the list's pane takes the whole width of the window

### Requirement: The widths follow the list and the window

The widths of the list's pane and the code SHALL follow each list from the hub and each new size of the window without a key press.

#### Scenario: A longer name arrives

- **WHEN** the code of a session is open and the hub sends a list with a session whose name is longer than every name before
- **THEN** the list's pane widens for it, up to a third of the window, with no key pressed

### Requirement: Enter opens the session's code in its own Neovim

`enter` in the list SHALL show the code of the selected session beside the list in the user's own Neovim, with the user's own configuration, and SHALL move the focus there. When that session's Neovim already runs, `enter` SHALL show it and start no other. The Neovim of the session that was on screen before SHALL keep running out of sight.

#### Scenario: First open

- **WHEN** the code of no session is open and the user presses `enter` on session A
- **THEN** a Neovim whose working folder is A's `cwd` is shown beside the list and has the focus

#### Scenario: The user's own setup

- **WHEN** the user's Neovim configuration sets a global variable and the user opens a session's code
- **THEN** that Neovim has the variable set

#### Scenario: Open again

- **WHEN** session A's Neovim runs out of sight and the user presses `enter` on A
- **THEN** A's Neovim is shown and the number of Neovim processes of the window does not change

### Requirement: A session's Neovim starts in its folder with no file

A session's first `enter` SHALL start its Neovim in the session's folder `cwd` with no file named on its command line, as `nvim` alone would start in that folder (owner decision, issue #79, 2026-12-25, OD 2 of design.md). The window SHALL work in any folder: it SHALL NOT need git, a branch or a ticket (owner, issue #79, 2026-12-25).

#### Scenario: No file named

- **WHEN** the user opens the code of a session for the first time
- **THEN** its Neovim's argument list is empty and its working folder is the session's `cwd`

#### Scenario: A folder without git

- **WHEN** a session's `cwd` is a folder that is not in a git repository, and the session has no branch, and the user opens its code
- **THEN** its Neovim starts in that folder as for any other session, and the window names no missing repository, branch or ticket

### Requirement: Each opened session keeps its Neovim

Each session whose code was opened SHALL keep its own Neovim, running, until the user ends it or quits the window. Showing the code of another session SHALL NOT end, restart or send a key to it (ADR 0022).

#### Scenario: Switch and back

- **WHEN** the user has an unsaved edit in a file of session A with the cursor on line 12, column 4, opens session B's code and then A's code again
- **THEN** A's Neovim shows the same file with the unsaved edit and the cursor on line 12, column 4

#### Scenario: Out of sight keeps running

- **WHEN** session A's code is on screen and the user opens session B's code
- **THEN** A's Neovim process still runs

### Requirement: A session that cannot be opened says why

When the selected session's folder does not exist, `enter` SHALL say that the session's folder is gone, name the folder, and start nothing. When the session's `machine` is not this machine's host name, `enter` SHALL say on which machine the session runs and that its code is not on this one, and start nothing (owner decision, issue #79, 2026-12-25, OD 4 of design.md; a read-only live view of such a session comes with #61 and #55). The message SHALL stay in the list's pane until the next key.

#### Scenario: Folder gone

- **WHEN** the selected session's `cwd` does not exist and the user presses `enter`
- **THEN** the list's pane says that the folder of that session is gone and names the folder, and no Neovim starts

#### Scenario: Another machine

- **WHEN** the selected session's `machine` is `laptop-b`, this machine is called otherwise, and the user presses `enter`
- **THEN** the list's pane says that the session runs on `laptop-b` and that its code is not on this machine, and no Neovim starts, also when a folder with the same path exists here

### Requirement: ctrl-l moves from the list to the code

In the list, `ctrl-l` SHALL move the focus to the code when code is open, and do nothing otherwise; `ctrl-h` SHALL do nothing (ADR 0022).

#### Scenario: From the list to the code

- **WHEN** the code of a session is open, the list has the focus and the user presses `ctrl-l`
- **THEN** the code has the focus

#### Scenario: No code open

- **WHEN** no code is open and the user presses `ctrl-l` in the list
- **THEN** the screen does not change

### Requirement: ctrl-h and ctrl-l in Neovim go through its splits first

In Neovim's normal mode, `ctrl-h` SHALL move to Neovim's split on the left, and from the leftmost split to the list; `ctrl-l` SHALL move to the split on the right, and do nothing in the rightmost split (ADR 0022). aphelion SHALL add these two keys to the Neovims it starts, in normal mode only, after the user's configuration has loaded. In every other mode they keep their meaning in the user's Neovim.

#### Scenario: Neovim's splits first

- **WHEN** the session's Neovim has two splits side by side, the cursor is in the right one in normal mode and the user presses `ctrl-h` twice
- **THEN** the first press moves to the left split and the second moves the focus to the list

#### Scenario: Insert mode

- **WHEN** the session's Neovim is in insert mode and the user presses `ctrl-h`
- **THEN** the focus stays in Neovim and Neovim handles the key as it would without aphelion

### Requirement: alt-s is full screen and back

`alt-s` SHALL show the pane with the focus over the whole window, except the key line, and `alt-s` again SHALL bring back the window as it was. It SHALL work in the list and in Neovim in every mode (ADR 0022). Moving the focus to another pane SHALL bring back the whole window.

#### Scenario: Full screen and back

- **WHEN** the code has the focus, Neovim is in insert mode and the user presses `alt-s` twice
- **THEN** after the first press the code fills the window above the key line, and after the second the list and the code are side by side as before

#### Scenario: Leaving full screen by moving

- **WHEN** the code fills the window and the user presses `ctrl-h` in Neovim's leftmost split in normal mode
- **THEN** the list and the code are side by side and the list has the focus

### Requirement: One line shows aphelion's keys

The window's last line SHALL always show the keys that aphelion claims in the pane with the focus, each with what it does, and SHALL change when the focus moves (ADR 0022). The line SHALL stay in full screen, SHALL be grey (requirement "Grey is for what is quiet"), and SHALL be cut at the right with `…` when the window is narrower than it (requirement "Rows fit the terminal").

#### Scenario: In full screen

- **WHEN** the code fills the window after `alt-s`
- **THEN** the last line still shows the keys

### Requirement: The key line names the keys of the pane with the focus

With the focus in the list, the key line SHALL name `enter`, `ctrl-l`, `alt-s`, `?` and `q`. With the focus in the code, it SHALL name `ctrl-h`, `ctrl-l` and `alt-s`, and say that `ctrl-h` and `ctrl-l` work in normal mode.

#### Scenario: Focus in the list

- **WHEN** the list has the focus
- **THEN** the last line of the window names `enter`, `ctrl-l`, `alt-s`, `?` and `q`

#### Scenario: Focus in the code

- **WHEN** the code has the focus
- **THEN** the last line names `ctrl-h`, `ctrl-l` and `alt-s`, says normal mode, and does not name `enter`

### Requirement: The code's title names its session

The line above the code SHALL show the name of the session whose code it is, cleaned as the requirement "Text from sessions cannot control the terminal" says and shortened at the right with `…` when it does not fit.

#### Scenario: Title

- **WHEN** the code of session `9-tui-list` is open
- **THEN** the line above the code shows `9-tui-list`

### Requirement: The pane with the focus is marked

The lines between the panes SHALL be grey, and the line of the pane with the focus SHALL be teal (draft ADR 0024). Without colour, the key line, which differs between the list and the code, SHALL show where the focus is.

#### Scenario: No colour

- **WHEN** `NO_COLOR` is set to `1` and the window is open with code beside the list
- **THEN** the window holds no colour escape sequence, and the key line differs between focus in the list and focus in the code

### Requirement: Text from sessions is only text to tmux

Every value from the hub that aphelion gives to tmux, such as a session's name in a title or its folder, SHALL be shown or used as exactly that text. tmux SHALL NOT expand it as a format, a style or a command, such as `#(…)`, `#{…}` or `#[…]`, and no shell SHALL read it (draft ADR 0023).

#### Scenario: A command in a name

- **WHEN** a session's name is `#(touch /tmp/aphelion-pwned)x` and the user opens its code
- **THEN** the title shows `#(touch /tmp/aphelion-pwned)x` and the file `/tmp/aphelion-pwned` does not exist

#### Scenario: A style in a name

- **WHEN** a session's name is `#[fg=red]x` and its code is open
- **THEN** the title shows `#[fg=red]x` in the title's own style

#### Scenario: A format in a folder

- **WHEN** a session's `cwd` is a folder named `#{pane_id}` and the user opens its code
- **THEN** its Neovim's working folder is that folder, named `#{pane_id}`

### Requirement: Closing the terminal closes nothing

When the terminal that shows the window closes, the window's tmux server, its Neovims and their unsaved edits SHALL keep running, and `aphelion tui` SHALL show that same window again, with the same code on screen (ADR 0022). When `aphelion tui` runs while the window is open in another terminal, both terminals SHALL show the same window.

#### Scenario: Back after closing the terminal

- **WHEN** session A's code is open with an unsaved edit, the terminal is closed, and the user runs `aphelion tui` in a new terminal
- **THEN** the window shows A's code with the unsaved edit, and no Neovim was started again

### Requirement: Quitting asks and closes everything

`q` and `ctrl+c` in the list SHALL quit. When no Neovim of the window runs, they SHALL close the window at once. Otherwise they SHALL first name the sessions whose code is open, name each file with an unsaved edit together with its session, and ask. `y` SHALL then close every Neovim of the window, throwing away its unsaved edits, and then the window; any other key SHALL close the question and keep everything (ADR 0022).

#### Scenario: An unsaved edit

- **WHEN** session A's Neovim has an unsaved edit in `internal/hub/hub.go` and the user presses `q` in the list
- **THEN** the list's pane names A and `hub.go` and asks, and every Neovim keeps running until the user answers

#### Scenario: Keep working

- **WHEN** the question is shown and the user presses `n`
- **THEN** the question closes, and every Neovim and the unsaved edit are still there

#### Scenario: Nothing open

- **WHEN** the code of no session was opened and the user presses `q`
- **THEN** the window closes without a question

### Requirement: Nothing of the window runs after quitting

After the user quits, no process that the window started SHALL still run, its sockets SHALL be gone, and the terminal SHALL be given back as it was.

#### Scenario: Nothing left after quitting

- **WHEN** two sessions' code was opened and the user presses `q` and then `y`
- **THEN** the program exits with status 0, the terminal leaves the alternate screen, no process of the window's tmux server or of its Neovims runs, and neither the tmux socket nor a Neovim socket is left

### Requirement: The quit question waits for no clock

A Neovim that has not yet answered whether it has unsaved edits SHALL be named in the quit question as not answering, and the question SHALL NOT wait a fixed time for it (ADR 0001, draft ADR 0023).

#### Scenario: A Neovim that does not answer

- **WHEN** session A's Neovim waits in a prompt and does not answer, and the user presses `q`
- **THEN** the question names A as not answering, and the user can still answer it

### Requirement: An editor the user ends leaves its place

When the user ends the Neovim that is on screen, for example with `:q`, its pane SHALL close and the list SHALL take the whole window. A later `enter` on that session SHALL start a new Neovim for it. A Neovim that ends out of sight SHALL be started again in the same way.

#### Scenario: :q

- **WHEN** session A's code is on screen and the user runs `:q` in its only window
- **THEN** the list takes the whole window and has the focus, and `enter` on A starts a new Neovim

### Requirement: The TUI writes only its sockets

No TUI code path SHALL write a file other than the socket of the window's tmux server and the sockets of its Neovims, in the folder of the requirement "The sockets are in a folder only the user can read", and none SHALL open a network connection. The TUI's connections SHALL be the hub's socket, the window's tmux server and its Neovims. What Neovim writes itself, such as swap, undo and history files, belongs to the user's Neovim and its configuration, as when the user runs it.

#### Scenario: Nothing written

- **WHEN** the TUI runs against a hub, the list changes, the user opens the key help, leaves it and quits without opening any code, with `HOME`, the XDG folders, `TMPDIR` and the working folder each set to an empty folder
- **THEN** those folders hold nothing new except the hub's own socket and the folder that holds it

### Requirement: A copy in the window reaches the terminal

aphelion's tmux server SHALL pass a copy that a program in the window makes with the terminal's clipboard escape sequence (OSC 52) on to the terminal that shows the window. aphelion SHALL NOT change the user's tmux to let the copy through when the window runs inside it (owner decision, issue #79, 2026-12-25, OD 5 of design.md: aphelion's server sets `set-clipboard on`).

#### Scenario: Copy from Neovim

- **WHEN** Neovim in the window writes an OSC 52 sequence for the text `hello`
- **THEN** the terminal that shows the window receives an OSC 52 sequence for `hello`

## MODIFIED Requirements

### Requirement: One command opens the session list

One command SHALL open aphelion's window with a full-screen list of the sessions that the hub on this machine serves, controlled by the keyboard only (ADR 0007, ADR 0022). Owner decision, issue #9, 2026-12-25: the command is `aphelion tui`, and `aphelion` alone keeps printing its usage. When the window is already open, the command SHALL show that window (requirement "Closing the terminal closes nothing").

#### Scenario: The command

- **WHEN** tmux and Neovim are installed, the window is not open and the user runs `aphelion tui`
- **THEN** the window opens with the session list across its whole width, above the key line

#### Scenario: No command

- **WHEN** the user runs `aphelion` with no command
- **THEN** it prints its usage, which names `tui`, and opens no list

#### Scenario: Open with sessions

- **WHEN** the daemon lists three sessions and the user runs the command
- **THEN** the screen shows those three sessions without a key press

#### Scenario: No sessions

- **WHEN** the daemon lists no session and the user runs the command
- **THEN** the screen says that there are no sessions on this machine

### Requirement: Without a daemon the screen says how to start one

When nothing answers on the hub's socket, the screen SHALL say that no aphelion daemon runs on this machine, SHALL show the command `aphelion daemon` that starts one, and SHALL show no session list. When `XDG_RUNTIME_DIR` is not set, `aphelion tui` SHALL say that the hub is off because `XDG_RUNTIME_DIR` is not set, and SHALL start no window, because the window's sockets belong in the same folder (requirement "The sockets are in a folder only the user can read").

#### Scenario: Start before the daemon

- **WHEN** the user opens the list while no daemon runs
- **THEN** the screen says that no daemon runs and shows `aphelion daemon`

#### Scenario: No runtime folder

- **WHEN** the user runs `aphelion tui` while `XDG_RUNTIME_DIR` is not set
- **THEN** it says that the hub is off because `XDG_RUNTIME_DIR` is not set (hub requirement "Only the user's own account can reach the hub"), and no tmux server starts

### Requirement: Keys

`j` and the down arrow SHALL select the next session, `k` and the up arrow the previous one, `enter` SHALL open the selected session's code (requirement "Enter opens the session's code in its own Neovim"), `ctrl-l` SHALL move to the code (requirement "ctrl-h and ctrl-l move between the list and the code"), `alt-s` SHALL show the list over the whole window and back (requirement "alt-s is full screen and back"), `?` SHALL show and hide the key help, and `q` and `ctrl+c` SHALL quit (requirement "Quitting asks and closes everything"). Owner decision, issue #9, 2026-12-25: the list answers to no other key; issue #79 adds `enter`, `ctrl-l` and `alt-s` (ADR 0022).

#### Scenario: Other keys do nothing

- **WHEN** the list is open and the user presses `g`, `G` or `/`
- **THEN** the screen does not change

#### Scenario: Leave

- **WHEN** the list is open, the code of no session was opened, and the user presses `q`
- **THEN** the program exits with status 0 and the terminal leaves the alternate screen

#### Scenario: Selection at the end

- **WHEN** the last session is selected and the user presses `j`
- **THEN** the last session stays selected

### Requirement: The key help lists every active key

The key help SHALL list every key the TUI answers to on the screen it was opened from, each with what it does, and no key it does not answer to.

#### Scenario: Help is complete

- **WHEN** the user presses `?` on the session list
- **THEN** the help lists `j`, `k`, the arrows, `enter`, `ctrl-l`, `alt-s`, `?`, `q` and `ctrl+c`, and no other key

### Requirement: The list and the selected session sit side by side

While no code is open beside the list and the list's pane is 80 columns wide or more, the screen SHALL show the list of sessions on the left and the details of the selected session on the right, separated by a vertical line, under a header line and a horizontal line (owner decision, layout C, issue #72, 2026-12-25). 80 columns is the width of the acceptance criterion of issue #72, 80x24 (owner decision, issue #72, 2026-12-25).

#### Scenario: Side by side at 80x24

- **WHEN** the terminal is 80 by 24, no code is open and the hub serves six sessions
- **THEN** the six sessions are listed on the left, one line each, and the selected session's details are on the right of the vertical line

#### Scenario: Details follow the selection

- **WHEN** the first session is selected and the user presses `j`
- **THEN** the details show the second session and nothing of the first

### Requirement: On a narrow terminal the details go below the list

When the list's pane is narrower than 80 columns, or code is open beside the list, the screen SHALL show the details of the selected session below the list, over the whole width of the list's pane, separated by a horizontal line (issue #79: the list column shows the details below the list). The list SHALL take the rows it needs, but at most half of the rows below the header, and always the selected session's row; the line and the details SHALL take the rest (owner decision, issue #72, 2026-12-25). The header is the header line and the horizontal line under it.

#### Scenario: 79 columns against 80

- **WHEN** no code is open and the terminal is 80 columns wide and is then made 79 columns wide
- **THEN** at 80 columns the details are to the right of the list, and at 79 columns they are below it, with no key pressed

#### Scenario: A short list takes only its rows

- **WHEN** the terminal is 43 by 36 and the hub serves six sessions
- **THEN** the list takes six rows, and the horizontal line and the details follow directly below it

#### Scenario: A long list stops at half

- **WHEN** the terminal is 43 by 20, which leaves 18 rows below the header, and the hub serves twelve sessions
- **THEN** the list takes nine rows, and the horizontal line and the details take the other nine

#### Scenario: Beside code on a wide window

- **WHEN** the window is 240 by 50, code is open beside the list, and a long name makes the list's pane 80 columns wide, a third of the window
- **THEN** the details are below the list and not beside it

### Requirement: Colours follow the style guide

The screen SHALL use colour only in the roles of draft ADR 0020, and only on top of a mark or word that is already there (owner decision, issue #72, 2026-12-25). Teal SHALL mark aphelion itself: the word `aphelion`, the selected session's mark and name, the name atop the details, and in the window the line of the pane with the focus (draft ADR 0024). All text without a role SHALL keep the terminal's normal colour.

#### Scenario: Teal is aphelion itself

- **WHEN** the screen is drawn with colour and a `working` session is selected
- **THEN** `aphelion`, the session's `▸` and name in the list and its name atop the details are teal, and its status has no colour

#### Scenario: Teal marks the focus

- **WHEN** the window is drawn with colour, code is open and the code has the focus
- **THEN** the line around the code is teal and the other lines between panes are grey

## REMOVED Requirements

### Requirement: The TUI writes only to the terminal

**Reason**: The window of ADR 0022 starts a tmux server and Neovims and talks to them over sockets, so the TUI no longer writes only to the terminal (issue #79).

**Migration**: Replaced by the requirement "The TUI writes only its sockets", which keeps the rule that the TUI writes no other file and opens no network connection, and names the sockets it now writes.
