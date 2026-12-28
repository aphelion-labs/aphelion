# Design: key help by place, ctrl-l gives way in Neovim, alt-g keeps the full screen (#138)

## Context

See proposal.md, "Why". Today:

- The key help is drawn by the list in its own pane (`helpLines` in `internal/tui/view.go`): one column of the keys the list answers to on that screen (`m.active()`), then a short list of marks. Beside code the list's pane is a third of the window (draft ADR 0024), so the help's texts are cut. While it is shown every key of the list still works; `q` quits, `?` hides it, `alt-n` and `a` close it.
- `ctrl-h` and `ctrl-l` are mapped in Neovim's normal mode by `editor.lua` once `VimEnter` has run, after the user's configuration. At the edge, `ctrl-h` runs the tmux command `select-pane -t` to the list and `ctrl-l` does nothing (`Edge` is empty). The mapping replaces the user's own and Neovim's default mapping of `<C-l>`, which since Neovim 0.6 is `<Cmd>nohlsearch|diffupdate|normal! <C-L><CR>`.
- `alt-g` is a binding of aphelion's tmux server (`KeySwitch` in `internal/window/keys.go`): `select-pane -t` to the code or the agent. `select-pane` without `-Z` ends full screen (`docs/tmux-and-neovim.md`, row "`select-pane -t`").
- A question sets the key line through the list's pane option `optKeysAsked` (`internal/window/window.go`).

The owner's decisions are in the comment of 2026-12-28 on #112 and in issue #138; this design adds only what they leave open. Each decision is recorded in draft ADR 0058.

## Goals / Non-Goals

**Goals:**

- The three results of the key review that #138 names, as the delta specs say.
- The help, its test of completeness and the keyboard map all come from the one table of keys (ADR 0043), as the key line does.

**Non-Goals:**

- The other results of #112 (`shift-enter` #137, `alt-z` #81, the planned list keys #60, #62, #80): draft ADR 0058 records them; their tickets build them.
- Which keys the key line names when not all fit. The owner decided it on 2026-12-28 (comment on #138): as many keys as fit, the most important first; draft ADR 0058 records it, and the first ticket that adds a key to the list builds it (#80).
- Users changing keys (#82).

## Decisions

### D 1. The help fills the window by zooming the list's pane

When `?` opens the help, the list zooms its own pane (`resize-pane -Z -t` the list's pane) unless the list already fills the window, and remembers which it was. `esc`, `q` and `?` unzoom it again only when the help zoomed it. The panes beside the list keep their sizes while they are hidden, so neither Neovim nor the agent is resized or redrawn. tmux keeps the key line (the status line) in full screen.

Whatever else ends the zoom closes the help: the list hears it as a smaller size of its pane (`tea.WindowSizeMsg`). That covers every way the focus can leave the list while the help is shown, because each of them ends the zoom: `ctrl-l`, `alt-g` from the list and tmux's own pane keys run `select-pane` without `-Z`, `alt-n` brings back the whole window (`Whole`), `alt-s` unzooms, and the hidden panes cannot be clicked. A loss of focus alone does not close it, because tmux also reports one when the terminal itself loses focus (`focus-events`), and switching to another program should not close the help.

Considered and rejected:

- A tmux popup (`display-popup`, tmux 3.2): a second program would have to draw the help and read its keys, the list's title bar and colours would have to be repeated there, and the popup's border takes cells.
- A tmux window of its own for the help: the code's and agent's title bars and the key line are per window, so the help's line and the way back need state of their own.
- Widening the list's pane: Neovim and the agent are resized and redraw, the agent's text reflows, and the old widths must be put back.

### D 2. While the help is shown it takes the list's keys, like a question

`esc`, `q` and `?` close it; `ctrl-l` closes it and moves (the existing requirement "ctrl-l moves from the list to the code" says it works from the help); `ctrl+c` quits as in the list, because the issue takes only `q`'s quitting away; every other list key does nothing. tmux's `alt` keys work as everywhere and close the help through D 1.

Considered and rejected: every list key keeps working except `q`, as today. `j` and `k` would move a selection that the help hides, and `enter` and `a` would open code or a question under the help and end its full screen, against "nothing else happens" in the issue's acceptance criteria.

### D 3. The key line names only the help's keys: `esc q ? close`

As a question does (draft ADR 0054): the list sets `optKeysAsked` to one item, keys `esc q ?` and word `close`, while the help is shown, and clears it when the help closes. The word is the picture's (`? close` in `moonfly/07-key-help.png`); the keys stand in the order the issue names them.

Considered and rejected:

- The list's own line: it names `q quit` and `? keys`, which no longer do that in the help (draft ADR 0054: only keys that do something there).
- The list's line with `esc q ? close` in front: after D 2 it would name `enter` and `a`, which do nothing in the help.

### D 4. The layout of the help

- **The rule is the first line**, as the issue words it. The groups alone would show the rule, but say it nowhere, and ADR 0044 asks for "one rule that can be said in a sentence". At 80 columns it takes two lines, and the help with its empty rows then fills exactly the 22 rows of 80x24.
- **The groups come from the table of keys**: a key whose first name starts with `alt-` is in `Everywhere`, which is the rule itself; a key the list reads (`Tea`) is in `In the list`; a key Neovim maps (`Vim`) is in `In your code (normal mode)`. `ctrl-l` is in both of the last two. A key that fits no group fails the test of completeness.
- **Each key gets a help text for each place**, as it has a key-line text for each kind of pane (`Does`), so `ctrl-l`'s two texts come from the table and the keyboard map can show them.
- **The key column is as wide as the widest key names and the gap the help uses today** (`colGap`), and the states' column as wide as the widest state with its icon; no width is chosen (ADR 0001). The states stand beside the keys where both columns fit with no text wrapped; otherwise below.
- **What goes first when rows are short**: the empty rows, where that makes the states fit, then the states, whole, then the rule, and never a key (owner's comment on #138, 2026-12-28: #80, #81, #60 and #62 add keys, and a key matters more than the sentence). Considered and rejected: cutting states one by one from the bottom, because a part of the list of states reads as if it were all of them.
- Narrower than 80 columns, texts wrap and are never cut (requirement "Rows fit the terminal" has no smallest size).

### D 5. ctrl-l in the rightmost split runs what was there before aphelion

When `editor.lua` maps `<C-l>` after `VimEnter`, it first reads the normal-mode mapping it replaces from `vim.api.nvim_get_keymap("n")`: the user's own or Neovim's default mapping. Not `vim.fn.maparg("<C-l>", "n", false, true)`, because Neovim 0.7.0's `maparg` gives a Lua callback as a number that cannot be called, and `nvim_get_keymap` gives it as a function on 0.7.0 and 0.11.6 (tried in task 3.3); it lists only global mappings, which is what aphelion's global mapping replaces. In the rightmost split it runs that mapping: its Lua callback if it has one, else its right-hand side through `nvim_feedkeys` after `nvim_replace_termcodes`, remapped or not as the mapping says, evaluated first if it is an `<expr>` mapping. Without any mapping it runs `normal! <C-L>`. `ctrl-h` does not change: at its edge aphelion needs it to go to the list. A buffer-local mapping of the user's already wins over aphelion's global one in that buffer, as today.

Considered and rejected:

- Mapping `<C-l>` only while a split is on the right, with autocommands on `WinNew`, `WinClosed` and `WinEnter`: more events to follow, and a window opened by a plugin without those events would leave the wrong mapping.
- Always running Neovim's default at the edge: the acceptance criteria ask for the user's own mapping where aphelion does not need the key.

### D 6. alt-g keeps the zoom with `select-pane -Z`

Between the code and the agent (`toCodeOrAgent`), `alt-g` runs `select-pane -Z -t`, which moves the full screen to the pane it selects (tmux 3.1 and later; `docs/tmux-and-neovim.md` says `cmd-select-pane.c` unzooms "from 3.1 ... unless `-Z` is given"). From the list (`toLoneAgent`, and `toCodeOrAgent` when the list has the focus) it stays `select-pane -t`, which ends the full screen as the owner's decision says. tmux keeps the panes' sizes under the zoom, and the `window-layout-changed` hook sets the list's width again when the zoom ends, as for `alt-s` today. 3.1 is older than tmux 3.2a, so the oldest versions do not change.

Considered and rejected: `resize-pane -Z` after `select-pane`: two commands, and the window is drawn unzoomed in between.

## Risks / Trade-offs

- [The help's zoom fires `window-layout-changed`, which sets the list's width] → the scenario "Back as before" checks the widths and heights after the help with tmux 3.2a and 3.6.
- [A mapping replayed through `nvim_feedkeys` differs from the original, for example one with `<SID>` or `<silent>`] → `nvim_get_keymap`'s dictionaries give the right-hand side with `<SNR>` already put in and the flags; the tests cover a Lua callback, a remapped and a non-remapped mapping, and Neovim's default. A mapping a plugin makes later still replaces aphelion's, as today.
- [Neovim 0.7.0 may not give a mapping's Lua callback] → tried with Neovim 0.7.0 (task 3.3): its `maparg` gives the callback as a number that cannot be called, its `nvim_get_keymap` as a function, so the build reads the mapping with `nvim_get_keymap`. Had neither given it, the build would have stopped and asked the owner, because raising the oldest Neovim is ADR 0025's to change.
- [A way out of the list that keeps the zoom would leave the help shown in another pane's place] → none is known (D 1); the tests press each key of the window in the help and check that the help is either still shown over the whole window or closed.
- [`q` in the help no longer quits, and muscle memory may press it twice] → the second `q` quits from the list, as asked.

## Migration Plan

None. Nothing is stored; the keys change with the binary.

## Open Questions

None. The owner approved D 1 to D 6 as proposed on 2026-12-28 (comment on #138), with two corrections folded in above: the key line is decided, and the rule leaves before any key when rows are short.
