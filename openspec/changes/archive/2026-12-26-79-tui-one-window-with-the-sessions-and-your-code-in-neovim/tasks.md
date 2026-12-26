# Tasks

Acceptance criteria (AC) are numbered in the order issue #79 lists them: AC1 an unsaved edit and the cursor survive switching; AC2 quitting with an unsaved edit asks and names the file; AC3 closing the terminal and running `aphelion tui` again returns to the same editors; AC4 no file of the user's tmux or Neovim configuration changes and the user's tmux server is never contacted; AC5 without tmux or Neovim the message names what is missing and `aphelion daemon` starts without both; AC6 a session name with tmux format characters is shown as text and runs nothing; AC7 both sockets are in a folder only the user can read; AC8 a session whose folder is gone gives a clear message; AC9 after quitting nothing of the window runs. "OD n" and "D n" are in design.md. Every test of the window runs on a tmux server of its own, with its own `HOME`, `XDG_RUNTIME_DIR` and a real Neovim (issue #79, definition of done).

One check can only be done by a person, so it is not a task here: the owner runs the window in a real terminal, outside and inside their tmux, copies a line from Neovim to the system clipboard, and confirms the look of drawings A and B. The pull request names it (owner, 2026-12-25).

## 1. Owner decisions

- [x] 1.1 Record the owner's answers to OD 1 to OD 5 in the tui delta spec, design.md and draft ADRs 0023 to 0025, and remove each "Open decision" label that is answered; verify that `openspec validate 79-tui-one-window-with-the-sessions-and-your-code-in-neovim --strict` passes and no answered decision is still marked open
- [x] 1.2 Fill the version table of draft ADR 0025 (OD 3): for each tmux and Neovim feature the window uses, the version that introduced it, with its source in the upstream changelog; verify every feature used by the code of groups 2 to 5 has a row, and the oldest versions are the highest of each column

## 2. Starting the window

- [x] 2.1 Before anything starts, check `tmux` and `nvim` on `PATH` against the versions of task 1.2 (tmux 3.2, Neovim 0.7.0), and name every missing or older program with the version it needs (AC5); verify tests with `PATH` holding neither, only one, and a fake `tmux` that reports an older version, each exiting with a status other than 0 and leaving no tmux server
- [x] 2.2 Prove that the daemon needs neither program (AC5); verify a test that runs `aphelion daemon` with `PATH` holding neither and reads a session from the hub's socket
- [x] 2.3 Use `$XDG_RUNTIME_DIR/aphelion/`, create it with mode 0700 when missing, refuse it when another account owns it or can read, write or enter it, and say that the hub is off and start nothing when `XDG_RUNTIME_DIR` is not set (AC7); verify tests for a missing folder, a folder with mode 0755 and no `XDG_RUNTIME_DIR`
- [x] 2.4 Start aphelion's tmux server on `-S $XDG_RUNTIME_DIR/aphelion/tmux.sock` with `-f /dev/null`, `TMUX` and `TMUX_PANE` removed, and the settings of D1 given as tmux commands; attach when it already runs (AC3, AC4); verify tests that the server has no prefix key and binds only the window's keys, that a key bound in a test `~/.tmux.conf` is not bound, and that a second `aphelion tui` attaches to the same session
- [x] 2.5 Run `aphelion tui` inside a test tmux server standing for the user's, with `TMUX` set to it, open a session's code and quit (AC4); verify that server's sessions, windows, panes, options and buffers are the same before and after, that it saw no client but the test's own (its `client-attached` hook logs each one), and that `aphelion tui` and its children never ran tmux without `-S` (a `tmux` wrapper first on `PATH` logs each call)

## 3. The list beside the code

- [x] 3.1 Run the list in the window's first pane, and make every size rule of #9 and #72 use the pane's size; while code is open, draw the details below the list at every width (D6); verify the existing golden files still pass for the list on its own, and a new golden at an 80-column pane beside code shows the details below
- [x] 3.2 Set the list's pane to the width of its rows on screen plus one space, at most a third of the window rounded down, and the code to the rest, again on each list from the hub and each new size; let the list take the whole window while no code is open (OD 1); verify tests at 120x36 (40 columns, `Nightly dependency audit` ends in `…`, code 79) and 200x50 (42 columns, no name cut, code 157), one with a name that needs 70 columns at 120 (40 columns) and at 200 (66 columns), the name ending in `…` in both, and one where a longer name arrives with no key pressed
- [x] 3.3 On `enter`, start the selected session's Neovim in its folder with no file, in a hidden tmux window, and swap its pane into the code's place; show an already running Neovim without starting another; move the focus to the code (OD 2, D2); verify tests that the Neovim's working folder is the session's `cwd`, its argument list is empty, a test Neovim configuration's global variable is set, a second `enter` starts no process, and a session whose folder is not in a git repository and that has no branch opens the same way
- [x] 3.4 Switch between two sessions' code with an unsaved edit and the cursor on line 12, column 4 in A (AC1); verify a test that, after A, B and A again, A's buffer is modified with the same text and the cursor is on line 12, column 4, and A's process id did not change
- [x] 3.5 When the session's folder is gone, say so and name the folder; when its `machine` is not this host's name, say where it runs; start nothing in either case (AC8, OD 4; the read-only live view comes with #61 and #55); verify tests for both, including a folder with the same path that exists on this machine
- [x] 3.6 Name each Neovim socket after its tmux pane number, never after session text (D3); verify a test with `session_id` `../../x` that no file appears outside `$XDG_RUNTIME_DIR/aphelion/` (AC7)
- [x] 3.7 Double every `#` in session text that goes to tmux, clean the code's title of control and bidirectional characters, and start every program as an argument list (D4, AC6); verify tests with the name `#(touch /tmp/aphelion-pwned)x` (title shows it, file absent), the name `#[fg=red]x` (shown as written) and a folder named `#{pane_id}` (Neovim's working folder is that folder)
- [x] 3.8 When the shown Neovim ends, let the list take the whole window; a later `enter` starts a new one; verify a test that runs `:q` and then `enter`

## 4. Keys, the key line and the focus

- [x] 4.1 Define every key of the window once, and build the tmux bindings, the Lua mappings, the key help and the key line from that table (design.md "What later tickets need from this one", #82); verify a test that the key help lists `j`, `k`, the arrows, `enter`, `ctrl-l`, `alt-s`, `?`, `q` and `ctrl+c` and no other key, and that `g`, `G` and `/` change nothing
- [x] 4.2 Pass the Lua of D3 with `--cmd` and add the normal-mode mappings of `ctrl-h` and `ctrl-l` after the user's configuration; `ctrl-l` in the list moves to the code; verify tests with two splits that `ctrl-h` twice reaches the list, that `ctrl-l` in the rightmost split does nothing, that `ctrl-h` in insert mode stays in Neovim, and that a test configuration that maps `ctrl-h` is overridden only in normal mode
- [x] 4.3 Bind `alt-s` to tmux's zoom of the pane with the focus; verify tests that it works from the list and from Neovim in insert mode, that pressing it again restores the layout, and that `ctrl-h` from the leftmost split leaves full screen
- [x] 4.4 Show the key line in tmux's status line, by the kind of pane with the focus, grey, cut with `…`; draw the lines between panes grey and the line of the pane with the focus teal; no colour with `NO_COLOR` (D5); verify tests that capture the key line with the focus in the list, in the code and in full screen, and that with `NO_COLOR=1` the captured window holds no colour escape sequence
- [x] 4.5 Give the code's pane the session's name as its title; verify a test that captures the title of `9-tui-list`
- [x] 4.6 Set `set-clipboard on` in aphelion's server (OD 5); verify a test that an OSC 52 sequence written in a pane reaches the output of the attached client; the owner's check in a real terminal is named in the pull request

## 5. Closing and quitting

- [x] 5.1 Keep the server and every Neovim when the terminal closes, and attach again on `aphelion tui` (AC3); verify a test that kills the attached client, runs `aphelion tui` again, and finds the same Neovim processes with the unsaved edit
- [x] 5.2 On `q` or `ctrl+c` with a Neovim running, ask every Neovim at once over its socket and show the quit question of design.md "Rules the drawings follow", filling in answers as they come and naming those that have not answered; `y` quits, any other key keeps everything; with nothing open, quit at once (AC2, D5); verify tests that the question names the session and `hub.go`, that `n` keeps the unsaved edit, that a Neovim held in a prompt is named as not answering while the question still takes `y`, and that no code path waits a fixed time
- [x] 5.3 On `y`, end every Neovim with `:qa!` over its socket, end the tmux server, and remove the sockets (AC9); verify a test that lists the process ids of the server and its Neovims before quitting and finds none of them, and no socket, after `aphelion tui` exits with status 0
- [x] 5.4 Replace `internal/tui/writes_test.go` by the requirement "The TUI writes only its sockets" (AC4); verify a test with empty `HOME`, XDG folders, `TMPDIR` and working folder that runs the list, the key help and `q` and finds nothing new but the hub's socket and its folder, and a test that every file of a test tmux and Neovim configuration has the same content and modification time after opening two sessions, switching and quitting

### From the review of the pull request, 2026-12-26

- [x] 5.5 Name unsaved files first in the quit question, give it the list's whole pane when it needs it, and count what does not fit (requirement "The quit question leaves nothing out"); verify a test at every height from 1 to 60 lines that `y` quits only where everything is named or counted
- [x] 5.6 Keep a row for open code whose session the hub does not list, and store what it needs with the Neovim's pane (D7, requirements "Open code keeps a row" and "The row of open code makes up no status"); verify a test in which the session leaves, its folder is removed, the daemon stops, the list is killed and a daemon comes back, and the same Neovim opens each time
- [x] 5.7 Let open code follow its process to a new session, and keep two rows with any doubt (D7, requirements "Open code follows its process to a new session" and "Two sessions never share a Neovim"); verify a test with `/clear` in two sessions of one folder, and one test for each doubt
- [x] 5.8 Let `ctrl-l` go to the code from every screen of the list, set the list's width once full screen ends, and draw no line above the list alone; verify a test for each

## 6. Docs and checks

- [x] 6.1 Update `docs/tui.md` (the window, the keys, inside and outside the user's tmux, the clipboard note of OD 5: inside their own tmux, users set `set-clipboard on` there too; key clashes from design.md "Risks / Trade-offs") and `README.md` (what works today, tmux and Neovim needed for `aphelion tui` only); keep draft ADRs 0023 to 0025 and their rows in `docs/decisions/README.md` in line with what was built; verify the docs name the versions of draft ADR 0025 and no ADR status was changed
- [x] 6.2 Install tmux and Neovim in the CI job that runs the tests, and run `make check`; verify it passes, including the `mnd` linter, where every named constant cites a spec requirement, ADR 0022 or draft ADRs 0023 to 0025

## Workflow follow-up

- Archive the change in the same pull request (ADR 0004) with `/aphelion-sdlc:issue-finish`.
