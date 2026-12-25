# tui Specification

## Purpose
aphelion's terminal UI: a keyboard-only workplace that shows what the agent sessions are doing and why (ADR 0007). It is a client of the hub and never parses agent internals (ADR 0009).

## Requirements

### Requirement: One command opens the session list

One command SHALL open a full-screen list of the sessions that the hub on this machine serves, controlled by the keyboard only (ADR 0007). Owner decision, issue #9, 2026-12-25: the command is `aphelion tui`, and `aphelion` alone keeps printing its usage.

#### Scenario: The command

- **WHEN** the user runs `aphelion tui`
- **THEN** the session list opens full-screen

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

### Requirement: The TUI writes only to the terminal

No TUI code path SHALL write a file, open a network connection or change anything outside the terminal it draws on. Its only connection is to the hub's socket.

#### Scenario: Nothing written

- **WHEN** the TUI runs against a hub, the list changes, the user opens the key help and leaves, with `HOME`, the XDG folders, `TMPDIR` and the working folder each set to an empty folder
- **THEN** those folders hold nothing new except the hub's own socket

### Requirement: The list follows the hub without a key press

Each list the hub sends SHALL replace the whole list on screen and redraw it without a key press (hub requirement "Clients can follow changes", ADR 0017). The TUI SHALL keep no session state of its own between lists.

#### Scenario: A status changes

- **WHEN** the list is open and a session goes from `working` to `waiting: question`
- **THEN** its row shows `waiting: question` with no key pressed

#### Scenario: A session leaves

- **WHEN** the list is open and the hub sends a list without one of the sessions
- **THEN** that session's row is gone with no key pressed

### Requirement: Each row shows the session as the hub serves it

Each session SHALL show its `name`, its `status` word exactly as the hub serves it, its latest activity from `activity.action` and `activity.target`, its folder `cwd` and its `branch`. The TUI SHALL NOT change, infer or time out a status (ADR 0008).

#### Scenario: Status shown verbatim

- **WHEN** the hub serves a session with status `waiting: input needed`
- **THEN** its row shows the words `waiting: input needed` unchanged

#### Scenario: No activity yet

- **WHEN** the hub serves a session with no `activity`
- **THEN** its row shows no activity and invents none

#### Scenario: Exited session

- **WHEN** the hub serves a session with status `exited`
- **THEN** its row shows `exited` for as long as the hub serves it

### Requirement: Rows are ordered by need

The rows SHALL be ordered by need: first the waiting sessions, then `working`, then custom statuses, then `idle 60s+`, then `idle`, then `exited`. Within each group the session with the oldest `started_at` SHALL come first (owner decision, issue #9, 2026-12-25).

#### Scenario: Rows ordered by need

- **WHEN** the hub serves sessions with statuses `exited`, `idle`, `idle 60s+`, `compacting`, `working` and `waiting: question`
- **THEN** the rows show them in the order `waiting: question`, `working`, `compacting`, `idle 60s+`, `idle`, `exited`

#### Scenario: Oldest first within a group

- **WHEN** the hub serves two `working` sessions that started at different times
- **THEN** the one that started first is on the higher row

### Requirement: Each session takes two lines

Each session SHALL take two lines: the first holds the marks, the name, the status and the latest activity, and the second holds the folder and the branch. When the first line does not fit, the activity SHALL give way first and then the name. When the second line does not fit, the folder SHALL be shortened from the left first and then the branch cut at the right (owner decision, issue #9, 2026-12-25).

#### Scenario: Two lines per session

- **WHEN** the hub serves a session with a name, a status, an activity, a folder and a branch
- **THEN** its first line shows the name, the status and the activity, and its second line shows the folder and the branch

#### Scenario: Activity gives way first

- **WHEN** a session's first line is wider than the terminal
- **THEN** its activity is shortened with `…` before its name is, and its marks and status are shown whole while the terminal is wide enough for them

#### Scenario: Folder gives way first

- **WHEN** a session's second line is wider than the terminal
- **THEN** its folder is shortened from the left with `…` before its branch is cut

### Requirement: Exited sessions stay in place

An exited session SHALL stay in the list with the word `exited`, last in the order, and SHALL also be drawn dimmed (owner decision, issue #9, 2026-12-25).

#### Scenario: Exited last

- **WHEN** the hub serves an `exited` session and a `working` session
- **THEN** the exited session is on the last row and shows the word `exited`

### Requirement: Rows fit the terminal

No line SHALL be wider than the terminal. A field of a session that does not fit SHALL be shortened with `…` rather than wrapped or dropped; a status fact that does not fit SHALL wrap, so no part of it is hidden. At 80 columns by 24 rows, the size the ux reviewer persona checks (ADR 0011), every session SHALL show all five fields of the requirement "Each row shows the session as the hub serves it". There is no smallest supported size (owner decision, issue #9, 2026-12-25).

#### Scenario: Long branch at 80x24

- **WHEN** the terminal is 80 by 24 and a session's branch is longer than the room left for it
- **THEN** the branch ends in `…` and no line is wider than 80 columns

#### Scenario: Long fact at 80x24

- **WHEN** the terminal is 80 by 24 and the selected session has a fact longer than 80 columns
- **THEN** the whole fact is shown over more than one line

### Requirement: The selected session shows why it has its status

The screen SHALL show every entry of the selected session's `status_facts` (ADR 0008). Moving the selection SHALL show the facts of the newly selected session.

#### Scenario: Move the selection

- **WHEN** the first session is selected and the user presses `j`
- **THEN** the screen shows the `status_facts` of the second session and not those of the first

### Requirement: The selection stays on its session

When a new list arrives, the selection SHALL stay on the session with the same `session_id`, wherever its row moved. When that session left the list, the selection SHALL move to the session now at the same position, or to the last session when the list got shorter.

#### Scenario: Rows reorder

- **WHEN** session B is selected and a new list moves B from the second row to the first
- **THEN** B is still selected and its facts are shown

#### Scenario: Selected session leaves

- **WHEN** the last session is selected and it leaves the list
- **THEN** the session that is now last is selected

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

A status other than `working`, `idle`, `idle 60s+`, `exited`, `waiting` or one beginning with `waiting: ` SHALL show its word unchanged together with a mark that a user sees without colour (owner requirement, issue #9, 2026-12-24). Owner decision, issue #9, 2026-12-25: the mark is `? ` before the word, and the word is also drawn dimmed.

#### Scenario: Compacting

- **WHEN** the screen is drawn without colour and the hub serves a session with status `compacting`
- **THEN** its row shows `? compacting`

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

When nothing answers on the hub's socket, the screen SHALL say that no aphelion daemon runs on this machine, SHALL show the command `aphelion daemon` that starts one, and SHALL show no session list.

#### Scenario: Start before the daemon

- **WHEN** the user opens the list while no daemon runs
- **THEN** the screen says that no daemon runs and shows `aphelion daemon`

#### Scenario: No runtime folder

- **WHEN** the user opens the list while `XDG_RUNTIME_DIR` is not set
- **THEN** the screen says that the hub is off because `XDG_RUNTIME_DIR` is not set (hub requirement "Only the user's own account can reach the hub")

### Requirement: The TUI connects by itself when a daemon starts

Once a daemon serves the hub's socket, the TUI SHALL connect and show the sessions without a key press. It SHALL notice the socket by watching its path, with no retry interval to choose (draft ADR 0019).

#### Scenario: Daemon starts later

- **WHEN** the screen says that no daemon runs and a daemon then starts and lists two sessions
- **THEN** the screen shows those two sessions with no key pressed

#### Scenario: Socket left by a killed daemon

- **WHEN** a killed daemon left its socket file, the user opens the list, and a new daemon then starts
- **THEN** the screen first says that no daemon runs and then shows the new daemon's sessions

### Requirement: A daemon that stops is shown as gone

When the hub's connection ends, the TUI SHALL at once stop showing the list and SHALL say that the daemon stopped, never leaving a list on screen that looks live. It SHALL then connect again by itself as in the requirement "The TUI connects by itself when a daemon starts".

#### Scenario: Daemon stops

- **WHEN** the list is open and the daemon stops
- **THEN** the screen shows no session and says that the daemon stopped

#### Scenario: Daemon comes back

- **WHEN** the screen says that the daemon stopped and a daemon starts again
- **THEN** the screen shows that daemon's sessions with no key pressed

### Requirement: Keys

`j` and the down arrow SHALL select the next session, `k` and the up arrow the previous one, `?` SHALL show and hide the key help, and `q` and `ctrl+c` SHALL leave and give the terminal back as it was. Owner decision, issue #9, 2026-12-25: the TUI answers to no other key.

#### Scenario: Other keys do nothing

- **WHEN** the list is open and the user presses `g`, `G`, `/` or `enter`
- **THEN** the screen does not change

#### Scenario: Leave

- **WHEN** the list is open and the user presses `q`
- **THEN** the program exits with status 0 and the terminal leaves the alternate screen

#### Scenario: Selection at the end

- **WHEN** the last session is selected and the user presses `j`
- **THEN** the last session stays selected

### Requirement: The key help lists every active key

The key help SHALL list every key the TUI answers to on the screen it was opened from, each with what it does, and no key it does not answer to.

#### Scenario: Help is complete

- **WHEN** the user presses `?` on the session list
- **THEN** the help lists `j`, `k`, the arrows, `?`, `q` and `ctrl+c`, and no other key
