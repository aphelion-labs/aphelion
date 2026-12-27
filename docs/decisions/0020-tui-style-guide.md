---
title: "TUI style guide: a list beside its details, four colour roles, and marks that work without colour"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #72, 2026-12-25
---

# 0020 TUI style guide: a list beside its details, four colour roles, and marks that work without colour

> Amended by ADRs 0051 and 0053 (2026-12-26, issue #125). What is marked "replaced" below is no longer a rule. The colour roles are no longer drawn: no teal, no amber, no grey of the 256-colour palette, and none of the terminal's own colours. The window takes its colours from Moonfly on a dark background and GitHub Light on a light one, still chosen by the background and with Moonfly while it is not known (0051), with one meaning for each colour and four kinds of text (0053). The header line and the lines between the list and the details give way to title bars and surfaces; the marks `▸`, `!` and `? ` give way to `▌` and icons; the details have no labels and show the folder and the branch before the facts (0053). The widths of the layout, the text rules and marks that work without colour stay.

## Context and problem statement

The first TUI screen, the session list of issue #9, shipped without colour and with two lines per session. Using it with real sessions showed that one long name takes the room from the activity in every row, and that the facts are hard to read. More screens are coming: the issues and pull requests panel (#60), the transcript (#61) and asking a session (#62). Issue #72 asks for the list's look and for a short style guide those screens can follow, so aphelion looks like one program. On 2026-12-25 the owner chose layout C of three drafts, gave the colour rules (issue #72 and its first comment) and answered the decisions that the first draft of this ADR had left open. This ADR records those rules and the few choices needed to build them.

## Decision drivers

- The owner's layout C and colour rules (issue #72, 2026-12-25).
- Colour is never the only signal; the screen works with `NO_COLOR` (issue #72; tui requirements "Sessions waiting for the user stand out without colour" and "Statuses aphelion does not know are marked as custom").
- Readable on dark and on light terminals (issue #72, acceptance criteria).
- The list also works in the narrow column beside the user's code (ADR 0022).
- No number someone has to choose; where one cannot be designed away, the owner chooses it (ADR 0001).
- The least that does this (owner, issue #72).

## Considered options

For the layout, the owner chose among three drafts on 2026-12-25:

1. A, quiet: the list of #9 with colour.
2. B, grouped: sessions under headings, "Waiting for you" first; idle and finished ones take one line.
3. C, split: one line per session on the left, the details of the selected one on the right.

For the choices the owner's rules left open, the options are under "Pros and cons of the options".

## Decision outcome

Chosen option: 3, C, split, because the owner chose it. The guide below is what every aphelion screen follows unless a later ADR changes it.

### Layout

- (Replaced by the title bars and the key line of ADR 0053.) A header line, then a horizontal line, on every screen. The header has ` aphelion` and the screen's state on the left, and the key hint on the right, for example ` aphelion  6 sessions · 2 waiting` and `? keys · q quit`.
- A screen with a list and details has one line per item in the list, and the details of the selected item beside or below it.
- **On 80 columns or more** the list is on the left and the details are on the right, on a surface of their own (ADR 0053 replaced the line between them). The list side is as wide as its rows on screen need, but at most half the screen; past half, names give way first (owner, 2026-12-25). 80 is the width of the acceptance criterion of #72, 80x24.
- **On fewer than 80 columns** the details go below the list, on a surface of their own. The list takes the rows it needs, but at most half of the rows below its title bar, the same even split, and the details take the rest (owner, 2026-12-25).
- There is no smallest size (owner decision 4, issue #9).
- (Labels and order replaced by ADR 0053, "The details and the questions".) The details have a title (the item's name), the item's state, then groups under grey labels, with a blank line between groups. What the user decides on comes first and what can be lost comes last, because a short window loses the end: for a session `Latest action`, `Why`, `Folder`, `Branch` (owner, 2026-12-25).
- No decorative borders, no custom themes (ADR 0051 leaves choosing among schemes to #82), no animations (owner, issue #72). (Replaced by the surfaces of ADR 0053:) The lines that separate the header, the list and the details are structure, not decoration, and are grey.
- ADR 0022 decides how the list, the user's code and the agent share one window. There the list is in a narrow column beside the code, and the details fit in the empty space under the list. This answers its open point "Where the details of a session go".

This guide does not cover how the focus between panes is shown (ADR 0053), or text input (ADR 0036 for the folder question; #62 for asking a session).

### Colour roles (replaced by ADRs 0051 and 0053)

Those two records also say what stays of this section: dark until the background is known, no colour with `NO_COLOR`, and bold.

| Role | Colour | Used for, and nothing else |
|---|---|---|
| aphelion | teal: `#26CEB4`, from the logo, on dark backgrounds; `#167969` on light ones | the word `aphelion`, the selection's mark and name, the title of the details |
| Waiting for the user | the terminal's yellow (amber) | the `!` mark and the waiting count; on dark backgrounds also the state of an item that waits for the user |
| Quiet | grey: the one of the 256-colour palette's 24 greys that is closest to the terminal's background with a contrast of at least 4.5:1 (draft ADR 0050) | idle and finished items in a list, folders, branches, labels, lines, the key hint |
| Trouble | the terminal's red | a state that is wrong, such as no daemon, a stopped daemon or the hub being off |
| Everything else | the terminal's normal colour | all other text, including a custom status |

- Amber and red come from the terminal's 16-colour theme, and the grey is chosen by its text and background colours, so all three fit the user's theme (owner, issues #72 and #84). Only teal is a fixed colour.
- The screen asks the terminal for its text colour and its background when it starts, and in the window again whenever a terminal shows it or leaves it. The grey is one of the 24 greys of the 256-colour palette, sent as that palette colour: the one with the least contrast with the background that is still at least 4.5:1 (WCAG 2, level AA for normal text; owner, issue #84, 2026-12-25) and less than the text colour's. Draft ADR 0050 says why, and what a terminal shows for it; until then the grey was a computed mix of the two colours (issue #84), which a terminal or tmux with 256 colours rounds.
- Quiet text is drawn in the normal text colour when no such grey exists, as where the text colour itself has less than 4.5:1 with the background, until the terminal has reported both colours, with `NO_COLOR`, and on a terminal with 16 colours (issue #84). The screen never waits for the answer and has no timer; it redraws with the grey when the answer arrives.
- The state of an item that waits for the user is bold. On a light background it is not amber but keeps the normal text colour, because yellow has a contrast of only 1.8 to 2.5:1 on most light themes (owner, 2026-12-25).
- `#167969` is the logo's hue with a lightness of 28%. It keeps a contrast of at least 4.5:1 (WCAG 2, level AA for normal text) on white, Solarized Light, Catppuccin Latte and Gruvbox Light (owner, 2026-12-25).
- A selected item keeps the look of its state, so amber always means waiting. Its name is teal and never grey.
- Until the terminal reports its background, it counts as dark, as `lipgloss.HasDarkBackground` does.
- With `NO_COLOR` set, no colour is drawn and the characters are the same. Bold is not a colour and stays.

### Marks and text

- Every colour sits on top of a mark or word that carries the same meaning without colour: `▌` the selection, and an icon beside each state's word (ADR 0053, which replaced `▸`, `!` and `? `). Bold may be added on top of a mark, as on a waiting row; it is the only text attribute in use. Reverse video is not used.
- Text from sessions is cleaned of control and bidirectional characters, and measured in terminal cells (tui requirement "Text from sessions cannot control the terminal").
- A field that does not fit is shortened with `…`: a path from the left, everything else at the right. Prose, such as a status fact, and the latest action wrap instead.
- Nothing is cut without a sign: a view shows `…` where content is hidden. It stands on the last line when the rest is below, on the first line when the rest is above, as in a list that has scrolled or in a view that opens at its end (#61), and on both when both are true.
- The selected item of a list is always visible, also when that leaves no row for a sign.
- Times are shown in the machine's local time zone, as `15:04` on the current day and `2 Jan 15:04` on another day, before the text they belong to. The day is read when the screen is drawn; no timer redraws it.
- Text that comes from the daemon, such as a fact, is shown as written and never parsed (daemon requirement "Every status carries its facts").
- A state is shown as the hub serves it, in the list without a prefix `waiting: `, because the icon says it. Only a word that aphelion itself defines may be written out as a fixed phrase, one phrase for each word, and only in the details: `waiting: permission` as `Waiting for your permission` and `waiting: question` as `Waiting for your answer` (owner, 2026-12-25). This changes and infers no state, so ADR 0008 holds.

### Consequences

- Good, because #60, #61 and #62 get one layout, four colour roles and one set of text rules, so a new screen needs no new style decision unless it needs a new role.
- Good, because the user's theme decides amber, grey and red, so the screen fits light, dark and custom themes, and only teal is fixed.
- Good, because the meaning survives `NO_COLOR`, colour blindness and monochrome terminals: every colour has a mark or word under it.
- Good, because the same list works full-screen and in the narrow column of ADR 0022.
- Bad, because there are two layouts to draw and test, and the screen changes between them at 80 columns.
- Bad, because the theme's yellow is weak on most light themes, so `!` and the waiting count are hard to see there. The bold row still carries the meaning.
- Bad, because a light terminal that does not report its background gets the teal for dark backgrounds, with a contrast of 1.99:1 on white. The `▸` mark has the same weak teal, so what is left to show the selection is its shape.
- Bad, because quiet text looks like normal text where the grey cannot be drawn: on a terminal that does not report both colours, on 16 colours, and on themes whose text is near 4.5:1, such as Solarized Light and Solarized Dark (issue #84). That loses the quiet look but no meaning.
- Bad, because inside tmux the colours reported are tmux's answer, not necessarily the outer terminal's, and a terminal whose user changed the palette's greys gets another contrast (draft ADR 0050, "Consequences").

### Confirmation

- Golden files of the session list without colour at 80x24, at 120x36 and in two windows narrower than 80 columns, and with colour on a dark background, on a light background and with `NO_COLOR` (issue #72, acceptance criteria).
- (Replaced by the tests of ADRs 0051 and 0053.) Tests that amber appears only on waiting marks, counts and, on a dark background, states, and red only on trouble states.
- (Replaced by the tests of ADRs 0051 and 0053.) Tests that the grey on 16 common themes, among them Catppuccin Latte and Nord, has at least 4.5:1 with the background and less than the text's own (draft ADR 0050), that quiet text falls back to the normal text colour in each case above, and that no screen holds the SGR 2 sequence (issue #84, acceptance criteria).
- The owner's session looks at the list in real terminals, dark and light, before the pull requests of #72 and #84 are merged.
- Review of each new screen against this ADR; a screen that needs a new colour role or a new mark needs a new ADR.

## Pros and cons of the options

### Layout: A, quiet

- Good, because it changes the least code.
- Bad, because one long name still takes the room from the activity in every row, which issue #72 reports.

### Layout: B, grouped

- Good, because "Waiting for you" stands out as a heading.
- Bad, because the headings take rows, and a session that changes group jumps on screen.

### Layout: C, split

- Good, because the list shows only marks, names and states, so a long name shortens only itself, and the details have room for whole facts.
- Bad, because the width must be shared between two sides, and a narrow terminal needs a second layout.

The options for sharing the width and for a narrow terminal are in design.md of the change, OD 1 and OD 2.

### Grey: a grey of the 256-colour palette, a colour made from the terminal's colours, the faint attribute, or the theme's bright black

- A grey of the 256-colour palette, chosen by the terminal's background (issue #123, draft ADR 0050): its contrast with the background is never above the text's own nor below 4.5:1, also with 256 colours and through any tmux. It needs the terminal to report both colours; elsewhere quiet text is normal text. It has no tint.
- A colour made from the terminal's text colour and background, chosen by the owner on 2026-12-25 (issue #84) and replaced with issue #123: it has the tint of every theme and the same contrast, but needs the terminal to draw true colour, which inside a tmux nobody can know.
- Faint, chosen first (issue #72) and rejected by the owner on 2026-12-25 (issue #84): several terminals, among them VTE, which the GNOME terminals use, dim a colour by darkening it. On a dark background that makes text quieter, on a light one stronger. Contrast with the background, normal text against faint text: Catppuccin Latte 7.1 against 10.8, Solarized Light 4.1 against 7.5, GitHub Light 15.8 against 18.0, Nord 9.2 against 4.1, Solarized Dark 4.7 against 2.4 (issue #84).
- Bright black: it is the grey of the 16-colour palette, but themes use it for other things. In the original Solarized Dark theme it is the background colour, so the text disappears; its contrast is 1.69:1 on Nord and 2.46:1 on Catppuccin Mocha.

### A waiting state on a light background: amber, or bold in the normal text colour

- Bold in the normal text colour, chosen by the owner on 2026-12-25: the word the user must read stays readable, and `!` and the count keep the amber.
- Amber: the same look as on dark backgrounds, but at 1.8 to 2.5:1 on most light themes the most important word is the hardest to read.

### Teal on light backgrounds: `#167969`, or `#198574`

- `#167969`, chosen by the owner on 2026-12-25: 5.29:1 on white, 4.90 on Solarized Light, 4.67 on Catppuccin Latte and 4.66 on Gruvbox Light.
- `#198574`: the first step of the logo's hue that reaches 4.5:1 on white (4.52:1), but 4.19, 3.99 and 3.98 on the other three.

### The selected row: teal mark and name, or the whole row in teal or reverse video

- Teal mark and name, chosen: the state keeps its colour, so amber keeps one meaning.
- Whole row in teal: a selected waiting row would lose its amber.
- Reverse video in teal: the state's colour is lost in the same way, and #9's reverse video is not needed once teal and `▸` mark the selection.

### Times: `15:04` always, or `15:04` today and `2 Jan 15:04` otherwise

- `15:04` always: shortest, and the owner's example ("Since 14:02") reads this way.
- Today and another day, chosen: sessions can stay idle for days, and `09:12` from yesterday would read as today. It needs no number and no timer.

### Background unknown: dark, light, or no teal

- Dark, chosen: it is lipgloss's own default, so the TUI adds no rule of its own.
- Light: a wrong guess would cost less contrast, because `#167969` has 3.97:1 on black and `#26CEB4` only 1.99:1 on white. But the TUI would need a rule of its own against the library's default.
- No teal until the answer: the screen would change colour shortly after it opens.

## More information

- Issue #72, description and the owner's comment of 2026-12-25 with the drawing of layout C (checked 2026-12-25).
- Change folder: `openspec/changes/archive/2026-12-25-72-tui-colours-layout-and-a-style-guide/design.md`, drawings A to D, "Colours", "Answered decisions" OD 1 to OD 3.
- Issue #84 and its change folder: `openspec/changes/archive/2026-12-25-84-fix-tui-quiet-text-is-too-strong-on-light-themes/design.md`, D1 to D4 and the answered OD 1 (checked 2026-12-25). Issue #123 and draft ADR 0050 replace D1 and D3 (2026-12-26).
- ADR 0022, how the list, the code and the agent share a window.
- `charm.land/lipgloss/v2` v2.1.1, `query.go`, `HasDarkBackground` returns dark when the terminal does not answer (checked 2026-12-25).
- WCAG 2.2, success criterion 1.4.3, contrast minimum 4.5:1 for normal text. The contrasts in this ADR are computed with the WCAG relative-luminance formula from the published colours of each theme (2026-12-25); `#26CEB4` has 10.57:1 on black. The range for yellow on light themes comes with the owner's answer; Catppuccin Latte (2.31:1) and Gruvbox Light (2.19:1) are inside it, and Solarized Light (2.98:1) is above it.
- NO_COLOR, https://no-color.org: a program that sees `NO_COLOR` with any value that is not empty adds no colour.
