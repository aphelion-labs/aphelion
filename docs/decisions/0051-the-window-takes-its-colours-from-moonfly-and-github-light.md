---
title: "The window takes its colours from established schemes: Moonfly on dark terminals, GitHub Light on light ones"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #125, 2026-12-26
---

# 0051 The window takes its colours from established schemes: Moonfly on dark terminals, GitHub Light on light ones

## Context and problem statement

Issue #125 gives the window the look "Colourful": every part on a background of its own, and six colours with one meaning each. Draft ADR 0020 took amber and red from the terminal's 16 colours, a fixed teal from the logo, and, by draft ADR 0050, a grey of the 256-colour palette chosen by the terminal's background. Backgrounds for the parts need more: several surfaces that differ from each other and from the code beside them, with known contrast for every text on every surface. Where do the colours come from? The issue left this open, and the owner answered it on 2026-12-26 after seeing the draft in eight schemes.

## Decision drivers

- The owner's decision on #125, 2026-12-26: "an established colour scheme instead of colours of our own or the terminal's"; Moonfly for dark terminals, GitHub Light as its light partner.
- Text keeps at least 4.5:1 with its background on dark and light terminals, measured in tests (issue #125, acceptance criteria).
- It works with 256 colours, with `NO_COLOR` and on tmux 3.2a (issue #125, acceptance criteria; draft ADR 0025).
- The agent's own colours and the inside of Neovim are not changed (issue #125).
- More schemes and a way to choose one come with #82; this one only has to allow it (owner, 2026-12-26).
- No number someone has to pick (ADR 0001).

## Considered options

1. Established schemes that aphelion brings along: Moonfly on dark terminals and GitHub Light on light ones.
2. The terminal's own 16 colours, with surfaces mixed from them (the draft "Colourful" of `13-window-drafts`).
3. Colours of aphelion's own, as the teal of draft ADR 0020.
4. Another pair of the schemes the owner saw: Carbonfox, Catppuccin Mocha, Tokyo Night or Gruvbox for dark; Flexoki Light or Dayfox for light.

## Decision outcome

Chosen option: 1, because the owner chose it (comment on #125, 2026-12-26).

### The schemes

A scheme is one table: surfaces, kinds of text, six meanings, its source and its licence. Each colour keeps the name it has in its own project. The values come from the draft `15-colour-schemes`, `src/internal/tui/schemes.json`, which the owner saw in pictures.

| Role | Moonfly | GitHub Light |
|---|---|---|
| Surface: the agent's pane, a question's field | `#080808` black | `#FFFFFF` white |
| Surface: the details | `#121212` grey7 | `#F6F8FA` neutral.1 |
| Surface: the list | `#212121` grey13 | `#E6EAEF` neutral.3 |
| Surface: bars (title bars, bottom line) | `#2E2E2E` grey18 | `#D1D9E0` neutral.6 |
| Surface: the chip of a title without focus | `#444444` grey27 | `#F6F8FA` neutral.1 |
| Surface: the title bar with the focus | `#4D5D8D` bay | `#80CCFF` blue.2 |
| Surface: the selected row with focus | `#4D5D8D` bay | `#DDF4FF` blue.0 (the draft: `#B6E3FF` blue.1; see OD 6) |
| Surface: the selected row without focus | `#323437` grey0 | `#F6F8FA` neutral.1 (the draft: `#D1D9E0` neutral.6; see OD 6) |
| Surface: a question | `#323437` grey0 | `#DDF4FF` blue.0 |
| Text: normal | `#C6C6C6` white | `#25292E` neutral.12 |
| Text: strong | `#E4E4E4` grey89 | `#1F2328` black |
| Text: soft | `#B2B2B2` grey70 | `#454C54` neutral.10 |
| Text: quiet | `#9E9E9E` grey62 | `#59636E` neutral.9 |
| Text: on a badge or chip | `#1C1C1C` grey11 | `#FFFFFF` white |
| Waits for you | `#E3C78A` yellow | `#7D4E00` yellow.6 |
| Badge of waiting | `#E3C78A` yellow | `#EAC54F` yellow.2 |
| Works | `#8CC85F` green | `#116329` green.6 |
| Busy with something else | `#CF87E8` violet | `#6639BA` purple.6 |
| Where the keys go, and the keys | `#80A0FF` blue | `#0550AE` blue.6 |
| Where the work is | `#79DAC8` turquoise | `#106E75` display.teal.6 |
| Goes wrong or gets lost | `#FF5D5D` red | `#A40E26` red.6 |

- Moonfly: github.com/bluz71/vim-moonfly-colors, commit 2b11ac6 of 2026-12-19, MIT, "Copyright (c) 2017-present vim-moonfly-colors authors".
- GitHub Light: github.com/primer/primitives, 11.10.1, commit 4f2d11b, MIT, "Copyright (c) 2018 GitHub Inc.".
- Both licences ask that the copyright notice and the permission notice go with copies of substantial portions. The repository keeps both notices beside the tables, the Go file with the tables names them, and `docs/tui.md` names both projects and their licences.

### Choosing the scheme

- The terminal's background decides: dark gives Moonfly, light gives GitHub Light, by the rule the list uses today (`IsDark` of the terminal's answer, draft ADR 0020).
- The list learns the background as draft ADR 0050 says: it asks the terminal through tmux, asks again when a terminal attaches or detaches, and when tmux 3.6 reports that it learned the colours, and on a key press while the background is missing. Two terminals that show the window at once get one scheme, by the background tmux reports for the first.
- **Background not known** (no answer yet, and always with tmux 3.2a to 3.3a): the whole window is drawn in Moonfly, as the background counted as dark before (draft ADR 0020), the agent's pane too (owner, OD 2 of change 125's design.md, 2026-12-26). For this one case, that replaces the rule that a dark scheme is never put behind an agent on a light terminal. `docs/tui.md` says that an agent with a light theme of its own can be hard to read there, and that tmux 3.4 or newer, which reports the background, solves it.

### The agent's pane

While a scheme is drawn, tmux gives the agent's pane the scheme's pane surface as background and its normal text as default text colour, so that the window matches and text without a colour of its own stays readable (owner, 2026-12-26). Where the background is known, that is the scheme that fits it; while it is not known, Moonfly. The agent's own colours pass unchanged. Neovim gets nothing: it draws its whole pane itself.

### Colour depth

- **24-bit colour:** each colour reaches the terminal as written.
- **256 colours:** the list and tmux send each colour as 24-bit colour, and tmux rounds it to the nearest of the 256-colour palette by its own rule (`colour_find_rgb`), whether aphelion's tmux or the user's own does so. That rule is known, so the contrast after rounding is computed and tested for every pair. Moonfly keeps at least 4.76:1 for text and 3.43:1 for icons after rounding. With the draft's selection surfaces of GitHub Light, its yellow falls to 3.81:1 and 4.10:1 after rounding, and its magenta and blue would too (computed 2026-12-26 from the pairs the draft drew, `pictures/<scheme>/contrast.tsv`, and for the other meanings). The lighter surfaces in the table keep every colour of GitHub Light at 5.25:1 or more, exactly and after rounding. The owner chose them (OD 6 of change 125's design.md, 2026-12-26).
- **Fewer than 256 colours** (tmux reports no feature `256` for a terminal that shows the window, as draft ADR 0050 detects): no colour at all, as with `NO_COLOR`, because the contrast of a terminal's own 16 colours cannot be known. The owner chose this (OD 3 of change 125's design.md, 2026-12-26).
- **`NO_COLOR`:** no colour and no background; icons, words and bold stay, and tmux's lines stand between the areas.

### What this changes in other records

- Draft ADR 0020: the colour roles (teal, amber, quiet grey, red, the terminal's normal colour) give way to the scheme and the meanings of draft ADR 0053. Its layout and text rules stay, as far as ADR 0053 does not change them.
- Draft ADR 0050: the grey of the 256-colour palette is no longer drawn where a scheme is drawn, which is everywhere aphelion draws while there are 256 colours or more. How the list learns the terminal's colours and its colour depth, and when it asks again, stays and is used to choose the scheme.
- Draft ADR 0024: the teal line of the focus gives way to draft ADR 0053.

### Consequences

- Good, because every colour on every surface is known beforehand, so contrast is tested, not hoped for.
- Good, because the whole window, the agent's pane included, matches, and the parts can have surfaces.
- Good, because two established projects chose colours that work together; aphelion picks none of its own.
- Bad, because the window no longer follows the user's terminal theme; on a terminal with another dark theme, the window is Moonfly beside a Neovim in the user's colours.
- Bad, because with tmux 3.2a to 3.3a, and with a newer tmux until it has the answer, a light terminal gets Moonfly everywhere, behind the agent too; an agent with a light theme of its own can be hard to read there. A newer tmux solves it.
- Bad, because a terminal with 16 colours gets no colour at all.
- Bad, because two notices of other projects must be kept.

### Confirmation

- A test reads both tables and checks every field and that the repository holds each project's notice (window-look requirement "A scheme is a table with its source and licence").
- A test draws every situation of the drafts in both schemes, records every pair of text or icon colour and surface, and checks 4.5:1 for text and 3:1 for icons, exactly and after tmux's rounding to 256 colours (window-look requirement "Text and icons can be read on their surface").
- The tests of draft ADR 0050 with a real tmux are kept and check the scheme in place of the grey, with tmux 3.2a and 3.6.
- The owner saw the pictures of the finished program before the pull request of #125 was merged (2026-12-27).

## Pros and cons of the options

### Established schemes (chosen)

- Good, because the owner chose them after pictures, and because each colour's contrast is known.
- Bad, because the user's theme no longer decides the window's colours.

### The terminal's own colours

- Good, because the window follows the user's theme.
- Bad, because nobody knows those colours beforehand: the draft had to shift colours until they reached 4.5:1 and mix surfaces from them, and it looked dirty on some themes (critique, "Where my wishes pull against each other"; owner, 2026-12-26).

### Colours of aphelion's own

- Bad, because each would be a choice nobody can justify (ADR 0001), and the owner decided against it.

### Another pair

- Each was shown in pictures (`~/DEV/aphelion-poc/15-colour-schemes/schemes.html`). The owner chose Moonfly and GitHub Light; #82 can add others as tables.

## More information

- Issue #125 and the owner's comments of 2026-12-26, among them the answers to OD 2, OD 3 and OD 6.
- Draft: `~/DEV/aphelion-poc/15-colour-schemes/` (README, `schemes.html`, `pictures/moonfly/`, `pictures/github-light/`, `src/internal/tui/schemes.json`), read 2026-12-26.
- tmux `colour.c`, `colour_find_rgb` (the rounding to 256 colours), as read for draft ADR 0050.
- WCAG 2.2, success criteria 1.4.3 (4.5:1 for text) and 1.4.11 (3:1 for graphical objects).
- Change 125's design.md: D 1, D 6, OD 2, OD 3 and OD 6.
