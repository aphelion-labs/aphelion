---
title: "The oldest tmux and Neovim that aphelion accepts come from the features the window uses"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #79, 2026-12-25
---

# 0025 The oldest tmux and Neovim that aphelion accepts come from the features the window uses

> Amended by draft ADRs 0051 and 0053 (2026-12-26, issue #125) in what two rows of the table say the features are for. The window no longer draws the teal line of the focus or the grey `colour247`: its colours come from Moonfly and GitHub Light and are sent as 24-bit colour (0051), and the focus is marked by its title bar and edge (0053). The rule, the oldest versions and the sources stay.

## Context and problem statement

ADR 0022 makes tmux and Neovim required for aphelion's window and leaves open "the oldest versions of tmux and Neovim that work, taken from the features the window uses". Issue #79 asks `aphelion tui` to say what is missing and not start without them. A version that is too old is as good as missing, so the check needs the oldest versions that work, and they must not be numbers someone picks (ADR 0001).

## Decision drivers

- No number that someone picks (ADR 0001).
- A user whose versions work is not turned away; one whose versions do not work hears why before anything starts.
- The versions in the code and in the documentation cannot drift apart.

## Considered options

1. The newest feature the window uses: for each tmux and Neovim feature that aphelion uses, the version that introduced it, from the upstream changelogs; the oldest version aphelion accepts is the highest of them.
2. The versions in the oldest Ubuntu LTS and Debian stable releases that are still supported.
3. Only the versions the developers test with, today tmux 3.6 and Neovim 0.11.6 on megatron.

## Decision outcome

Chosen option: 1, because the versions then follow from the code and nobody picks them. The owner chose it on 2026-12-25 (issue #79, OD 3 of the change's design.md).

**The oldest versions `aphelion tui` accepts are tmux 3.2a and Neovim 0.7.0.** Two features need tmux 3.2: it is the first tmux that draws `##` as one `#`, which the window relies on to show a session's name as text and never as a style, and the first in which `window-layout-changed` is a hook of one window, which sets the list's width once full screen ends. The letter comes from a fault: 3.2 often draws the list wrongly, so that the quit question cannot be read, and 3.2a does not (owner decision, 2026-12-26; "What tests with several versions showed"). The check compares the letter too: 3.2 is refused, and 3.2a, 3.3 and `next-3.7` are accepted. Neovim 0.7.0 is set by three: `vim.keymap.set`, Lua autocommands with `vim.api.nvim_create_autocmd`, and `--server` with `--remote-expr`.

The table lists every tmux and Neovim feature the window of #79 uses (design.md of the change, D1 to D5), the first version that has it, and where that version comes from. `CHANGES` is tmux's upstream changelog (https://raw.githubusercontent.com/tmux/tmux/master/CHANGES); a section is named by its heading, such as "FROM 3.0a TO 3.1". The oldest entries of `CHANGES`, from 2008 and 2009, are dated, not versioned, and sit under its last heading, "FROM 0.8 TO 0.9"; a feature named only there is given as "1.0 or earlier". Neovim's `news` files start with 0.9, so older Neovim versions come from the release notes on GitHub (https://github.com/neovim/neovim/releases) and from the help files at a release's tag. Where a changelog does not name a feature, the row says so and gives the oldest source file, at a release's tag, that has it; versions before that were not checked, which the row says too. Every source was read on 2026-12-25; on 2026-12-26 the table was checked against the built code, rows for features it does not use were removed, and the sources of the changed rows were read again. On the same day the window's tests ran with older versions of both programs, which added the row for `##` and raised tmux from 3.1 to 3.2, and added the row for the output of `--remote-expr`. Also on 2026-12-26, issue #10 added the rows for the tmux features that its agents use, marked "issue #10", from `CHANGES` and the source files at the tags they name, read that day; none raises the oldest versions. The row for a list drawn right names a fix, not a feature, and raises tmux from 3.2 to 3.2a. Also on 2026-12-26, issue #123 added the rows for the tmux features by which quiet text gets its grey, marked "issue #123", from `CHANGES` and the source files at the tags they name, read that day; none raises the oldest versions.

| Program | Feature the window uses | First version | Source |
|---|---|---|---|
| tmux | `-S socket-path` and `-f file` (`-f /dev/null`); Neovim's Lua also runs `tmux -S`; `-V` (the check of the version) | 1.0 or earlier | `CHANGES` "FROM 0.8 TO 0.9" describes `-S` with `-L` and adds `-V` in a dated entry; `-f` is not named there, and `tmux.c` at tag 1.0 takes both |
| tmux | `new-session`, `attach-session`, `has-session`, `kill-session` (quitting ends the session, and the server with it), `set-option -g` and `-s`, a pane that closes when its program ends (`remain-on-exit` off, the default) | 1.0 or earlier | `CHANGES` "FROM 0.8 TO 0.9", dated entries |
| tmux | A program given as several arguments runs without a shell (`new-session`, `new-window`, `respawn-pane`) | 2.0 | `CHANGES` "FROM 1.9a TO 2.0" ("understand multiple arguments", which names all three); that no shell runs then is from `man tmux` 3.6, "shell-command" |
| tmux | `prefix None` | 2.2 | Not in `CHANGES`. `key-string.c` reads `None` at tag 2.2 and not at tag 2.1 |
| tmux | `unbind-key -a -T` with the tables `prefix`, `root`, `copy-mode` and `copy-mode-vi` (no default keys) | 2.4 | `-a`: `CHANGES` "FROM 1.3 TO 1.4"; key tables: "FROM 2.0 TO 2.1", and `cmd-unbind-key.c` takes `-T` at tag 2.1; the tables `copy-mode` and `copy-mode-vi`: "FROM 2.3 TO 2.4", which replaces `emacs-copy` and `vi-copy` with them |
| tmux | `bind-key -n` (keys without a prefix) | 1.0 or earlier | Not in `CHANGES`; `cmd-bind-key.c` takes `-n` at tag 1.0 |
| tmux | Formats `#{…}` with `#{?…}` conditionals | 1.6 | `CHANGES` "FROM 1.5 TO 1.6" |
| tmux | User options `@name` | 1.8 | `CHANGES` "FROM 1.7 TO 1.8" |
| tmux | Pane options with `set-option -p` (the session of each pane's code, its title, and the id of its Neovim's process) | 3.0 | `CHANGES` "FROM 2.9 TO 3.0" |
| tmux | `status-format` (the key line) | 2.9 | `CHANGES` "FROM 2.8 TO 2.9" |
| tmux | `#[align=left list=on]` with `#[list=right-marker]` (the key line and the code's title cut with `…`) | 2.9 | `CHANGES` "FROM 2.8 TO 2.9" adds "align" and "list" to the `#[]` syntax; `style.c` at tag 2.9 reads `right-marker` |
| tmux | `#{window_zoomed_flag}` (the list's width waits for the end of full screen) | 2.0 | Not in `CHANGES`; `format.c` has it at tag 2.0 and not at tag 1.9 |
| tmux | `if-shell -F` (whether one pane fills the window now) | 2.0 | `CHANGES` "FROM 1.9a TO 2.0" |
| tmux | `set-hook -w` with `window-layout-changed`, a hook of one window (the list's width, once full screen ends, and the heights of the code and the agent; issue #10) | **3.2** | `CHANGES` "FROM 3.1c TO 3.2", which makes it a window option; `cmd-set-option.c` gives `set-hook` no `-w` at tag 3.1 |
| tmux | A hook as a list, `window-layout-changed[1]` (the width and the heights wait side by side; issue #10) | 3.0 | `CHANGES` "FROM 2.9 TO 3.0" ("Hooks are now stored in the options tree as array options") |
| tmux | `status-style`, `pane-border-style`, `pane-active-border-style` (grey lines, the teal line of the focus) | 1.9 | `CHANGES` "FROM 1.8 TO 1.9" (the `-style` options) |
| tmux | `pane-border-status` `top` for every pane, and one global `pane-border-format` that reads pane options (each pane's title bar; issue #125) | 2.3 | `CHANGES` "FROM 2.2 TO 2.3"; `options-table.c` has `pane-border-format` at tag 2.3 |
| tmux | A colour such as `#26CEB4` in a style | 1.5 | `CHANGES` "FROM 1.4 TO 1.5" (mapped to the nearest of 256 colours); drawn as 24-bit colour from 2.2 where tmux knows the outer terminal has it, "FROM 2.1 TO 2.2" |
| tmux | `new-window -d -P -F '#{pane_id}'` (a hidden window for each Neovim) | 1.7 | `-P` and pane ids: `CHANGES` "FROM 1.4 TO 1.5"; `-F` is not named in `CHANGES` for `new-window`, and `cmd-new-window.c` takes it at tag 1.7 |
| tmux | `respawn-pane -k -c` (Neovim replaces the program a new pane starts with, once the pane's number is known) | 2.6 | `respawn-pane` with `-k`: `CHANGES` "FROM 1.4 TO 1.5"; `cmd-respawn-pane.c` takes `-k` at tag 1.5; `-c`: `CHANGES` "FROM 2.5 TO 2.6" |
| tmux | `kill-pane -t` | 1.0 or earlier | `CHANGES` "FROM 0.8 TO 0.9", dated entries |
| tmux | `join-pane -d -h -s -t` (the first code beside the list) | 1.2 | `CHANGES` "FROM 1.1 TO 1.2"; `cmd-join-pane.c` takes `-d`, `-h`, `-s`, `-t` at tag 1.2 |
| tmux | `swap-pane -d -s -t` (show another session's code) | 1.5 or earlier | Not dated in `CHANGES`; `cmd-swap-pane.c` takes `-d`, `-s`, `-t` at tag 1.5 |
| tmux | `select-pane -t`, leaving full screen when the focus moves to another pane | 1.8 | `-t`: `CHANGES` "FROM 0.8 TO 0.9", dated entries; full screen came with `resize-pane -Z` in "FROM 1.7 TO 1.8", and `cmd-select-pane.c` unzooms before it selects another pane at tag 1.8 and at every tag up to 3.0; from 3.1 it does unless `-Z` is given |
| tmux | `resize-pane -x` (the list's width) and `resize-pane -Z` (`alt-s`) | 1.8 | `CHANGES` "FROM 1.7 TO 1.8" |
| tmux | `display-message -p` with `#{window_width}` and `#{window_panes}` (the list's width, and whether code is shown) | 1.7 | `-p`: `CHANGES` "FROM 1.1 TO 1.2"; `format.c` has `window_panes` at tag 1.7 and not at tag 1.6 |
| tmux | `list-panes -s -F` (every pane of aphelion's session, also in the hidden windows) | 1.7 | `CHANGES` "FROM 1.6 TO 1.7"; `cmd-list-panes.c` takes `-s` and `-F` at tag 1.7 |
| tmux | `split-window -h -b` and `new-window -t` (a list that ended is started again left of the code, or in a window of its own) | 2.0 | `-b`: `CHANGES` "FROM 1.9a TO 2.0"; `new-window -t`: `cmd-new-window.c` takes it at tag 1.0 |
| tmux | `exit-empty` (the server keeps an error of the list until `aphelion tui` has read it) | 2.7 | `CHANGES` "FROM 2.6 TO 2.7" |
| tmux | `show-options -sqv`, `set-option -s -u`, `list-clients -t` and `detach-client -s` (the list's error, and the terminals it goes to) | 1.8 | `-q`: `CHANGES` "FROM 1.7 TO 1.8", and `cmd-show-options.c` takes `-v` at tag 1.8 and not at tag 1.7; `list-clients -t` and `detach-client -s`: "FROM 1.4 TO 1.5"; `cmd-set-option.c` takes `-u` at tag 1.5 |
| tmux | `assume-paste-time 0` (an `alt` key that arrives together with typed keys is still aphelion's; issue #10) | 1.8 | `CHANGES` "FROM 1.7 TO 1.8" ("New session option 'assume-paste-time'"); `man tmux`: zero disables it |
| tmux | `set-clipboard on`: passes a program's OSC 52 copy on to the terminal | 2.6 | `CHANGES` "FROM 2.5 TO 2.6", which makes `on` one of three states: send copies out and accept them from programs inside |
| tmux | `escape-time` (Esc in Neovim without a delay, and never taken for alt) | 1.2 | `CHANGES` "FROM 1.1 TO 1.2" |
| tmux | `focus-events on` | 1.9 | `CHANGES` "FROM 1.7 TO 1.8" adds focus notifications without naming the option; `options-table.c` has `focus-events` at tag 1.9 and not at 1.8 |
| tmux | `##` drawn as one `#` in the text of an option that a format shows (a session's name in the code's title) | **3.2** | `CHANGES` "FROM 3.1c TO 3.2" ("Make replacement of ##s consistent when drawing formats, whether followed by [ or not"); `format-draw.c` reads only `#[` at tag 3.1c, and a run of `#` at tag 3.2; tmux 3.1c draws `##(x)` where 3.2a draws `#(x)` (tried 2026-12-26) |
| tmux | A window is sized to the terminal used last (`window-size latest`, the default) | 3.1 | `CHANGES` "FROM 3.0a TO 3.1"; at tag 3.0 the default is `smallest` (`options-table.c`) |
| tmux | Lines that change in the list's pane are drawn right (a fix: with 3.2, parts of old lines stay, in the quit question among others; issue #10) | **3.2a** | Tried 2026-12-26, see "What tests with several versions showed"; `CHANGES` "FROM 3.2 TO 3.2a" names fixes for the scroll region, the likely cause |
| tmux | `remain-on-exit` set for one pane with `set-option -p` (an agent's pane keeps its last screen; issue #10) | 3.1 | Not in `CHANGES`. `options-table.c` gives `remain-on-exit` the scope of a pane, and `server-fn.c` reads it from the pane, at tag 3.1; at tag 3.0 it is a window option only |
| tmux | `set-hook -g` with `pane-exited` (the list hears that a Neovim ended; issue #10) | 2.2 | `CHANGES` "FROM 2.1 TO 2.2", which lists it among the hooks |
| tmux | `set-hook -p` with `pane-died`, a hook of one pane and a list (the list and quitting hear that an agent ended, only where the system gives no handle to wait on its process; issue #10) | **3.2** | `CHANGES` "FROM 3.1c TO 3.2", which makes `pane-died` a pane option; `cmd-set-option.c` gives `set-hook` `-p` at tag 3.2 and not at tag 3.1c |
| tmux | `wait-for` (the list waits for `pane-exited`, and with quitting for an agent's `pane-died`, without a clock; issue #10), and `wait-for -S` keeping a signal that no client waits for yet, so that an end before the wait is not missed | 1.8 | `CHANGES` "FROM 1.7 TO 1.8" ("New command 'wait-for'"); `cmd-wait-for.c` at tag 3.2 keeps such a signal (`woken`) and returns at once to the next wait |
| tmux | `display-message -d 0` (the messages of `alt-n` stay in place of the key line until the next key; issue #10) | **3.2** | `CHANGES` "FROM 3.1c TO 3.2" ("Add a -d option to display-message to set delay"); `cmd-display-message.c` takes `-d` at tag 3.2 |
| tmux | `#{pane_dead}`, `#{pane_pid}`, `#{pane_index}` and `#{pane_height}` (whether an agent ended, its process, `alt-g`, the heights of code and agent; issue #10) | 1.6 | `CHANGES` "FROM 1.5 TO 1.6" adds formats; `format.c` has all four at tag 1.6, the first tag with `format.c` |
| tmux | `#{==:…}` (`alt-g` counts the panes and reads the index of the pane with the focus; issue #10) | 2.4 | `CHANGES` "FROM 2.3 TO 2.4" ("Formats now have simple comparisons") |
| tmux | `if-shell -F -t` (`alt-g` reads whether the pane beside the list is an agent; issue #10) | 2.0 | `-t`: `cmd-if-shell.c` takes it at tag 1.8; `-F`: `CHANGES` "FROM 1.9a TO 2.0" |
| tmux | `send-keys -t` with a key name (`alt-n` handed to the list; issue #10) | 1.0 or earlier | Not in `CHANGES`; `cmd-send-keys.c` takes `-t` and key names at tag 1.0 |
| tmux | `split-window -d -v -P -F '#{pane_id}'` (the agent's pane below new code; issue #10) | 1.7 | `-P`: `CHANGES` "FROM 1.4 TO 1.5"; `cmd-split-window.c` takes `-F` at tag 1.7 and not at tag 1.6 |
| tmux | `join-pane -v` and `-b` (the agent below its code, and new code above an agent; issue #10) | 1.7 | `-v`: `CHANGES` "FROM 1.1 TO 1.2", and `cmd-join-pane.c` takes it at tag 1.2; `-b`: `CHANGES` "FROM 1.6 TO 1.7" |
| tmux | `resize-pane -y` (the code and the agent share the height; issue #10) | 1.8 | `CHANGES` "FROM 1.7 TO 1.8" ("resize-pane learnt '-x' and '-y'") |
| tmux | `set-option -q` (an option that the running tmux may not know, `remain-on-exit-format`, is set without an error; issue #10) | 1.7 | `CHANGES` "FROM 1.6 TO 1.7" ("set-option learns -q"); `cmd-set-option.c` at tag 3.2 returns without an error for an option it does not know when `-q` is given |
| tmux | A colour of the 256-colour palette in a style, `colour247` (the grey lines and key line; issue #123) | 1.0 or earlier | `CHANGES`, 8 September 2008 ("256 colour support"); `colour_fromstring` in `colour.c` takes it at tag 3.2 |
| tmux | `-2`, the client flag that makes tmux take the terminal for one with 256 colours (issue #123) | 1.0 or earlier | `CHANGES`, 25 September 2008; `tmux.c` at tag 3.2 adds the feature `256` for it |
| tmux | `list-clients -t -F '#{client_termfeatures}'` (whether every terminal that shows the window has 256 colours; issue #123) | 3.2 | `-F`: `CHANGES` "FROM 1.6 TO 1.7"; `client_termfeatures` is not named in `CHANGES`, and `format.c` has it at tag 3.2 and not at tag 3.1c |
| tmux | `set-hook -g` with `client-attached` and `client-detached`, each signalling a `wait-for` channel (the list hears that a terminal came or left; issue #123) | 2.2 | `CHANGES` "FROM 2.1 TO 2.2", which lists both among the hooks; `server_client_lost` in `server-client.c` at tags 3.2a and 3.6 takes the client off the list of clients before `client-detached` runs |
| Neovim | `--listen {addr}` | 0.3.0 or earlier | `runtime/doc/starting.txt` at tag v0.3.0; older versions not checked |
| Neovim | `--cmd {command}` | 0.3.0 or earlier | `runtime/doc/starting.txt` at tag v0.3.0 (from Vim); older versions not checked |
| Neovim | `--server {addr}` with `--remote-expr {expr}` (the quit question) and `--remote-send {keys}` (`:qa!` for a Neovim that did not answer) | **0.7.0** | Release notes v0.7.0, "remote: add basic --remote support"; `runtime/doc/remote.txt` at tag v0.7.0 is the first to document `--server`, and documents `--remote-send` |
| Neovim | The answer of `--remote-expr`, read from stdout, or from stderr when stdout is empty | **0.7.0** | As `--remote-expr` above. Neovim prints the answer on stdout from 0.9.2 on (release notes v0.9.2, "remote: Make --remote-expr print to stdout") and on stderr before (tried with 0.7.0 and 0.9.0 on 2026-12-26); read from stdout alone, it would need 0.9.2 |
| Neovim | `:lua {chunk}` given with `--cmd`, the chunk one Lua string on one line run with Lua 5.1's `loadstring` | 0.3.0 or earlier | `runtime/doc/if_lua.txt` at tag v0.3.0 (`:lua`); `runtime/doc/lua.txt` at tag v0.7.0: "The Lua 5.1 language is builtin and always available"; `loadstring` is in Lua 5.1's basic functions; older versions not checked |
| Neovim | `vim.keymap.set` with `desc` | **0.7.0** | Release notes v0.7.0, "lua: add vim.keymap"; `runtime/doc/api.txt` at tag v0.7.0 names "desc" among the options of a mapping |
| Neovim | `vim.api.nvim_create_autocmd` (`VimEnter`, `once`) | **0.7.0** | Release notes v0.7.0, "api: add api and lua autocmds"; `runtime/doc/api.txt` at tag v0.7.0 documents `once` |
| Neovim | `vim.schedule`, `vim.fn`, `vim.bo[buf]`, `vim.cmd` (`wincmd` to the next split) | 0.5.0 | `runtime/doc/lua.txt` at tag v0.5.0, which documents `vim.cmd()`, not in `if_lua.txt` at tag v0.4.0; `vim.bo` takes a buffer number in `runtime/lua/vim/_meta.lua` at tag v0.5.0 |
| Neovim | `$NVIM_LOG_FILE` (aphelion's own `nvim --version` and calls over a socket log to `/dev/null`) | 0.7.0 or earlier | `runtime/doc/starting.txt` at tag v0.7.0, "LOG FILE"; older versions not checked |
| Neovim | `vim.api.nvim_list_bufs`, `vim.api.nvim_buf_get_name` | 0.3.0 or earlier | `runtime/doc/api.txt` at tag v0.3.0; older versions not checked |
| Neovim | `vim.fn.winnr('h')` and `vim.fn.winnr('l')` (is there a split to the left or right) | 0.4.0 | `runtime/doc/eval.txt` documents `{N}h` and `{N}l` at tag v0.4.0 and not at v0.3.0 |
| Neovim | `vim.fn.system` with a list (runs `tmux` without a shell) | 0.3.0 or earlier | `runtime/doc/eval.txt` at tag v0.3.0: `{cmd}` "is treated exactly as in jobstart()"; older versions not checked |
| Neovim | `vim.fn.json_encode` and `luaeval()` (the answer about unsaved files), `execute()` (`:qa!` for a Neovim that answered) | 0.3.0 or earlier | `runtime/doc/eval.txt` at tag v0.3.0; older versions not checked |
| Neovim | `vim.fn.getpid()` (the process id each Neovim stores in its pane option, which quitting kills) | 0.3.0 or earlier | `runtime/doc/eval.txt` at tag v0.3.0 (from Vim); older versions not checked |
| Neovim | `vim.fn.fnamemodify` with `:~` and `:.` (the names of unsaved files) | 0.3.0 or earlier | `runtime/doc/cmdline.txt` at tag v0.3.0, "filename-modifiers"; older versions not checked |

Three features are used only where tmux has them, so they raise no version:

- `remain-on-exit-format` set empty for an agent's pane (3.3, `CHANGES` "FROM 3.2a TO 3.3", "Add remain-on-exit-format"), so that tmux's own line about the ended pane does not push its first line out. It is set with `set-option -q`, which tmux 3.2a ignores; there that one line is lost (issue #10, design.md D5 of its change).
- tmux's answer to the list's questions for the terminal's text colour and background, OSC 10 and 11, with those of the terminal that shows the window (3.4, `CHANGES` "FROM 3.3a TO 3.4", "Query the client terminal for foreground and background colours"). Before, the list never learns them, and quiet text stays in the normal text colour (requirement "Quiet text falls back to the normal text colour"; draft ADR 0050).
- tmux's report to a pane that it has learned the terminal's background, mode 2031 (3.6, `CHANGES` "FROM 3.5a TO 3.6", "Add mode 2031 support"). Before, over a slow connection, the list learns the colours with the next key press (draft ADR 0050).

### What tests with several versions showed

On 2026-12-26 the window's tests ran with tmux 3.2, 3.3a, 3.4, 3.5 and 3.6, built from the release tarballs of github.com/tmux/tmux, and with the packages of Ubuntu 22.04 (3.2a-4ubuntu0.2) and 24.04 (3.4-1ubuntu0.3). The tarball of 3.2a gives a detached session 80 by 24 whatever `new-session -x -y` says, so the tests, which made their terminal that way, ran with Ubuntu's 3.2a. Since issue #133 the tests also give their terminal its size with `resize-window` before its program starts, so they run with the tarball's 3.2a too. The layout came out the same with each. What differs, or what the window must not rely on:

- **tmux up to 3.5a, built with utempter, can miss that a program has ended.** When a program closes its terminal, tmux runs utempter's helper, and libutempter sets SIGCHLD to its default meanwhile (`execute_helper` in its `iface.c`), so a SIGCHLD that arrives then is lost. The pane reads `pane_dead` 1, but `pane-died` does not run and the process stays a zombie until another child of tmux ends. tmux 3.6 sends itself SIGCHLD afterwards (`server_destroy_pane` in `server-fn.c`; not at tag 3.5a). Ubuntu builds tmux with `--enable-utempter` (`debian/rules` of 3.4-1ubuntu0.3). So the window waits for no `pane-died` where it can wait on the process itself, neither in the list nor on quitting. Where it cannot, as on macOS, `pane-died` told of each of 20 ends with 3.2a, 3.3a, 3.4, 3.5 and 3.6 built without utempter, and missed one within three with Ubuntu's 3.2a and 3.4. `pane-exited` of a pane without `remain-on-exit` runs all the same, because it needs no exit status.
- **tmux 3.2 often draws the list wrongly in places**: parts of old lines stay in the quit question, with Neovim 0.7.0, 0.8.3, 0.9.5 and 0.11.6 alike, more or less often with the moment. Two tests of the quit question's text failed for it in 41 of 64 runs with 3.2 and in none of 64 with Ubuntu's 3.2a, 16 with each of these versions of Neovim. The `CHANGES` of 3.2a ("FROM 3.2 TO 3.2a") names fixes for the scroll region, which is the likely cause. The owner therefore raised the oldest tmux to 3.2a (2026-12-26) rather than keep 3.2 with this fault, and the tests no longer have to pass with 3.2.
- **tmux before 3.4 ends when it passes a copy on to the terminal, if it runs with ncurses 6.4-20230424 or newer**: 3.4 uses `tparm_s` for it (`CHANGES` "FROM 3.3a TO 3.4"). With ncurses 6.3 the copy works in 3.2, 3.2a and 3.3a. aphelion can do nothing about such a build.
- **tmux 3.4 as released can crash as the window ends, seen only on one processor**: `aphelion tui` then says `[server exited unexpectedly]` and exits with status 1, after every Neovim and agent has ended. It frees a window twice (`window_remove_ref`, called by `notify_callback`). It happened in 14 of 540 quits of the tests on one processor, before issue #10's last fixes in 4 of 540, and in none of 180 each with 3.3a, 3.5, 3.6 and Ubuntu's own build of 3.4, nor with four processors. aphelion does not work around it.
- **tmux tells a program its new size at once, but the next one only 250 ms later** (`server_client_check_pane_resize` in `server-client.c`, 3.2 to 3.6). A size message can therefore reach the list late and put right what was wrong until then, on a fast machine and not on a slow one. The window's layout must be right without it.
- **tmux takes keys less than 1 ms apart for pasted and then ignores its own keys** (`assume-paste-time`, on by default in 3.2 to 3.6). `a`, `b` and `alt-w` sent together left the focus where it was with each version, and moved it with the option at 0. The window's tests lost an `alt` key that way now and then, and so could a user whose keys arrive together over a slow connection. The window therefore sets it to 0. The other side: the bytes of an `alt` key of aphelion's inside a paste that the terminal does not mark as one now count as that key.
- **A new line of the terminal goes to the first pane**, the code, each time (`layout_resize_adjust` in `layout.c`, 3.2 to 3.6), so the list shares the height again after each new size.

Features the window does not use, because they would raise the oldest versions: in tmux, `pane-border-format` set for one pane (3.3, "FROM 3.2a TO 3.3"); in Neovim, `vim.cmd.<command>` (0.8.0, release notes "lua: Allow vim.cmd to be indexed") and `vim.system` (0.10.0, `news-0.10.txt`).

When the implementation uses a feature that is not in the table, or does not use one that is, the table changes with it, and so may the oldest versions. The code keeps the two versions in one place, which the check of `aphelion tui` reads and `docs/tui.md` quotes.

### Consequences

- Good, because no one picks a version, and the check and the documentation read the same table.
- Good, because a user with an old tmux or Neovim hears which version is needed before anything starts.
- Bad, because the table must be kept in step with the features the code uses; review of each change to the window checks it.
- Bad, because a version may introduce a feature with a bug that a later version fixed; such a case adds a row that names the fix.

### Confirmation

- A test runs the check of `aphelion tui` with a fake `tmux` and a fake `nvim` that report the version just below each minimum and the minimum itself.
- Review of each change to the window: a new tmux or Neovim feature has a row.
- The CI job runs the window's tests with the versions it installs, on 2026-12-26 tmux 3.4 and Neovim 0.9.5; the owner decides later whether CI also runs the minimum versions.

## Pros and cons of the options

### The newest feature used

- Good, because the numbers follow from the code.
- Bad, because a changelog can be wrong or vague about when a feature arrived.

### Oldest supported distribution releases

- Good, because most users install tmux and Neovim from their distribution.
- Bad, because such a release may lack a feature the window needs, and the choice of distributions is itself a pick.

### Only tested versions

- Good, because they are known to work.
- Bad, because users with older versions that would work are turned away, and the minimum moves whenever a developer upgrades.

## More information

- ADR 0022, "Open decisions"; ADR 0001.
- Issue #79, "Open decisions".
- Change folder `openspec/changes/79-tui-one-window-with-the-sessions-and-your-code-in-neovim/design.md`, OD 3.
- tmux `CHANGES`: https://raw.githubusercontent.com/tmux/tmux/master/CHANGES, and tmux's source files at the tags named in the table (read 2026-12-25).
- Neovim release notes: https://github.com/neovim/neovim/releases (v0.4.0 to v0.11.0), `runtime/doc/news-0.9.txt` to `news-0.11.txt`, and the help files at the tags named in the table (read 2026-12-25).
- libutempter 1.2.1, `iface.c`, and Ubuntu's source package of tmux 3.4-1ubuntu0.3, `debian/rules` (read 2026-12-26).
- `tmux -V` reports `tmux 3.6` and `nvim --version` reports `NVIM v0.11.6` on megatron (checked 2026-12-25).
