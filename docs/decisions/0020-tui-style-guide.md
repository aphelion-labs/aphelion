---
title: "TUI style guide: a list beside its details, four colour roles, and marks that work without colour"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #72, 2026-12-25
---

# 0020 TUI style guide: a list beside its details, four colour roles, and marks that work without colour

## Context and problem statement

The first TUI screen, the session list of issue #9, shipped without colour and with two lines per session. Using it with real sessions showed that one long name takes the room from the activity in every row, and that the facts are hard to read. More screens are coming: the issues and pull requests panel (#60), the transcript (#61) and asking a session (#62). Issue #72 asks for the list's look and for a short style guide those screens can follow, so aphelion looks like one program. On 2026-12-25 the owner chose layout C of three drafts and gave the colour rules (issue #72 and its first comment). This ADR records those rules and the few choices needed to build them.

## Decision drivers

- The owner's layout C and colour rules (issue #72, 2026-12-25).
- Colour is never the only signal; the screen works with `NO_COLOR` (issue #72; tui requirements "Sessions waiting for the user stand out without colour" and "Statuses aphelion does not know are marked as custom").
- Readable on dark and on light terminals (issue #72, acceptance criteria).
- No number someone has to choose; where one cannot be designed away, the owner chooses it (ADR 0001).
- The least that does this (owner, issue #72).

## Considered options

For the layout, the owner chose among three drafts on 2026-12-25:

1. A, quiet: the list of #9 with colour.
2. B, grouped: sessions under headings, "Waiting for you" first; idle and finished ones take one line.
3. C, split: one line per session on the left, the details of the selected one on the right.

For the choices the owner's rules leave open, the options are under "Pros and cons of the options".

## Decision outcome

Chosen option: 3, C, split, because the owner chose it. The guide below is what every aphelion screen follows unless a later ADR changes it.

### Layout

- A header line, then a horizontal line, on every screen. The header has ` aphelion` and the screen's state on the left, and the key hint on the right, for example ` aphelion  6 sessions · 2 waiting` and `? keys · q quit`.
- A screen with a list and details puts the list on the left, one line per item, and the details of the selected item on the right, after a vertical line. The list side is no wider than its rows need.
- Open decision 1 (issue #72, design.md OD 1): how the width is shared between the two sides. Recommended: the list side as wide as its rows need, but at most half the screen.
- Open decision 2 (issue #72, design.md OD 2): what the screen does when it is too narrow for two sides. Recommended: keep both sides and shorten as needed, with no smallest size (owner decision 4, issue #9).
- The details side has a title (the item's name), the item's state, then groups under grey labels such as `Why`, `Latest action`, `Folder` and `Branch`, with a blank line between groups.
- No decorative borders, no custom themes, no animations (owner, issue #72). The lines that separate the header and the two sides are structure, not decoration, and are grey.

### Colour roles

| Role | Colour | Used for, and nothing else |
|---|---|---|
| aphelion | teal: `#26CEB4`, from the logo, on dark backgrounds; Open decision 3 on light ones | the word `aphelion`, the selection's mark and name, the title of the details side |
| Waiting for the user | the terminal's yellow (amber) | the `!` mark, the waiting count, the state of an item that waits for the user |
| Quiet | the terminal's bright black (grey) | idle and finished items, folders, branches, labels, lines, the key hint |
| Trouble | the terminal's red | a state that is wrong, such as no daemon, a stopped daemon or the hub being off |
| Everything else | the terminal's normal colour | all other text, including a custom status |

- Amber, grey and red come from the terminal's 16-colour theme, so they follow the user's theme (owner, issue #72). Only teal is a fixed colour.
- A selected item keeps the colour of its state, so amber always means waiting.
- Open decision 3 (issue #72, design.md OD 3): the darker teal for light backgrounds. Recommended: `#198574`, the logo's hue and saturation darkened to the first step with a contrast of 4.5:1 on white (WCAG 2, level AA for normal text).
- Until the terminal reports its background, it counts as dark, as `lipgloss.HasDarkBackground` does.
- With `NO_COLOR` set, no colour is drawn and the characters are the same.

### Marks and text

- Every colour sits on top of a mark or word that carries the same meaning without colour: `▸` the selection, `!` waits for the user, `? ` before a word aphelion does not know. Bold may be added on top of a mark, as on a waiting row; faint and reverse video are not used.
- Text from sessions is cleaned of control and bidirectional characters, and measured in terminal cells (tui requirement "Text from sessions cannot control the terminal").
- A field that does not fit is shortened with `…`: a path from the left, everything else at the right. Prose, such as a status fact, wraps instead.
- Nothing is cut without a sign. When a side is taller than the screen, its last line is `…`.
- Times are shown in the machine's local time zone, as `15:04` on the current day and `2 Jan 15:04` on another day, before the text they belong to. The day is read when the screen is drawn; no timer redraws it.
- Text that comes from the daemon, such as a fact, is shown as written and never parsed (daemon requirement "Every status carries its facts").

### Consequences

- Good, because #60, #61 and #62 get one layout, four colour roles and one set of text rules, so a new screen needs no new style decision unless it needs a new role.
- Good, because the user's theme decides amber, grey and red, so the screen fits light, dark and custom themes, and only teal is fixed.
- Good, because the meaning survives `NO_COLOR`, colour blindness and monochrome terminals: every colour has a mark or word under it.
- Bad, because the theme's yellow can be weak on some light themes. The `!` mark and bold still carry the meaning.
- Bad, because a terminal that does not report its background gets the dark-background teal on a light background; the `▸` mark still shows the selection.
- Bad, because the layout needs two answers from the owner (Open decisions 1 and 2) before it can be built.

### Confirmation

- Golden files of the session list without colour at 80x24 and 120x36, and with colour on a dark background, on a light background and with `NO_COLOR` (issue #72, acceptance criteria).
- Tests that amber appears only on waiting marks, counts and states, and red only on trouble states.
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
- Bad, because the width must be shared between two sides (Open decisions 1 and 2).

### Grey: the theme's bright black, or the faint attribute

- Bright black, chosen: it is the grey of the 16-colour palette and follows the theme, as the owner asked for grey.
- Faint: it needs no colour, but some terminals ignore it, and it is not a colour, which the owner's rules name.

### The selected row: teal mark and name, or the whole row in teal or reverse video

- Teal mark and name, chosen: the state keeps its colour, so amber keeps one meaning.
- Whole row in teal: a selected waiting row would lose its amber.
- Reverse video in teal: the state's colour is lost in the same way, and #9's reverse video is not needed once teal and `▸` mark the selection.

### Times: `15:04` always, or `15:04` today and `2 Jan 15:04` otherwise

- `15:04` always: shortest, and the owner's example ("Since 14:02") reads this way.
- Today and another day, chosen: sessions can stay idle for days, and `09:12` from yesterday would read as today. It needs no number and no timer.

### Background unknown: dark, light, or no teal

- Dark, chosen: it is lipgloss's own default, so the TUI adds no rule of its own.
- Light: the light teal on a dark terminal is the darker colour on a dark background, which reads worse than the reverse.
- No teal until the answer: the screen would change colour shortly after it opens.

## More information

- Issue #72, description and the owner's comment of 2026-12-25 with the drawing of layout C (checked 2026-12-25).
- Change folder: `openspec/changes/72-tui-colours-layout-and-a-style-guide/design.md`, drawings A to D, "Colours", OD 1 to OD 3.
- `charm.land/lipgloss/v2` v2.1.1, `query.go`, `HasDarkBackground` returns dark when the terminal does not answer (checked 2026-12-25).
- WCAG 2.2, success criterion 1.4.3, contrast minimum 4.5:1 for normal text. Contrast of `#26CEB4`: 1.99:1 on white, 10.57:1 on black; of `#198574`: 4.52:1 on white (computed 2026-12-25 with the WCAG relative-luminance formula).
- NO_COLOR, https://no-color.org: a program that sees `NO_COLOR` adds no colour.
