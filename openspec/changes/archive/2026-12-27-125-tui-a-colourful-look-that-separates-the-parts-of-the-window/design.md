# Design: a colourful look that separates the parts of the window (#125)

## Context

See proposal.md, "Why". Today the list draws its own header, lines and marks in four colour roles (draft ADR 0020), with quiet text in a grey of the 256-colour palette (draft ADR 0050), and tmux draws the window's lines, the code's and the agent's titles and the key line in grey, the line of the focus in teal (draft ADR 0024). The list learns the terminal's colours and colour depth through aphelion's tmux and asks again when a terminal attaches or detaches (draft ADR 0050).

The owner chose the draft "Colourful" (`~/DEV/aphelion-poc/13-window-drafts/`, look 2) and its colours in two schemes (`~/DEV/aphelion-poc/15-colour-schemes/`), and made a Nerd Font a requirement (comments on #125, 2026-12-26). Both drafts are throwaway code; this change writes the look anew, and the drafts are read only for what they do. The critique that ranks the eight problems is copied beside this file as `critique.md`, as the owner asked.

Draft ADRs: 0051 (the colour schemes), 0052 (a Nerd Font is required), 0053 (the look: surfaces, icons, meanings) and 0054 (the key line).

## Goals / Non-Goals

**Goals**

- The parts of the window told apart at a glance, by surfaces and title bars.
- One meaning for each colour, an icon beside each state, three levels of loudness.
- Text at 4.5:1 or more with its surface, in both schemes, with 24-bit colour and 256 colours, measured in tests.
- Each of the critique's eight problems solved (table below).

**Non-Goals**

- More schemes, and a way to choose one (#82). The table only allows it.
- The arrangement, the order of the list and the keys (issue #125). The draft's list is at least 42 columns wide; the real one keeps its width of a third beside code (draft ADR 0024). The draft's keys `c`, `b`, `1` to `3` and `i` are not built.
- The inside of Neovim and of the agent.
- A field `source` for facts in the hub's feed (OD 5).

## Decisions

### D 1. Colours come from two schemes as data

Moonfly on a dark background and GitHub Light on a light one, as tables of surfaces, kinds of text and six meanings, with project, version, licence, copyright and each colour's name in its project (draft ADR 0051, table). The tables are Go data in the package that draws the list; tmux's styles are made from the same table. The two MIT notices are kept beside the tables in the repository, and `docs/tui.md` names both projects. Draft ADR 0051.

Rejected: the terminal's own colours (the draft of `13-window-drafts`), and colours of aphelion's own; see draft ADR 0051.

### D 2. Where each colour is used

| Colour | Used for |
|---|---|
| yellow (wait) | the icon and word of a waiting state in the list; the phrase in the details; the badge `N waiting` in the list's title bar; the state badge in the agent's title bar while it waits; a waiting agent's status in the quit question |
| green (work) | the icon and word of `working` |
| magenta (busy) | the icon and word of every status aphelion does not know |
| blue (keys) | the chip of the area with the focus; `▌` of the selection with the focus; key names in the key line, the key help, the details' answer line and the questions; a question's heading |
| cyan (place) | folder and branch and their icons in the details and the title bars |
| red (loss) | `no daemon`, `daemon stopped`, `hub off` as a red badge in the list's title bar; a question's error and its icon; `Not saved, would be lost` and its files in the quit question |
| quiet | `idle`, `idle 60s+`, `exited`, `code open`, `agent open`, `agent ended`, labels, times, `▌` without focus, the separators of the key line |

### D 3. Surfaces, title bars, focus and selection

- tmux draws the title bars (`pane-border-status top` for every pane, also the list's, with `pane-border-format` reading pane options, as today for the code's title) and the bottom line (`status-style` and `status-format`). The list draws its rows, details and questions on its own surfaces, and tmux gives the list's pane the list's surface as `window-style`, so that cells the list does not draw match.
- The chip at the start of a title bar ends in a slant, U+E0BC of the Nerd Fonts' Powerline Extra set, in the chip's colour on the bar, then one space, and two spaces between the items after it, as in the chosen pictures (built after the owner's session looked at the first build, comment on #125, 2026-12-27). Without colour there is no chip to end, so a space stands in its place and nothing moves.
- The focus: the title bar of the pane with the focus gets the focus surface, its chip blue (`pane-active-border-style` and a format that tests `pane_active`), and its edge is drawn in the focus surface's colour, line and ground, so that it melts into the title bar, also in the two cells that tmux draws before each title and, up to 3.5, after it. Every other edge is in the bar's colour. This replaces the teal of draft ADR 0024.
- The code above an agent has no edge of the focus, only its title bar: tmux counts the line with the agent's title bar as the code's edge too, so the edge would run one row past the code and colour the cells before the agent's title, and no style of a single pane avoids it. `pane-active-border-style` is therefore a format that takes the bar's colour while a pane of code is active, three panes are shown and none fills the window. The two cells before the code's title are then in the bar's colour, as in the chosen picture 04.
- Decided on #125 on 2026-12-27 (option B of that day's comment), because it is what the pictures the owner chose show; the owner saw the built pictures on 2026-12-27 and is happy with them. Rejected: the first build's blue line on the bar (A), which left a stub before each focused title and ran past the code; and a solid blue column (C), which kept two blue cells before the agent's title.
- The selection: `▌` and the selection surface; with the focus elsewhere, the quieter surface and a quiet `▌` (the list knows whether its pane is active from tmux's focus events, which it already gets for the key line). While a question is shown, it takes the keys, so the selected row is the quieter one too, as in the chosen pictures 05 and 06.
- Margins: the details keep a margin at their left and right as wide as the list's own margin (OD 8).
- Empty rows, as in the chosen pictures: between the list's groups, under its title bar, after its last session, at the top of the details and at the end of a question.
- What goes first where the height is short, as in the chosen picture 11 at 80x24 (owner, comment on #125, 2026-12-27) and with no number: first, together, the rows between the groups and the one under the title bar, which stand only where every session and every empty row fit in the rows the list may take; then the facts; then the row at the top of the details, which stands while every line above the facts fits below it, with a row left where facts are cut; then the branch and the folder. The row after the last session does not depend on the details: it goes only where it would hide a session. A question's last row stands only where a row is left, and a question that would hide the list takes the list's empty rows, the one after the last session last. Which rows the list has never depends on the selected session, so none of its rows jumps when the selection moves.
- The draft has the same order for the list (`layout.go`, `listRows`), and keeps the row at the top of the details where they have more than eight rows. That number has no source, so the rule above takes its place; at 80x24 both draw the same. Rejected: the first build's order, the details' row first and the rows between the groups last, which cut the branch at 80x24 with eight sessions.

### D 4. Icons

The icons of draft ADR 0053's table, all from the Material Design set of the Nerd Fonts (U+F0001 to U+F1AF0), each followed by a space (OD 7). The latest action has one icon whatever the tool, because the list does not read an agent's tool names (ADR 0009); the draft had one per Claude Code tool.

A test checks each icon against the font files of one Nerd Font in its "Mono" and its normal variant, read with a font library in the test only (not a module of the program): the glyph exists and its advance is one cell. In the normal variant the glyph may be drawn wider than its advance; it then overlaps only its own space (OD 7).

`go-runewidth`, which the list uses to measure text, gives the Supplementary Private Use Area the East Asian width "ambiguous": one cell unless the locale is East Asian. The list measures with ambiguous characters as one cell, as it does today; the risk is below.

### D 5. Loudness and contrast

Four kinds of text, strong, normal, soft and quiet, from the scheme. Each pair of text colour and surface that the window can draw is computed in a test from the tables, exactly and after tmux's rounding (D 6): text needs 4.5:1, an icon 3:1 (WCAG 2.1, 1.4.11). Where a kind of text falls short on a surface, the next louder kind of the same scheme is drawn there (quiet, soft, normal, strong). Where a meaning's colour falls short for a word, the word is drawn in strong text, and its icon keeps the colour where it has 3:1, else it is strong too. This is the draft's rule (`scheme.go`); the replacements are computed by the code from the tables, not written by hand, and tested. No colour of a scheme is changed.

Computed 2026-12-26 for every kind of text and meaning on every surface, exactly and rounded (the draft recorded only the pairs it drew, so some of these were not in its `contrast.tsv`):

- Moonfly's focus surface, bay `#4D5D8D`, is the title bar with the focus and the selected row with the focus. Normal text has 3.76:1 there, and every meaning less than 4.5:1; strong text has 5.06:1 (4.76:1 rounded). So on a selected row with the focus, the name and the state's word are strong, and the icons of waiting (3.92:1) and working (3.23:1) keep their colour, those of busy (2.54:1) and `▌` in blue (2.57:1) do not. In the code's and the agent's title bars with the focus, the folder is strong.
- Moonfly's red on the bar has 4.51:1 and 4.43:1 rounded. So trouble in the list's title bar is a red badge with the badge text (5.66:1), like the waiting badge, not red text on the bar.
- GitHub Light's quiet text on the bar has 4.28:1, and its cyan 4.19:1: the folder in a title bar without focus is strong, its icon cyan.
- GitHub Light's draft selection surfaces fail for yellow, magenta and blue only after rounding, so it takes lighter ones (OD 6).

### D 6. 256 colours

aphelion sends each colour as 24-bit colour, in the list and in tmux's styles, and tmux rounds it where the terminal has 256 colours, by `colour_find_rgb`, the same in 3.2a and 3.6. That is so whether aphelion's tmux rounds or the user's own tmux does: both round by the same rule, so the contrast after rounding is known. The list writes 24-bit colour in the window whatever profile its environment suggests, so that it never rounds by another rule first. The contrast test runs on the rounded values too.

Computed 2026-12-26 from the pairs the draft drew: Moonfly keeps at least 4.76:1 for text and 3.43:1 for icons after rounding. GitHub Light's draft selection surfaces fail, and its lighter ones keep every colour at 5.25:1 or more (OD 6).

Rejected: a 256-colour table per scheme picked by hand (more colours nobody can justify, ADR 0001); sending palette colours always, as the grey of draft ADR 0050 (loses the exact colours on terminals with 24-bit colour, and still fails the same pairs).

### D 7. The details

Order: the state's icon and name; the status, written out for `waiting: permission` and `waiting: question`; the latest action, with one icon, its action and target, and below in quiet text its time and `latest action` or `no result yet`, on a surface of its own while the session waits; for a waiting session how to answer, with the key in blue; the folder and the branch with their icons in cyan (OD 4); the facts with their icon, the time quiet and the whole text soft, its source in brackets with it (OD 5). Labels go. The answer line:

- `alt-g answer it`, when the session's agent of the window is shown beside the list, without the draft's "below the code", because an agent can be shown without code (owner, comment on #125, 2026-12-27);
- `enter show it, then alt-g answer it`, when the session has an agent of the window that is not shown;
- `Answer it in the terminal it runs in.`, quiet, for a session the window did not start.

The words come from the draft (`layout.go`), with `alt-g` added where the draft said only "answer the agent", because `enter` moves the focus to the code (agents requirement "Enter shows a session's agent with its code").

### D 8. The questions

On the question surface, headed in blue `Start an agent in which folder?` and `Quit aphelion?`. The folder's line on the pane surface; an error below it in red after the icon of loss. The quit question: `Not saved, would be lost` (red badge) with each file and `in <session>` quiet; `Agents that would end` with each agent's status in its colour; `Code that would close`; then `y` and what it does (`quit and lose the file`, `quit and lose the N files`, or `quit`) and `any other key stay`. Wording from the draft (`layout.go`), which the owner saw in picture 06. What the question names, counts and leaves out is unchanged (tui requirements "Quitting asks and closes everything" and "The quit question leaves nothing out").

### D 9. The key line

Draft ADR 0054 and OD 1: today's short words, styled, and only keys that do something there. The lines are still made from the one key table in `internal/window/keys.go`, which now knows for each key in which situations it does something; `make keymap` writes them into the keyboard map.

### D 10. The specs are split

`tui` has 1,196 lines; this change would take it near the limit of 1,500 (ADR 0012). The requirements about colour move to a new capability `window-look`, as `agents` was split off for #10. The owner asked for a split by subject if `tui` grew too long (comment on #125). A new capability needs the owner's approval (`openspec/config.yaml`); the owner approved `window-look` on 2026-12-26. The delta of `window-look` carries its Purpose, as that of `agents` did, so that the archive writes it.

## The critique, point by point

| # | Problem | How it is solved |
|---|---|---|
| 1 | The program's own areas are one black sheet | Every part on a surface of its own, no two neighbours alike (D 3); the list, the details, the bars and the bottom line differ; the details have a margin (OD 8); lines go |
| 2 | Everything is equally loud | Four kinds of text; labels go, times and resting states are quiet, the facts soft (D 5, D 7) |
| 3 | Focus is too weak and partly wrong | The title bar of the area with the focus on the focus surface with a blue chip, and its edge on the same surface, never past the area; the list has a title bar; the selection is quieter without focus (D 3) |
| 4 | The questions look like details, and the bottom line contradicts them | A surface of their own, a heading that asks a sentence, unsaved files first in red, and the key line names only the question's keys (D 8, D 9) |
| 5 | States have to be read word by word | One icon per state, beside the word; exited is quiet; unknown has its own icon, not `?`; selection by background and `▌` (D 4, D 3) |
| 6 | What the agent wants is buried | The latest action on its own surface right below the phrase, then the line with the key that answers it (D 7) |
| 7 | Key lines cannot be parsed, useful words cut | Keys bold blue, words soft, ` · ` between items; the title bar drops whole items, the waiting count last (D 9, window-look "The list's title bar counts the sessions") |
| 8 | Colour and names carry several meanings | One meaning per colour (D 2); waiting is yellow in both schemes; titles name the kind, `Code` and `Agent` |

## Decisions of the owner

These were open decisions. The owner decided each on 2026-12-26 (comment on #125); the delta specs and the draft ADRs follow the answers. Each keeps its options for the record, the chosen one in bold. OD 2 and OD 8 differ from the recommendation.

| OD | Decided |
|---|---|
| 1 | B: today's short words, styled, only keys that do something there; ADR 0022 stays as it is |
| 2 | C: Moonfly everywhere while the background is not known, behind the agent too, with the scheme's text colour |
| 3 | B: no colour, as with `NO_COLOR` |
| 4 | A: folder and branch, then the facts |
| 5 | C: the whole fact soft, its time quiet |
| 6 | A: the lighter selection surfaces |
| 7 | A: one cell of advance, and a space after every icon |
| 8 | A new option: as wide as the list's own margin at every width, so that the details and the list line up |

### OD 1. The key line (draft ADR 0054)

The owner chose one short text for every width on #10, and ADR 0022 (accepted) keeps aphelion's keys always visible. The issue asks for keys and words told apart and only keys that do something there. The draft shows longer words and leaves out what does not fit.

| Option | What it means for the user |
|---|---|
| A. Today's text, styled | Keys and words told apart; every key always named, also `ctrl-l code` and `alt: g agent` with no code and no agent |
| **B. Today's words, only keys that do something there (recommended, chosen)** | As A, but a key that does nothing there is left out; every key that works stays at every width; a question's line names only its keys |
| C. The draft | A chip with the area's kind, long words at 180 columns; at 100 and 80 columns `ctrl-l` and `alt-s` are left out of the list's line though they work, which needs ADR 0022 amended |

Pictures in Moonfly, focus in the list, made with the draft's kit on 2026-12-26 (only the list's line differs between the options; at 180 columns code is shown without an agent, at 100 and 80 code and agent); the files are in `~/DEV/aphelion-poc/16-colourful-built/plan-pictures/`):

| Width | A | B | C |
|---|---|---|---|
| 180 | `keyline-A-180-strip.png` | `keyline-B-180-strip.png` | `keyline-C-180-strip.png` |
| 100 | `keyline-A-100-strip.png` | `keyline-B-100-strip.png` | `keyline-C-100-strip.png` |
| 80 | `keyline-A-80-strip.png` | `keyline-B-80-strip.png` | `keyline-C-80-strip.png` |
| 100, list alone | `keyline-A-100-list-alone-strip.png` | `keyline-B-100-list-alone-strip.png` | `keyline-C-100-list-alone-strip.png` |

The text in each:

- A, every width: `enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full` (80 columns exactly).
- B: at 180 with code and no agent `enter open · a new · ctrl-l code · ? keys · q quit · alt: n next s full`; at 100 and 80 with code and agent as A; the list alone `enter open · a new · ? keys · q quit · alt: n next`.
- C: at 180 `List │ enter open  a new agent  alt-n next waiting  alt-g agent  ctrl-l code  alt-s full screen  ? keys  q quit … aphelion`; at 100 `List │ enter open  a new  alt-n next  alt-g agent  ? keys  q quit … aphelion`; at 80 the same without `aphelion`.

Recommendation: B, because it does what the issue asks within ADR 0022 and the owner's words of #10.

Decided by the owner on 2026-12-26: B. ADR 0022 stays as it is.

### OD 2. While the terminal's background is not known

tmux 3.2a to 3.3a never report it; newer ones may report it late.

| Option | What it means for the user |
|---|---|
| A. aphelion's parts in Moonfly, the agent's pane on the terminal's background (recommended) | The look everywhere; on a light terminal with an old tmux, dark parts beside a light agent and the user's own Neovim |
| B. No scheme until it is known: the window as without colour | Never a dark part on a light terminal; with tmux 3.2a to 3.3a never any colour |
| **C. Moonfly everywhere, the agent's pane too (chosen)** | One look, but a dark scheme behind an agent on a light terminal, which the owner had ruled out before this answer |

Recommendation: A, because it keeps draft ADR 0020's rule that an unknown background counts as dark, and never puts a scheme behind an agent that may not match it. Pictures: `~/DEV/aphelion-poc/15-colour-schemes/pictures/moonfly/08-light-theme-focus-agent.png` shows Moonfly on a light terminal, with the agent on the scheme's background, close to C; A differs only in the agent's pane.

Decided by the owner on 2026-12-26: C. While the background is not known, the whole window is drawn in Moonfly, the agent's pane too: tmux gives it Moonfly's pane surface and normal text as `window-style`. The text colour keeps text without a colour of its own readable. This replaces, for this one case, the rule that a dark scheme is never put behind an agent on a light terminal; where the background is known, the scheme that fits it is used as before. `docs/tui.md` says that an agent with a light theme of its own can be hard to read there, and that a newer tmux, which reports the background, solves it.

### OD 3. Fewer than 256 colours

| Option | What it means for the user |
|---|---|
| A. The meanings in the terminal's own 16 colours, no surfaces, lines between the areas | Some colour, but contrast unknown: yellow on most light themes has 1.8 to 2.5:1 (draft ADR 0020) |
| **B. No colour, as with `NO_COLOR` (recommended, chosen)** | Readable on every theme; icons, words and bold carry the meaning |
| C. The scheme, rounded by tmux to 16 colours | The terminal's 16 colours replace the scheme's, so surfaces and text may meet at any contrast |

Recommendation: B, because only it keeps the promise of 4.5:1, and terminals with 16 colours are rare. Today quiet text there is already normal text (draft ADR 0050).

Decided by the owner on 2026-12-26: B.

### OD 4. The folder and branch before the facts

Draft ADR 0020 put the facts before the folder and branch, so that a short window loses folder and branch first (owner, #72). The chosen draft puts folder and branch, two short lines, before the facts, which wrap and can be many (pictures `moonfly/01`, `03`, `11`).

| Option | What it means for the user |
|---|---|
| **A. As the draft: folder and branch, then the facts (recommended, chosen)** | The place is always seen; long facts are cut at the end with `…` |
| B. As today: the facts, then folder and branch | The place can vanish in a short window, as today |

Recommendation: A, because it is what the owner chose in the pictures, and the code's and the agent's title bars show the folder too, so it is the facts that say most beyond what is on screen. It changes the tui requirements "Each row shows the session as the hub serves it" and "Details cut by the height end with a sign".

Decided by the owner on 2026-12-26: A.

### OD 5. How a fact's source steps back

The issue asks that sources step back. A fact's source is the last word of its text in brackets, such as `(hook)`, and the list must not parse a fact's text (tui requirement "The selected session shows why it has its status"; daemon requirement "Every status carries its facts"). The draft split it off, which parses the text.

| Option | What it means for the user |
|---|---|
| A. Split the bracket off the text and draw it quiet | As the draft, but it breaks two requirements and ADR 0008's spirit of showing facts as written |
| B. A field `source` in the hub's feed, drawn quiet | Right, but a change of the hub's contract and the daemon (capabilities `daemon` and `hub`), beyond this issue |
| **C. The whole fact soft, its time quiet (recommended, chosen)** | The facts as a whole step back below the request; the source steps back with them |
| D. The fact in normal text | Sources stay as loud as today |

Recommendation: C now, and B as its own issue if the owner wants the source quieter than the fact.

Decided by the owner on 2026-12-26: C. A fact's text, its source in brackets with it, is drawn whole in soft text as the hub serves it, and its time in quiet text; the list does not split the source off.

### OD 6. GitHub Light's selection surfaces with 256 colours

With the draft's selection surfaces of GitHub Light (blue.1 `#B6E3FF` with focus, neutral.6 `#D1D9E0` without), tmux's rounding to 256 colours takes yellow to 3.81:1 and 4.10:1, magenta to 3.74:1 and 4.01:1, and blue to 4.30:1 on the first (computed 2026-12-26). The draft's pictures with 256 colours did not show it because only yellow was drawn there.

| Option | What it means for the user |
|---|---|
| **A. Lighter selection surfaces: blue.0 `#DDF4FF` with focus, neutral.1 `#F6F8FA` without (recommended, chosen)** | Every colour of GitHub Light keeps at least 5.25:1 on them, exactly and rounded; the selection is a lighter step from the list (1.06:1 and 1.13:1) and is also marked by `▌`. With 256 colours tmux draws them as `#D7FFFF` and `#FFFFFF`, a pale cyan and white. The selection with focus then has the question's surface; the two meet only when a question stands right below a selected last row |
| B. The draft's surfaces, with D 5's rule | The draft's look with 24-bit colour, but aphelion cannot know whether a tmux rounds, so on a selected row the word of waiting, busy and the blue `▌` would always be strong, also where the colour would have been readable |
| C. A darker yellow, yellow.8 `#4D2D00` | Rounded to 256 colours it becomes `#5F0000`, a dark red, so waiting looks like trouble (pictures below) |
| D. Accept less than 4.5:1 with 256 colours | Breaks the acceptance criterion |

Pictures, light terminal, focus in the list at 80x24, list's top rows (same folder as above):

| | yellow.6, 24-bit colour | yellow.6, 256 colours | yellow.8, 256 colours |
|---|---|---|---|
| Draft's surfaces | `gh-wait-yellow6-focus-list-80x24-crop.png` | `gh256-wait-yellow6-focus-list-80x24-crop.png` | `gh256-wait-yellow8-focus-list-80x24-crop.png` |

| | 24-bit colour | 256 colours | 256 colours, a selected `compacting` row |
|---|---|---|---|
| Option A's surfaces, yellow.6 | `gh-lightsel-focus-list-80x24-crop.png` | `gh256-lightsel-focus-list-80x24-crop.png` | `gh256-lightsel-compacting-crop.png` |

The selection without focus, option A, 256 colours: `gh256-lightsel-crop.png`

Recommendation: A, because GitHub Light then keeps every meaning's colour on every row, as in the pictures the owner chose. Moonfly's focus surface keeps D 5's rule, as in the draft the owner saw.

Decided by the owner on 2026-12-26: A.

### OD 7. What "one cell wide" means for the normal Nerd Font

The owner asked that each icon be one cell wide in the fonts' "Mono" and their normal variant. In the normal variant the Nerd Fonts give an icon the advance of one cell but may draw it wider, over the next cell.

| Option | What it means for the user |
|---|---|
| **A. The advance is one cell in both variants, and a space follows every icon (recommended, chosen)** | No row ever shifts; an icon drawn wider overlaps only its own space, as in the draft's pictures, made with "0xProto Nerd Font" |
| B. The glyph's ink also fits one cell in the normal variant | Fewer icons qualify; some of the table may have to change |

Recommendation: A, because it is how the pictures the owner chose were made.

Decided by the owner on 2026-12-26: A.

### OD 8. The margin of the details

The critique asks for "a margin of one cell between areas"; the draft gives the details two cells, and one below 40 columns.

| Option | What it means for the user |
|---|---|
| A. One cell at every width (recommended) | Text never touches the edge; no width threshold to justify |
| B. The draft: two cells, one below 40 columns | A little more air on wide windows, but a number and a threshold that only the draft gives |
| **C. As wide as the list's own margin, at every width (the owner's option, chosen)** | The details and the list line up; no number and no threshold of the details' own |

Recommendation: A.

Decided by the owner on 2026-12-26: C, an option of the owner's own. The details keep a margin at their left and their right as wide as the list's own margin, at every width, so that the details and the list line up. It has no number and no threshold of its own.

The list's own margin is the column at the start of each row that holds the selection mark: `markSelected` or, on other rows, `markNone` in `internal/tui/view.go`, before the waiting mark and `markGap`. With this change `▌` stands in that column, and the state's icon with its space takes the place of the waiting mark and `markGap` (window-look "The selected row has a background and a mark", "Each state has an icon beside its word"). So the details' first character stands as far from their edge as the list's icons from the list's edge, and below the list, in the same column as those icons. Side by side, the list leaves the same width after its widest status (`sidePad`; tui "The two sides share the width"). If the build changes the width of that column, the details' margin follows it.

## Risks / Trade-offs

- [A terminal in an East Asian locale may draw Private Use Area icons two cells wide] → the list measures them as one cell, as most terminals draw them; the pictures are taken with a common setup, and the risk is named in `docs/tui.md`.
- [The user changed the 256-colour palette, or the terminal makes it from the theme (kitty, Ghostty), as draft ADR 0050 notes] → contrast after rounding is then not the one tested; aphelion cannot know, as before.
- [Two terminals with different backgrounds show the window] → one scheme, by tmux's answer for the first; named in `docs/tui.md`.
- [With tmux 3.2a to 3.3a, or before a newer tmux has the answer, a light terminal gets Moonfly behind the agent too, and an agent with a light theme of its own can be hard to read there] → the owner's choice (OD 2); the agent's pane gets Moonfly's normal text, so text without a colour of its own stays readable; `docs/tui.md` names the risk and that tmux 3.4 or newer, which reports the background, solves it.
- [The window no longer follows the user's terminal theme] → the owner's choice (draft ADR 0051); #82 adds schemes.
- [Pictures differ between the draft and the build] → the acceptance criterion asks for pictures of the finished program with the same kit, seen by the owner (2026-12-27: happy with them).
- [The draft code is copied unread] → this design and the specs describe the behaviour; the build writes it anew (owner, issue #125).

## Migration Plan

No data changes. The look changes with the release that carries it. A user without a Nerd Font sees boxes in place of icons until they install one; `README.md` and `docs/tui.md` say so. Rollback is reverting the pull request.

## What the owner approves on their own

Approved by the owner on 2026-12-26 (comment on #125):

- A Nerd Font as a requirement of the window. Draft ADR 0052 stays `proposed` until the owner accepts the drafts.
- The new capability `window-look` (D 10).
- OD 1 to OD 8, as "Decisions of the owner" says. OD 1 is B, so ADR 0022 is not amended.

Still with the owner: accepting draft ADRs 0051 to 0054.

Accepted ADRs are not changed here. Draft ADRs 0020, 0024, 0037 and 0050 are amended by 0051, 0053 and 0054; a note at the top of each says so in the build (tasks.md, 7).
