## ADDED Requirements

### Requirement: The folder question is asked as a sentence

The folder question SHALL stand on the question's surface under the sentence `Start an agent in which folder?`, with the folder's line on a surface of its own (issue #125; window-look requirement "Questions stand on a surface of their own"). What enter found wrong, such as a folder that does not exist, SHALL stand below the line in red after the icon of trouble.

#### Scenario: Asked as a sentence

- **WHEN** the user presses `a`
- **THEN** the question reads `Start an agent in which folder?` above the line with the folder, and the key line names `enter` and `esc` and no other key

#### Scenario: A folder that is not there

- **WHEN** the line names a folder that does not exist and the user presses `enter`
- **THEN** the icon of trouble and `There is no such folder.` stand below the line, and no agent starts

### Requirement: The agent's title says what its session does

After the name, the agent's title bar SHALL show the icon and word of its session's status, as a yellow badge while the session waits and in quiet text otherwise, nothing until the hub lists the session, and that the agent has ended once it has (issue #125). Where the bar has room after them, it SHALL show the icon of the folder and the agent's folder in cyan, which SHALL be left out before the name is cut.

#### Scenario: Working

- **WHEN** the agent of session `review-53` is shown and its status is `working`
- **THEN** its title bar shows `Agent`, `review-53` and `working`

#### Scenario: Waiting

- **WHEN** the agent of session `review-53` is shown and its status is `waiting: question`
- **THEN** its title bar shows `question` after the icon of `waiting: question`, as a yellow badge

## MODIFIED Requirements

### Requirement: The folder is edited in one line

The question SHALL stand in place of the details, with the rows still on screen, and hold the folder in one line that is never wider than its place; of a longer folder it SHALL show the part around the cursor, with `…` at each end that is cut. Every key that types a character SHALL type it, `q`, `a` and `?` among them. `esc` and, instead of quitting, `ctrl+c` SHALL close the question and start nothing. Moving the focus to another pane SHALL keep the question and its text.

#### Scenario: A long folder

- **WHEN** the list's pane is 40 columns wide, the selected session's folder is 82 characters long and the user presses `a`
- **THEN** the line starts with `…` and shows the end of the folder, and no line is wider than the pane

#### Scenario: Letters are text

- **WHEN** the question is shown and the user types `q`
- **THEN** the line holds a `q` at the cursor, and the window neither closes nor asks to

#### Scenario: Leave

- **WHEN** the question is shown and the user presses `esc` or `ctrl+c`
- **THEN** the details are shown again, the window stays open and no agent was started

#### Scenario: Away and back

- **WHEN** code is beside the list, the user typed `/src/ot` into the question, presses `ctrl-l` and later comes back to the list
- **THEN** the question still holds `/src/ot`

### Requirement: The agent's title names its session

The agent's title bar SHALL show the agent's icon, `Agent` and the name of its session (window-look requirement "Each area has a title bar"), cleaned as the requirement "Text from sessions cannot control the terminal" says, with each `#` shown as written, and shortened at the right with `…` when it does not fit. Until the hub lists the agent's session, it SHALL show the last element of the agent's folder. When the agent has ended, it SHALL say so.

#### Scenario: Title

- **WHEN** the agent of session `review-53` is shown
- **THEN** its title bar shows `Agent` and `review-53`

#### Scenario: A command in a folder's name

- **WHEN** an agent was started in a folder named `#(touch pwned)x` and the hub does not list its session yet
- **THEN** its title bar shows `#(touch pwned)x`, and no file `pwned` exists

#### Scenario: Ended

- **WHEN** the agent of session `review-53` has ended
- **THEN** its title bar shows `review-53` and `ended`
