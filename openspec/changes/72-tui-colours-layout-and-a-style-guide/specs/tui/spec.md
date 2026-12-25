## ADDED Requirements

### Requirement: The list and the selected session sit side by side

The screen SHALL show the list of sessions on the left and the details of the selected session on the right, separated by a vertical line, under a header line and a horizontal line (owner decision, layout C, issue #72, 2026-12-25).

#### Scenario: Side by side at 80x24

- **WHEN** the terminal is 80 by 24 and the hub serves six sessions
- **THEN** the six sessions are listed on the left, one line each, and the selected session's details are on the right of the vertical line

#### Scenario: Details follow the selection

- **WHEN** the first session is selected and the user presses `j`
- **THEN** the right side shows the second session's details and none of the first's

### Requirement: The two sides share the width

The list side SHALL be no wider than its rows need. How the width is shared between the two sides is Open decision 1, and what the screen does when it is too narrow for two sides is Open decision 2 (design.md). Until the owner answers, no width, share or breakpoint is chosen (ADR 0001).

#### Scenario: Short names on a wide terminal

- **WHEN** the terminal is 120 by 36 and every name and status fits
- **THEN** the vertical line stands one space after the widest status in the list

#### Scenario: Too narrow for both sides

- **WHEN** the terminal is narrower than the list side and the details side need together
- **THEN** no line is wider than the terminal and every session's marks are shown

### Requirement: Each session takes one line

Each session SHALL take one line in the list, holding its marks, its name and its status (owner decision, layout C, issue #72, 2026-12-25). When the line does not fit, the name SHALL give way first, so the marks and the status are shown whole while the list side is wide enough for them. A name SHALL be cut only in its own row: a long name SHALL NOT shorten another session's row.

#### Scenario: One line per session

- **WHEN** the hub serves a session with a name, a status, an activity, a folder and a branch
- **THEN** its line in the list shows its marks, its name and its status, and nothing else

#### Scenario: A long name shortens no other row

- **WHEN** one session's name is wider than the list side allows and the other names are short
- **THEN** that name ends in `…`, and every other row shows its name and status whole

### Requirement: Colours follow the style guide

The screen SHALL use colour only in the roles of draft ADR 0020, and only on top of a mark or word that is already there (owner decision, issue #72, 2026-12-25). Teal SHALL mark aphelion itself: the word `aphelion`, the selected session's mark and name, and the name atop the details. Grey, the terminal's bright black, SHALL mark idle and exited rows, folders, branches, labels, lines and the key hint. All other text SHALL keep the terminal's normal colour.

#### Scenario: Idle and exited are grey

- **WHEN** the screen is drawn with colour and sessions read `idle`, `idle 60s+` and `exited`
- **THEN** their rows are grey

### Requirement: Amber is only for waiting

Amber, the terminal's yellow, SHALL mark the `!` mark, the waiting count in the header and the status of a session that waits for the user, and nothing else (owner decision, issue #72, 2026-12-25).

#### Scenario: Waiting is amber

- **WHEN** the screen is drawn with colour and a session reads `waiting: question` while another reads `working`
- **THEN** the waiting session's `!` and status are amber, and no text of the working session is amber

### Requirement: Red is only for trouble

Red, the terminal's red, SHALL mark only the header's state when there is no daemon, the daemon stopped or the hub is off (owner decision, issue #72, 2026-12-25).

#### Scenario: Trouble is red

- **WHEN** the screen says that no daemon runs
- **THEN** the words `no daemon` in the header are red, and no other text is red

### Requirement: Teal follows the terminal's background

On a dark background the teal SHALL be `#26CEB4`, from the logo; on a light background it SHALL be the darker teal of Open decision 3 (design.md). Until the terminal reports its background, the background SHALL count as dark, as lipgloss's own default does (draft ADR 0020).

#### Scenario: Light background

- **WHEN** the terminal reports a light background
- **THEN** the teal text is drawn in the darker teal of Open decision 3, and every other colour is the same as on a dark background

#### Scenario: Background not reported

- **WHEN** the terminal does not report its background
- **THEN** the teal text is drawn in `#26CEB4`

### Requirement: The screen works without colour

When `NO_COLOR` is set, the screen SHALL draw no colour and SHALL show the same characters as with colour (issue #72).

#### Scenario: No colour

- **WHEN** `NO_COLOR` is set
- **THEN** the screen holds no colour escape sequence, and its characters are the same as on a screen drawn with colour

## MODIFIED Requirements

### Requirement: Each row shows the session as the hub serves it

The list SHALL show each session's `name` and `status`. The details side SHALL show the selected session's `name`, its `status` word exactly as the hub serves it, its `status_facts`, its latest activity from `activity.action`, `activity.target` and `activity.at`, its folder `cwd` and its `branch`. In the list, a status that begins with `waiting: ` SHALL be shown without that prefix, because the `!` mark already says that the session waits (owner's drawing, issue #72, 2026-12-25). The TUI SHALL NOT change, infer or time out a status (ADR 0008).

#### Scenario: Status shown verbatim

- **WHEN** the hub serves a session with status `waiting: input needed` and it is selected
- **THEN** its row in the list shows `!` and `input needed`, and the details side shows the words `waiting: input needed` unchanged

#### Scenario: Bare waiting in the list

- **WHEN** the hub serves a session with status `waiting`
- **THEN** its row in the list shows `!` and `waiting`

#### Scenario: No activity yet

- **WHEN** the hub serves a session with no `activity` and it is selected
- **THEN** the details side shows no activity and invents none

#### Scenario: Exited session

- **WHEN** the hub serves a session with status `exited`
- **THEN** its row shows `exited` for as long as the hub serves it

### Requirement: Exited sessions stay in place

An exited session SHALL stay in the list with the word `exited`, last in the order, and SHALL also be drawn grey (owner decision, issue #9, 2026-12-25; colour, owner decision, issue #72, 2026-12-25).

#### Scenario: Exited last

- **WHEN** the hub serves an `exited` session and a `working` session
- **THEN** the exited session is on the last row and shows the word `exited`

### Requirement: Rows fit the terminal

No line SHALL be wider than the terminal. A field of a session that does not fit SHALL be shortened with `…` rather than wrapped or dropped; a status fact that does not fit its width SHALL wrap, so no part of it is hidden. When the details of the selected session are taller than the room for them, their last line shown SHALL be `…`, so nothing is cut without a sign. At 80 columns by 24 rows, the size the ux reviewer persona checks (ADR 0011), every session SHALL show its marks, its name and its status, and the selected session SHALL show all its fields of the requirement "Each row shows the session as the hub serves it". There is no smallest supported size (owner decision, issue #9, 2026-12-25), unless the owner's answer to Open decision 2 sets one.

#### Scenario: Long branch at 80x24

- **WHEN** the terminal is 80 by 24 and the selected session's branch is longer than the room left for it
- **THEN** the branch ends in `…` and no line is wider than 80 columns

#### Scenario: Long fact at 80x24

- **WHEN** the terminal is 80 by 24 and the selected session has a fact longer than the details side is wide
- **THEN** the whole fact is shown over more than one line

#### Scenario: Details taller than the screen

- **WHEN** the selected session's details need more lines than the terminal has rows below the header
- **THEN** the last line of the details side is `…`

### Requirement: The selected session shows why it has its status

The details side SHALL show every entry of the selected session's `status_facts` (ADR 0008), each as its `text` after its time `at` in the machine's local time zone, and with no time when the entry has no `at`. A time SHALL read `15:04` when it falls on the current local day and `2 Jan 15:04` otherwise (draft ADR 0020). The activity's `at` SHALL be shown the same way. The TUI SHALL NOT parse a fact's `text` (daemon requirement "Every status carries its facts"). Moving the selection SHALL show the facts of the newly selected session.

#### Scenario: Move the selection

- **WHEN** the first session is selected and the user presses `j`
- **THEN** the screen shows the `status_facts` of the second session and not those of the first

#### Scenario: Local time today

- **WHEN** the local time zone is `Europe/Berlin`, the local date is 2026-12-25, and the selected session has the fact text `Registry says busy` with `at` `2026-12-25T14:17:40Z`
- **THEN** the details side shows `15:17` followed by `Registry says busy`

#### Scenario: Local time on another day

- **WHEN** the local time zone is `UTC`, the local date is 2026-12-25, and a fact's `at` is `2026-12-24T09:12:00Z`
- **THEN** the fact's time reads `24 Dec 09:12`

#### Scenario: Fact without a time

- **WHEN** the selected session has a fact with no `at`
- **THEN** the details side shows the fact's text with no time and invents none

### Requirement: Statuses aphelion does not know are marked as custom

A status other than `working`, `idle`, `idle 60s+`, `exited`, `waiting` or one beginning with `waiting: ` SHALL show its word unchanged together with a mark that a user sees without colour (owner requirement, issue #9, 2026-12-24). Owner decision, issue #9, 2026-12-25: the mark is `? ` before the word. The word is drawn in the terminal's normal colour (owner decision, issue #72, 2026-12-25: all text without a colour role keeps the normal colour).

#### Scenario: Compacting

- **WHEN** the screen is drawn without colour and the hub serves a session with status `compacting`
- **THEN** its row shows `? compacting`

#### Scenario: Known statuses carry no custom mark

- **WHEN** the hub serves sessions with statuses `working`, `idle`, `idle 60s+`, `exited` and `waiting: question`
- **THEN** none of their rows carries the custom mark

## REMOVED Requirements

### Requirement: Each session takes two lines

**Reason**: The owner chose layout C on 2026-12-25 (issue #72): one line per session in the list, and the details of the selected session on the right. This replaces decision 3 of issue #9.

**Migration**: The requirements "Each session takes one line" and "The list and the selected session sit side by side" replace it. The activity, the folder and the branch move to the details side, where they are shortened as the requirement "Rows fit the terminal" says.
