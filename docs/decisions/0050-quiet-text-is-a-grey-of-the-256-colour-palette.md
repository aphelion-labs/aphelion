---
title: "Quiet text is a grey of the 256-colour palette, chosen by the terminal's background and sent as that palette colour"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, fix run and rework for issue #123, 2026-12-26; review of pull request #124
---

# 0050 Quiet text is a grey of the 256-colour palette, chosen by the terminal's background and sent as that palette colour

> Amended by ADR 0051 (2026-12-26, issue #125). What is marked "replaced" below is no longer a rule. The grey of the 256-colour palette is no longer drawn: quiet text is the quiet text of the scheme, Moonfly or GitHub Light, and every colour is sent as 24-bit colour, which tmux rounds where a terminal has 256 colours, with the contrast after rounding tested. With fewer than 256 colours the window draws no colour at all, instead of quiet text in the normal text colour. How the list learns the terminal's background and colour depth, and when it asks again, stays, and now chooses the scheme; it no longer asks for the text colour.

## Context and problem statement

Since issue #84 the grey for quiet text was a mix of the terminal's text colour and its background, computed to one of 16 million colours, and drawn only where the list found 24-bit colour; with 256 colours quiet text was normal text. In aphelion's window the list runs in aphelion's own tmux server (draft ADR 0023), where it always finds 256 colours, so the grey never appeared there, nor in tmux's key line, titles and borders (issue #123).

The first way tried, in pull request #124, asked aphelion's tmux whether each terminal has 24-bit colour. The review found that nobody can know this inside the user's own tmux, which is how the owner works. That tmux says "24-bit colour" whatever its terminal has: 3.6 sets `COLORTERM=truecolor` in every pane, and aphelion's tmux takes any tmux for a terminal with `RGB`. When its terminal has only 256 colours it rounds each 24-bit colour to the nearest of them, which can fall below the contrast of 4.5:1 that the grey promises. How can quiet text be grey with a known contrast, whatever stands between aphelion and the screen?

## Decision drivers

- The grey keeps at least 4.5:1 with the background and is never louder than the text (owner, issue #84).
- It is right in a terminal, in aphelion's tmux, and in aphelion's tmux inside the user's own.
- It is right again when the window is closed and opened in another terminal (issue #123).
- What the terminal can do is not found out from a list of names (issue #123).
- Terminals with 16 colours, and `NO_COLOR`, stay as they are.
- It works with the oldest tmux aphelion accepts, 3.2a (draft ADR 0025).

## Considered options

1. One of the 24 greys of the 256-colour palette, sent as that palette colour.
2. The computed grey as 24-bit colour, where tmux says that every terminal has 24-bit colour (the first version of pull request #124).
3. The computed grey as 24-bit colour everywhere, rounded by whoever has to.
4. No grey inside a tmux.
5. The faint attribute, or the theme's bright black.

## Decision outcome

Chosen option: 1, because a palette colour passes every tmux as it is, so nobody has to know whether the terminal has 24-bit colour, and its value, and so its contrast, is known beforehand.

- **The grey.** (Replaced by ADR 0051.) Of the palette's colours 232 to 255, `#080808` to `#EEEEEE` in steps of 10, quiet text gets the one with the least contrast with the terminal's background that is at least 4.5:1 and less than the text colour's. When none qualifies, or the terminal has not reported both colours, quiet text is normal text. It is sent as `38;5;n`, and to tmux for its own lines as `colourn`.
- **Fewer than 256 colours.** In the window the list's own terminal is tmux, which always has 256 colours, and for a terminal with fewer tmux turns a grey into the theme's bright black or into black, which can be the background (`colour_256to16`, `tty_check_fg`). So `aphelion tui` gives its tmux client `-2` when the environment of its terminal says 256 colours or more, as `colorprofile` reads it, and the list asks tmux with `client_termfeatures` whether every terminal that shows the window has the feature `256`. Without it no colour is drawn, in the list and in tmux's lines (ADR 0051; before, only quiet text was normal text).
- **Another terminal.** tmux's hooks `client-attached` and `client-detached` tell the list that a terminal came or left. It then forgets what was reported, asks again, and draws by the new answer; until then the background counts as dark (draft ADR 0020).
- **An answer that comes late.** tmux answers the list for the terminal, from what the terminal answered when it was attached; asked before that, as over a slow connection, it says nothing. No waiting time settles this, but two events do:
  - From 3.6 on, tmux reports to a pane that asked for it (mode 2031) that it has learned the background, which the terminal sends after its text colour. The list asks for this report and asks for both colours again on it. The report also comes when the user's own tmux moves to a terminal with a different background while aphelion runs in it.
  - A key press in the list, while a colour is missing, asks again. The terminal sent its answers before any key pressed on the screen tmux drew after asking, and tmux reads both in that order, so it knows the colours by then.

(Replaced by ADR 0051.) The teal stays as it was: `#26CEB4` or `#167969` in a terminal's own list, and in the window the nearest of 256 colours, as the list's profile there says.

### Is the ramp the same everywhere?

By default, in all terminals checked. A theme does not change it unless its author or the user does so explicitly. Sources read 2026-12-26:

| Terminal | The ramp in its source | What changes it |
|---|---|---|
| xterm | `256colres.pl`: 8 + 10n | the resources `color232` to `color255` |
| VTE (GNOME terminals, Ptyxis) | `vte.cc`: 8 + 10n | no setting; its palettes hold 16 colours |
| kitty | `colors.c`: 8 + 10n | `color232` to `color255`; `palette_generate`, from 0.47.0, `fixed` by default |
| Alacritty | `display/color.rs`: 10n + 8 | `indexed_colors` |
| WezTerm | `term/src/color.rs`: a table with the same values | `colors.indexed` |
| Ghostty | `terminal/color.zig`: 10n + 8 | `palette = N=...`; `palette-generate`, from 1.3.0, off by default |
| iTerm2 | `NSColor+iTerm.m`: 10n + 8 | no setting for these colours found in that file |
| Windows Terminal | `colorTable.cpp`: 10n + 8 | no setting; its schemes hold 16 colours |

Any program can also change a palette colour with OSC 4. tmux holds the same table (`colour_256toRGB`, the same in 3.2a, 3.4 and 3.6) and passes a palette colour on to a terminal with 256 colours as it is (`tty_check_fg`), unless its own user changed it with `pane-colours`. None of the 497 themes of kovidgoyal/kitty-themes, and none of the 1,329 that mbadolato/iTerm2-Color-Schemes has for Ghostty and kitty, sets one of the colours 232 to 255.

### How far is it from the computed grey?

Contrast with the background, on common themes from mbadolato/iTerm2-Color-Schemes:

| Theme | Text | Computed grey | Grey of the palette |
|---|---|---|---|
| Catppuccin Latte | 7.06 | `#696C82` 4.57 | 242 `#6C6C6C` 4.64 |
| Catppuccin Mocha | 11.34 | `#81869E` 4.56 | 245 `#8A8A8A` 4.75 |
| Dracula | 13.36 | `#909194` 4.52 | 246 `#949494` 4.69 |
| GitHub Light Default | 15.80 | `#74767A` 4.55 | 243 `#767676` 4.54 |
| Gruvbox Dark | 10.75 | `#978E77` 4.53 | 246 `#949494` 4.86 |
| Gruvbox Light | 10.22 | `#736D60` 4.53 | 242 `#6C6C6C` 4.63 |
| Nord | 9.25 | `#969CA7` 4.53 | 247 `#9E9E9E` 4.66 |
| TokyoNight | 10.59 | `#7C82A0` 4.52 | 245 `#8A8A8A` 4.95 |
| Solarized Dark (iTerm2) | 4.75 | `#7F9193` 4.56 | none, normal text |
| Solarized Light (iTerm2) | 4.13 | none, normal text | none, normal text |

The grey is as quiet as before, at most 5.23:1 over all 1,329 themes, but it is neutral: it loses the tint of the theme. On 6 of the 1,329 themes the computed grey existed and the palette has none: X Oslo, Everforest Light Med, iTerm2 Solarized Dark, Ujima Workshop, Inside the Cabins and De Amaral — Pirámide D. Their text itself has only 4.57 to 5.04:1. On 32 more there was no grey before either.

### Consequences

- Good, because the grey appears in the window, with the same colour and the contrast chosen, in a terminal with 24-bit colour, in one with 256 colours, and inside the user's own tmux.
- Good, because it needs no knowledge about 24-bit colour, and terminals with 256 colours get the grey too.
- Good, because issue #125 can build on it: the palette's colours 16 to 255 all have values fixed by the same convention and pass every tmux in the same way, so backgrounds and text colours taken from them have a contrast that can be computed and tested. The list knows the terminal's background and text colour, whether there are 256 colours, and when to ask again. Which colours that look uses is decided there.
- Bad, because the grey is neutral on a theme whose text and background are tinted, and 6 themes lose it.
- Bad, because in a terminal whose user changed the greys, or lets it make them from the theme (`palette-generate` in Ghostty, `palette_generate` in kitty, both off by default), the contrast is not the one chosen: computed with their formula between 2.1 and 5.4:1 on the themes above, lowest on light ones. aphelion does not notice. From tmux 3.6 on it could ask for the real colour with OSC 4; that is not built.
- Bad, because in the user's own tmux on a terminal with 16 colours, that tmux says 256 and turns the grey into the theme's bright black. The user's tmux is never asked, so aphelion cannot know.
- Bad, because with tmux 3.4 to 3.5a over a slow connection quiet text is normal text until the first key press in the list, and a background that changes while the window stays open is not noticed before the window is opened again; from 3.7 on tmux reports a change only between dark and light.
- Bad, because two terminals that show the window at once get one grey, by the colours of the first (`window_pane_get_fg` and `window_get_bg_client` of tmux).
- tmux 3.2a to 3.3a do not tell a pane the colours of its terminal (draft ADR 0025), so with them quiet text stays normal text in every terminal. Asking the terminal before the window opens would mean to wait for an answer that may not come; the owner decided against it (issue #123, 2026-12-26).

### Confirmation

- (Replaced by the contrast tests of ADR 0051.) A test compared the grey on 16 common themes with values worked out by another program, and measured its contrast.
- Tests with a real tmux open the window in stand-in terminals, one after another: 256 colours, 24-bit colour and fewer than 256, dark and light; inside a tmux that stands for the user's own, on a terminal with 256 and with 24-bit colour, also when that tmux moves to another terminal; and with the terminal's answer held back (`cmd/aphelion/colour_test.go`). They ran with tmux 3.2a, 3.3a, 3.4, 3.5, 3.6 and 3.8a on 2026-12-26.
- `TestPaletteOfEachTerminal` checks what tmux says of the terminals (`internal/window/colour_test.go`), and `TestNoColour` that `NO_COLOR` holds although the terminal reports its colours.

## Pros and cons of the options

### A grey of the palette

- Good, because it is a colour that every terminal with 256 colours or more can show exactly, and no tmux rounds.
- Bad, because there are only 24, without tint.

### The computed grey where tmux says 24-bit colour

- Good, because the grey follows the theme's tint.
- Bad, because inside the user's own tmux the answer says nothing about the terminal, so the contrast is not kept there (review of pull request #124).
- Bad, because it needs the client flag `-T RGB` before tmux 3.6 and a colour profile handed to Bubble Tea.

### The computed grey everywhere

- Good, because it needs no question.
- Bad, because where there are 256 colours it is rounded, and tmux's rounding (`colour_find_rgb`) takes it below 4.5:1 on 5 of the 18 themes measured for issue #84: Gruvbox Dark 4.27, Atom One Light and Solarized Dark 4.35, Solarized Dark Higher Contrast 4.36, Atom One Dark 4.46.

### No grey inside a tmux

- Good, because it is never wrong.
- Bad, because the owner works inside a tmux and would never see the grey.

### Faint, or bright black

- Rejected in draft ADR 0020, "Grey": terminals draw faint in different ways, and themes use bright black for other things.

## More information

- Issues #123, #84 and #125; pull request #124 and its review.
- Requirements "The terminal's background chooses the scheme" and "With fewer than 256 colours the window draws no colour" of the capability `window-look`, which took the place of those on the grey.
- Draft ADRs 0020, 0023, 0024 and 0025.
- Sources read 2026-12-26 on the main branch of each terminal's repository: ThomasDickey/xterm-snapshots, GNOME/vte, kovidgoyal/kitty (also `docs/changelog.rst` and `kitty/options/definition.py`), alacritty/alacritty, wezterm/wezterm, ghostty-org/ghostty (also `src/config/Config.zig`), gnachman/iTerm2, microsoft/terminal.
- tmux at tags 3.2a, 3.4, 3.6, 3.7b and 3.8: `colour.c`, `tty.c`, `tty-features.c`, `tty-keys.c`, `input.c`, `window.c`, `server-client.c`, `environ.c`, `options-table.c`, `tmux.c`, and `CHANGES` (read 2026-12-26).
- charmbracelet/colorprofile v0.4.3, `env.go`; Bubble Tea v2.4.1, `input.go` (read 2026-12-26).
