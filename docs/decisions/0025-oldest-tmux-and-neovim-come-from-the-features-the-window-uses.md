---
title: "The oldest tmux and Neovim that aphelion accepts come from the features the window uses"
status: proposed
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #79, 2026-12-25
---

# 0025 The oldest tmux and Neovim that aphelion accepts come from the features the window uses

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

**The oldest versions `aphelion tui` accepts are tmux 3.1 and Neovim 0.7.0.** tmux 3.1 is set by one feature: it is the first tmux that sizes a window to the terminal used last, which the window relies on when two terminals show it. Neovim 0.7.0 is set by three: `vim.keymap.set`, Lua autocommands with `vim.api.nvim_create_autocmd`, and `--server` with `--remote-expr`.

The table lists every tmux and Neovim feature the window of #79 uses (design.md of the change, D1 to D5), the first version that has it, and where that version comes from. `CHANGES` is tmux's upstream changelog (https://raw.githubusercontent.com/tmux/tmux/master/CHANGES); a section is named by its heading, such as "FROM 3.0a TO 3.1". The oldest entries of `CHANGES`, from 2008 and 2009, are dated, not versioned, and sit under its last heading, "FROM 0.8 TO 0.9"; a feature named only there is given as "1.0 or earlier". Neovim's `news` files start with 0.9, so older Neovim versions come from the release notes on GitHub (https://github.com/neovim/neovim/releases) and from the help files at a release's tag. Where a changelog does not name a feature, the row says so and gives the oldest source file, at a release's tag, that has it; versions before that were not checked, which the row says too. Every source was read on 2026-12-25.

| Program | Feature the window uses | First version | Source |
|---|---|---|---|
| tmux | `-S socket-path` and `-f file` (`-f /dev/null`); Neovim's Lua also runs `tmux -S` | 1.0 or earlier | `CHANGES` "FROM 0.8 TO 0.9" describes `-S` with `-L`; `-f` is not named there, and `tmux.c` at tag 1.0 takes both |
| tmux | `new-session -d`, `attach-session`, `has-session`, `kill-session` (quitting ends the session, and the server with it), `set-option -g`, `remain-on-exit off` | 1.0 or earlier | `CHANGES` "FROM 0.8 TO 0.9", dated entries |
| tmux | `new-session -x -y` (the size of a session started without a client) | 1.5 | `CHANGES` "FROM 1.4 TO 1.5" |
| tmux | A program given as several arguments runs without a shell (`new-session`, `new-window`) | 2.0 | `CHANGES` "FROM 1.9a TO 2.0" ("understand multiple arguments"); that no shell runs then is from `man tmux` 3.6, "shell-command" |
| tmux | `new-window -e` (a variable for the started program) | 3.0 | `CHANGES` "FROM 2.9 TO 3.0" |
| tmux | `prefix None` | 2.2 | Not in `CHANGES`. `key-string.c` reads `None` at tag 2.2 and not at tag 2.1 |
| tmux | `unbind-key -a -T root` (no default keys) | 2.1 | `-a`: `CHANGES` "FROM 1.3 TO 1.4"; key tables: "FROM 2.0 TO 2.1"; `cmd-unbind-key.c` takes `-T` at tag 2.1 |
| tmux | `bind-key -n` (keys without a prefix) | 1.0 or earlier | Not in `CHANGES`; `cmd-bind-key.c` takes `-n` at tag 1.0 |
| tmux | `if-shell -F` | 2.0 | `CHANGES` "FROM 1.9a TO 2.0" |
| tmux | Formats `#{…}` with `#{?…}` conditionals | 1.6 | `CHANGES` "FROM 1.5 TO 1.6" |
| tmux | `#{==:…}` comparisons | 2.4 | `CHANGES` "FROM 2.3 TO 2.4" |
| tmux | User options `@name` | 1.8 | `CHANGES` "FROM 1.7 TO 1.8" |
| tmux | Pane options with `set-option -p` (the kind and title of each pane, and the id of its Neovim's process) | 3.0 | `CHANGES` "FROM 2.9 TO 3.0" |
| tmux | `status-format` (the key line) | 2.9 | `CHANGES` "FROM 2.8 TO 2.9" |
| tmux | `#[align=left list=on]` with `#[list=right-marker]` (the key line and the code's title cut with `…`) | 2.9 | `CHANGES` "FROM 2.8 TO 2.9" adds "align" and "list" to the `#[]` syntax; `style.c` at tag 2.9 reads `right-marker` |
| tmux | `#{window_zoomed_flag}` (the list sets no width in full screen) | 2.0 | Not in `CHANGES`; `format.c` has it at tag 2.0 and not at tag 1.9 |
| tmux | `status-style`, `pane-border-style`, `pane-active-border-style` (grey lines, the teal line of the focus) | 1.9 | `CHANGES` "FROM 1.8 TO 1.9" (the `-style` options) |
| tmux | `pane-border-status top` and one global `pane-border-format` that reads a pane option (the code's title) | 2.3 | `CHANGES` "FROM 2.2 TO 2.3"; `options-table.c` has `pane-border-format` at tag 2.3 |
| tmux | A colour such as `#26CEB4` in a style | 1.5 | `CHANGES` "FROM 1.4 TO 1.5" (mapped to the nearest of 256 colours); drawn as 24-bit colour from 2.2 where tmux knows the outer terminal has it, "FROM 2.1 TO 2.2" |
| tmux | `new-window -d -P -F '#{pane_id}' -c <folder>` (a hidden window for each Neovim) | 1.9 | `-P` and pane ids: `CHANGES` "FROM 1.4 TO 1.5"; `-c`: "FROM 1.8 TO 1.9"; `-F` is not named in `CHANGES` for `new-window`, and `cmd-new-window.c` takes it at tag 1.7 |
| tmux | `respawn-pane -k -c` (Neovim replaces the program a new pane starts with, once the pane's number is known) | 2.6 | `respawn-pane` with `-k`: `CHANGES` "FROM 1.4 TO 1.5"; `cmd-respawn-pane.c` takes `-k` at tag 1.5; `-c`: `CHANGES` "FROM 2.5 TO 2.6" |
| tmux | `kill-pane -t` | 1.0 or earlier | `CHANGES` "FROM 0.8 TO 0.9", dated entries |
| tmux | `join-pane -h -s -t` (the first code beside the list) | 1.2 | `CHANGES` "FROM 1.1 TO 1.2"; `cmd-join-pane.c` takes `-h`, `-s`, `-t` at tag 1.2 |
| tmux | `swap-pane -d -s -t` (show another session's code) | 1.5 or earlier | Not dated in `CHANGES`; `cmd-swap-pane.c` takes `-d`, `-s`, `-t` at tag 1.5 |
| tmux | `break-pane -d -s` | 2.1 | `-d`: `cmd-break-pane.c` at tag 1.5; `-s`: not in `CHANGES`, `cmd-break-pane.c` takes it at tag 2.1 and not at 2.0 |
| tmux | `select-pane -L`, `-R`, `-t`, leaving full screen when the focus moves | 2.2 | `-L`/`-R`: `CHANGES` "FROM 1.2 TO 1.3"; unzoom on `select-pane -LRUD`: "FROM 2.1 TO 2.2". That `-t` also unzooms is only implied by "FROM 3.0a TO 3.1", which adds `-Z` "to preserve zoomed state"; `cmd-select-pane.c` at tag 3.1 unzooms for `-t` without `-Z`; older versions not checked |
| tmux | `resize-pane -x` (the list's width) and `resize-pane -Z` (`alt-s`) | 1.8 | `CHANGES` "FROM 1.7 TO 1.8" |
| tmux | `display-message -p` | 1.2 | `CHANGES` "FROM 1.1 TO 1.2" |
| tmux | `list-panes -F` | 1.7 | `CHANGES` "FROM 1.6 TO 1.7" |
| tmux | `set-clipboard on`: passes a program's OSC 52 copy on to the terminal | 2.6 | `CHANGES` "FROM 2.5 TO 2.6", which makes `on` one of three states: send copies out and accept them from programs inside |
| tmux | `focus-events on` | 1.9 | `CHANGES` "FROM 1.7 TO 1.8" adds focus notifications without naming the option; `options-table.c` has `focus-events` at tag 1.9 and not at 1.8 |
| tmux | A window is sized to the terminal used last (`window-size latest`, the default) | **3.1** | `CHANGES` "FROM 3.0a TO 3.1"; at tag 3.0 the default is `smallest` (`options-table.c`) |
| Neovim | `--listen {addr}` | 0.3.0 or earlier | `runtime/doc/starting.txt` at tag v0.3.0; older versions not checked |
| Neovim | `--cmd {command}` | 0.3.0 or earlier | `runtime/doc/starting.txt` at tag v0.3.0 (from Vim); older versions not checked |
| Neovim | `--server {addr}` with `--remote-expr {expr}` (the quit question) and `--remote-send {keys}` (`:qa!` for a Neovim that did not answer) | **0.7.0** | Release notes v0.7.0, "remote: add basic --remote support"; `runtime/doc/remote.txt` at tag v0.7.0 is the first to document `--server`, and documents `--remote-send` |
| Neovim | `:lua {chunk}` given with `--cmd`, the chunk one Lua string on one line run with Lua 5.1's `loadstring` | 0.3.0 or earlier | `runtime/doc/if_lua.txt` at tag v0.3.0 (`:lua`); `runtime/doc/lua.txt` at tag v0.7.0: "The Lua 5.1 language is builtin and always available"; `loadstring` is in Lua 5.1's basic functions; older versions not checked |
| Neovim | `vim.keymap.set` with `desc` | **0.7.0** | Release notes v0.7.0, "lua: add vim.keymap"; `runtime/doc/api.txt` at tag v0.7.0 names "desc" among the options of a mapping |
| Neovim | `vim.api.nvim_create_autocmd` (`VimEnter`, `once`) | **0.7.0** | Release notes v0.7.0, "api: add api and lua autocmds"; `runtime/doc/api.txt` at tag v0.7.0 documents `once` |
| Neovim | `vim.schedule`, `vim.fn`, `vim.bo[buf]` | 0.5.0 | `runtime/doc/lua.txt` at tag v0.5.0; `vim.bo` takes a buffer number in `runtime/lua/vim/_meta.lua` at tag v0.5.0 |
| Neovim | `vim.api.nvim_list_bufs`, `vim.api.nvim_buf_get_name` | 0.3.0 or earlier | `runtime/doc/api.txt` at tag v0.3.0; older versions not checked |
| Neovim | `vim.fn.winnr('h')` and `vim.fn.winnr('l')` (is there a split to the left or right) | 0.4.0 | `runtime/doc/eval.txt` documents `{N}h` and `{N}l` at tag v0.4.0 and not at v0.3.0 |
| Neovim | `vim.fn.system` with a list (runs `tmux` without a shell) | 0.3.0 or earlier | `runtime/doc/eval.txt` at tag v0.3.0: `{cmd}` "is treated exactly as in jobstart()"; older versions not checked |
| Neovim | `vim.fn.json_encode` and `luaeval()` (the answer about unsaved files), `execute()` (`:qa!` for a Neovim that answered) | 0.3.0 or earlier | `runtime/doc/eval.txt` at tag v0.3.0; older versions not checked |
| Neovim | `vim.fn.getpid()` (the process id each Neovim stores in its pane option, which quitting kills) | 0.3.0 or earlier | `runtime/doc/eval.txt` at tag v0.3.0 (from Vim); older versions not checked |
| Neovim | `vim.fn.fnamemodify` with `:~` and `:.` (the names of unsaved files) | 0.3.0 or earlier | `runtime/doc/cmdline.txt` at tag v0.3.0, "filename-modifiers"; older versions not checked |

Features the window does not use, because they would raise the oldest versions: in tmux, `new-session -e` (3.2, "FROM 3.1c TO 3.2"), `terminal-features` (3.2, same section) and `pane-border-format` set for one pane (3.3, "FROM 3.2a TO 3.3"); in Neovim, `vim.cmd.<command>` (0.8.0, release notes "lua: Allow vim.cmd to be indexed") and `vim.system` (0.10.0, `news-0.10.txt`).

When the implementation uses a feature that is not in the table, or does not use one that is, the table changes with it, and so may the oldest versions. The code keeps the two versions in one place, which the check of `aphelion tui` reads and `docs/tui.md` quotes.

### Consequences

- Good, because no one picks a version, and the check and the documentation read the same table.
- Good, because a user with an old tmux or Neovim hears which version is needed before anything starts.
- Bad, because the table must be kept in step with the features the code uses; review of each change to the window checks it.
- Bad, because a version may introduce a feature with a bug that a later version fixed; such a case adds a row that names the fix.

### Confirmation

- A test runs the check of `aphelion tui` with a fake `tmux` and a fake `nvim` that report the version just below each minimum and the minimum itself.
- Review of each change to the window: a new tmux or Neovim feature has a row.
- The CI job runs the window's tests with the versions it installs; the owner decides later whether CI also runs the minimum versions.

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
- `tmux -V` reports `tmux 3.6` and `nvim --version` reports `NVIM v0.11.6` on megatron (checked 2026-12-25).
