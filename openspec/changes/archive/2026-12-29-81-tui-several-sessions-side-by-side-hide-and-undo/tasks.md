# Tasks

Acceptance criteria of #81, as the owner amended them on 2026-12-28, and the tasks that cover them:

- AC 1, two sessions side by side and `ctrl-h`/`ctrl-l` move between them after Neovim's splits: 2.1, 5.1, 5.2.
- AC 2, hiding and bringing back several panes restores them in reverse order, in their places, with unsaved edits: 6.1, 6.2, 6.3, 6.4.
- AC 3, without room for another editor a message says so and nothing on screen changes: 4.1, 4.2, 4.3.
- AC 4, each agent's title is always right (replaces "the agent pane follows the focus"): 8.1.
- AC 5, quitting still finds unsaved edits in hidden editors: 7.1.
- The owner's other decisions of 2026-12-28 (`alt-n` replaces the session used last, `alt-z` after `alt-n`, the mark of sessions on screen, `alt-w` from any column): 3.3, 6.5, 6.6, 8.2, 5.3.

## 1. Before building

- [x] 1.1 Once #137, #138 and #80 are archived, copy every MODIFIED block of this change again from the living specs as they then are, keep their changes and add this change's, and run `openspec validate 81-tui-several-sessions-side-by-side-hide-and-undo --strict`; verified by that command passing and by `git diff` showing no scenario of theirs dropped.
- [x] 1.2 Fold the owner's answers to OD 1 to OD 15 of design.md into the delta specs, design.md and draft ADR 0061, so that no "Open decision" is left that the build depends on; verified by `grep -n "Open decision" docs/decisions/0061-*.md` naming none that a task below needs.

## 2. Columns

- [x] 2.1 Show each session on screen in a column of its own to the right of the list, code above agent, in the order they were put there, the width shared evenly (D 1, OD 3); verified by real-tmux tests of the side-by-side requirements "Several sessions stand side by side" and "The sessions on screen share the width evenly" (160 and 161 columns), of the tui requirement "The list stands beside the code" ("Two sessions keep the list's width"), and of the agents requirement "Each session on screen keeps its agent below its code".
- [x] 2.2 Replace the fixed targets `aphelion:0.1` and `aphelion:0.2` with the panes of each column, and keep every existing window test passing; verified by `make test`.
- [x] 2.3 Add a row to `docs/tmux-and-neovim.md` for each tmux or Neovim feature newly used, `getwininfo()`'s `textoff` among them, checked against tmux 3.2a and Neovim 0.7.0 (ADR 0025); verified by the tests running with tmux 3.2a and the newest tmux the tests use.

## 3. ctrl-v, enter and the session used last

- [x] 3.1 Add `ctrl-v` to the one key table and to the list: a new column right of the session used last, as `enter` with nothing on screen, starting what `enter` starts, never a step; verified by tests of "ctrl-v opens a session beside the one used last" and "ctrl-v starts what enter would start".
- [x] 3.2 Keep the order in which the columns had the focus in the tmux server and derive the session used last from it (D 3, OD 5); verified by tests of "The session used last".
- [x] 3.3 Make `enter` replace the session used last, focus a session on screen, and bring back what of it `alt-x` hid; verified by tests of "Enter opens the session's code in its own Neovim" and "A session on screen is never shown twice".

## 4. Room for one more

- [x] 4.1 Ask each Neovim that would be on screen for `&winwidth + getwininfo(win_getid())[0].textoff` over its socket, with no clock (D 2, OD 1, OD 2); verified by tests of "One more session fits when each Neovim keeps its need" (39 columns each at 120), "A column without a Neovim to ask needs what the others need" and "The room question waits for no clock" with a Neovim that runs a loop reading no key.
- [x] 4.2 Without room, say so in place of the key line with the narrowest width and the need, and change nothing on screen; verified by the test "No room for a third", which compares the panes, their sizes and the focus before and after and counts the Neovim processes.
- [x] 4.3 Check that the code names no width of its own for room or for an agent; verified by `make lint` (`mnd`) and by a review of the constants in the diff.

## 5. Moving between the columns

- [x] 5.1 Extend `ctrl-h` and `ctrl-l` in Neovim's normal mode (`editor.lua`) to go from the leftmost or rightmost split to the column beside, and keep Neovim's own `ctrl-l` in the rightmost column (OD 6); verified by tests of "ctrl-h and ctrl-l in Neovim go through its splits first", all six scenarios.
- [x] 5.2 `ctrl-l` from the list goes to the code of the column right beside the list, or to its agent when it shows no code (OD 7); verified by the test "ctrl-l from the list" of "Moving between the sessions side by side".
- [x] 5.3 `alt-w` from any column; `alt-g` within its column, and from the list to the agent of the session used last, or, when it shows none, of the one used before it that shows one (OD 7), with the key help's new text of `alt-g`; verified by the test "alt-w from the right", the tests of the agents requirements "alt-g stays in its column" ("From the list", "Back with alt-w and alt-g", "The session used last shows no agent") and "alt-g switches between the code and the agent", and the test "The groups, their keys and texts" of the tui requirement "The key help lists every active key".

## 6. alt-x, alt-z and alt-n

- [x] 6.1 Add `alt-x` to the key table as a key of aphelion's tmux server: hide the area with the focus into a hidden window of its own (D 4), close the gap (OD 8), nothing in the list; verified by tests of "alt-x hides the area with the focus" (also with a hanging Neovim and in full screen) and "After alt-x the rest of the window closes the gap".
- [x] 6.2 Record each `alt-x` and each `alt-n` that changed something as a step in the tmux server (D 3, OD 11); verified by a unit test of the steps' text, which holds only pane ids and places, and by the test "The list is started again".
- [x] 6.3 Add `alt-z`: undo the latest step, bring back an area in its place, ask for room before it adds a column and keep the step without room (OD 9), say when nothing is left; verified by tests of "alt-z undoes the latest alt-n or alt-x" and "alt-z brings back what alt-x hid in its place".
- [x] 6.4 Skip steps whose session, code or agent has ended, and steps that cannot be undone exactly (OD 10); verified by tests of "alt-z skips what it cannot bring back exactly".
- [x] 6.5 Make `alt-n` replace the session used last and only focus a waiting session on screen; verified by the tests of the agents requirement "alt-n goes to the next agent that waits" and of the side-by-side requirement "alt-n replaces the session used last".
- [x] 6.6 `alt-z` after `alt-n` brings back the replaced session and the focus with its mode; verified by tests of "alt-z goes back to what was there before alt-n".
- [x] 6.7 Add `alt-x` and `alt-z` to aphelion's `alt` keys in an agent; verified by the tests of the agents requirement "In an agent every other key is the agent's", `ctrl-v reaches the agent` among them.

## 7. What is hidden, quitting and restarting

- [x] 7.1 Code and agents that `alt-x` hid keep running and are named by the quit question; verified by tests of "What is hidden keeps running", "Quitting finds unsaved edits in hidden code" with an unsaved edit in hidden code, and the existing quit tests.
- [x] 7.2 The columns, what is hidden, the session used last and the steps survive a killed list and a closed terminal; verified by tests of "The sessions on screen outlive the list and the terminal" and the existing test "Back after closing the terminal" with two columns.
- [x] 7.3 A narrower window hides nothing (OD 12); verified by the test "Narrower and back" of "A narrower window hides nothing".
- [x] 7.4 `:q` in one of several columns closes only its column; verified by the test ":q in one of two sessions" of "An editor the user ends leaves its place".

## 8. Titles and the list

- [x] 8.1 Each agent's and each code's title names its own session in every column, after `alt-n`, `alt-z` and `/clear`; verified by tests of the agents requirement "Each agent's title names its own session" with a stand-in agent that gets a new session.
- [x] 8.2 The list marks the sessions on screen with the icon of OD 13 at the end of their rows, counted in the list's width; verified by tests of "The list marks the sessions on screen" with `NO_COLOR` set, and by the icon test of the window-look requirement "Each icon takes one cell and a space" with the new icon.

## 9. Keys, help and docs

- [x] 9.1 The key line names `ctrl-v beside`, `x hide` and `z back` where they do something, and shows as many keys as fit, the most important first, as #80 built it; verified by tests of the tui requirement "The key line names the keys of the pane with the focus" and the side-by-side requirement "The key line names ctrl-v, alt-x and alt-z where they do something" at 120, 80, 60 and 50 columns.
- [x] 9.2 The key help lists `ctrl-v`, `alt-x` and `alt-z`, with the new texts of `alt-g`, `ctrl-h` and `ctrl-l`; verified by the tests "The groups, their keys and texts" and "Help is complete" of "The key help lists every active key", and of "The key help leaves out empty rows first, then the states, then the rule" at its new heights.
- [x] 9.3 Run `make keymap`, and update the hand-written rows of `ctrl-v`, `alt-x` and `alt-z` in `docs/keyboard-map/index.html` (their status, the panes they work in, and the sources #81 and draft ADR 0061), and of `alt-n`, and the words of `alt-g` from the list (OD 7) and of `ctrl-l` in Neovim's rightmost split (OD 6) (CLAUDE.md, rule 13); verified by the keymap test passing and by reading the words of each changed key again.
- [x] 9.4 `docs/tui.md` describes the columns, `ctrl-v`, `alt-x` and `alt-z`, and names the terminals that keep `ctrl-v` and how each passes it on; verified by the scenario "The docs on ctrl-v" read against `docs/tui.md`.

## 10. Check

- [x] 10.1 `make check` passes, and no file is longer than 1,500 lines (`scripts/check-file-length.sh`); verified by its output.
- [x] 10.2 Take one, two and three sessions side by side, `alt-g`, `alt-x`, `alt-z`, `alt-n`, a narrower window and the key help at 80x24 from the finished program with the kit (`~/DEV/aphelion-poc/19-side-by-side/kit/shoot.py`), dark and light, at 180, 120 and 80 columns, put them on one page (`~/DEV/aphelion-poc/19-side-by-side/side-by-side.html`) and name both in the pull request, on which the owner looks at them before the merge; verify each picture by eye against ADR 0053: which area has the focus, what is cut, and the mark of the sessions on screen. The owner saw them on 2026-12-29, before the merge, and is happy with them (https://github.com/aphelion-labs/aphelion/issues/81#issuecomment-8193929213).

## 11. The titles in a narrow column (owner, 2026-12-29; D 7)

- [x] 11.1 Leave out the word `Agent`, then the state's word, whose icon stays, and then shorten the name where an agent's title has no room, and do the same in the code's title; verified by `TestNarrowTitles` at every width from 100 columns down, for every state and for names short, long, wide and with `#`, `,` and `}`, and by `TestTitlesInNarrowColumns` in the window, with tmux 3.2a and 3.6.
- [x] 11.2 Take the narrow titles before and after in the same moment, dark and light, and every state in narrow columns, for the page of task 10.2; verify by eye that nothing is cut inside a state.

## Workflow follow-up

- `openspec archive 81-tui-several-sessions-side-by-side-hide-and-undo` runs in this pull request once the tasks are done (ADR 0004), through `/aphelion-sdlc:issue-finish`.
