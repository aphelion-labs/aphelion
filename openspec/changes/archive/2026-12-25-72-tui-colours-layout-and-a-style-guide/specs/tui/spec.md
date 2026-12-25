## ADDED Requirements

### Requirement: The list and the selected session sit side by side

On a terminal of 80 columns or more, the screen SHALL show the list of sessions on the left and the details of the selected session on the right, separated by a vertical line, under a header line and a horizontal line (owner decision, layout C, issue #72, 2026-12-25). 80 columns is the width of the acceptance criterion of issue #72, 80x24 (owner decision, issue #72, 2026-12-25).

#### Scenario: Side by side at 80x24

- **WHEN** the terminal is 80 by 24 and the hub serves six sessions
- **THEN** the six sessions are listed on the left, one line each, and the selected session's details are on the right of the vertical line

#### Scenario: Details follow the selection

- **WHEN** the first session is selected and the user presses `j`
- **THEN** the details show the second session and nothing of the first

### Requirement: On a narrow terminal the details go below the list

On a terminal narrower than 80 columns, the screen SHALL show the details of the selected session below the list, over the whole width, separated by a horizontal line. The list SHALL take the rows it needs, but at most half of the rows below the header, and always the selected session's row; the line and the details SHALL take the rest (owner decision, issue #72, 2026-12-25). The header is the header line and the horizontal line under it.

#### Scenario: 79 columns against 80

- **WHEN** the terminal is 80 columns wide and is then made 79 columns wide
- **THEN** at 80 columns the details are to the right of the list, and at 79 columns they are below it, with no key pressed

#### Scenario: A short list takes only its rows

- **WHEN** the terminal is 43 by 36 and the hub serves six sessions
- **THEN** the list takes six rows, and the horizontal line and the details follow directly below it

#### Scenario: A long list stops at half

- **WHEN** the terminal is 43 by 20, which leaves 18 rows below the header, and the hub serves twelve sessions
- **THEN** the list takes nine rows, and the horizontal line and the details take the other nine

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

The screen SHALL use colour only in the roles of draft ADR 0020, and only on top of a mark or word that is already there (owner decision, issue #72, 2026-12-25). Teal SHALL mark aphelion itself: the word `aphelion`, the selected session's mark and name, and the name atop the details. All text without a role SHALL keep the terminal's normal colour.

#### Scenario: Teal is aphelion itself

- **WHEN** the screen is drawn with colour and a `working` session is selected
- **THEN** `aphelion`, the session's `▸` and name in the list and its name atop the details are teal, and its status has no colour

### Requirement: Grey is for what is quiet

Grey SHALL mark idle and exited rows, folders, branches, labels, lines and the key hint. It SHALL be the terminal's normal text colour with the faint attribute, not the terminal's bright black, which some themes make unreadable (owner decision, issue #72, 2026-12-25).

#### Scenario: Idle and exited are grey

- **WHEN** the screen is drawn with colour, sessions read `idle`, `idle 60s+` and `exited`, and none of them is selected
- **THEN** their rows are faint and carry no colour

#### Scenario: Grey on a selected row

- **WHEN** the screen is drawn with colour and the selected session reads `idle`
- **THEN** its mark and name are teal and not faint, and its status is faint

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
- **THEN** the teal text is drawn in `#167969`, and apart from the teal and the status of waiting sessions every colour is the same as on a dark background

#### Scenario: Background not reported

- **WHEN** the terminal does not report its background
- **THEN** the screen is drawn as on a dark background, with the teal text in `#26CEB4`

### Requirement: The screen works without colour

When `NO_COLOR` is set to any value that is not empty (https://no-color.org), the screen SHALL draw no colour and SHALL show the same characters as with colour (issue #72). Bold and faint are not colours and stay.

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

## MODIFIED Requirements

### Requirement: The list follows the hub without a key press

Each list the hub sends SHALL replace the whole list on screen and redraw it without a key press (hub requirement "Clients can follow changes", ADR 0017). The TUI SHALL keep no session state of its own between lists.

#### Scenario: A status changes

- **WHEN** the list is open and a session goes from `working` to `waiting: question`
- **THEN** its row shows `!` and `question` with no key pressed

#### Scenario: A session leaves

- **WHEN** the list is open and the hub sends a list without one of the sessions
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

### Requirement: Exited sessions stay in place

An exited session SHALL stay in the list with the word `exited`, last in the order, and SHALL also be drawn grey (owner decision, issue #9, 2026-12-25; colour, owner decision, issue #72, 2026-12-25).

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

### Requirement: Statuses aphelion does not know are marked as custom

A status other than `working`, `idle`, `idle 60s+`, `exited`, `waiting` or one beginning with `waiting: ` SHALL show its word unchanged together with a mark that a user sees without colour (owner requirement, issue #9, 2026-12-24). Owner decision, issue #9, 2026-12-25: the mark is `? ` before the word. The word is drawn in the terminal's normal colour (owner decision, issue #72, 2026-12-25: all text without a colour role keeps the normal colour).

#### Scenario: Compacting

- **WHEN** the screen is drawn without colour, the hub serves a session with status `compacting` and it is selected
- **THEN** its row and the details show `? compacting`

#### Scenario: Known statuses carry no custom mark

- **WHEN** the hub serves sessions with statuses `working`, `idle`, `idle 60s+`, `exited` and `waiting: question`
- **THEN** none of their rows carries the custom mark

## REMOVED Requirements

### Requirement: Each session takes two lines

**Reason**: The owner chose layout C on 2026-12-25 (issue #72): one line per session in the list, and the details of the selected session beside or below it. This replaces decision 3 of issue #9.

**Migration**: The requirements "Each session takes one line", "The list and the selected session sit side by side" and "On a narrow terminal the details go below the list" replace it. The activity, the folder and the branch move to the details, where they wrap or are shortened as the requirement "Rows fit the terminal" says.
