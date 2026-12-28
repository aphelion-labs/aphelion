# Tasks: see what a session changed (#80)

Acceptance criteria (AC) in the order issue #80 lists them: AC1 committed, uncommitted and new files all appear; AC2 `enter` on a changed line opens that file at that line; AC3 files that are open with unsaved edits are not disturbed; AC4 a session on the default branch, one without a git folder and one without changes each get a clear message; AC5 a file name with special characters cannot run anything in Neovim. AC6 gathers the owner's further points of 2026-12-28: the key line by width, git only for `d`, the folder's programs kept from running, a slow git, several sessions in one folder. "D n" and "OD n" are in design.md. The build starts after #137 and #138 are merged (owner, 2026-12-28).

## 1. Before the build

- [x] 1.1 Record the owner's answers to OD 1 to OD 11 in design.md, and change the delta spec and draft ADR 0060 where an answer differs from the pick; verify with `openspec validate 80-tui-see-what-a-session-changed --strict`
- [x] 1.2 Rebase on main after #137 and #138, and bring the MODIFIED requirements "Keys", "The key help lists every active key", "One line shows aphelion's keys" and "The key line names the keys of the pane with the focus" in line with #138's versions, copied whole; verify `openspec validate --strict` passes and `make check` passes on the rebased branch before any change of this ticket
- [x] 1.3 Find the oldest git that has every feature of D 2 by running the tests of group 3 against older releases, and write the version and its source into draft ADR 0060 (OD 9); verify the tests pass with that release and the newest, and fail or are refused with the one before

## 2. The key line by width (D 7; AC6)

- [x] 2.1 Give each key in `internal/window/keys.go` its place in the line and its rank for leaving, with the list's order and leaving order of the requirement "The key line names the keys of the pane with the focus", and the code's words `splits, list`; verify with unit tests of every scenario of that requirement
- [x] 2.2 Make the tmux format of each key line choose by `#{client_width}` the items that fit, keep the `alt` keys and `?`, and cut with `…` only when those do not fit; verify with real-tmux tests at 120, 80, 60, 50 and 30 columns and at every width from 120 down that no item is cut and no line is wider than the window (tui "One line shows aphelion's keys"), with tmux 3.2a and 3.6
- [x] 2.3 Run `make keymap` and read again the words of the map about each changed key line (CLAUDE.md, rule 13); verify its test passes

## 3. Reading the changes with git (D 1, D 2, D 3; AC1, AC4, AC6)

- [x] 3.1 Add one package that runs every git command of `d` as an argument list with the overrides of D 2, ends a run on request, and waits for no clock; verify with a test that no other code of `d` starts git (review point of draft ADR 0060)
- [x] 3.2 Find the commit to compare with as D 3 and OD 2 say, and the first line for each case; verify with tests on real repositories of every scenario of changes "The page compares with where the branch left origin's default branch" and "The page shows what git cannot compare with as it is", and of "Reading the changes contacts no remote" with a listening test server (AC4)
- [x] 3.3 Collect committed, uncommitted, staged, deleted and new files, leave out ignored ones, and name a new repository inside the folder without content; verify with tests of changes "The page shows committed, uncommitted and new files" (AC1)
- [x] 3.4 Override every setting of D 2's table; verify with a test folder that sets each of them, and a filter through `include.path`, each program writing a file, that none of the files exists, and that a partial clone with a missing object makes no connection (changes "d starts no program but git")
- [x] 3.5 Verify that reading writes nothing: a test compares every file of the folder and its git directory, the index included, by content and modification time before and after `d` and `q` (changes "Reading the changes writes nothing")

## 4. The page in Neovim (D 4, D 5, D 6; AC2, AC3, AC5)

- [x] 4.1 Add to aphelion's Lua the function that makes or replaces the page in a tab of its own from values of one call, with no file, swap file or modeline, and send it from the list over the session's socket; verify with tests of changes "d shows what changed in a session's folder", "d works on every row with a folder" and "d again reads the changes again", including that other tabs, splits, cursors and unsaved edits stay (AC3)
- [x] 4.2 Add the page's `]c`, `[c`, `q` and the line naming them, for its buffer only; verify with tests of changes "The page's keys"
- [x] 4.3 Add `enter` with the map from line to file and line, opening by `bufadd` and `nvim_win_set_buf` in the window of OD 3; verify with tests of changes "enter on the page opens the file at that line" and "enter on the page keeps open files as they are", a file with unsaved edits not read again (AC2, AC3)
- [x] 4.4 Name the unsaved files on the page, and the other sessions of the same working tree; verify with tests of changes "The page says that unsaved edits are not on it" and "The page of several sessions' folder says so"
- [x] 4.5 Verify with real Neovim tests of changes "File names and contents are only text to Neovim": every name of its scenario opens with `enter` and `/tmp/aphelion-pwned` never exists, a modeline changes no option, and a name with a newline starts no line (AC5)

## 5. d in the list (AC4, AC6)

- [x] 5.1 Add `d` to `keys.go`, the list's key handling and the key help; verify with tests of tui "Keys" and "The key help lists every active key", and `make keymap`
- [x] 5.2 Start the reading in the background, say in the list's pane that it reads, end it on `d` again and on quitting; verify with real-tmux tests of changes "A slow git leaves the window usable" with a stand-in `git` that never ends, and that no git process is left after quitting
- [x] 5.3 Say why there is no page, and close an open page then, as the changes requirements "d says why it shows no page" and "No page shows changes that are gone" say; verify with tests of each of their scenarios and of a git older than draft ADR 0060's (AC4)
- [x] 5.4 Verify that the window works without git: a test with `tmux` and `nvim` but no `git` on `PATH` opens the window and a session's code, and `d` says that it needs git (changes "The window needs git only for d")

## 6. Documentation

- [x] 6.1 Describe the page, what it compares with, its keys, that `d` needs git and what git settings it overrides in `docs/tui.md`, and what works in `README.md`; verify by reading them against the archived spec
- [x] 6.2 Change the keyboard map's hand-written rows of `d`, `]c`, `[c` and `enter` on the page to what this change says, add the page's `q`, and mark them as working once built (CLAUDE.md, rule 13); verify the map's test passes and the words of each row match the changes requirements "The page's keys" and "d shows what changed in a session's folder"

## 7. What the owner and the reviewer bot found (2026-12-28)

- [x] 7.1 Draw added lines, removed lines, places and headings apart in the groups of D 8, and call the page `aphelion://changes` (D 9); verify with tests of changes "The page tells its lines apart by the user's colours" and "The page has a name of its own" with Neovim 0.7.0 and 0.11.6, on the screen with `:syntax off`, and with pictures in a dark, a light and a plain Neovim
- [x] 7.2 Give up the empty rows of the key help one by one, the one at the top first; verify with a test of every height from 17 to 34 rows (tui "The key help leaves out empty rows first, then the states, then the rule")
- [x] 7.3 Leave `enter` and `d` out of the key line without a selected row; verify with a real-tmux test without a daemon, with a session and without one again (tui "The key line names the keys of the pane with the focus", scenario "No session in the list"), and `make keymap`
- [x] 7.4 Take the walk for pipes out; verify that the page opens beside a pipe and does not name it (changes "The page shows committed, uncommitted and new files")
- [x] 7.5 Keep a partial clone's missing object from starting any transport or bundle, whatever the folder allows, and check every setting and variable again (D 2; draft ADR 0060); verify with a test for each way, each with a control run in which the program does run, with git 2.26.0, 2.36.6, 2.43.0, 2.53.0 and 2.98.0
- [x] 7.6 Treat a default branch of `origin` that is gone as one that is not known (D 3); verify with a test of the scenario "origin renamed its default branch"
- [x] 7.7 Keep a page that comes late until `d` asks for it (D 10); verify with a real-tmux test that types on in the folder question and one in another session's code (changes "The page never takes the focus from where the user is")
- [x] 7.8 End every program that git started with it (D 1); verify with a git that leaves a child, still running and ended, and that quitting ends both
- [x] 7.9 Switch off every filter that git's configuration defines, the user's own too, so that `d` starts no program but git (D 2); verify with a trap filter in the system's, the user's, the folder's, an included, a worktree's and the environment's configuration, with git-lfs and a stand-in for it whose extension the folder names, with the files of a filter that are unchanged, touched, changed and binary, and with a trace of all that git starts over every hostile folder of the suite, with git 2.26.0, 2.36.6, 2.43.0, 2.53.0 and 2.98.0
- [x] 7.10 Open the page in normal mode (D 4); verify from insert, replace, visual, select, command-line and terminal mode and with an operator that waits, with Neovim 0.7.0 and 0.11.6, and once by typing in the real window (changes "The page opens in normal mode")

## 8. Integration

- [x] 8.1 Run `make check`, and the window's tests with the oldest and the newest accepted tmux and Neovim and the oldest git of task 1.3; verify all pass
- [x] 8.2 Try the scenarios of AC1 to AC5 by hand in the real window on a repository with a branch, on its default branch, without `origin`, without git and without changes; verify each behaves as the spec says, and note the result in the pull request

## Workflow follow-up

- `openspec archive 80-tui-see-what-a-session-changed` in the same pull request, through `/issue-finish` (ADR 0004).
