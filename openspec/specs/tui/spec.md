# tui Specification

## Purpose
aphelion's terminal UI: a keyboard-only workplace that shows what the agent sessions are doing and why (ADR 0007). It is a client of the hub and never parses agent internals (ADR 0009).

## Requirements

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

### Requirement: The TUI reads only the hub

The TUI SHALL take session state only from `GET /sessions/watch` on the hub's socket `$XDG_RUNTIME_DIR/aphelion/hub.sock` (hub requirement "Only the user's own account can reach the hub", ADR 0017). It SHALL NOT read a transcript, a file of an agent or anything from GitHub, and SHALL NOT import an adapter package (ADR 0013).

#### Scenario: Import boundary

- **WHEN** the import-boundary test reads the TUI's Go files
- **THEN** none of them imports a package under `internal/adapter/`

#### Scenario: Agent files absent

- **WHEN** the TUI runs against a hub with sessions while `HOME` points to an empty folder
- **THEN** it shows the sessions the hub serves

### Requirement: The list follows the hub without a key press

Each list the hub sends SHALL replace the whole list on screen and redraw it without a key press (hub requirement "Clients can follow changes", ADR 0017). The TUI SHALL keep no session state of its own between lists. What it shows of open code whose session is not listed comes from the window's running Neovims (requirement "Open code keeps a row").

#### Scenario: A status changes

- **WHEN** the list is open and a session goes from `working` to `waiting: question`
- **THEN** its row shows `!` and `question` with no key pressed

#### Scenario: A session leaves

- **WHEN** the list is open and the hub sends a list without one of the sessions, whose code is not open
- **THEN** that session's row is gone with no key pressed

### Requirement: Each row shows the session as the hub serves it

The list SHALL show each session's `name` and `status`, a status that begins with `waiting: ` without that prefix, because the `!` mark already says it (owner's drawing, issue #72, 2026-12-25). The details SHALL show, in this order, the selected session's `name`, `status`, latest `activity`, `status_facts`, folder `cwd` and `branch` (owner decision, issue #72, 2026-12-25). The TUI SHALL NOT change, infer or time out a status (ADR 0008).

#### Scenario: Status shown verbatim

- **WHEN** the hub serves a session with status `waiting: input needed` and it is selected
- **THEN** its row in the list shows `!` and `input needed`, and the details show the words `waiting: input needed` unchanged

#### Scenario: Bare waiting

- **WHEN** the hub serves a session with status `waiting` and it is selected
- **THEN** its row in the list shows `!` and `waiting`, and the details show `waiting`

#### Scenario: Order of the details

- **WHEN** the selected session has an activity, facts, a folder and a branch, and there is room for all of them
- **THEN** the details show its name, its status, its latest activity, its facts, its folder and its branch, from top to bottom

#### Scenario: No activity yet

- **WHEN** the hub serves a session with no `activity` and it is selected
- **THEN** the details show no activity and no label for it, and invent none

#### Scenario: Exited session

- **WHEN** the hub serves a session with status `exited`
- **THEN** its row shows `exited` for as long as the hub serves it

### Requirement: Rows are ordered by need

The rows SHALL be ordered by need: first the waiting sessions, then `working`, then custom statuses, then `idle 60s+`, then `idle`, then `exited`. Within each group the session with the oldest `started_at` SHALL come first (owner decision, issue #9, 2026-12-25). Rows of open code without a listed session SHALL come after all of them, by name (requirement "Open code keeps a row").

#### Scenario: Rows ordered by need

- **WHEN** the hub serves sessions with statuses `exited`, `idle`, `idle 60s+`, `compacting`, `working` and `waiting: question`
- **THEN** the rows show them in the order `waiting: question`, `working`, `compacting`, `idle 60s+`, `idle`, `exited`

#### Scenario: Oldest first within a group

- **WHEN** the hub serves two `working` sessions that started at different times
- **THEN** the one that started first is on the higher row

### Requirement: Exited sessions stay in place

An exited session SHALL stay in the list with the word `exited`, last in the order of the sessions, and SHALL also be drawn grey (owner decision, issue #9, 2026-12-25; colour, owner decision, issue #72, 2026-12-25).

#### Scenario: Exited last

- **WHEN** the hub serves an `exited` session and a `working` session
- **THEN** the exited session is on the last row and shows the word `exited`

### Requirement: Rows fit the terminal

No line SHALL be wider than the terminal. A name, a status, a folder or a branch that does not fit SHALL be shortened with `…`, the folder from the left and the others at the right. A status fact and the latest activity SHALL wrap instead (owner decision, issue #72, 2026-12-25). At 80 by 24, the size the ux reviewer persona checks (ADR 0011), every session in view SHALL show its marks, name and status. There is no smallest supported size (owner decision, issue #9, 2026-12-25).

#### Scenario: Long branch at 80x24

- **WHEN** the terminal is 80 by 24 and the selected session's branch is longer than the room left for it
- **THEN** the branch ends in `…` and no line is wider than 80 columns

#### Scenario: Long fact at 80x24

- **WHEN** the terminal is 80 by 24 and the selected session has a fact longer than the details side is wide
- **THEN** the whole fact is shown over more than one line

#### Scenario: Long latest action at 80x24

- **WHEN** the terminal is 80 by 24 and the selected session's latest activity is longer than the details side is wide
- **THEN** the whole activity, as the hub serves it, is shown over more than one line

### Requirement: The selected session shows why it has its status

The details SHALL show every entry of the selected session's `status_facts` (ADR 0008), as far as the height allows (requirement "Details cut by the height end with a sign"). The TUI SHALL NOT parse a fact's `text` (daemon requirement "Every status carries its facts"). Moving the selection SHALL show the facts of the newly selected session.

#### Scenario: Move the selection

- **WHEN** the first session is selected and the user presses `j`
- **THEN** the screen shows the `status_facts` of the second session and not those of the first

### Requirement: The selection stays on its session

When a new list arrives, the selection SHALL stay on the session with the same `session_id`, wherever its row moved. When that session left the list, the selection SHALL move to the session now at the same position, or to the last session when the list got shorter. When the code of the selected session goes to a new session of the same process, the selection SHALL go with it (requirement "Open code follows its process to a new session").

#### Scenario: Rows reorder

- **WHEN** session B is selected and a new list moves B from the second row to the first
- **THEN** B is still selected and its facts are shown

#### Scenario: Selected session leaves

- **WHEN** the last session is selected and it leaves the list
- **THEN** the session that is now last is selected

#### Scenario: Selected session after /clear

- **WHEN** session A is selected, its code is open, and its process gets the new session B
- **THEN** B is selected

### Requirement: Sessions waiting for the user stand out without colour

A session whose status is `waiting` or begins with `waiting: ` (daemon requirements "Waiting on a question", "Waiting on a permission", "Other registry waits pass through" and "Registry statuses without a rule pass through") SHALL carry a mark that a user sees without colour. Owner decision, issue #9, 2026-12-25: the mark is `!` before the session's name, the row is also drawn bold, and the header counts the waiting sessions as "N waiting".

#### Scenario: Waiting without colour

- **WHEN** the screen is drawn without colour and one session reads `waiting: permission` while another reads `working`
- **THEN** the waiting session's row carries the waiting mark and the working session's row does not

#### Scenario: Waiting count in the header

- **WHEN** the hub serves two sessions whose status begins with `waiting: ` and one that reads `working`
- **THEN** the header says `2 waiting`

#### Scenario: Bare waiting

- **WHEN** the screen is drawn without colour and the hub serves a session whose status is `waiting`
- **THEN** its row carries the `!` mark

### Requirement: Statuses aphelion does not know are marked as custom

A status other than `working`, `idle`, `idle 60s+`, `exited`, `waiting` or one beginning with `waiting: ` SHALL show its word unchanged together with a mark that a user sees without colour (owner requirement, issue #9, 2026-12-24). Owner decision, issue #9, 2026-12-25: the mark is `? ` before the word. The word is drawn in the terminal's normal colour (owner decision, issue #72, 2026-12-25: all text without a colour role keeps the normal colour).

#### Scenario: Compacting

- **WHEN** the screen is drawn without colour, the hub serves a session with status `compacting` and it is selected
- **THEN** its row and the details show `? compacting`

#### Scenario: Known statuses carry no custom mark

- **WHEN** the hub serves sessions with statuses `working`, `idle`, `idle 60s+`, `exited` and `waiting: question`
- **THEN** none of their rows carries the custom mark

### Requirement: Text from sessions cannot control the terminal

Every value from the hub SHALL be drawn with each control character (Unicode category Cc) and each bidirectional formatting character replaced by U+FFFD, so it cannot move the cursor, change colours or break the layout. Width SHALL be measured in terminal cells, so wide characters never push a line past the edge.

#### Scenario: Escape sequence in a name

- **WHEN** a session's name holds an escape sequence that would move the cursor and set a colour
- **THEN** the name is drawn with U+FFFD where the escape character was
- **AND** every other row is drawn exactly as it would be without that name

#### Scenario: Newline in an activity

- **WHEN** a session's `activity.target` holds a newline
- **THEN** the session takes the same number of lines as any other session

#### Scenario: Wide characters

- **WHEN** a session's name and folder are made of double-width characters
- **THEN** no line is wider than the terminal

### Requirement: Without a daemon the screen says how to start one

When nothing answers on the hub's socket, the screen SHALL say that no aphelion daemon runs on this machine, SHALL show the command `aphelion daemon` that starts one, and SHALL show no session, only rows of open code (requirement "Open code keeps a row"). When `XDG_RUNTIME_DIR` is not set, `aphelion tui` SHALL say that the hub is off for that reason, and SHALL start no window, because its sockets belong in that folder (requirement "The sockets are in a folder only the user can read").

#### Scenario: Start before the daemon

- **WHEN** the user opens the list while no daemon runs
- **THEN** the screen says that no daemon runs and shows `aphelion daemon`

#### Scenario: No runtime folder

- **WHEN** the user runs `aphelion tui` while `XDG_RUNTIME_DIR` is not set
- **THEN** it says that the hub is off because `XDG_RUNTIME_DIR` is not set (hub requirement "Only the user's own account can reach the hub"), and no tmux server starts

### Requirement: The TUI connects by itself when a daemon starts

Once a daemon serves the hub's socket, the TUI SHALL connect and show the sessions without a key press. It SHALL notice the socket by watching its path, with no retry interval to choose (draft ADR 0019).

#### Scenario: Daemon starts later

- **WHEN** the screen says that no daemon runs and a daemon then starts and lists two sessions
- **THEN** the screen shows those two sessions with no key pressed

#### Scenario: Socket left by a killed daemon

- **WHEN** a killed daemon left its socket file, the user opens the list, and a new daemon then starts
- **THEN** the screen first says that no daemon runs and then shows the new daemon's sessions

### Requirement: A daemon that stops is shown as gone

When the hub's connection ends, the TUI SHALL at once stop showing the sessions and SHALL say that the daemon stopped, never leaving a list on screen that looks live; only rows of open code, which show no status, stay (requirement "Open code keeps a row"). It SHALL then connect again by itself as in the requirement "The TUI connects by itself when a daemon starts".

#### Scenario: Daemon stops

- **WHEN** the list is open, no code is open and the daemon stops
- **THEN** the screen shows no session and says that the daemon stopped

#### Scenario: Daemon comes back

- **WHEN** the screen says that the daemon stopped and a daemon starts again
- **THEN** the screen shows that daemon's sessions with no key pressed

### Requirement: Keys

`j` and the down arrow SHALL select the next session, `k` and the up arrow the previous one, `enter` SHALL open the selected session's code, `ctrl-l` SHALL move to the code, `alt-s` SHALL show the list full screen and back, `?` SHALL show and hide the key help, and `q` and `ctrl+c` SHALL quit; the requirements below say how. Owner decision, #9, 2026-12-25: the list answers to no other key; #79 adds `enter`, `ctrl-l` and `alt-s` (ADR 0022), #111 `alt-w`, and #10 `a`, `alt-g` and `alt-n`.

#### Scenario: Other keys do nothing

- **WHEN** the list is open and the user presses `g`, `G` or `/`
- **THEN** the screen does not change

#### Scenario: Leave

- **WHEN** the list is open, the code of no session was opened, no agent was started, and the user presses `q`
- **THEN** the program exits with status 0 and the terminal leaves the alternate screen

#### Scenario: Selection at the end

- **WHEN** the last session is selected and the user presses `j`
- **THEN** the last session stays selected

### Requirement: The key help lists every active key

The key help SHALL list every key the TUI answers to on the screen it was opened from, each with what it does, and no key it does not answer to. In the window it SHALL also list `alt-w`, which does nothing in the list but moves to it from the code and from an agent.

#### Scenario: Help is complete

- **WHEN** the user presses `?` on the session list in the window
- **THEN** the help lists `j`, `k`, the arrows, `enter`, `a`, `ctrl-l`, `alt-w`, `alt-g`, `alt-n`, `alt-s`, `?`, `q` and `ctrl+c`, and no other key

#### Scenario: Help with an empty list

- **WHEN** the hub lists no session and the user presses `?`
- **THEN** the help lists `a` and `alt-n`, which says that no session waits

### Requirement: The list and the selected session sit side by side

While no code is open beside the list and the list's pane is 80 columns wide or more, the screen SHALL show the list of sessions on the left and the details of the selected session on the right, separated by a vertical line, under a header line and a horizontal line (owner decision, layout C, issue #72, 2026-12-25). 80 columns is the width of the acceptance criterion of issue #72, 80x24 (owner decision, issue #72, 2026-12-25).

#### Scenario: Side by side at 80x24

- **WHEN** the terminal is 80 by 24, no code is open and the hub serves six sessions
- **THEN** the six sessions are listed on the left, one line each, and the selected session's details are on the right of the vertical line

#### Scenario: Details follow the selection

- **WHEN** the first session is selected and the user presses `j`
- **THEN** the details show the second session and nothing of the first

### Requirement: On a narrow terminal the details go below the list

When the list's pane is narrower than 80 columns, or code is open beside it (issue #79), the screen SHALL show the selected session's details below the list, across the pane's width, after a horizontal line. The list SHALL take the rows it needs, at most half of the rows below the header and always the selected session's row; the line and the details SHALL take the rest (owner decision, issue #72, 2026-12-25). The header is the header line and the horizontal line under it.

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

### Requirement: The two sides share the width

Side by side, the list side SHALL be as wide as its rows on screen need, but at most half the screen, and the details side SHALL take the rest. When the rows need more than half, the names SHALL give way first (owner decision, issue #72, 2026-12-25).

#### Scenario: Short names on a wide terminal

- **WHEN** the terminal is 120 by 36 and every name and status fits in half the screen
- **THEN** the vertical line stands one space after the widest status in the list

#### Scenario: A long name at 80 columns

- **WHEN** the terminal is 80 by 24 and a session's name makes its row need more than 40 columns
- **THEN** the list side is 40 columns wide, that name ends in `…`, and every status is whole

### Requirement: Hidden sessions leave a sign

When the list has more sessions than rows, its first row SHALL be `…` when sessions above are hidden, and its last row SHALL be `…` when sessions below are hidden. The selected session SHALL always be visible (owner decision, issue #72, 2026-12-25), so a sign gives way when there is no row for it beside the selected session.

#### Scenario: Sessions hidden below

- **WHEN** the list has nine rows, the hub serves twelve sessions and the first is selected
- **THEN** the list shows the first eight sessions, and its last row is `…`

#### Scenario: Sessions hidden on both sides

- **WHEN** the list has nine rows, the hub serves twelve sessions and the ninth is selected
- **THEN** the first and the last row of the list are `…`, and the ninth session is on a row between them

#### Scenario: Sessions hidden above

- **WHEN** the list has nine rows, the hub serves twelve sessions and the last is selected
- **THEN** the first row of the list is `…`, and its last row shows the last session

#### Scenario: Side by side

- **WHEN** the terminal is 80 by 24 and the hub serves more than 22 sessions, the number of rows below the header
- **THEN** the selected session is visible, and `…` stands on the first or last row of the list where sessions are hidden

#### Scenario: Room for one row

- **WHEN** the list has one row and the hub serves three sessions
- **THEN** that row shows the selected session

### Requirement: Each session takes one line

Each session SHALL take one line in the list, holding its marks, its name and its status (owner decision, layout C, issue #72, 2026-12-25). When the line does not fit, the name SHALL give way first, so the marks and the status are shown whole while the list is wide enough for them. A name SHALL be cut only in its own row: a long name SHALL NOT shorten another session's row.

#### Scenario: One line per session

- **WHEN** the hub serves a session with a name, a status, an activity, a folder and a branch
- **THEN** its line in the list shows its marks, its name and its status, and nothing else

#### Scenario: A long name shortens no other row

- **WHEN** one session's name is wider than the list allows and the other names are short
- **THEN** that name ends in `…`, and every other row shows its name and status whole

### Requirement: Colours follow the style guide

The screen SHALL use colour only in the roles of draft ADR 0020, and only on top of a mark or word that is already there (owner decision, issue #72, 2026-12-25). Teal SHALL mark aphelion itself: the word `aphelion`, the selected session's mark and name, the name atop the details, and in the window the line of the pane with the focus (draft ADR 0024). All text without a role SHALL keep the terminal's normal colour.

#### Scenario: Teal is aphelion itself

- **WHEN** the screen is drawn with colour and a `working` session is selected
- **THEN** `aphelion`, the session's `▸` and name in the list and its name atop the details are teal, and its status has no colour

#### Scenario: Teal marks the focus

- **WHEN** the window is drawn with colour, code is open and the code has the focus
- **THEN** the line around the code is teal and the other lines between panes are grey

### Requirement: Grey is for what is quiet

Grey SHALL mark idle, exited and `code open` rows, folders, branches, labels, lines and the key hint. It SHALL be one of the greys 232 to 255 of the 256-colour palette, sent as that palette colour (draft ADR 0050): the one with the least contrast with the terminal's background that is at least 4.5:1 (WCAG 2, level AA for normal text; owner decision, issue #84, 2026-12-25) and less than the text colour's. It SHALL NOT be the faint attribute nor the terminal's bright black.

#### Scenario: Grey on a light background

- **WHEN** the terminal reports the text colour `#4C4F69` and the background `#EFF1F5` (Catppuccin Latte), and an `idle` session is not selected
- **THEN** its row is drawn in the palette's colour 242, `#6C6C6C`, whose contrast with the background is 4.64:1, and the text colour's is 7.06:1

#### Scenario: Grey on a dark background

- **WHEN** the terminal reports the text colour `#D8DEE9` and the background `#2E3440` (Nord), and an `idle` session is not selected
- **THEN** its row is drawn in the palette's colour 247, `#9E9E9E`, whose contrast with the background is 4.66:1, and the text colour's is 9.25:1

#### Scenario: Inside the user's own tmux

- **WHEN** `aphelion tui` runs in the user's own tmux, whose terminal has 256 colours and which tells aphelion that it has 24-bit colour
- **THEN** the terminal receives quiet text in the colour of the palette that aphelion chose

#### Scenario: Idle and exited are grey

- **WHEN** the screen is drawn with colour, the terminal has reported both colours, sessions read `idle`, `idle 60s+` and `exited`, and none of them is selected
- **THEN** their rows are drawn in the grey and carry no other colour

#### Scenario: Grey on a selected row

- **WHEN** the screen is drawn with colour, the terminal has reported both colours, and the selected session reads `idle`
- **THEN** its mark and name are teal, and its status is grey

#### Scenario: No faint text

- **WHEN** the screen is drawn in any state, with or without colour, before or after the terminal reports its colours
- **THEN** it holds no faint attribute

### Requirement: Amber is only for waiting

Amber, the terminal's yellow, SHALL mark the `!` mark and the waiting count in the header, and on a dark background also the status of a session that waits for the user, in the list and in the details, and nothing else. The status of a waiting session SHALL be bold in both places. On a light background it SHALL keep the terminal's normal text colour, because yellow is hard to read on most light themes (owner decision, issue #72, 2026-12-25).

#### Scenario: Waiting on a dark background

- **WHEN** the screen is drawn with colour on a dark background and a session reads `waiting: question` while another reads `working`
- **THEN** the waiting session's `!` and status are amber, and no text of the working session is amber

#### Scenario: Waiting on a light background

- **WHEN** the screen is drawn with colour on a light background and the selected session reads `waiting: question`
- **THEN** its `!` and the waiting count are amber, and its status is bold without a colour in the list and in the details

### Requirement: Red is only for trouble

Red, the terminal's red, SHALL mark only the header's state when there is no daemon, the daemon stopped or the hub is off (owner decision, issue #72, 2026-12-25).

#### Scenario: Trouble is red

- **WHEN** the screen says that no daemon runs
- **THEN** the words `no daemon` in the header are red, and no other text is red

### Requirement: Teal follows the terminal's background

On a dark background the teal SHALL be `#26CEB4`, from the logo; on a light background it SHALL be `#167969`, the logo's hue with a lightness of 28%, which keeps a contrast of at least 4.5:1 (WCAG 2, level AA for normal text) on white, Solarized Light, Catppuccin Latte and Gruvbox Light (owner decision, issue #72, 2026-12-25). Until the terminal reports its background, the background SHALL count as dark, as lipgloss's own default does (draft ADR 0020).

#### Scenario: Light background

- **WHEN** the terminal reports a light background
- **THEN** the teal text is drawn in `#167969`, and apart from the teal, the grey and the status of waiting sessions every colour is the same as on a dark background

#### Scenario: Background not reported

- **WHEN** the terminal does not report its background
- **THEN** the screen is drawn as on a dark background, with the teal text in `#26CEB4`

### Requirement: The screen works without colour

When `NO_COLOR` is set to any value that is not empty (https://no-color.org), the screen SHALL draw no colour and SHALL show the same characters as with colour (issue #72). Bold is not a colour and stays. Quiet text is drawn as normal text (requirement "Quiet text falls back to the normal text colour").

#### Scenario: No colour

- **WHEN** `NO_COLOR` is set to `1` or to `yes`
- **THEN** the screen holds no colour escape sequence, and its characters are the same as on a screen drawn with colour

### Requirement: The details write out what the session waits for

In the details, `waiting: permission` SHALL read `Waiting for your permission` and `waiting: question` SHALL read `Waiting for your answer`; every other status word SHALL be shown exactly as the hub serves it (owner decision, issue #72, 2026-12-25). This keeps ADR 0008: each phrase writes out one word that aphelion itself defines, and no status is changed or inferred.

#### Scenario: Waiting for permission

- **WHEN** the hub serves a session with status `waiting: permission` and it is selected
- **THEN** its row in the list shows `!` and `permission`, and the details show `Waiting for your permission`

#### Scenario: Waiting for an answer

- **WHEN** the hub serves a session with status `waiting: question` and it is selected
- **THEN** its row in the list shows `!` and `question`, and the details show `Waiting for your answer`

### Requirement: The latest action says when it has no result

The details SHALL show `activity.action` and `activity.target` under the label `Latest action`, or `Latest action, no result yet` while `activity.running` is true (owner decision, issue #72, 2026-12-25). The screen SHALL NOT say that this action is the one a permission is for, because no source reports that (ADR 0008).

#### Scenario: Latest action still running

- **WHEN** the selected session's `activity` has action `Bash`, target `go test ./...` and `running` true
- **THEN** the details show `Bash go test ./...` under the label `Latest action, no result yet`, above the facts

#### Scenario: Latest action finished

- **WHEN** the selected session's `activity` has `running` false
- **THEN** its label is `Latest action`

### Requirement: Times are local

The time of a status fact and of the latest activity SHALL be shown before its text in the machine's local time zone, as `15:04` when it falls on the current local day and as `2 Jan 15:04` otherwise (draft ADR 0020). A fact without an `at` SHALL be shown without a time.

#### Scenario: Local time today

- **WHEN** the local time zone is `Europe/Berlin`, the local date is 2026-12-25, and the selected session has the fact text `Busy (registry)` with `at` `2026-12-25T14:17:40Z`
- **THEN** the details show `15:17` followed by `Busy (registry)`

#### Scenario: Local time on another day

- **WHEN** the local time zone is `UTC`, the local date is 2026-12-25, and a fact's `at` is `2026-12-24T09:12:00Z`
- **THEN** the fact's time reads `24 Dec 09:12`

#### Scenario: Fact without a time

- **WHEN** the selected session has a fact with no `at`
- **THEN** the details show the fact's text with no time and invent none

### Requirement: Details cut by the height end with a sign

When the details of the selected session are taller than the room for them, their last line shown SHALL be `…`, so nothing is cut without a sign (issue #72). The folder and the branch come last, so they are hidden first (owner decision, issue #72, 2026-12-25).

#### Scenario: Details taller than the room

- **WHEN** the selected session's details need more lines than there are rows for them, side by side or below the list
- **THEN** their last line shown is `…`, and the lines above it are the first lines of the details

#### Scenario: Details that fit at 80x24

- **WHEN** the terminal is 80 by 24 and the selected session's details need no more than the 22 rows below the header
- **THEN** all its fields of the requirement "Each row shows the session as the hub serves it" are shown, with no `…` line at the end

### Requirement: Quiet text falls back to the normal text colour

Quiet text SHALL be drawn in the terminal's normal text colour when no grey has the contrast that the requirement "Grey is for what is quiet" asks for, when the terminal has not reported both colours, when `NO_COLOR` is set, and while a terminal that shows the screen says that it has 16 colours or fewer (issue #84). Its meaning is in its words. The screen SHALL NOT wait for the terminal's answer.

#### Scenario: Text already below 4.5:1

- **WHEN** the terminal reports the text colour `#657B83` and the background `#FDF6E3` (Solarized Light), whose contrast is below 4.5:1
- **THEN** idle rows, labels, folders, branches, lines and the key hint are drawn in the normal text colour

#### Scenario: No grey quieter than the text

- **WHEN** the terminal reports the text colour `#839496` and the background `#002B36` (Solarized Dark), whose contrast is 4.75:1, and no grey of the palette lies between 4.5:1 and that
- **THEN** quiet text is drawn in the normal text colour

#### Scenario: No answer from the terminal

- **WHEN** the terminal reports neither its text colour nor its background
- **THEN** the screen is drawn at once, readable, with quiet text in the normal text colour

#### Scenario: Only the background reported

- **WHEN** the terminal reports its background but not its text colour
- **THEN** quiet text is drawn in the normal text colour

#### Scenario: The answer comes later

- **WHEN** the screen is drawn with quiet text in the normal text colour and the terminal then reports both colours
- **THEN** the screen redraws with quiet text in the grey, with no key pressed

#### Scenario: Sixteen colours

- **WHEN** the terminal supports 16 colours and reports both colours
- **THEN** quiet text is drawn in the normal text colour, in the list and in the window's key line

#### Scenario: 256 colours

- **WHEN** the terminal supports 256 colours and reports both colours
- **THEN** quiet text does not fall back: it is drawn in the same grey of the palette as on a terminal with 24-bit colour that reports the same colours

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

While no code and no agent is shown, the list's pane SHALL take the whole window above the key line (owner decision, issue #79, 2026-12-25, OD 1 of design.md). When the shown session's Neovim ends while its agent runs, the agent SHALL take the code's place.

#### Scenario: No code open

- **WHEN** the window opens for the first time
- **THEN** the list's pane takes the whole width of the window, from its first line to the line above the key line

#### Scenario: The code ended

- **WHEN** the user ends the Neovim beside the list and no agent of the window runs below it
- **THEN** the list's pane takes the whole window again, from its first line to the line above the key line

#### Scenario: The code ended above a running agent

- **WHEN** the user ends the Neovim of a session whose agent of the window runs
- **THEN** the agent takes the whole height beside the list

### Requirement: The widths follow the list and the window

The widths of the list's pane and the code SHALL follow each list from the hub and each new size of the window without a key press. A list that arrives while one pane fills the window SHALL NOT end full screen; its width SHALL apply once full screen ends.

#### Scenario: A longer name arrives

- **WHEN** the code of a session is open and the hub sends a list with a session whose name is longer than every name before
- **THEN** the list's pane widens for it, up to a third of the window, with no key pressed

#### Scenario: A longer name arrives in full screen

- **WHEN** the code fills the window, the hub sends a list with a session whose name is longer than every name before, and the user then leaves full screen
- **THEN** the code fills the window until then, and the list's pane is then as wide as that list needs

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

### Requirement: Open code keeps a row

While the hub does not list the session of a running Neovim, also when no daemon runs, the list SHALL show a row for that code, grey, after every session, with the name its session had (draft ADR 0024). `enter` on it SHALL show that Neovim, also when its folder is gone. The row SHALL be there after the list was started again and after `aphelion tui` attached again, and SHALL go when its Neovim ends.

#### Scenario: The session leaves the list

- **WHEN** session A's code is open with an unsaved edit, and the hub sends a list without A
- **THEN** the last row reads A's name and `code open`, and `enter` on it shows A's Neovim with the unsaved edit

#### Scenario: The daemon stops

- **WHEN** the code of sessions A and B is open and the daemon stops
- **THEN** the screen says that the daemon stopped and shows a row `code open` for A and for B, and `enter` on each shows its Neovim

#### Scenario: The list is started again

- **WHEN** the hub no longer lists session A, whose code is open, the list's process was killed, and the user runs `aphelion tui` again
- **THEN** the list shows A's row `code open`, and `enter` on it shows the same Neovim

#### Scenario: Its Neovim ends

- **WHEN** the row of session A reads `code open` and the user ends A's Neovim
- **THEN** the row is gone

### Requirement: The row of open code makes up no status

The row of open code whose session the hub does not list SHALL read `code open` in place of a status, because the hub says nothing about that session any more (ADR 0008); with an agent of the window below the code, it SHALL read what the requirement "A started agent keeps a row" says. Its details SHALL show the folder and say why there is no status: that the daemon no longer lists the session or lists none for this code or agent, or, without a daemon, what the screen without a daemon says.

#### Scenario: No longer listed

- **WHEN** the hub lists other sessions but not session A, whose code is open, and A's row is selected
- **THEN** the row and the details read `code open`, not `exited` or `idle`, and the details show the folder and say that the daemon no longer lists the session

#### Scenario: No daemon

- **WHEN** no daemon runs, session A's code is open and its row is selected
- **THEN** the details say that no daemon runs and show `aphelion daemon`

#### Scenario: Code with an agent

- **WHEN** no daemon runs and the code and the running agent of one session are open
- **THEN** the list has one row for both, which reads `agent open`

### Requirement: Open code follows its process to a new session

An agent can give its running process a new session, as Claude Code does on `/clear`. When the session of open code is gone from the list or reads `exited`, and a listed session of this machine that has not ended has the same `pid` and the code's folder as its `cwd`, the code SHALL belong to that session: `enter` on it shows the running Neovim, and the code's title and the quit question name it (draft ADR 0024).

#### Scenario: Enter right after /clear

- **WHEN** session A of process 4101 has its code open with an unsaved edit, the hub sends a list in which A reads `exited` and session B has `pid` 4101 and the same `cwd`, and the user presses `enter` on B
- **THEN** A's Neovim is shown with the unsaved edit and B's name as its title, and no Neovim was started

#### Scenario: Two sessions in one folder

- **WHEN** sessions A and B of two processes in the same folder both have code open, and both get a new session
- **THEN** each new session opens the Neovim of its own process, and the list has one row for each

### Requirement: Two sessions never share a Neovim

With any doubt about which session open code belongs to, it SHALL stay with its old session and keep a row of its own: when its process is not known or had ended with its session, when more than one session matches, when the new session has code of its own, or when other open code had the same process and folder.

#### Scenario: The new session has code

- **WHEN** session A's code is open, A left the list, and session B with the same `pid` and folder has code of its own
- **THEN** B opens its own Neovim, and A's code has a row that reads `code open`

#### Scenario: The process number is used again

- **WHEN** session A, whose code is open, ended with its process, and later another process with the same `pid` runs session C in the same folder
- **THEN** A's code keeps its own row, and `enter` on C starts a new Neovim

### Requirement: A session that cannot be opened says why

When the selected session has no open code and its folder does not exist, `enter` SHALL say so, name the folder, and start nothing. When the session's `machine` is not this machine's host name, `enter` SHALL say on which machine it runs and that its code is not on this one, and start nothing (owner decision, issue #79, 2026-12-25, OD 4 of design.md; a read-only live view comes with #61 and #55). The message SHALL stay in the list's pane until the next key.

#### Scenario: Folder gone

- **WHEN** the selected session's `cwd` does not exist and the user presses `enter`
- **THEN** the list's pane says that the folder of that session is gone and names the folder, and no Neovim starts

#### Scenario: Another machine

- **WHEN** the selected session's `machine` is `laptop-b`, this machine is called otherwise, and the user presses `enter`
- **THEN** the list's pane says that the session runs on `laptop-b` and that its code is not on this machine, and no Neovim starts, also when a folder with the same path exists here

### Requirement: ctrl-l moves from the list to the code

In the list, `ctrl-l` SHALL move the focus to the code when code is beside the list, also with an agent below it, to the agent when only an agent is, and do nothing otherwise; `ctrl-h` SHALL do nothing (ADR 0022). `ctrl-l` SHALL do so on every screen of the list: also while the key help is shown, no daemon runs or the hub lists no session, and from the quit question, which it closes, so that the user can save what the question named.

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

#### Scenario: From the quit question

- **WHEN** the quit question is shown and the user presses `ctrl-l`
- **THEN** the question closes, everything keeps running and the code has the focus

#### Scenario: No code open

- **WHEN** no code and no agent is shown and the user presses `ctrl-l` in the list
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

`alt-s` SHALL show the pane with the focus over the whole window, except the key line, and `alt-s` again SHALL bring back the window as it was. It SHALL work in the list, in Neovim in every mode and in an agent (ADR 0022). Moving the focus to another pane SHALL bring back the whole window.

#### Scenario: Full screen and back

- **WHEN** the code has the focus, Neovim is in insert mode and the user presses `alt-s` twice
- **THEN** after the first press the code fills the window above the key line, and after the second the list and the code are side by side as before

#### Scenario: Leaving full screen by moving

- **WHEN** the code fills the window and the user presses `ctrl-h` in Neovim's leftmost split in normal mode
- **THEN** the list and the code are side by side and the list has the focus

#### Scenario: The agent in full screen

- **WHEN** an agent has the focus and the user presses `alt-s`
- **THEN** the agent fills the window above the key line and receives no key

### Requirement: One line shows aphelion's keys

The window's last line SHALL always show the keys that aphelion claims in the pane with the focus, each with what it does, and SHALL change when the focus moves (ADR 0022). The line SHALL stay in full screen, SHALL be grey (requirement "Grey is for what is quiet"), and SHALL be cut at the right with `…` when the window is narrower than it (requirement "Rows fit the terminal").

#### Scenario: In full screen

- **WHEN** the code fills the window after `alt-s`
- **THEN** the last line still shows the keys

### Requirement: The key line names the keys of the pane with the focus

The key line SHALL name every key of the pane with the focus in one short text for every width of the terminal, aphelion's `alt` keys together at the end after `alt:`, each as its letter and one word; the key help keeps the full words (owner decision, issue #10, 2026-12-26; ADR 0022, ADR 0044). In the list it SHALL read `enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full`, and in the code and in an agent as the scenarios say.

#### Scenario: Focus in the list

- **WHEN** the list has the focus
- **THEN** the last line of the window reads `enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full`

#### Scenario: Focus in the code

- **WHEN** the code has the focus
- **THEN** the last line reads `ctrl-h ctrl-l splits and list (normal mode) · alt: w list g agent n next s full`

#### Scenario: Focus in an agent

- **WHEN** an agent has the focus
- **THEN** the last line reads `alt: w list g code n next s full`

#### Scenario: 80 columns

- **WHEN** the terminal is 80 columns wide
- **THEN** each of the three lines is shown whole, with tmux's space before it

### Requirement: The code's title names its session

The line above the code SHALL show the name of the session whose code it is, cleaned as the requirement "Text from sessions cannot control the terminal" says and shortened at the right with `…` when it does not fit. When the session gets another name, the line SHALL show the new one.

#### Scenario: Title

- **WHEN** the code of session `9-tui-list` is open
- **THEN** the line above the code shows `9-tui-list`

#### Scenario: A session is renamed

- **WHEN** the code of session `9-tui-list` is open and the hub sends a list in which that session is called `tui-done`
- **THEN** the line above the code shows `tui-done` with no key pressed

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

When the terminal that shows the window closes, the window's tmux server, its Neovims and their unsaved edits, and its agents SHALL keep running, and `aphelion tui` SHALL show that same window again, with the same code and agent on screen (ADR 0022). An agent that waits on a question or a permission SHALL still wait, and the user SHALL be able to answer it then. When `aphelion tui` runs while the window is open in another terminal, both terminals SHALL show the same window.

#### Scenario: Back after closing the terminal

- **WHEN** session A's code is open with an unsaved edit, the terminal is closed, and the user runs `aphelion tui` in a new terminal
- **THEN** the window shows A's code with the unsaved edit, and no Neovim was started again

#### Scenario: A waiting agent survives

- **WHEN** a stand-in agent that the user started shows a question and waits for a line, the terminal is closed, the user runs `aphelion tui` in a new terminal and answers `y` in the agent
- **THEN** the agent's process id did not change, it shows the question before the answer, and it receives `y`

### Requirement: Quitting asks and closes everything

`q` and `ctrl+c` in the list SHALL quit. When no Neovim and no agent of the window runs, they SHALL close it at once. Otherwise they SHALL first name each file with an unsaved edit and its session, then each running agent with its session and status, then the sessions whose code is open, and ask. `y` SHALL then end every Neovim, with its unsaved edits, and every agent, as the requirements below say, and close the window; any other key SHALL close the question and keep everything (ADR 0022).

#### Scenario: An unsaved edit

- **WHEN** session A's Neovim has an unsaved edit in `internal/hub/hub.go` and the user presses `q` in the list
- **THEN** the list's pane names A and `hub.go` and asks, and every Neovim keeps running until the user answers

#### Scenario: A running agent

- **WHEN** session A's agent of the window is `working` and the user presses `q` in the list
- **THEN** the list's pane names A's agent and `working` and asks, and the agent keeps running until the user answers

#### Scenario: Keep working

- **WHEN** the question is shown and the user presses `n`
- **THEN** the question closes, and every Neovim, every agent and the unsaved edit are still there

#### Scenario: Nothing open

- **WHEN** the code of no session was opened, no agent was started, and the user presses `q`
- **THEN** the window closes without a question

### Requirement: The quit question leaves nothing out

`y` SHALL never throw away something that the quit question neither named nor counted. The question MAY take the list's whole pane. When its names do not fit even there, it SHALL say how many more there are of each kind, and names of unsaved files SHALL be the last to give way. In a pane too small for the numbers, the list SHALL say so instead of asking, and `y` SHALL keep everything.

#### Scenario: More unsaved files than lines

- **WHEN** the window is 80 by 24, twelve sessions have code open, nine of them with three unsaved files each, and the user presses `q` in the list
- **THEN** the question names unsaved files first, says how many more there are, and asks

#### Scenario: No room for the numbers

- **WHEN** the list's pane has fewer lines than the numbers and the question's keys need, and the user presses `q` and then `y`
- **THEN** the list says that it is too small to ask, and every Neovim keeps running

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

When the user ends the Neovim that is on screen, for example with `:q`, its pane SHALL close and the list SHALL take the whole window, unless the session's agent of the window still runs, which then takes the code's place. A later `enter` on that session SHALL start a new Neovim for it. A Neovim that ends out of sight SHALL be started again in the same way.

#### Scenario: :q

- **WHEN** session A's code is on screen, A has no agent of the window, and the user runs `:q` in its only window
- **THEN** the list takes the whole window and has the focus, and `enter` on A starts a new Neovim

#### Scenario: :q above an agent

- **WHEN** session A's code and running agent are on screen and the user runs `:q` in its only window
- **THEN** the agent takes the whole height beside the list, and `enter` on A starts a new Neovim above it

### Requirement: The TUI writes only its sockets

No TUI code path SHALL write a file other than the socket of the window's tmux server and the sockets of its Neovims, in the folder of the requirement "The sockets are in a folder only the user can read", and none SHALL open a network connection. The TUI's connections SHALL be the hub's socket, the window's tmux server and its Neovims. What Neovim or an agent writes itself, such as swap, undo and history files, belongs to that program and its configuration, as when the user runs it.

#### Scenario: Nothing written

- **WHEN** the TUI runs against a hub, the list changes, the user opens the key help, leaves it and quits without opening any code, with `HOME`, the XDG folders, `TMPDIR` and the working folder each set to an empty folder
- **THEN** those folders hold nothing new except the hub's own socket and the folder that holds it

#### Scenario: Starting an agent writes nothing of aphelion's

- **WHEN** the user starts a stand-in agent that writes nothing, with `HOME`, the XDG folders, `TMPDIR` and the working folder each set to an empty folder
- **THEN** those folders hold nothing new except the hub's own socket, the window's sockets, the folder that holds them, and what Neovim itself writes

### Requirement: A copy in the window reaches the terminal

aphelion's tmux server SHALL pass a copy that a program in the window makes with the terminal's clipboard escape sequence (OSC 52) on to the terminal that shows the window. aphelion SHALL NOT change the user's tmux to let the copy through when the window runs inside it (owner decision, issue #79, 2026-12-25, OD 5 of design.md: aphelion's server sets `set-clipboard on`).

#### Scenario: Copy from Neovim

- **WHEN** Neovim in the window writes an OSC 52 sequence for the text `hello`
- **THEN** the terminal that shows the window receives an OSC 52 sequence for `hello`

### Requirement: Quitting lets each Neovim end by itself

After `y` on the quit question, each Neovim of the window SHALL be told to end, also one that did not answer the question, and the window SHALL close once every Neovim and every agent has ended, with no fixed wait (ADR 0001, draft ADR 0024). While a Neovim has not ended, the list SHALL name its session as not ended yet; `y` SHALL then end by its process only the Neovim being ended at that moment, and any other key SHALL change nothing.

#### Scenario: A Neovim in a prompt ends by itself

- **WHEN** session A's Neovim has run a command, waits in its hit-enter prompt, and the user presses `q` and then `y`
- **THEN** the window closes without another key, A's Neovim has written that command to its history file, and no swap file of A's Neovim is left

#### Scenario: A Neovim that hangs

- **WHEN** session A's Neovim runs a loop that reads no key, and the user presses `q` and then `y`
- **THEN** the list names A as not ended yet and the window stays
- **AND** when the user presses `y` again, no process of the window runs and none of its sockets is left

#### Scenario: A Neovim that refuses to quit

- **WHEN** session A's Neovim refuses `:qa!`, for example because an autocommand stops it, and the user presses `q` and then `y`
- **THEN** the list names A as not ended yet and the window stays
- **AND** when the user presses `y` again, A's Neovim ends and the window closes

### Requirement: The window does not open inside itself

When `aphelion tui` runs in a pane of the window, for example in a terminal inside its Neovim, it SHALL say that this terminal is already in aphelion's window, exit with a status other than 0, and leave the window as it is. It SHALL tell so by the value `TMUX` had when it started, which names the window's own tmux socket.

#### Scenario: aphelion tui inside the window

- **WHEN** the window is open and the user runs `aphelion tui` in one of its panes
- **THEN** it says that this terminal is already in aphelion's window and exits with a status other than 0, and the window has the same panes and clients as before

#### Scenario: Inside the user's tmux

- **WHEN** `TMUX` names the user's own tmux server and the user runs `aphelion tui`
- **THEN** the window opens as the requirement "The window runs on a tmux server of aphelion's own" says

### Requirement: alt-w goes to the list from anywhere

`alt-w` SHALL move the focus to the list from any pane of the window, whatever its program does, also when it hangs, waits in a prompt or is in insert mode, because aphelion's tmux server takes the key before the pane (owner decision, issue #111, 2026-12-26). From full screen it SHALL bring back the whole window. In the list it SHALL do nothing, also in full screen. No program in the window SHALL receive `alt-w`.

#### Scenario: A hanging Neovim in front

- **WHEN** the code has the focus, its Neovim runs a loop that reads no key, and the user presses `alt-w`
- **THEN** the list has the focus
- **AND** when the user then presses `q`, the list asks the quit question

#### Scenario: From full screen

- **WHEN** the code fills the window and the user presses `alt-w`
- **THEN** the list and the code are side by side and the list has the focus

#### Scenario: In the list

- **WHEN** the list has the focus, beside the code or over the whole window, and the user presses `alt-w`
- **THEN** nothing changes

### Requirement: Neovims end one after another

After `y`, the window's Neovims SHALL end one after another, each only once the one before has ended, so that no two write their history file at once. A Neovim SHALL count as ended only once its process has ended. Those that answered the quit question SHALL end first, then those that did not, each in the order of the question. No error while a Neovim ends SHALL keep it waiting for a key.

#### Scenario: History of every Neovim kept

- **WHEN** four sessions' Neovims each have commands of their own in their history and the user presses `q` and then `y`
- **THEN** the history file holds every one of those commands, and no temporary file `*.tmp.*` is left beside it

#### Scenario: A hanging Neovim costs the others nothing

- **WHEN** session A's Neovim runs a loop that reads no key, session B's Neovim has a command in its history, and the user presses `q` and then `y`
- **THEN** B's Neovim ends by itself and has written that command to its history file, and the list names only A as not ended yet, with `y ends A now` as its last line

#### Scenario: The second y ends only one

- **WHEN** session A's Neovim refuses `:qa!`, session B's Neovim has a command in its history, the question names A first, and the user presses `q` and then `y`
- **THEN** the list names A and then B as not ended yet, and B's Neovim still runs
- **AND** when the user presses `y` again, B's Neovim ends by itself and has written that command to its history file, and the window closes

### Requirement: The colours follow the terminal that shows the window

When a terminal shows the window or leaves it, the list SHALL forget the reported colours, ask again and draw by the new answer (issue #123). When tmux learns the terminal's colours only later, as over a slow connection, the list SHALL ask again once tmux says so, which it does from 3.6 on, and on each key press in the list until it has both; it SHALL use no waiting time (draft ADR 0050). A tmux before 3.4 never tells them (draft ADR 0025).

#### Scenario: Opened in another terminal

- **WHEN** the window is closed in a terminal with the colours of Nord and opened in one with those of Catppuccin Latte
- **THEN** quiet text changes from the palette's colour 247 to 242, and the teal to `#167969`

#### Scenario: Fewer colours and back

- **WHEN** the window is closed and opened in a terminal with 16 colours, and then in one with 256
- **THEN** quiet text is in the normal text colour in the first and grey in the second

#### Scenario: A slow connection

- **WHEN** the terminal's answer reaches tmux only after the list has asked
- **THEN** quiet text is in the normal text colour until then and grey after, with tmux 3.6 with no key pressed, and with tmux 3.4 to 3.5a after the next key press in the list

#### Scenario: The user's tmux moves

- **WHEN** aphelion runs in the user's own tmux, that tmux is closed in a dark terminal and opened in a light one while aphelion runs on, and the tmux is 3.6
- **THEN** quiet text changes to the grey for the light background with no key pressed
