# Tasks

## 1. Decisions and what each tmux does

- [x] 1.1 Get the owner's answers to open decisions 1 and 2 of draft ADR 0059 and write them into the ADR and design.md; verify that no "Open decision" is left in either before task 2.1 starts.
- [x] 1.2 Find out what tmux 3.3a, 3.4 and 3.5 do with `extended-keys on`, as design.md did for 3.2a and 3.6: `shift-enter` and `ctrl-enter` to a program that asked and to one that did not, and `esc`, `enter`, `ctrl-j` and `alt-enter`, with a stand-in terminal that answers like xterm in mode 1 and 2; verify by adding each version's results, with the date, to the table of draft ADR 0059 (issue #137, "Find out what tmux 3.2a to 3.5 do").

## 2. The window's tmux passes extended keys on

- [x] 2.1 Add `extended-keys on` (server option) to `settings()` in `internal/window/window.go`, with the terminals of open decision 1 and the versions of open decision 2, each cited in a comment (ADR 0001); verify with a unit test of `settings()` and `make lint`.
- [x] 2.2 Write a window test with a stand-in terminal that sends `shift-enter` and `ctrl-enter` in their long form and a stand-in agent that asks for extended keys and records what it receives; verify that it fails before 2.1 and passes after, with tmux 3.2a and 3.6 (acceptance criterion 1; scenarios "shift-enter in an agent", "ctrl-enter in an agent").
- [x] 2.3 Extend that test to a window inside a tmux of the test's own, set up as the documentation says; verify that the agent receives `shift-enter` (scenario "Inside the user's tmux").
- [x] 2.4 Check that aphelion's tmux sends the terminal no request for the kitty keyboard protocol, from the bytes the stand-in terminal receives; verify with a test that fails when the request appears (scenario "No kitty protocol").
- [x] 2.5 Check a terminal that sends `shift-enter` as a plain carriage return; verify with a test that the agent receives `enter` (scenario "A terminal that cannot send the key").

## 3. Every other key as before

- [x] 3.1 Write window tests, run with tmux 3.2a and 3.6, that press every key of `internal/window/keys.go` in each place it works, and `esc` and `enter`, in the list, in Neovim and in an agent that asked for extended keys; verify that each does what it did before 2.1 (acceptance criterion 2; scenarios "aphelion's keys in an agent that asked", "The oldest and the newest tmux").
- [x] 3.2 Test `shift-enter` in the list; verify that it opens the selected session's code with tmux 3.2a and 3.6, as open decision 2 settles it (scenario "shift-enter in the list").
- [x] 3.3 Test `enter`, `ctrl-j`, `alt-enter` and `esc` in an agent that asked; verify that the stand-in agent reads each as that key (scenario "The agent's own keys").
- [x] 3.4 Test Neovim in insert mode with `ctrl-j`, `enter` and `esc`; verify two new lines and normal mode at once, with Neovim 0.7.0 and the newest Neovim (scenario "Neovim's keys"). Also try by hand a mapping of `ctrl-i` and of `tab` in the user's Neovim, and record the result in draft ADR 0059.
- [x] 3.5 Test the keys that delete, move, type, start and close in the folder question, from a terminal like xterm; verify that each does what it did, with tmux 3.2a, 3.4, 3.5, 3.5a and 3.6 (requirement "Other keys arrive as before").
- [x] 3.6 Turn extended keys on only from tmux 3.5a on, because 3.5 spoils `shift-backspace` and `alt-backspace`; verify with a unit test of `settings()` that 3.5 sets neither option and 3.5a and 3.6 set both (D4).
- [x] 3.7 Run `make check`; verify it passes.

## 4. Documentation and records

- [x] 4.1 In `docs/tui.md`, say which terminals send `shift-enter` and `ctrl-enter` without a setting (tmux knows iTerm2, foot, xterm and mintty), which need a setting and the line to add (Kitty, Alacritty), where the keys cannot work (GNOME Terminal, Ptyxis), and the two settings the user's own tmux needs when aphelion runs inside it, as under "Inside your own tmux"; verify each line by trying it, or mark the terminal "not checked" (acceptance criterion 3).
- [x] 4.2 Add rows for `extended-keys` and `terminal-features` (both tmux 3.2, `CHANGES` "FROM 3.1c TO 3.2") to the table in `docs/tmux-and-neovim.md` (ADR 0025), and a row for whatever version open decision 2 sets; verify that the oldest tmux in `docs/tui.md` and in the check of `aphelion tui` still agree with the table.
- [x] 4.3 Add to the keyboard map's hand-written rows Claude Code's `shift-enter` (new line) in an agent, and a note that `shift-enter` and `ctrl-enter` reach an agent only from a terminal that sends them; verify by opening `docs/keyboard-map/index.html` and by `make keymap` leaving `window-keys` unchanged (rule 13 of `CLAUDE.md`).
- [x] 4.4 Before the merge, the owner's session tries `shift-enter` and `ctrl-enter` with a real Claude Code in the window, with the oldest and newest tmux; record the result and the date in draft ADR 0059 (definition of done of #137).

## Workflow follow-up

- Archive the change in the same pull request, after the owner approves the implementation (ADR 0004).
