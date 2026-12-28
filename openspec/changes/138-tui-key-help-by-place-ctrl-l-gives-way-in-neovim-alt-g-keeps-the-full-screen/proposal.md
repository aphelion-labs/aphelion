Issue: #138

## Why

The key review (#112) compared every key of aphelion with what Claude Code, opencode, Neovim, tmux, shells, terminals and desktops do with it, and the owner decided on 2026-12-28 what changes (owner's comment on #112). Three of the results touch the same files and are this change. The key help is one column cut by the list's narrow pane and groups nothing; `ctrl-l` in Neovim's rightmost split does nothing, so aphelion takes away Neovim's own redraw that also clears the search highlighting; and `alt-g` from the code in full screen brings back the whole window, so the user who wanted the code and the agent large has to press `alt-s` again after every switch.

## What Changes

- **The key help (`?`)** is shown over the whole window, also while code and an agent are open, so that no text is cut. It groups the keys by where they work: everywhere (aphelion's `alt` keys), in the list, and in your code (Neovim's normal mode). Above them it says the rule the groups teach: "`alt` with a letter is aphelion's and works everywhere; every other key belongs to the area you are in." It uses the look and the short texts of the picture the owner chose for the new look (`moonfly/07-key-help.png` of #125). What a session does, each state with its icon, stands beside the keys where there is room, below where rows are left, and is left out when even the empty rows have gone. It names every key of the window, `ctrl-h` too, whatever screen it was opened from. Keys that are only planned are not in it.
- **`esc`, `q` and `?` close the help** and nothing else happens. **`q` in the help no longer quits aphelion.** While the help is shown it takes the list's keys, as a question does: `ctrl-l` still closes it and goes to the code, `ctrl+c` still quits, and the window's `alt` keys work as everywhere. The key line names only the help's keys. Anything that ends the full screen or takes the focus out of the list closes the help.
- **`ctrl-l` in Neovim's normal mode** goes to the split on the right if there is one. In the rightmost split it does what it does in that Neovim without aphelion: the user's own mapping of the key, or Neovim's default, which redraws and clears the search highlighting.
- **`alt-g` keeps the full screen:** from the code in full screen it shows the agent in full screen, and back. `alt-w`, `alt-n` and `ctrl-h` to the list end the full screen, as today, and so does `alt-g` from the list. When the full screen ends, the panes have the sizes they had before it.
- Draft ADR 0058 records the result of the key review: these three, the rule, and what #112 decided for later tickets (`shift-enter` #137, `alt-z` #81, `]w` and `[w` dropped, `m` for asking a session).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui`: the keys of the list and of the key help, the key help itself, what `ctrl-l` does in the list while the help is shown, `ctrl-l` in Neovim's rightmost split, `alt-s` and moving the focus in full screen, and the key line while the help is shown.
- `agents`: `alt-g` keeps the full screen between the code and the agent.

## Impact

- Code: `internal/tui` (the help's drawing, its keys, the list's pane over the whole window while the help is shown), `internal/window` (the help texts and groups in `keys.go`, `alt-g`'s tmux command, the help's key line, `editor.lua` for `ctrl-l` in the rightmost split), the window's real-tmux tests in `cmd/aphelion`.
- Specs: `tui` changes six requirements and adds seven; `agents` changes one.
- Decisions: draft ADR 0058, which amends accepted ADR 0022 (`]w` and `[w` dropped; `ctrl-l` at Neovim's last split) and draft ADRs 0024, 0037 and 0054 (the key help and the key line while it is shown). `docs/tmux-and-neovim.md` gets a row for each tmux or Neovim feature the build newly uses (ADR 0025); the design expects none to raise the oldest versions.
- Docs: the keyboard map, `docs/keyboard-map/index.html`, through `make keymap` and in its hand-written rows (CLAUDE.md, rule 13); `docs/tui.md` where it describes the help or these keys.
- Dependencies: none.
