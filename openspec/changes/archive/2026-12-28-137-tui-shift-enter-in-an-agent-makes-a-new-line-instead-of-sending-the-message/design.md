# Design

## Context

aphelion's tmux server starts with the settings of `settings()` in `internal/window/window.go` and reads no configuration file (ADR 0023). It sets neither `extended-keys` nor `terminal-features`, and `extended-keys` is `off` by default. tmux then never asks the terminal for the long form of a key, and a program in a pane gets `shift-enter` and `ctrl-enter` as a carriage return, which is `enter`.

The issue gives what the owner tried with tmux 3.6: with `extended-keys on` and the terminal feature `extkeys`, tmux asks the terminal for the long form once the terminal has introduced itself, and a pane that asked gets `shift-enter` as `ESC[27;2;13~`.

What this proposal run tried on 2026-12-28, with a tmux 3.6 as the terminal (its `extended-keys on`, keys sent with `send-keys`), and inside it the window's tmux, 3.2a or 3.6, with `extended-keys on` and `terminal-features '*:extkeys'`, the program in its pane asking with `CSI > 4 ; 1 m` or not:

| Inner tmux | Pane asked | `shift-enter` | `ctrl-enter` | `enter` | `esc` | `ctrl-j` | `alt-enter` |
|---|---|---|---|---|---|---|---|
| 3.2a | yes | `ESC[13;2u` | `ESC[13;5u` | `\r` | `ESC` | `\n` | `ESC \r` |
| 3.2a | no | nothing | nothing | `\r` | `ESC` | | |
| 3.2a, settings off | yes | `\r` | `\r` | `\r` | | | |
| 3.6 | yes | `ESC[27;2;13~` | `ESC[27;5;13~` | `\r` | `ESC` | `ESC[27;5;106~` | `ESC \r` |
| 3.6 | no | `\r` | `\r` | `\r` | `ESC` | | |
| 3.6, settings off | yes | `\r` | `\r` | `\r` | | | |

An empty cell was not tried. What the table shows:

- Both versions pass the two keys on to a pane that asked, in different forms: tmux 3.2 to 3.4 send only the CSI u form (`CHANGES` "FROM 3.1c TO 3.2": "only the latter is output"), and 3.5 and later send the xterm form by default (`extended-keys-format`, `CHANGES` "FROM 3.4 TO 3.5"). With D4, only 3.5a and later pass the keys on, so an agent gets the xterm form only; it is tried with a real Claude Code before the merge (definition of done of #137).
- **tmux 3.2a drops `shift-enter` and `ctrl-enter` for a pane that did not ask**, where 3.6 sends `enter`. In the list, `shift-enter` would then do nothing. D4 settles it.
- With 3.6, `ctrl-j` reached a pane that asked as `ESC[27;5;106~`. The outer tmux here was the "terminal", and a real xterm in mode 1 sends `ctrl-j` as `\n`. The implementation checks this with a terminal that behaves like xterm.
- tmux 3.3a, 3.4 and 3.5 were not tried by this run. `CHANGES` names a rework of extended keys in 3.5 ("tmux to always request mode 2 from parent terminal") and fixes in 3.5a ("Fix so that keys with Shift are represented correctly with extended keys", "Do not translate BSpace as Unicode with extended keys").

The apply run tried every version from 3.2a to 3.6 on 2026-12-28, with a terminal that sends keys as xterm does in the mode it was asked for; its table is in draft ADR 0059, "What each tmux does". tmux 3.2a, 3.3a and 3.4 drop `shift-enter` and `ctrl-enter` for a pane that did not ask; 3.5 and 3.6 send them as `enter`. But 3.5 sends `shift-backspace` and `alt-backspace` to every program as a character of its own, which 3.5a mended (`CHANGES` "FROM 3.5 TO 3.5a", "Do not translate BSpace as Unicode with extended keys"; tried with 3.5, 3.5a and 3.6 on 2026-12-28). With a terminal like xterm, `ctrl-j` reached a pane that asked as `\n` with every version.

Which terminals tmux takes to have extended keys without a setting: tmux's built-in list gives `extkeys` to mintty, iTerm2 and XTerm in 3.2a and 3.6, and to foot in 3.6 (`tty-features.c`). It does not give it to `tmux`, which is how the user's own tmux introduces itself. So inside the user's tmux, aphelion's tmux does not ask for the long form unless it is told that its terminal has it. D3 settles it.

The list asks for keys in their long form too: Bubble Tea asks every terminal for mode 2 of `modifyOtherKeys`, and Bubble Tea has no option to leave that out. From tmux 3.5a on, the window's tmux would therefore pass `shift-enter` to the list told apart from `enter` (found by the apply run; D5).

## Goals / Non-Goals

**Goals:**

- A program that asked for extended keys gets `shift-enter` and `ctrl-enter` when the terminal sends them (requirement "The window passes on keys in their long form").
- Nothing else changes for any key, in any pane, with the oldest and newest tmux (requirement "Other keys arrive as before").
- The documentation says which terminal needs what.

**Non-Goals:**

- The kitty keyboard protocol (owner, issue #137: tmux 3.6 then no longer reads `esc`).
- Changing a terminal's or the user's tmux settings. aphelion changes no setting of the user's (ADR 0046; requirement "The user's tmux and Neovim configuration stays as it is"); the documentation says what to add.
- Any new key of aphelion's. `internal/window/keys.go` does not change.

## Decisions

The decisions and their options are written out in draft ADR 0059. In short:

- **D1. `extended-keys on`, set with `set-option -s` among the window's settings.** Not `always`, which would send long forms also to a program that did not ask, the list included (`CHANGES` "FROM 3.2 TO 3.2a"). Not `off`, which is the fault. `extended-keys-format` keeps its default, `xterm`, the form the issue names; only tmux 3.5 and later have the option.
- **D2. No kitty keyboard protocol**, as the owner said in the issue.
- **D3. Every terminal is taken to have extended keys, `terminal-features '*:extkeys'`** (owner, issue #137, 2026-12-28, option (b)). The other options were (a) only those tmux knows by itself, which fails inside the user's tmux even when that tmux is set up, and (c) those tmux knows, plus the user's tmux (a pattern for `TERM` `tmux*` and `screen*`). (b) covers the user's tmux and every terminal that has the mode but that tmux does not know. Its risk was a terminal that misreads tmux's request; the owner's rule was to fall back to (c) if one of the common terminals did. xterm, Kitty, Alacritty, rxvt-unicode and st were tried on 2026-12-28 and none did (draft ADR 0059, "What each tmux does"), so (b) stands.
- **D4. Extended keys only from tmux 3.5a on** (owner, issue #137, 2026-12-28, option (a)): only from the first version that handles them correctly. 3.2a, 3.3a and 3.4 drop the two keys for a program that did not ask, and 3.5 spoils `shift-backspace` and `alt-backspace` in every program. The window decides it from the version that the check of `aphelion tui` already reads (ADR 0025; `extendedKeysTmux` in `internal/window/programs.go`). With an older tmux the window's settings stay as they were, and `shift-enter` stays `enter` everywhere, in an agent too. The oldest accepted tmux stays 3.2a. So the requirement "The window passes on keys in their long form" holds from tmux 3.5a on. The other options were (b) turn them on everywhere and accept that with such a tmux `shift-enter` does nothing in the list, which breaks the second acceptance criterion, and (c) raise the oldest tmux to 3.5a, which changes ADR 0025's rule that the oldest version comes from the features used.
- **D5. The list does not ask for the long form.** Bubble Tea asks for it, so from tmux 3.5a on the list would get every key with `ctrl`, `alt` or `shift` in that form, and `shift-enter` would no longer open code. The list's output leaves the request out (`shortKeys` in `internal/tui/model.go`), so that tmux gives it each key as before (requirement "Other keys arrive as before", scenario "shift-enter in the list"). `internal/window/keys.go` does not change.

## Risks / Trade-offs

- [An agent does not read the xterm form] → From tmux 3.5a on, the only versions with which the window passes the keys on, tmux sends the xterm form; the owner's session tries a real Claude Code before the merge, and the documentation names a form that does not work if one is found.
- [Neovim gets keys in their long form, because it asks for them itself] → The scenario "Neovim's keys" and the tests with the oldest and newest tmux; a user's mapping of `ctrl-i` or `tab` was tried by hand, because Neovim tells them apart only when keys arrive in their long form; draft ADR 0059 has the result.
- [A terminal misreads `CSI > 4 ; m`] → xterm, Kitty, Alacritty, rxvt-unicode and st were tried and none did; those not tried are listed as not checked.
- [aphelion's `alt` keys arrive in their long form] → From 3.5a on, the window's tmux asks the terminal for mode 2, in which a terminal may send `alt-w` as `ESC[27;3;119~`. tmux reads it as `M-w` and its bindings match it; the scenario "aphelion's keys in an agent that asked" checks it.

## Migration Plan

None. The settings are given each time the window's tmux server starts; a running window keeps its old settings until it is quit and started again.
