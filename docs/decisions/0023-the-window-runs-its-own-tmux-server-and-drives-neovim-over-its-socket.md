---
title: "The window runs its own tmux server in the hub's folder and drives Neovim over its socket"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #79, 2026-12-25
---

# 0023 The window runs its own tmux server in the hub's folder and drives Neovim over its socket

## Context and problem statement

ADR 0022 decides that one window holds the list of sessions and the user's own Neovim, that tmux arranges it on a server of aphelion's own with no prefix key, and that aphelion changes no file of the user's. Issue #79 builds the first step and adds rules: the tmux and Neovim sockets belong in a folder only the user can read, the user's tmux server is never contacted, and names, folders and branches from sessions must never be expanded by tmux, which can run commands. This record decides how aphelion starts and drives tmux and Neovim to meet them. The prototype `~/DEV/aphelion-poc/07-one-window/` showed the behaviour; its code is not reused.

## Decision drivers

- The issue's rules above, and ADR 0022.
- No number that someone picks, also no timeout (ADR 0001).
- Unsaved edits, cursors and undo survive showing another session (ADR 0022).
- The least code; tmux and Neovim do the work (ADR 0022).

## Considered options

For the server and its sockets:

1. A server on `-S $XDG_RUNTIME_DIR/aphelion/tmux.sock`, the hub's folder, with `-f /dev/null` and the settings given as tmux commands.
2. A server named with `-L`, whose socket goes to tmux's own folder (`$TMUX_TMPDIR` or `/tmp/tmux-UID`), and a settings file.
3. The user's own tmux server.

For keeping a session's editor while another is shown:

1. Each Neovim in a hidden tmux window of its own, swapped into the window when its session is opened.
2. End the Neovim and restore it later from `:mksession`.
3. One tmux window per session, each with its own copy of the list.

For text from sessions:

1. Double every `#` in a value that goes to tmux, and start every program as an argument list.
2. Keep session text away from tmux altogether.

## Decision outcome

Chosen: option 1 in each group.

- **Server.** Every tmux command of aphelion carries `-S $XDG_RUNTIME_DIR/aphelion/tmux.sock` and runs with `TMUX` and `TMUX_PANE` removed, so it cannot reach the user's server from inside it. aphelion also removes both from its own environment before any library is initialised, because lipgloss's colour detection runs `tmux info` when `TMUX` is set, which would reach the user's server (package `internal/notmux`). The server starts with `-f /dev/null`, so no configuration file of the user's is read, and aphelion's settings are tmux commands on the same command line, so no settings file is written. Among them is `set-clipboard on`, so a copy with OSC 52 reaches the terminal; `docs/tui.md` tells people who run the window inside their own tmux to set the same there, and aphelion does not change their tmux (owner, issue #79, 2026-12-25, OD 5). Another is `escape-time 10`: tmux before 3.5 waits 500 ms after Esc for the rest of an alt key, which delays every Esc in Neovim and turns Esc and a fast `s` into `alt-s`. 10 ms is tmux's own default from 3.5 on (its `CHANGES`, "FROM 3.4 TO 3.5"); 0 would break `alt-s` where its two bytes arrive apart, as over a slow connection. The folder is the hub's, mode 0700 (hub requirement "Only the user's own account can reach the hub"); `aphelion tui` creates it when missing and refuses it when other accounts can use it. Without `XDG_RUNTIME_DIR` there is neither a hub nor a place for the sockets, so the window does not start.
- **Editors.** Each session's Neovim runs in a hidden tmux window of its own. Opening the session moves its pane beside the list with `join-pane` when no code is shown, and otherwise swaps it in with `swap-pane`; the pane that was there goes to the hidden window and keeps running untouched. Only the list moves panes, so two keys never race.
- **Neovim.** It starts in the session's folder as `nvim --listen <socket> --cmd <lua>`, with no file, as `nvim` alone would there (owner, issue #79, 2026-12-25, OD 2); a later ticket (#80) may open the files a session changed. The window needs no git, branch or ticket: aphelion is a general-purpose tool and works in any folder (owner, 2026-12-25). Each socket is named after the tmux pane that holds it, a number tmux chooses, so no file name comes from a session. That number is known only once the pane exists, so the hidden window starts with `cat`, which waits and touches no file, and `respawn-pane -k -c <folder>` then replaces it with Neovim, once the pane stands beside the list at its size: a Neovim whose terminal changes its size while it starts can miss that, as 0.7.0 does, and then draws for the wrong size. The Lua is part of the aphelion binary. It adds aphelion's keys after the user's configuration, a function that reports unsaved buffers, a call that stores Neovim's process id in a pane option, and one that draws the window again after Neovim's first screen (ADR 0057). `--cmd` takes one command line, so the Lua goes in as one Lua string on one line, which `lua assert(loadstring(…))()` runs.
- **aphelion's own Neovim calls.** `nvim --version` and the calls over a Neovim's socket run with `NVIM_LOG_FILE=/dev/null`, because Neovim otherwise creates its log file even for `--version`.
- **Text from sessions.** A name that tmux draws has each `#` doubled, which tmux draws as one `#`. A folder goes to tmux in an option, and `respawn-pane -c` names that option: `-c` expands what it is given as a format, and how `##` and `#[` are read there differs between versions of tmux, but the value of an option is not expanded again. Both get a `\` before a last `;`, which would end the tmux command there, also in an argument list; what follows them is always aphelion's own words, so no text of a session can run as a command. Values that aphelion reads back, a session's id and name, go to tmux in hex. Every program is started as an argument list, never through a shell. Tests with `#(…)`, `#{…}`, `#[…]` and a last `;` in names and folders run against the real tmux.
- **Another machine.** When a session's `machine` is not this host's name, `enter` says on which machine it runs and opens nothing, also when the same path exists here (owner, issue #79, 2026-12-25, OD 4). The owner wants a read-only live view of such a session; it comes with #61 and #55 and replaces this message, and nothing here builds it.
- **No clock.** Before quitting, the list asks every Neovim over its socket at once and shows the answers as they come; one that has not answered is named, and the user can still decide. Nothing waits a fixed time.
- **Quitting.** The Neovims end one after another, each told with `silent! qa!` over its socket as an expression; one that did not answer first gets the keys `<C-\><C-N>:silent! qa!<CR>` with `--remote-send`, which it reads also in a prompt. In which order, and that the user and no clock ends one that hangs, is in draft ADR 0024 (issues #105 and #111). The list then kills each Neovim whose pane is still there by the process id it stored, and ends aphelion's tmux session with `kill-session`; the server, which then has no session, ends too. The kill is needed because from Neovim 0.10 on, the process with the buffers can outlive its pane, and a Neovim busy in a loop reads neither the question nor the keys.
- **When the list ends by itself.** Its pane closes with it, and what it printed there is gone. A list that ends with an error therefore stores it, in hex, in an option of aphelion's tmux server and detaches the terminals; the `aphelion tui` on the terminal reads it, prints it and ends with a status other than 0. No file is written for it. Open code stays open, and the next `aphelion tui` starts the list again beside it. A list that is killed can say nothing: the terminal keeps showing the code alone, and the next `aphelion tui` brings the list back too.

### Consequences

- Good, because the tmux socket and the Neovim sockets sit in one folder whose mode the hub already guarantees and the TUI checks.
- Good, because nothing is written but sockets, and the user's tmux and Neovim configuration files are never opened for writing.
- Good, because a running Neovim is shown again in about 25 ms, measured in the prototype (ADR 0022), with its edits, cursor and undo.
- Good, because #10 can park agents the same way.
- Bad, because every hidden Neovim keeps its memory until it ends or the user quits.
- Bad, because doubling `#` must reach every place where session text goes to tmux; a new place needs a new test.
- Bad, because `XDG_RUNTIME_DIR` is now required for the window, not only for the hub.

### Confirmation

- Tests of the tui requirements "The window runs on a tmux server of aphelion's own", "The sockets are in a folder only the user can read", "Socket names never come from sessions", "Text from sessions is only text to tmux", "Each opened session keeps its Neovim" and "The quit question waits for no clock", all on a tmux server of the test's own.
- Review: no tmux call in the code without `-S`, and no `exec.Command` of a shell.

## Pros and cons of the options

### Server: `-S` in the hub's folder

- Good, because both kinds of socket share one private folder that is already checked.
- Bad, because `aphelion tui` must handle the folder's absence and wrong modes itself when the daemon has not run yet.

### Server: `-L` in tmux's folder

- Good, because tmux manages its own socket folder, which is also private.
- Bad, because the Neovim sockets would live elsewhere, and a settings file would be written.

### Server: the user's own

- Bad, because ADR 0022 rules it out: aphelion would change the user's tmux.

### Editors: hidden windows and swapping

- Good, because Neovim never stops, so nothing is lost.
- Bad, because the list must track which pane is where.

### Editors: end and restore

- Bad, because unsaved edits and undo are lost, which ADR 0022 forbids.

### Editors: one window per session

- Bad, because each window needs its own list, so the list runs once per session.

### Text: doubled `#` and argument lists

- Good, because it is one rule for every value, and tmux documents `##` as a literal `#`.
- Bad, because it relies on knowing every place where tmux expands.

### Text: no session text in tmux

- Good, because nothing can be expanded.
- Bad, because the code's title must name its session, and the start folder of a pane is given to tmux; both would need a second program between tmux and Neovim.

## More information

- Issue #79, description and the owner's comment of 2026-12-25.
- Change folder `openspec/changes/archive/2026-12-26-79-tui-one-window-with-the-sessions-and-your-code-in-neovim/design.md`, D1 to D5.
- ADR 0022; hub requirement "Only the user's own account can reach the hub"; draft ADR 0024 for the window's layout and keys.
- `man tmux` (tmux 3.6, checked 2026-12-25): `-S socket-path`, `-f file`, `set-clipboard`, `swap-pane`, `join-pane`, `respawn-pane`, formats and `##`.
- Neovim `:help --listen`, `:help --remote-expr`, `:help $NVIM_LOG_FILE` and https://neovim.io/doc/user/remote/ (checked 2026-12-25).
- Prototype: `~/DEV/aphelion-poc/07-one-window/README.md`, "How it works" (2026-12-25).
