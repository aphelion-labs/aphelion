# Tasks

## 1. alt-w goes to the list from anywhere

- [x] 1.1 Add `alt-w` to the key table, bound in aphelion's tmux server to `select-pane` on the list's pane. Verify: `TestKeysFromTable` (tmux binds `M-w` and `M-s`) and `TestTUIStartsItsOwnServer` (the server binds exactly those two).
- [x] 1.2 Name `alt-w` in the `?` help in the window and in the key line with the focus in the code, not in the list. Verify: `TestKeyHelp`, `TestKeyLine` in `internal/window` and `TestKeyLine` in `cmd/aphelion`.
- [x] 1.3 Typed in the terminal with a Neovim in front that runs `:lua while true do end`, `alt-w` moves to the list; from the code in full screen it brings back the whole window; in the list it changes nothing, also in full screen; `q`, `y`, "Not ended yet" and a second `y` then quit. Verify: `TestHangingNeovimAltWAndQuit`.

## 2. Neovims end one after another

- [x] 2.1 `End` returns only once the Neovim's process has ended: it reads a connection of its own to the socket until Neovim closes it, and quits with `silent! qa!`. Verify: the experiments of design.md D3 and D4, and `TestQuitRefusedNeovim`.
- [x] 2.2 After `y`, end the Neovims one after another, those that answered first, and name them in that order with `y ends <session> now`. Verify: `TestQuitYesEndsEach` and `TestQuitAnsweredEndFirst`; `TestQuitKeepsEveryHistory` (four Neovims, every history entry kept, no `*.tmp.*` file).
- [x] 2.3 While closing, `y` kills only the Neovim being ended (`Kill`), and the rest end by themselves; when the kill fails, the list quits and closes the window. Verify: `TestQuitYesWhileEnding`, `TestQuitKillFails`, `TestQuitRefusedNeovim`, and in `TestHangingNeovimAltWAndQuit` session-b's Neovim ends by itself with its history before the hanging one.
- [x] 2.4 The quit tests with a Neovim in front that waits or hangs type their keys in the terminal. Verify: `TestQuitAsksAndKeeps`, `TestQuitPromptNeovimEndsByItself` and `TestHangingNeovimAltWAndQuit` use `typeKeys`.

## 3. Documentation

- [x] 3.1 Amend draft ADR 0024, "Keys" and "Quitting", keeping its status `proposed`, and add the new requirements to its Confirmation. Verify: the ADR names `alt-w`, one after another, ended only when the process has, and the second `y` ending only the current one.
- [x] 3.2 `docs/tui.md`: `alt-w` in the keys and key clashes; "Quitting" names "Not ended yet", the second `y` and the order. Verify: by reading.

## 4. Integration

- [ ] 4.1 Run `make check` and `openspec validate 111-fix-tui-a-hanging-neovim-keeps-you-from-the-list-and-quitting-loses-history --strict`. Verify: both exit 0.

## Workflow follow-up

- Archive the change with `openspec archive` inside this pull request (ADR 0004), then run `openspec validate --all --strict`.
