## MODIFIED Requirements

### Requirement: Grey is for what is quiet

Grey SHALL mark idle and exited rows, folders, branches, labels, lines and the key hint. It SHALL be a mix of the terminal's text colour and its background colour, as close to the background as a contrast of at least 4.5:1 with the background allows (owner decision, issue #84, 2026-12-25; WCAG 2, level AA for normal text, as for the teal of draft ADR 0020). It SHALL NOT be the faint attribute, which some terminals draw darker, nor the terminal's bright black.

#### Scenario: Grey on a light background

- **WHEN** the terminal reports the text colour `#4C4F69` and the background `#EFF1F5` (Catppuccin Latte), and an `idle` session is not selected
- **THEN** its row is drawn in a colour that lies between the two, with a contrast of at least 4.5:1 with the background and less than the text colour's own

#### Scenario: Grey on a dark background

- **WHEN** the terminal reports the text colour `#D8DEE9` and the background `#2E3440` (Nord), and an `idle` session is not selected
- **THEN** its row is drawn in a colour that lies between the two, with a contrast of at least 4.5:1 with the background and less than the text colour's own

#### Scenario: Idle and exited are grey

- **WHEN** the screen is drawn with colour, the terminal has reported both colours, sessions read `idle`, `idle 60s+` and `exited`, and none of them is selected
- **THEN** their rows are drawn in the grey and carry no other colour

#### Scenario: Grey on a selected row

- **WHEN** the screen is drawn with colour, the terminal has reported both colours, and the selected session reads `idle`
- **THEN** its mark and name are teal, and its status is grey

#### Scenario: No faint text

- **WHEN** the screen is drawn in any state, with or without colour, before or after the terminal reports its colours
- **THEN** it holds no faint attribute

### Requirement: The screen works without colour

When `NO_COLOR` is set to any value that is not empty (https://no-color.org), the screen SHALL draw no colour and SHALL show the same characters as with colour (issue #72). Bold is not a colour and stays. Quiet text is drawn as normal text (requirement "Quiet text falls back to the normal text colour").

#### Scenario: No colour

- **WHEN** `NO_COLOR` is set to `1` or to `yes`
- **THEN** the screen holds no colour escape sequence, and its characters are the same as on a screen drawn with colour

### Requirement: Teal follows the terminal's background

On a dark background the teal SHALL be `#26CEB4`, from the logo; on a light background it SHALL be `#167969`, the logo's hue with a lightness of 28%, which keeps a contrast of at least 4.5:1 (WCAG 2, level AA for normal text) on white, Solarized Light, Catppuccin Latte and Gruvbox Light (owner decision, issue #72, 2026-12-25). Until the terminal reports its background, the background SHALL count as dark, as lipgloss's own default does (draft ADR 0020).

#### Scenario: Light background

- **WHEN** the terminal reports a light background
- **THEN** the teal text is drawn in `#167969`, and apart from the teal, the grey and the status of waiting sessions every colour is the same as on a dark background

#### Scenario: Background not reported

- **WHEN** the terminal does not report its background
- **THEN** the screen is drawn as on a dark background, with the teal text in `#26CEB4`

## ADDED Requirements

### Requirement: Quiet text falls back to the normal text colour

Quiet text SHALL be drawn in the terminal's normal text colour when the text colour has a contrast below 4.5:1 with the background, when the terminal has not reported both colours, when `NO_COLOR` is set, and on a terminal with 16 colours (issue #84) or 256 colours (owner, OD 1, issue #84, 2026-12-25). Its meaning is in its words. The screen SHALL NOT wait for the terminal's answer.

#### Scenario: Text already below 4.5:1

- **WHEN** the terminal reports the text colour `#657B83` and the background `#FDF6E3` (Solarized Light), whose contrast is below 4.5:1
- **THEN** idle rows, labels, folders, branches, lines and the key hint are drawn in the normal text colour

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
- **THEN** quiet text is drawn in the normal text colour

#### Scenario: 256 colours

- **WHEN** the terminal supports 256 colours and reports both colours
- **THEN** quiet text is drawn in the normal text colour
