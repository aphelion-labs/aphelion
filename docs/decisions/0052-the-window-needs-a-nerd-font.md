---
title: "The window needs a Nerd Font, as it needs tmux and Neovim"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #125, 2026-12-26
---

# 0052 The window needs a Nerd Font, as it needs tmux and Neovim

## Context and problem statement

The look "Colourful" that the owner chose for the window on 2026-12-26 puts an icon before each session's state, the folder, the branch, the latest action and each area (issue #125). Such icons are in the private use area of Unicode and are drawn only by fonts that carry them, of which the Nerd Fonts are the common set. A program in a terminal cannot find out which font the terminal draws with: no escape sequence reports it, and tmux passes none on. Issue #125 left open how aphelion knows whether to draw icons. Should aphelion guess, ask the user, fall back to plain characters, or require the font?

## Decision drivers

- The owner's decision on #125, 2026-12-26: "aphelion should just assume a nerd font is installed."
- Each state stays an icon and a word, never a colour or an icon alone (draft ADR 0020; issue #125).
- No setting and no number that someone has to pick (ADR 0001).
- aphelion is general purpose (ADR 0033): what it requires is said plainly, where tmux and Neovim are.

## Considered options

1. A Nerd Font is required by the window; there is no version with plain characters.
2. Plain characters by default, icons after a setting or a key.
3. Icons by default, plain characters after a setting or a key (the draft's key `i`).
4. Guess from the environment, such as the terminal's name or installed fonts.

## Decision outcome

Chosen option: 1, because the owner decided it (comment on #125, 2026-12-26).

- The window draws icons of the Nerd Fonts and has no version with plain characters, no guess whether such a font is installed, and no setting and no key for it.
- Because a program cannot find out which font a terminal uses, `aphelion tui` gives no message about it, unlike for tmux and Neovim. `README.md` and `docs/tui.md` name the requirement where they name tmux and Neovim, say what the window looks like without the font (boxes or empty cells in place of the icons, the words unchanged) and link to the fonts.
- Each state keeps its word beside its icon, so the window is still readable without the font.
- Each icon has an advance of one cell both in the fonts' "Mono" variant and in their normal variant, and a space follows it, so a row never shifts and an icon drawn wider overlaps only its own space (owner, OD 7 of change 125's design.md, 2026-12-26). Which icons meet this is checked against the font files (draft ADR 0053, "Confirmation").
- `aphelion daemon` and every command other than `tui` need no Nerd Font.

### Consequences

- Good, because there is one look to draw, test and picture, not two.
- Good, because no guess can be wrong and no setting has to be found.
- Bad, because a user without a Nerd Font sees boxes in place of icons until they install one. The words still carry every meaning.
- Bad, because it adds a third thing the user must install for the window, and the only one aphelion cannot check.
- Bad, because the issue's acceptance criterion "without a Nerd Font" is dropped (owner, 2026-12-26).

### Confirmation

- `README.md` and `docs/tui.md` name the Nerd Font beside tmux and Neovim, with a link and what the window looks like without it; review checks this.
- A test reads every icon the window draws from one table and fails when an icon is missing or has no advance of one cell in the "Mono" or the normal variant of a Nerd Font installed on the machine (design.md of change 125, D 4). Without such a font it is skipped.

## Pros and cons of the options

### A Nerd Font is required (chosen)

- Good, because the owner decided it, and it matches how tmux and Neovim are required.
- Bad, because a missing font shows as boxes and aphelion cannot warn.

### Plain characters by default, icons by a setting

- Good, because it works with any font.
- Bad, because most users would never see the chosen look, and it needs a setting (ADR 0001).

### Icons by default, plain characters by a setting or key

- Good, because a user without the font has a way out.
- Bad, because there are two looks to keep, and the owner decided against a setting and a key.

### Guess from the environment

- Bad, because no source says which font a terminal draws with; a guess from names would be wrong without anyone noticing.

## More information

- Issue #125 and the owner's comments of 2026-12-26 ("Icons" and "Decided by the owner").
- Nerd Fonts: https://www.nerdfonts.com and https://github.com/ryanoasis/nerd-fonts (MIT for the patcher; each font keeps its own licence).
- Draft ADR 0053, the window's look; ADR 0025, the oldest tmux and Neovim.
- The draft that showed both versions: `~/DEV/aphelion-poc/13-window-drafts/`, `./try colourful plain` and picture `pictures/2/12-plain-characters.png` (2026-12-26).
