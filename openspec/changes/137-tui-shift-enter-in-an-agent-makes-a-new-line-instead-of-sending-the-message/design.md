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

- Both versions pass the two keys on to a pane that asked, in different forms: tmux 3.2 to 3.4 send only the CSI u form (`CHANGES` "FROM 3.1c TO 3.2": "only the latter is output"), and 3.5 and later send the xterm form by default (`extended-keys-format`, `CHANGES` "FROM 3.4 TO 3.5"). An agent must read both forms. Claude Code with each is tried with a real Claude Code before the merge (definition of done of #137).
- **tmux 3.2a drops `shift-enter` and `ctrl-enter` for a pane that did not ask**, where 3.6 sends `enter`. In the list, `shift-enter` would then do nothing. This is open decision 2.
- With 3.6, `ctrl-j` reached a pane that asked as `ESC[27;5;106~`. The outer tmux here was the "terminal", and a real xterm in mode 1 sends `ctrl-j` as `\n`. The implementation checks this with a terminal that behaves like xterm.
- tmux 3.3a, 3.4 and 3.5 were not tried. `CHANGES` names a rework of extended keys in 3.5 ("tmux to always request mode 2 from parent terminal") and fixes in 3.5a ("Fix so that keys with Shift are represented correctly with extended keys", "Do not translate BSpace as Unicode with extended keys").

Which terminals tmux takes to have extended keys without a setting: tmux's built-in list gives `extkeys` to mintty, iTerm2 and XTerm in 3.2a and 3.6, and to foot in 3.6 (`tty-features.c`). It does not give it to `tmux`, which is how the user's own tmux introduces itself. So inside the user's tmux, aphelion's tmux does not ask for the long form unless it is told that its terminal has it. This is open decision 1.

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
- **D3. Which terminals aphelion's tmux takes to have extended keys: open decision 1.** Options: (a) only those tmux knows by itself, which fails inside the user's tmux even when that tmux is set up; (b) every terminal, `terminal-features '*:extkeys'`, so that tmux asks every terminal with `CSI > 4 ; 1 m` (mode 2 from 3.5 on), a control sequence that a terminal without the mode is expected to ignore (not tried); (c) those tmux knows, plus the user's tmux (a pattern for `TERM` `tmux*` and `screen*`). This run tried (b) only. Recommendation: (b), because it covers the user's tmux and every terminal that has the mode but that tmux does not know. Its risk is a terminal that misreads the request, which the implementation checks with the terminals the documentation names.
- **D4. A tmux that drops the two keys for a program that did not ask: open decision 2.** Options: (a) turn extended keys on only from the first tmux version that sends them as `enter` to such a program, which the implementation finds by trying 3.3a, 3.4 and 3.5, and which the window decides from the version that the check of `aphelion tui` already reads (ADR 0025); with older tmux, `shift-enter` stays `enter` everywhere, as today; (b) turn them on everywhere and accept that with such a tmux `shift-enter` does nothing in the list; (c) raise the oldest tmux to that version. Recommendation: (a), because it is the only option that keeps both acceptance criteria of #137 with the oldest tmux and turns away no user. (b) breaks the second acceptance criterion, (c) changes ADR 0025's rule that the oldest version comes from the features used.

## Risks / Trade-offs

- [An agent reads one form and not the other] → tmux 3.2 to 3.4 send CSI u and 3.5 on the xterm form; the owner's session tries a real Claude Code before the merge, and the documentation names a form that does not work if one is found.
- [Neovim gets keys in their long form, because it asks for them itself] → The scenario "Neovim's keys" and the tests with the oldest and newest tmux; a user's mapping of `ctrl-i` or `tab` is tried by hand, because Neovim tells them apart only when keys arrive in their long form.
- [A terminal misreads `CSI > 4 ; m`] → Only under D3 (b); the terminals the documentation names are tried, and those not tried are listed as not checked.
- [aphelion's `alt` keys arrive in their long form] → From 3.5 on, tmux asks the terminal for mode 2, in which a terminal may send `alt-w` as `ESC[27;3;119~`. tmux reads it as `M-w` and its bindings match it; the scenario "aphelion's keys in an agent that asked" checks it.

## Migration Plan

None. The settings are given each time the window's tmux server starts; a running window keeps its old settings until it is quit and started again.
