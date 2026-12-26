## MODIFIED Requirements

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

## ADDED Requirements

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
