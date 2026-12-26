## MODIFIED Requirements

### Requirement: The list follows the hub without a key press

Each list the hub sends SHALL replace the whole list on screen and redraw it without a key press (hub requirement "Clients can follow changes", ADR 0017). The TUI SHALL keep no session state of its own between lists. What it shows of open code whose session is not listed comes from the window's running Neovims (requirement "Open code keeps a row").

#### Scenario: A status changes

- **WHEN** the list is open and a session goes from `working` to `waiting: question`
- **THEN** its row shows the icon of `waiting: question` and `question` with no key pressed

#### Scenario: A session leaves

- **WHEN** the list is open and the hub sends a list without one of the sessions, whose code is not open
- **THEN** that session's row is gone with no key pressed

### Requirement: Each row shows the session as the hub serves it

The list SHALL show each session's state icon, `name` and `status`, a status that begins with `waiting: ` without that prefix, because the icon of waiting already says it (owner's drawing, issue #72, 2026-12-25; window-look requirement "Each state has an icon beside its word"). The details SHALL show, in this order, the selected session's state icon and `name`, its `status`, its latest `activity`, for a session that waits how the user answers it, its folder `cwd` and `branch`, and its `status_facts` (issue #125: what an agent asks for comes first, with the key that answers it; design.md OD 4). How to answer SHALL read `alt-g answer it below the code` when the session's agent of the window is shown beside the list, `enter show it, then alt-g answer it` when the session has an agent of the window that is not shown, and `Answer it in the terminal it runs in.` for a session that the window did not start. The TUI SHALL NOT change, infer or time out a status (ADR 0008).

#### Scenario: Status shown verbatim

- **WHEN** the hub serves a session with status `waiting: input needed` and it is selected
- **THEN** its row in the list shows the icon of waiting and `input needed`, and the details show the words `waiting: input needed` unchanged

#### Scenario: Bare waiting

- **WHEN** the hub serves a session with status `waiting` and it is selected
- **THEN** its row in the list shows the icon of waiting and `waiting`, and the details show `waiting`

#### Scenario: Order of the details

- **WHEN** the selected session waits, has an activity, facts, a folder and a branch, and there is room for all of them
- **THEN** the details show its name, its status, its latest activity, how to answer it, its folder, its branch and its facts, from top to bottom

#### Scenario: The key that answers

- **WHEN** session A, whose agent of the window is shown below its code, reads `waiting: question` and is selected
- **THEN** the details show `alt-g answer it below the code` below A's latest activity, with `alt-g` in blue

#### Scenario: Started elsewhere

- **WHEN** a session that the window did not start reads `waiting: permission` and is selected
- **THEN** the details say `Answer it in the terminal it runs in.` below its latest activity

#### Scenario: Not waiting

- **WHEN** the selected session reads `working`
- **THEN** the details say nothing about how to answer it

#### Scenario: No activity yet

- **WHEN** the hub serves a session with no `activity` and it is selected
- **THEN** the details show no activity and no label for it, and invent none

#### Scenario: Exited session

- **WHEN** the hub serves a session with status `exited`
- **THEN** its row shows `exited` for as long as the hub serves it

### Requirement: Sessions waiting for the user stand out without colour

A session whose status is `waiting` or begins with `waiting: ` (daemon requirements "Waiting on a question", "Waiting on a permission", "Other registry waits pass through" and "Registry statuses without a rule pass through") SHALL carry a mark that a user sees without colour. Owner decision, issue #9, 2026-12-25, changed by issue #125: the mark is the icon of its waiting status before the session's name, the row's name, icon and word are also drawn bold, and the list's title bar counts the waiting sessions as "N waiting".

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

A status other than `working`, `idle`, `idle 60s+`, `exited`, `waiting` or one beginning with `waiting: ` SHALL show its word unchanged together with a mark that a user sees without colour (owner requirement, issue #9, 2026-12-24). Owner decision, issue #9, 2026-12-25, changed by issue #125: the mark is the icon of a status aphelion does not know, before the session's name in the list and in the details, in place of `? `. The word and its icon are drawn in magenta, the colour of something busy with something else (window-look requirement "Each colour has one meaning").

#### Scenario: Compacting

- **WHEN** the screen is drawn without colour, the hub serves a session with status `compacting` and it is selected
- **THEN** its row and the details show the icon of a status aphelion does not know and `compacting`, and no `?`

#### Scenario: Known statuses carry no custom mark

- **WHEN** the hub serves sessions with statuses `working`, `idle`, `idle 60s+`, `exited` and `waiting: question`
- **THEN** none of their rows carries the icon of a status aphelion does not know

### Requirement: The list and the selected session sit side by side

While no code is open beside the list and the list's pane is 80 columns wide or more, the screen SHALL show the list of sessions on the left and the details of the selected session on the right, each on a surface of its own, under the list's title bar (owner decision, layout C, issue #72, 2026-12-25; issue #125). 80 columns is the width of the acceptance criterion of issue #72, 80x24 (owner decision, issue #72, 2026-12-25).

#### Scenario: Side by side at 80x24

- **WHEN** the terminal is 80 by 24, no code is open and the hub serves six sessions
- **THEN** the six sessions are listed on the left, one line each, and the selected session's details are on their own surface to the right of the list

#### Scenario: Details follow the selection

- **WHEN** the first session is selected and the user presses `j`
- **THEN** the details show the second session and nothing of the first

### Requirement: On a narrow terminal the details go below the list

When the list's pane is narrower than 80 columns, or code is open beside it (issue #79), the screen SHALL show the selected session's details below the list, across the pane's width, on a surface of their own (issue #125). The list SHALL take the rows it needs, at most half of the rows below the title bar and always the selected session's row; the details SHALL take the rest (owner decision, issue #72, 2026-12-25). The title bar is the list's first line (window-look requirement "Each area has a title bar").

#### Scenario: 79 columns against 80

- **WHEN** no code is open and the terminal is 80 columns wide and is then made 79 columns wide
- **THEN** at 80 columns the details are to the right of the list, and at 79 columns they are below it, with no key pressed

#### Scenario: A short list takes only its rows

- **WHEN** the terminal is 43 by 36 and the hub serves six sessions of one group
- **THEN** the list takes six rows, and the details' surface follows directly below it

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

### Requirement: The details write out what the session waits for

In the details, `waiting: permission` SHALL read `Waiting for your permission` and `waiting: question` SHALL read `Waiting for your answer`; every other status word SHALL be shown exactly as the hub serves it (owner decision, issue #72, 2026-12-25). This keeps ADR 0008: each phrase writes out one word that aphelion itself defines, and no status is changed or inferred.

#### Scenario: Waiting for permission

- **WHEN** the hub serves a session with status `waiting: permission` and it is selected
- **THEN** its row in the list shows the icon of `waiting: permission` and `permission`, and the details show `Waiting for your permission`

#### Scenario: Waiting for an answer

- **WHEN** the hub serves a session with status `waiting: question` and it is selected
- **THEN** its row in the list shows the icon of `waiting: question` and `question`, and the details show `Waiting for your answer`

### Requirement: The latest action says when it has no result

The details SHALL show `activity.action` and `activity.target` after the icon of the latest action, and below them, in quiet text, the action's time and `latest action`, or `no result yet` while `activity.running` is true (owner decision, issue #72, 2026-12-25; issue #125: labels step back). While the session waits, the latest action SHALL stand on a surface of its own within the details, so that what the agent asks for is found first. The screen SHALL NOT say that this action is the one a permission is for, because no source reports that (ADR 0008).

#### Scenario: Latest action still running

- **WHEN** the selected session's `activity` has action `Bash`, target `go test ./...`, `running` true and a time of 14:06 today
- **THEN** the details show `Bash go test ./...` after the icon of the latest action, and below it `14:06` and `no result yet` in quiet text, above the folder

#### Scenario: Latest action finished

- **WHEN** the selected session's `activity` has `running` false
- **THEN** the quiet line below it reads its time and `latest action`

### Requirement: Details cut by the height end with a sign

When the details of the selected session are taller than the room for them, their last line shown SHALL be `…`, so nothing is cut without a sign (issue #72). The facts come last, so they are hidden first (issue #125; design.md OD 4).

#### Scenario: Details taller than the room

- **WHEN** the selected session's details need more lines than there are rows for them, side by side or below the list
- **THEN** their last line shown is `…`, and the lines above it are the first lines of the details

#### Scenario: Details that fit at 80x24

- **WHEN** the terminal is 80 by 24 and the selected session's details need no more than the rows below the title bar
- **THEN** all its fields of the requirement "Each row shows the session as the hub serves it" are shown, with no `…` line at the end

### Requirement: One line shows aphelion's keys

The window's last line SHALL always show the keys that aphelion claims in the pane with the focus, each with what it does, and SHALL change when the focus moves (ADR 0022). The line SHALL stay in full screen, SHALL tell keys and words apart (window-look requirement "The key line tells keys and words apart"), and SHALL be cut at the right with `…` when the window is narrower than it (requirement "Rows fit the terminal"). While a question is shown, it SHALL show the question's keys instead.

#### Scenario: In full screen

- **WHEN** the code fills the window after `alt-s`
- **THEN** the last line still shows the keys

#### Scenario: A question

- **WHEN** the quit question is shown
- **THEN** the last line names `y` and `any other key` and none of the list's keys

### Requirement: The key line names the keys of the pane with the focus

The key line SHALL name every key that does something in the pane with the focus, in one short text for every width of the terminal, aphelion's `alt` keys together at the end after `alt:`, each as its letter and one word; the key help keeps the full words (owner decision, issue #10, 2026-12-26; ADR 0022, ADR 0044). A key that does nothing in that place, such as `ctrl-l` and `alt-g` in the list while no code and no agent is shown, SHALL be left out (issue #125; design.md OD 1). With code and an agent shown, the list's line SHALL read `enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full`, and the code's and the agent's lines as the scenarios say.

#### Scenario: Focus in the list

- **WHEN** the list has the focus and a session's code and agent are shown
- **THEN** the last line of the window reads `enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full`

#### Scenario: Focus in the list beside code

- **WHEN** the list has the focus and the code of a session started elsewhere is shown
- **THEN** the last line reads `enter open · a new · ctrl-l code · ? keys · q quit · alt: n next s full`

#### Scenario: The list alone

- **WHEN** no code and no agent is shown
- **THEN** the last line reads `enter open · a new · ? keys · q quit · alt: n next`

#### Scenario: Focus in the code

- **WHEN** the code has the focus and an agent is shown below it
- **THEN** the last line reads `ctrl-h ctrl-l splits and list (normal mode) · alt: w list g agent n next s full`

#### Scenario: Focus in the code without an agent

- **WHEN** the code of a session started elsewhere has the focus
- **THEN** the last line reads `ctrl-h ctrl-l splits and list (normal mode) · alt: w list n next s full`

#### Scenario: Focus in an agent

- **WHEN** an agent has the focus and its code is shown above it
- **THEN** the last line reads `alt: w list g code n next s full`

#### Scenario: 80 columns

- **WHEN** the terminal is 80 columns wide
- **THEN** each of these lines is shown whole, with tmux's space before it

### Requirement: The code's title names its session

The code's title bar SHALL show the code's icon, `Code`, and the name of the session whose code it is, cleaned as the requirement "Text from sessions cannot control the terminal" says, and, where the bar has room after the name, the icon of the folder and the session's folder in cyan (window-look requirement "Each area has a title bar"). The name SHALL be shortened at the right with `…` when it does not fit, and the folder SHALL be left out before the name is cut. When the session gets another name, the bar SHALL show the new one.

#### Scenario: Title

- **WHEN** the code of session `9-tui-list` in the folder `~/src/aphelion` is open and the bar has room
- **THEN** the code's title bar shows `Code`, `9-tui-list` and `~/src/aphelion`

#### Scenario: A session is renamed

- **WHEN** the code of session `9-tui-list` is open and the hub sends a list in which that session is called `tui-done`
- **THEN** the code's title bar shows `tui-done` with no key pressed

#### Scenario: A narrow bar

- **WHEN** the code's title bar has room for `Code` and the name but not for the folder
- **THEN** it shows `Code` and the whole name, and no folder

### Requirement: Quitting asks and closes everything

`q` and `ctrl+c` in the list SHALL quit. When no Neovim and no agent of the window runs, they SHALL close it at once. Otherwise they SHALL first ask `Quit aphelion?` on the question's surface (window-look requirement "Questions stand on a surface of their own"), then name what would be lost, each file with an unsaved edit and its session under `Not saved, would be lost` in red, then each running agent with its session and status under `Agents that would end`, then the sessions whose code is open under `Code that would close`, and name the keys: `y` with what it does, which names the unsaved files when there are any, and `any other key` with `stay` (issue #125). `y` SHALL then end every Neovim, with its unsaved edits, and every agent, as the requirements below say, and close the window; any other key SHALL close the question and keep everything (ADR 0022).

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

## REMOVED Requirements

### Requirement: Colours follow the style guide

**Reason**: Issue #125 replaces the colour roles of draft ADR 0020, with teal for aphelion itself, by colour schemes in which each colour has one meaning (draft ADRs 0051 and 0053).

**Migration**: window-look requirements "The window takes its colours from a scheme", "Each colour has one meaning" and "The area with the focus is marked over its whole length".

### Requirement: Grey is for what is quiet

**Reason**: Quiet text takes the scheme's quiet colour, not a grey of the 256-colour palette chosen by the terminal's background (owner, issue #125, 2026-12-26; draft ADR 0051 amends draft ADR 0050).

**Migration**: window-look requirements "Labels, times and sources step back" and "Text and icons can be read on their surface".

### Requirement: Amber is only for waiting

**Reason**: Waiting is the scheme's yellow in both schemes, also on a light background, and is one of six meanings (issue #125; critique problem 8).

**Migration**: window-look requirement "Each colour has one meaning".

### Requirement: Red is only for trouble

**Reason**: Red is the scheme's red and also marks what gets lost, such as unsaved files in the quit question (issue #125).

**Migration**: window-look requirement "Each colour has one meaning".

### Requirement: Teal follows the terminal's background

**Reason**: The window has no teal any more; the focus and the keys are the scheme's blue, and places its cyan (issue #125; critique problem 8).

**Migration**: window-look requirements "Each colour has one meaning" and "The terminal's background chooses the scheme".

### Requirement: The screen works without colour

**Reason**: Moved, with the surfaces and lines it now has to cover, to the capability of the window's look.

**Migration**: window-look requirement "Without colour the icons and words carry everything".

### Requirement: Quiet text falls back to the normal text colour

**Reason**: The scheme's quiet colour is known beforehand, so there is no grey that may be missing. Where no scheme is drawn, the window draws no colour at all (issue #125; design.md OD 3).

**Migration**: window-look requirements "Text and icons can be read on their surface", "With fewer than 256 colours the window draws no colour" and "Without colour the icons and words carry everything".

### Requirement: The pane with the focus is marked

**Reason**: The focus is marked by the title bar and the edge of the area over its whole length, not by a teal line (critique problem 3).

**Migration**: window-look requirement "The area with the focus is marked over its whole length".

### Requirement: The colours follow the terminal that shows the window

**Reason**: Moved to the capability of the window's look, where the terminal's background chooses the scheme.

**Migration**: window-look requirement "The terminal's background chooses the scheme".
