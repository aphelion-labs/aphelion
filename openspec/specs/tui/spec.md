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
- **THEN** its row shows the icon of `waiting: question` and `question` with no key pressed

#### Scenario: A session leaves

- **WHEN** the list is open and the hub sends a list without one of the sessions, whose code is not open
- **THEN** that session's row is gone with no key pressed

### Requirement: Each row shows the session as the hub serves it

The list SHALL show each session's state icon, `name` and `status`, without a prefix `waiting: `, because the icon of waiting says it (owner, issue #72, 2026-12-25). The details SHALL show, in this order, the selected session's state icon and `name`, its `status`, its latest `activity`, for a session that waits how the user answers it, its folder `cwd` and `branch`, and its `status_facts` (issue #125; design.md OD 4). The TUI SHALL NOT change, infer or time out a status (ADR 0008).

#### Scenario: Status shown verbatim

- **WHEN** the hub serves a session with status `waiting: input needed` and it is selected
- **THEN** its row in the list shows the icon of waiting and `input needed`, and the details show the words `waiting: input needed` unchanged

#### Scenario: Bare waiting

- **WHEN** the hub serves a session with status `waiting` and it is selected
- **THEN** its row in the list shows the icon of waiting and `waiting`, and the details show `waiting`

#### Scenario: Order of the details

- **WHEN** the selected session waits, has an activity, facts, a folder and a branch, and there is room for all of them
- **THEN** the details show its name, its status, its latest activity, how to answer it, its folder, its branch and its facts, from top to bottom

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

A session whose status is `waiting` or begins with `waiting: ` (daemon requirements "Waiting on a question", "Waiting on a permission", "Other registry waits pass through" and "Registry statuses without a rule pass through") SHALL carry a mark that a user sees without colour: the icon of its waiting status before its name (owner, issue #9, 2026-12-25; issue #125). Its name, icon and word SHALL be bold, and the list's title bar SHALL count the waiting sessions as "N waiting".

#### Scenario: Waiting without colour

- **WHEN** the screen is drawn without colour and one session reads `waiting: permission` while another reads `working`
- **THEN** the waiting session's row carries the icon of `waiting: permission` and is bold, and the working session's row carries the icon of `working` and is not bold

#### Scenario: Waiting count in the header

- **WHEN** the hub serves two sessions whose status begins with `waiting: ` and one that reads `working`
- **THEN** the list's title bar says `2 waiting`

#### Scenario: Bare waiting

- **WHEN** the screen is drawn without colour and the hub serves a session whose status is `waiting`
- **THEN** its row carries the icon of a waiting status and is bold

### Requirement: Statuses aphelion does not know are marked as custom

A status other than `working`, `idle`, `idle 60s+`, `exited`, `waiting` or one beginning with `waiting: ` SHALL show its word unchanged together with a mark that a user sees without colour (owner requirement, issue #9, 2026-12-24): the icon of a status aphelion does not know, before the session's name in the list and in the details (issue #125). The word and its icon SHALL be magenta (window-look requirement "Each colour has one meaning").

#### Scenario: Compacting

- **WHEN** the screen is drawn without colour, the hub serves a session with status `compacting` and it is selected
- **THEN** its row and the details show the icon of a status aphelion does not know and `compacting`, and no `?`

#### Scenario: Known statuses carry no custom mark

- **WHEN** the hub serves sessions with statuses `working`, `idle`, `idle 60s+`, `exited` and `waiting: question`
- **THEN** none of their rows carries the icon of a status aphelion does not know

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

### Requirement: The list and the selected session sit side by side

While no code is open beside the list and the list's pane is 80 columns wide or more, the screen SHALL show the list of sessions on the left and the details of the selected session on the right, each on a surface of its own, under the list's title bar (owner decision, layout C, issue #72, 2026-12-25; issue #125). 80 columns is the width of the acceptance criterion of issue #72, 80x24 (owner decision, issue #72, 2026-12-25).

#### Scenario: Side by side at 80x24

- **WHEN** the terminal is 80 by 24, no code is open and the hub serves six sessions
- **THEN** the six sessions are listed on the left, one line each, and the selected session's details are on their own surface to the right of the list

#### Scenario: Details follow the selection

- **WHEN** the first session is selected and the user presses `j`
- **THEN** the details show the second session and nothing of the first

### Requirement: On a narrow terminal the details go below the list

When the list's pane is narrower than 80 columns, or code is open beside it (issue #79), the selected session's details SHALL stand below the list, across the pane's width, on a surface of their own (issue #125). The list SHALL take the rows it needs, at most half of the rows below the title bar and always the selected session's row; the details SHALL take the rest (owner, issue #72, 2026-12-25). The title bar is the list's first line (window-look requirement "Each area has a title bar").

#### Scenario: 79 columns against 80

- **WHEN** no code is open and the terminal is 80 columns wide and is then made 79 columns wide
- **THEN** at 80 columns the details are to the right of the list, and at 79 columns they are below it, with no key pressed

#### Scenario: A short list takes only its rows

- **WHEN** the terminal is 43 by 36 and the hub serves six sessions of one group
- **THEN** the list takes eight rows, the six sessions and an empty row above and below them, and the details' surface follows directly below it

#### Scenario: A long list stops at half

- **WHEN** the list's pane leaves 18 rows below the title bar and the hub serves twelve sessions
- **THEN** the list takes nine rows, and the details take the other nine

#### Scenario: Beside code on a wide window

- **WHEN** the window is 240 by 50, code is open beside the list, and a long name makes the list's pane 80 columns wide, a third of the window
- **THEN** the details are below the list and not beside it

### Requirement: The two sides share the width

Side by side, the list side SHALL be as wide as its rows on screen need, but at most half the screen, and the details side SHALL take the rest. When the rows need more than half, the names SHALL give way first (owner decision, issue #72, 2026-12-25).

#### Scenario: Short names on a wide terminal

- **WHEN** the terminal is 120 by 36 and every name and status fits in half the screen
- **THEN** the details' surface begins one space after the widest status in the list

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

### Requirement: The details write out what the session waits for

In the details, `waiting: permission` SHALL read `Waiting for your permission` and `waiting: question` SHALL read `Waiting for your answer`; every other status word SHALL be shown exactly as the hub serves it (owner decision, issue #72, 2026-12-25). This keeps ADR 0008: each phrase writes out one word that aphelion itself defines, and no status is changed or inferred.

#### Scenario: Waiting for permission

- **WHEN** the hub serves a session with status `waiting: permission` and it is selected
- **THEN** its row in the list shows the icon of `waiting: permission` and `permission`, and the details show `Waiting for your permission`

#### Scenario: Waiting for an answer

- **WHEN** the hub serves a session with status `waiting: question` and it is selected
- **THEN** its row in the list shows the icon of `waiting: question` and `question`, and the details show `Waiting for your answer`

### Requirement: The latest action says when it has no result

The details SHALL show `activity.action` and `activity.target` after the icon of the latest action, and below them, in quiet text, the action's time and `latest action`, or `no result yet` while `activity.running` is true (owner, issue #72, 2026-12-25; issue #125). While the session waits, they SHALL stand on a surface of their own, so that what the agent asks for is found first. The screen SHALL NOT say that this action is the one a permission is for, because no source reports that (ADR 0008).

#### Scenario: Latest action still running

- **WHEN** the selected session's `activity` has action `Bash`, target `go test ./...`, `running` true and a time of 14:06 today
- **THEN** the details show `Bash go test ./...` after the icon of the latest action, and below it `14:06` and `no result yet` in quiet text, above the folder

#### Scenario: Latest action finished

- **WHEN** the selected session's `activity` has `running` false
- **THEN** the quiet line below it reads its time and `latest action`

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

When the details of the selected session are taller than the room for them, their last line shown SHALL be `…`, so nothing is cut without a sign (issue #72). The facts come last, so they are hidden first (issue #125; design.md OD 4).

#### Scenario: Details taller than the room

- **WHEN** the selected session's details need more lines than there are rows for them, side by side or below the list
- **THEN** their last line shown is `…`, and the lines above it are the first lines of the details

#### Scenario: Details that fit at 80x24

- **WHEN** the terminal is 80 by 24 and the selected session's details need fewer rows than there are below the title bar
- **THEN** all its fields of the requirement "Each row shows the session as the hub serves it" are shown, with no `…` line at the end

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

`q` and `ctrl+c` in the list SHALL quit. When no Neovim and no agent of the window runs, they SHALL close it at once. Otherwise they SHALL first ask (requirement "The quit question names first what would be lost"). `y` SHALL then end every Neovim, with its unsaved edits, and every agent, as the requirements below say, and close the window; any other key SHALL close the question and keep everything (ADR 0022).

#### Scenario: An unsaved edit

- **WHEN** session A's Neovim has an unsaved edit in `internal/hub/hub.go` and the user presses `q` in the list
- **THEN** the list's pane asks `Quit aphelion?`, names A and `hub.go` first, under `Not saved, would be lost`, and every Neovim keeps running until the user answers

#### Scenario: A running agent

- **WHEN** session A's agent of the window is `working` and the user presses `q` in the list
- **THEN** the list's pane names A's agent and `working` under `Agents that would end` and asks, and the agent keeps running until the user answers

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

### Requirement: The quit question names first what would be lost

Under `Quit aphelion?`, the quit question SHALL name each file with an unsaved edit and its session under `Not saved, would be lost` in red, then each running agent with its session and status under `Agents that would end`, then the sessions whose code is open under `Code that would close`, and last its keys: `y` with what it does, which names the unsaved files when there are any, and `any other key` with `stay` (issue #125).

#### Scenario: What would be lost comes first

- **WHEN** session A's Neovim has an unsaved edit in `hub.go`, session B's agent runs and the user presses `q` in the list
- **THEN** the question names `hub.go` under `Not saved, would be lost`, then B under `Agents that would end`, then the sessions whose code is open, and then `y quit and lose the file` and `any other key stay`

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

### Requirement: A key help cut by the height ends with a sign

No key SHALL be left out for the states, the rule or the empty rows. Where even the keys do not fit without them, the help SHALL show the rows of keys that fit and end the last one with `…` (requirement "Details cut by the height end with a sign").

#### Scenario: A very short terminal

- **WHEN** the terminal is 80 by 12 and the user presses `?`
- **THEN** the help shows no rule, no empty row and no state, its last row ends in `…`, and no line is wider than 80 columns
