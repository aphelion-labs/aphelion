# window-look Specification

## Purpose
How aphelion's window looks: the colour schemes and how one is chosen, the surface of each part, the title bars, how the focus and the selection are marked, the one meaning of each colour, the icons, the empty rows, the contrast of text, and what happens with 256 colours, fewer, and without colour (ADR 0051, ADR 0052, ADR 0053, ADR 0054). What the list, the details and the questions say is in the capabilities `tui` and `agents`.

## Requirements

### Requirement: The window takes its colours from a scheme

Everything aphelion draws in its window SHALL take its colours from one colour scheme that aphelion brings along: Moonfly on a dark background and GitHub Light on a light one (owner decision, issue #125, 2026-12-26; draft ADR 0051). While a scheme is drawn, aphelion SHALL NOT use the terminal's 16 colours, colours of its own, or the grey of the 256-colour palette of draft ADR 0050.

#### Scenario: Dark terminal

- **WHEN** the terminal reports the background `#000000` and the window is drawn with 24-bit colour
- **THEN** the list's surface is Moonfly's `#212121`, its normal text `#C6C6C6`, and the state of a waiting session Moonfly's yellow `#E3C78A`

#### Scenario: Light terminal

- **WHEN** the terminal reports the background `#FFFFFF`
- **THEN** every colour aphelion draws is one of GitHub Light's table in draft ADR 0051, and none is one of Moonfly's

#### Scenario: The terminal's palette is not used

- **WHEN** the terminal reports a red of its own in its 16 colours and the daemon is not running
- **THEN** the words `no daemon` are drawn in the scheme's red, not in the terminal's

### Requirement: The terminal's background chooses the scheme

The scheme SHALL be Moonfly when the terminal's background is dark and GitHub Light when it is light, by the rule the list uses today (draft ADR 0020). When a terminal shows the window or leaves it, and when tmux learns the colours later, the list SHALL ask again and draw by the answer, as draft ADR 0050 says, with no waiting time. Two terminals that show the window at once SHALL get one scheme, by the background tmux reports.

#### Scenario: Opened in another terminal

- **WHEN** the window is closed in a terminal with a dark background and opened in one with a light background
- **THEN** it is drawn in Moonfly in the first and in GitHub Light in the second, with no key pressed

#### Scenario: A slow connection

- **WHEN** the terminal's answer reaches tmux only after the list has asked, and the background is light
- **THEN** the window is drawn in Moonfly until then and in GitHub Light after, with tmux 3.6 with no key pressed, and with tmux 3.4 to 3.5a after the next key press in the list

#### Scenario: The user's tmux moves

- **WHEN** aphelion runs in the user's own tmux 3.6, which is closed in a dark terminal and opened in a light one while aphelion runs on
- **THEN** the window changes to GitHub Light with no key pressed

### Requirement: Until the background is known the window is drawn in Moonfly

Until the terminal's background is known, and always with tmux 3.2a to 3.3a, which do not report it (draft ADR 0025), the whole window SHALL be drawn in Moonfly, the agent's pane too, as the requirement "The agent's pane takes the scheme's background" says (owner decision, issue #125, 2026-12-26; design.md OD 2). `docs/tui.md` SHALL say that an agent with a light theme of its own can be hard to read there, and that tmux 3.4 or newer, which reports the background, solves it.

#### Scenario: Background not reported

- **WHEN** the terminal does not report its background and an agent is shown
- **THEN** the list, the title bars and the bottom line are drawn in Moonfly, and the cells of the agent's pane that the agent gives no colour have Moonfly's pane surface `#080808` and normal text `#C6C6C6`

### Requirement: A scheme is a table with its source and licence

A scheme SHALL be one table of surfaces, kinds of text and six meanings, so that another scheme is one more table (#82 adds more and a way to choose). Each table SHALL carry the project it comes from, the version it was taken from, its licence, its copyright notice and the name each colour has there (owner, issue #125, 2026-12-26). The notices SHALL be kept in the repository as the licences ask, and `docs/tui.md` SHALL name both projects and their licences.

#### Scenario: Notices kept

- **WHEN** a test reads the scheme tables
- **THEN** each has a project, a version, a licence and a copyright notice that is not empty, and the repository holds the MIT licence text with each project's copyright notice

### Requirement: Each part of the window has a surface of its own

The list, the details, the title bars, the bottom line and a question SHALL each be drawn on a background of their own from the scheme, and no two neighbouring parts that aphelion draws SHALL share one, so that the parts are told apart without a line (issue #125; critique problem 1, design.md). While a scheme is drawn, aphelion SHALL draw no line between two parts; the edge that marks the focus is a surface too (requirement "The area with the focus is marked").

#### Scenario: List and details

- **WHEN** the window is drawn in Moonfly and the details stand below the list
- **THEN** the list's rows are on `#212121`, the details on `#121212`, and no line stands between them

#### Scenario: The bottom line

- **WHEN** an agent has the focus and the window is drawn in a scheme
- **THEN** the window's last line is on the scheme's bar surface, and the agent's own key hints above it are on the agent's pane surface

### Requirement: The details line up with the list

The details SHALL keep a margin at their left and at their right as wide as the list's own margin, the column at the start of each of the list's rows that holds the selection mark `▌`, at every width, so that the details and the list line up (owner decision, issue #125, 2026-12-26; design.md OD 8). The margin SHALL have no width and no threshold of its own: it follows that column.

#### Scenario: Details below the list

- **WHEN** the terminal is 43 by 36 and the details stand below the list
- **THEN** the details' state icon stands in the same column as the state icons of the list's rows

#### Scenario: Details beside the list

- **WHEN** the terminal is 80 by 24, no code is open, and the selected session has a folder and facts longer than the details are wide
- **THEN** no text of the details stands in the margin at their left or their right, and the details' surface shows in it

### Requirement: Each area has a title bar

The list, the code and the agent SHALL each have a title bar of one line at its top, on the scheme's bar surface, that begins with the area's icon and its kind: `Sessions`, `Code` or `Agent` (critique problems 3 and 8). The rest of the code's and the agent's bars is in the requirements "The code's title names its session", "The agent's title names its session" and "The agent's title says what its session does".

#### Scenario: Three areas

- **WHEN** the list, the code and the agent are shown
- **THEN** the first line of each begins with its icon and `Sessions`, `Code` or `Agent`

### Requirement: The list's title bar counts the sessions

After its kind, the list's title bar SHALL show the number of sessions and, as a yellow badge, the number of waiting sessions, or as a red badge the trouble that the list says in place of sessions, such as `no daemon`. When the bar is too narrow, the number of sessions SHALL go first, then the word `Sessions`, and the waiting count last; nothing SHALL be cut inside an item (critique problem 7).

#### Scenario: The list's title bar

- **WHEN** the hub serves eight sessions, three of them waiting, and the list's pane is 60 columns wide
- **THEN** the list's first line shows the list's icon, `Sessions`, `8` and a badge `3 waiting`

#### Scenario: A narrow list

- **WHEN** the list's pane is too narrow for `Sessions`, the number and the badge
- **THEN** the number is left out first, then `Sessions`, and `3 waiting` stays whole as long as it fits

### Requirement: A chip ends in a slant

The area's icon and kind SHALL stand on a chip at the start of its title bar, which SHALL end in a slant, one cell wide, in the chip's colour on the bar (U+E0BC of the Nerd Fonts; draft ADR 0053), as in the pictures the owner chose (issue #125). One space SHALL follow the slant, and two SHALL stand between the items after it. Without colour, where no chip is to be seen, a space SHALL stand in place of the slant.

#### Scenario: The list's chip

- **WHEN** Moonfly is drawn, the list has the focus and the hub serves eight sessions, three of them waiting
- **THEN** after `Sessions` the bar shows a slant in Moonfly's blue `#80A0FF` on its focus surface, a space, `8`, two spaces and the badge `3 waiting`

#### Scenario: The slant without colour

- **WHEN** `NO_COLOR` is set to `1`
- **THEN** no title bar shows a slant, and what follows stands in the same columns as with a scheme

### Requirement: The area with the focus is marked

The title bar of the area with the focus SHALL lie on the scheme's focus surface, its chip in blue, and its edge that faces another area SHALL lie on the focus surface too, over its whole height, so that the two are one shape; every other bar and edge SHALL lie on the bar surface. Code above an agent SHALL be marked by its title bar alone (issue #125, 2026-12-27; design.md D 3). Exactly one area SHALL be marked (critique problem 3). Without colour, its kind SHALL be bold.

#### Scenario: The agent has the focus

- **WHEN** the list, the code and the agent are shown and the agent has the focus
- **THEN** the agent's title bar is on the focus surface with a blue chip `Agent`, the list's and the code's title bars are on the bar surface, and the edge between the agent and the list is on the focus surface, with no line to see in it, from the agent's title bar to the line above the key line

#### Scenario: The list has the focus

- **WHEN** the code is open and the list has the focus
- **THEN** the list's title bar carries the focus surface from its first cell and the blue chip `Sessions`, the edge between the list and the code is on the focus surface over its whole height, and the code's title bar is on the bar surface

#### Scenario: The code above an agent

- **WHEN** the list, the code and the agent are shown and the code has the focus
- **THEN** the code's title bar is on the focus surface with a blue chip `Code`, and the edge beside the list and the agent's title bar are on the bar surface

#### Scenario: No colour

- **WHEN** `NO_COLOR` is set to `1` and the window is open with code beside the list
- **THEN** the window holds no colour escape sequence, the title of the area with the focus is bold and the others are not, and the key line differs between focus in the list and focus in the code

### Requirement: The selected row has a background and a mark

The selected session's row SHALL carry the mark `▌` at its start and lie on the scheme's selection surface across the list's width while the keys go to the list, and on the quieter surface for a selection without focus, with the mark in quiet text, while another area has the focus or a question takes the keys (critique problem 3). The row SHALL keep the colour of its state as far as the requirement "Text and icons can be read on their surface" allows. The mark `▸` SHALL no longer be drawn.

#### Scenario: Selection with the focus

- **WHEN** GitHub Light is drawn, the list has the focus and session A is selected
- **THEN** A's row starts with `▌` in blue and lies on the selection surface

#### Scenario: Selection without the focus

- **WHEN** the agent has the focus and session A is selected
- **THEN** A's row starts with `▌` in quiet text and lies on the surface for a selection without focus

#### Scenario: A question

- **WHEN** the list has the focus, session A is selected and the user presses `a`
- **THEN** A's row lies on the surface for a selection without focus until the folder question closes

#### Scenario: A selected waiting row

- **WHEN** GitHub Light is drawn and the selected session reads `waiting: question`
- **THEN** its icon and its word are drawn in the scheme's yellow on the selection surface, with the focus in the list and with the focus elsewhere

### Requirement: Each colour has one meaning

In what aphelion draws, yellow SHALL mark only what waits for the user; green only `working`; magenta only a status aphelion does not know, such as `compacting`; blue only where the keys go and key names; cyan only folders and branches; red only trouble, the error of a question and what quitting would lose (owner, issue #125). What rests, such as `idle`, `exited` and `code open`, SHALL be quiet. design.md, D 2, lists each use.

#### Scenario: Yellow is only waiting

- **WHEN** the hub serves sessions with statuses `waiting: question`, `working`, `compacting`, `idle` and `exited`
- **THEN** only the waiting session's icon and word and the waiting count are yellow, `working` is green, `compacting` is magenta, and `idle` and `exited` are quiet

#### Scenario: Red is only trouble and loss

- **WHEN** the daemon runs, no question is shown and no session waits
- **THEN** nothing aphelion draws is red

#### Scenario: Cyan is only the place

- **WHEN** the selected session has a folder and a branch
- **THEN** the folder and the branch and their icons are cyan, and no other text in the details is

### Requirement: Labels, times and sources step back

aphelion's text SHALL have levels of loudness from the scheme: strong for the name and phrase of a session that waits and the title of the details; normal for names and values; soft for the names of resting sessions, the words of the key line and the whole text of a fact; quiet for labels, times and the states of resting sessions (critique problem 2). Bold SHALL be the only text attribute besides colour; faint and reverse video SHALL NOT be used.

#### Scenario: No faint text

- **WHEN** the window is drawn in any state, with or without colour
- **THEN** the list holds no faint attribute and no reverse video

### Requirement: A fact's source steps back with its fact

The text of a fact, its source in brackets with it, SHALL be drawn whole in soft text as the hub serves it, and its time in quiet text. The list SHALL NOT split the source off, because it does not parse a fact's text (owner decision, issue #125, 2026-12-26; design.md OD 5).

#### Scenario: A fact with a time

- **WHEN** the selected session has the fact `Asked a question (hook)` at 14:06 local time
- **THEN** `14:06` is drawn in quiet text and `Asked a question (hook)` whole in soft text, `(hook)` included

### Requirement: Text and icons can be read on their surface

Every text aphelion draws SHALL have at least 4.5:1 with its surface (WCAG 2, level AA; issue #125, acceptance criteria), and every icon at least 3:1 (WCAG 2.1, 1.4.11; draft ADR 0053), in both schemes, with 24-bit colour and after tmux's rounding to 256 colours (requirement "Louder text where a colour falls short").

#### Scenario: Every pair is measured

- **WHEN** a test draws every situation of the requirement "The look is checked in pictures" in both schemes and records every pair of text colour and surface the window draws
- **THEN** each pair of text has at least 4.5:1 and each pair of icon and surface at least 3:1, also after each colour is rounded as tmux rounds to 256 colours

### Requirement: Louder text where a colour falls short

Where a kind of text falls short of 4.5:1 on a surface, the next louder kind of the same scheme SHALL be drawn there (quiet, soft, normal, strong). Where a meaning's colour falls short for a word, the word SHALL be strong, and its icon SHALL keep the colour only where it has 3:1. No colour of a scheme SHALL be changed (draft ADR 0053).

#### Scenario: Quiet text on a bar

- **WHEN** GitHub Light is drawn, whose quiet text has 4.28:1 on its bar surface
- **THEN** text that would be quiet on a bar is drawn in its soft text

#### Scenario: A selected row on Moonfly's focus surface

- **WHEN** Moonfly is drawn, the list has the focus and the selected session reads `waiting: question`
- **THEN** its name and `question` are drawn in strong text, and its icon in yellow, which has 3.92:1 on that surface

### Requirement: Each state has an icon beside its word

Each session's row SHALL begin with an icon of its state and show its state as a word, and the details SHALL show the same icon before the name. An icon SHALL never stand without its word (owner, issue #125; critique problem 5), except that of the state in the title of an agent without room for the word (agents requirement "In a narrow title the state keeps its icon"). Each of the states of draft ADR 0053's table SHALL have an icon of its own. The marks `!` and `? ` SHALL no longer be drawn.

#### Scenario: States without colour

- **WHEN** `NO_COLOR` is set and the hub serves sessions with statuses `waiting: permission`, `working`, `idle` and `compacting`
- **THEN** each row starts with a different icon and shows its word, and none shows `!` or `? `

#### Scenario: A status aphelion does not know

- **WHEN** the hub serves a session with status `compacting`
- **THEN** its row shows the icon of a status aphelion does not know and the word `compacting`, unchanged

### Requirement: Places and areas have icons

The folder and the branch in the details and in the title bars, the latest action, each fact in the details, what goes wrong or gets lost, and the list, the code, the agent, the key help and the questions in their title bars or chips SHALL each have an icon of their own, one for each kind (issue #125). The latest action SHALL have one icon whatever its action is, so that aphelion reads no agent's tool names (ADR 0009). The icons are in draft ADR 0053.

#### Scenario: Folder and branch

- **WHEN** the selected session has a folder and a branch
- **THEN** the details show the folder's icon before the folder and the branch's icon before the branch

#### Scenario: Any action

- **WHEN** two sessions' latest actions are `Bash` and `Edit`
- **THEN** both show the same icon of the latest action

### Requirement: The window needs a Nerd Font

The window SHALL draw its icons from the Nerd Fonts, with no version with plain characters, no setting and no key for it, and SHALL NOT guess whether such a font is installed (owner decision, issue #125, 2026-12-26; draft ADR 0052). `aphelion daemon` and every command other than `tui` SHALL need no such font.

#### Scenario: Only the window needs it

- **WHEN** `aphelion daemon` runs in a terminal without a Nerd Font
- **THEN** it writes no icon of the Nerd Fonts

### Requirement: Each icon takes one cell and a space

Each icon SHALL have an advance of one cell in a Nerd Font's "Mono" variant and in its normal variant, and a space SHALL follow every icon, so that an icon the normal variant draws wider overlaps only its own space (owner decision, issue #125, 2026-12-26; design.md OD 7).

#### Scenario: Icons are one cell

- **WHEN** a test reads each icon of the window from a "Mono" and from a normal variant of a Nerd Font
- **THEN** each icon is in the font, and its advance is one cell in both

#### Scenario: A space after each icon

- **WHEN** the window is drawn with a waiting session selected and its folder and branch shown
- **THEN** every icon in the window is followed by a space

### Requirement: The docs name the Nerd Font

`README.md` and `docs/tui.md` SHALL name the Nerd Font where they name tmux and Neovim, say that without it boxes stand in place of the icons while the words stay, and link to the fonts (owner, issue #125, 2026-12-26).

#### Scenario: The docs name the font

- **WHEN** `README.md` and `docs/tui.md` name tmux and Neovim as what the window needs
- **THEN** they also name a Nerd Font, say what the window looks like without one, and link to the fonts

### Requirement: Groups of the list are set apart

Where the list has rows to spare, it SHALL leave one empty row between the sessions that wait, those that work or are busy, and those that rest, in the order of the requirement "Rows are ordered by need". These rows SHALL count as rows the list needs only when every session and every empty row of the list, also the two around it, fit in the rows the list may take; otherwise the list SHALL leave none between its groups.

#### Scenario: Room for the groups

- **WHEN** the list may take eleven rows and the hub serves two waiting, two working and three idle sessions
- **THEN** the list shows the three groups apart from each other by one empty row each

#### Scenario: No room

- **WHEN** the list may take ten rows and the hub serves the same seven sessions
- **THEN** the list shows the seven sessions in seven rows, one below the other

### Requirement: Empty rows set the parts apart

The list SHALL leave an empty row under its title bar and one after its last session, the details one at their top, and a question one at its end, so that each surface reads as an area of its own, as in the pictures the owner chose (issue #125). Which of them go in a short window is in the requirement "Short of rows, the parts stay apart longest".

#### Scenario: Room for every row

- **WHEN** the list may take twelve rows and the hub serves two waiting, two working and three idle sessions
- **THEN** the list shows an empty row, the three groups with an empty row between each two, and an empty row, eleven rows in all

### Requirement: Short of rows, the parts stay apart longest

Where rows are short, the empty rows between the list's groups and under its title bar SHALL go first, together, and the rows that set list and details apart SHALL stay longer (owner, issue #125, 2026-12-27): the one after the last session goes only where it would hide a session, and the one at the top of the details only where it would hide a line above the facts. A question's last row SHALL go before a line of it, and the list's empty rows before the question hides the list.

#### Scenario: The rows between the groups go first

- **WHEN** the list may take ten rows and the hub serves two waiting, two working and three idle sessions
- **THEN** the list takes eight rows, the seven sessions one below the other and an empty row after the last

#### Scenario: Eight sessions at 80 by 24

- **WHEN** the window is 80 by 24 and shows code and an agent, the hub serves eight sessions in three groups, and the selected session waits for an answer
- **THEN** the list shows the eight sessions and an empty row, and the details an empty row and every line down to the folder and the branch

#### Scenario: The facts go before the details' empty row

- **WHEN** the selected session's details fit without their facts below the empty row, but not with them
- **THEN** the details begin with the empty row and end in `…` in place of the facts that do not fit

#### Scenario: The details need every row

- **WHEN** the empty row at the top of the details would hide the folder or the branch
- **THEN** the details begin with the session's name

#### Scenario: A question

- **WHEN** a question fits below the sessions but not below the sessions and the list's empty rows
- **THEN** the list gives up empty rows, the one after its last session last, and stays on screen above the question

### Requirement: The agent's pane takes the scheme's background

While a scheme is drawn, the agent's pane SHALL get the scheme's pane surface as its background and the scheme's normal text as its default text colour, so that the whole window matches and text without a colour of its own stays readable (owner decisions, issue #125, 2026-12-26). That is the scheme that fits the terminal's background where it is known, and Moonfly while it is not (requirement "Until the background is known the window is drawn in Moonfly").

#### Scenario: A dark terminal

- **WHEN** the terminal's background is `#1E1E2E` and an agent is shown
- **THEN** the cells of the agent's pane that the agent gives no background have Moonfly's `#080808`

#### Scenario: A light terminal

- **WHEN** the terminal's background is `#FFFFFF`, tmux reports it, and an agent is shown
- **THEN** the cells of the agent's pane that the agent gives no background have GitHub Light's `#FFFFFF`, and its text without a colour of its own has GitHub Light's normal text `#25292E`

#### Scenario: Background not known

- **WHEN** the window runs with tmux 3.3a in a terminal with a light background and an agent is shown
- **THEN** the cells of the agent's pane that the agent gives no colour have Moonfly's `#080808` and `#C6C6C6`, and the agent's own colours reach the terminal unchanged

### Requirement: The insides of Neovim and the agent stay as they are

aphelion SHALL NOT change the colours, the text or the characters that a Neovim or an agent draws in its pane, beyond the background and default text colour of the agent's pane (requirement "The agent's pane takes the scheme's background"). It SHALL give Neovim no colour scheme, option or highlight, and SHALL set no option that changes how a program in a pane draws (issue #125, acceptance criteria).

#### Scenario: An agent's colours

- **WHEN** a stand-in agent draws a line in its own red and a line with its own background
- **THEN** both reach the terminal with the colours the agent gave them

#### Scenario: Neovim's colours

- **WHEN** the user's Neovim configuration sets a colour scheme and the user opens a session's code
- **THEN** that Neovim's colour scheme and highlights are those of the user's configuration, and its pane has no style of aphelion's

### Requirement: With 256 colours the scheme keeps its contrast

On a terminal with 256 colours, and in a tmux that rounds aphelion's colours to 256, each colour of the scheme SHALL reach the terminal as the palette colour that tmux's rounding gives for it, and every pair SHALL keep the contrast of the requirement "Text and icons can be read on their surface". On a terminal with 24-bit colour each colour SHALL reach it unchanged.

#### Scenario: Moonfly with 256 colours

- **WHEN** the window is drawn in Moonfly on a terminal with 256 colours
- **THEN** every text has at least 4.5:1 with its surface as the terminal draws them

#### Scenario: GitHub Light with 256 colours

- **WHEN** the window is drawn in GitHub Light on a terminal with 256 colours and the selected session waits
- **THEN** its state has at least 4.5:1 with the selection surface as the terminal draws them

#### Scenario: Inside the user's own tmux

- **WHEN** `aphelion tui` runs in the user's own tmux, whose terminal has 256 colours
- **THEN** every text has at least 4.5:1 with its surface as that terminal draws them

### Requirement: With fewer than 256 colours the window draws no colour

While a terminal that shows the window has fewer than 256 colours, as tmux reports it (draft ADR 0050), the window SHALL be drawn as without colour (requirement "Without colour the icons and words carry everything"), because the terminal's own 16 colours have no contrast that aphelion can know (owner decision, issue #125, 2026-12-26; design.md OD 3). When such a terminal leaves, the scheme SHALL come back without a key press.

#### Scenario: Sixteen colours

- **WHEN** the window is opened in a terminal with 16 colours that reports a dark background
- **THEN** the window holds no colour escape sequence, and its characters are the same as with Moonfly, but for the slants of the chips

#### Scenario: Back to 256

- **WHEN** the window is closed in a terminal with 16 colours and opened in one with 256
- **THEN** it is drawn in the scheme

### Requirement: Without colour the icons and words carry everything

When `NO_COLOR` is set to any value that is not empty (https://no-color.org), the window SHALL draw no colour and no background, and SHALL show the same characters as with colour, but for the slants of the chips (requirement "A chip ends in a slant"); bold stays (draft ADR 0020). tmux's lines SHALL then stand between the areas, since there are no surfaces to tell them apart (critique, "Where my wishes pull against each other").

#### Scenario: No colour

- **WHEN** `NO_COLOR` is set to `1` or to `yes`
- **THEN** the window holds no colour escape sequence, its characters are those of a window drawn in a scheme but for the slants of the chips, and a line stands between the list and the code

### Requirement: The key line tells keys and words apart

The window's last line SHALL draw each key's name in bold blue and its words in soft text, on the scheme's bar surface, with ` · ` between the items in quiet text, so that the line can be read without knowing the keys (critique problem 7). While a question is shown, the line SHALL name the question's keys and no others (critique problem 4).

#### Scenario: Keys and words

- **WHEN** the list has the focus and the window is drawn in a scheme
- **THEN** `enter`, `a`, `?` and `q` in the last line are bold and blue, and `open`, `new`, `keys` and `quit` are soft and not bold

#### Scenario: The quit question

- **WHEN** the quit question is shown
- **THEN** the last line names `y` and `any other key`, each with what it does, and no other key

#### Scenario: The folder question

- **WHEN** the folder question is shown
- **THEN** the last line names `enter` and `esc`, each with what it does, and no other key

### Requirement: Questions stand on a surface of their own

The folder question and the quit question SHALL stand in place of the details on the scheme's question surface, under a heading in blue that asks the question as a sentence, `Start an agent in which folder?` and `Quit aphelion?` (critique problem 4). The folder's line SHALL stand on the pane surface, so that it looks like a field. What the questions say is in the requirements "The folder question is asked as a sentence" and "The quit question names first what would be lost".

#### Scenario: The folder question

- **WHEN** the user presses `a`
- **THEN** the details give way to a surface that differs from the details', headed `Start an agent in which folder?`, with the folder on a surface of its own below

#### Scenario: The quit question

- **WHEN** code is open and the user presses `q`
- **THEN** the details give way to the question's surface, headed `Quit aphelion?`

### Requirement: The look is checked in pictures

The situations of the drafts SHALL be made from the finished program with the kit of the drafts, in both schemes, at 180, 100 and 80 columns, with 256 colours and with `NO_COLOR`, and with tmux 3.2a and 3.6, and the owner SHALL have seen them before the pull request is merged (issue #125, acceptance criteria). The pictures SHALL show the eight problems of the critique solved as design.md says.

#### Scenario: Pictures made

- **WHEN** the pull request of #125 is ready for review
- **THEN** its description links the pictures of every situation of the drafts, made from its own build, and says for each problem of the critique where it is solved
