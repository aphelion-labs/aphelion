# Tasks: key help by place, ctrl-l gives way in Neovim, alt-g keeps the full screen (#138)

Acceptance criteria (AC) in the order issue #138 lists them: AC1 the help shows every key of `internal/window/keys.go` in its group, whole at 80x24, also while code and an agent are open; AC2 `esc`, `q` and `?` close the help and nothing else happens; AC3 with one split `ctrl-l` in normal mode clears the search highlighting, with a split on the right it goes there, and a mapping of the user's own is used where aphelion does not need the key; AC4 `alt-g` in full screen shows the other pane in full screen, and the size of the panes is right after the full screen ends; AC5 tested with the oldest and the newest accepted tmux. "D n" is in design.md. The real-tmux tests run with tmux 3.2a (the oldest, ADR 0025) and the newest tmux the window's tests use.

## 1. Before the build

- [x] 1.1 Record the owner's answers to D 1 to D 6 of design.md, and change the delta specs and draft ADR 0058 where an answer differs from the recommendation; verify with `openspec validate 138-tui-key-help-by-place-ctrl-l-gives-way-in-neovim-alt-g-keeps-the-full-screen --strict`
- [x] 1.2 Rebase on main and verify `make check` passes on the rebased branch before any change of this ticket

## 2. The help's groups and texts in the table of keys (D 4)

- [x] 2.1 Give each `Key` in `internal/window/keys.go` a help text for each place where it works, the texts of the tui requirement "The key help lists every active key", and derive its groups from the table (`alt-` keys `Everywhere`, keys the list reads `In the list`, keys Neovim maps `In your code (normal mode)`); verify with a unit test that every key of `Keys` is in at least one group with a text there, that `ctrl-l` is in both `In the list` and `In your code (normal mode)`, and that the test fails for a key with no group or text (AC1; scenario "Every key of the table")
- [x] 2.2 Run `make keymap` and read again the map's words about each changed key; verify the keyboard map's test passes (CLAUDE.md, rule 13)

## 3. ctrl-l in Neovim's rightmost split (D 5)

- [x] 3.1 In `editor.lua`, read the normal-mode mapping of `<C-l>` before aphelion's replaces it, and in the rightmost split run it (Lua callback, or right-hand side through `nvim_feedkeys` with its remap and `<expr>` flags), or `normal! <C-L>` without one; verify with real-Neovim tests that with one split and no mapping of the user's a highlighted search is cleared and the focus stays in the code, that a user's own mapping (a Lua callback, a `noremap` and a remapping one) runs there, and that with a split on the right `ctrl-l` moves to it and the user's mapping does not run (AC3; tui "ctrl-h and ctrl-l in Neovim go through its splits first", "ctrl-l in Neovim's rightmost split works as without aphelion")
- [x] 3.2 Keep `ctrl-h`, insert mode and the key line's code text unchanged; verify the existing scenarios "Neovim's splits first" and "Insert mode" still pass and the code's key line still reads `ctrl-h ctrl-l splits and list (normal mode) · …`
- [x] 3.3 Try task 3.1's tests with Neovim 0.7.0, the oldest Neovim aphelion accepts; verify they pass, or stop, label the issue `status:blocked` and ask the owner if a feature needs a newer Neovim (ADR 0025)

## 4. alt-g keeps the full screen (D 6)

- [x] 4.1 Make `alt-g` between the code and the agent run `select-pane -Z`, and keep `select-pane` without `-Z` from the list; verify with real-tmux tests, on tmux 3.2a and the newest, the agents scenarios "Full screen there and back", "The sizes after full screen" (code 10 lines, agent 11, list as wide as before at 80x24) and "From the list in full screen", and the tui scenario "Switching in full screen" (AC4, AC5)
- [x] 4.2 Keep `alt-w`, `alt-n` and `ctrl-h` to the list ending the full screen; verify the existing scenarios "From full screen" of `alt-w` and `alt-n` and "Leaving full screen by moving" pass on both tmux versions (AC4, AC5)

## 5. The help over the whole window (D 1, D 2, D 3, D 4)

- [x] 5.1 Zoom the list's pane when `?` opens the help, unless the list already fills the window, and put it back as it was when `esc`, `q` or `?` closes it; close the help when anything else ends the zoom; verify with real-tmux tests on tmux 3.2a and the newest the scenarios "Over code and agent at 80x24", "Back as before", "The list was in full screen" and "Leaving with alt-g", and that the code's and agent's programs receive no key while the help is shown (AC1, AC2, AC5; tui "The key help fills the window", "Closing the key help brings back the window as it was")
- [x] 5.2 Make the help take the list's keys: `esc`, `q` and `?` close it, `ctrl-l` closes it and moves, `ctrl+c` quits, other list keys do nothing; verify with unit tests of the model the scenarios "esc closes", "The list's keys do nothing", "alt-n", "ctrl+c quits", "q in the key help" and "From the key help", and that the quit question is not asked after `q` in the help (AC2; tui "The key help takes the list's keys", "The window's own keys still work from the key help", "Keys", "ctrl-l moves from the list to the code")
- [x] 5.3 While the help is shown, set the key line to `esc q ? close` as a question's line is set, and clear it when the help closes; verify with a real-tmux test of the scenario "The key help" and that the list's line is back after `esc` (tui "One line shows aphelion's keys")
- [x] 5.4 Draw the help as the requirements say: the rule first, the three groups in order with their headings and texts from task 2.1, every key whole, the states with their icons, words, colours and texts beside or below, the empty rows, then the states, then the rule left out when rows are short and never a key, and the last row ending in `…` when even the keys do not fit; verify with golden files at 180x48, 100x40, 80x30, 80x24, 80x19 and 80x12 in Moonfly, in GitHub Light and with `NO_COLOR`, the scenarios "Help is complete", "Help with an empty list", "Beside the keys", "Below the keys", "Without the empty rows", "At 80x24", "Without the rule" and "A very short terminal", and that no line is wider than the terminal (AC1; tui "The key help lists every active key", "The key help starts with the rule of its groups", "The key help explains what a session does", "The key help tells headings, keys and texts apart", "The states stand beside the keys where there is room", "The key help leaves out empty rows first, then the states, then the rule", "A key help cut by the height ends with a sign")
- [x] 5.5 Remove the help's old marks and the code only they used; verify `make lint` reports nothing unused
- [x] 5.6 Take a picture of the help at 80x24 with code and an agent open, and at 180x48, with the kit of change 125, and put them in the pull request for the owner (AC1)

## 6. Documentation and decisions

- [x] 6.1 Update the keyboard map's hand-written rows: `ctrl-l in Neovim` (Neovim's own in the rightmost split), `alt-g` (keeps the full screen), the help's `esc`, `q` and `?`, `]w` and `[w` as dropped and `m` as planned for asking a session (draft ADR 0058); verify by reading the map in a browser and with the keyboard map's test (CLAUDE.md, rule 13)
- [x] 6.2 Update `docs/tui.md` where it describes the key help, `q`, `ctrl-l` in Neovim and `alt-g`; verify by reading it against the delta specs
- [x] 6.3 Add a row to `docs/tmux-and-neovim.md` for each tmux or Neovim feature the build newly uses (`select-pane -Z`, `resize-pane -Z`, `nvim_get_keymap`, `nvim_feedkeys`, `nvim_replace_termcodes`), with the first version that has it and its source, as that page asks (ADR 0025); verify none is newer than tmux 3.2a or Neovim 0.7.0, or stop and ask the owner, because only then does ADR 0025 need a record that amends it

## 7. Integration

- [x] 7.1 Run the window's real-tmux tests with tmux 3.2a and with the newest tmux the tests use; verify both pass and name the versions in the pull request (AC5)
- [x] 7.2 Run `make check`; verify it passes

## Workflow follow-up

- `/aphelion-sdlc:issue-finish 138` ticks the tasks, archives the change so `openspec/specs/tui` and `openspec/specs/agents` update in this pull request, and marks it ready for review.
