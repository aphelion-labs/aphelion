# Design

## Context

See proposal.md, "Why". The owner decided on issue #111 (2026-12-26) that `alt-w` goes to the list from anywhere, and asked that the Neovims end one after another, that a hanging one does not cost the others their history, and that the design says what `alt-w` does elsewhere. Everything below marked "checked" was run on this machine on 2026-12-26 with tmux 3.6 and Neovim 0.11.6, and again in an Ubuntu 24.04 container with tmux 3.4 and Neovim 0.9.5, the versions CI installs (`.github/workflows/ci.yml`). The oldest versions of draft ADR 0025, tmux 3.2 and Neovim 0.7.0, were checked in their source only where this says so.

## Goals / Non-Goals

**Goals:**

- One key reaches the list whatever the pane in front does, and the quit question from there.
- Quitting keeps the history of every Neovim that can end, and leaves no temporary ShaDa file.
- A Neovim counts as ended only when its process has ended.

**Non-Goals:**

- Letting the user choose the key; that is #82.
- Ordering Neovims that aphelion did not start.

## Decisions

### D1. alt-w is a key of aphelion's own tmux server

`alt-w` is one more entry of the key table in `internal/window/keys.go`, bound in tmux's root table as `M-w select-pane -t aphelion:0.0`, as `alt-s` is bound to `resize-pane -Z`. tmux runs it before any pane reads a key, so a Neovim in a loop, in a prompt or in insert mode cannot keep it.

- From the code, `select-pane` moves the focus to the list, and moving the focus ends full screen, as `ctrl-h` does (requirement "alt-s is full screen and back").
- In the list, `select-pane` on the pane that has the focus already returns before it touches full screen: `if (wp == activewp) return` comes before `window_push_zoom` in `cmd_select_pane_exec` of tmux's `cmd-select-pane.c`, read at the tags 3.2 and 3.4. Checked with tmux 3.6 through an attached client: `alt-w` in the list in full screen keeps full screen. So no `if-shell` guard is needed.
- The list never receives `alt-w`. Its key map has a binding for it only so that the `?` help lists it; like `alt-s`, that binding matches no key the list gets.
- The key line names `alt-w list` with the focus in the code and not in the list, where it does nothing. The help says "move to the list from the code, whatever runs there".

### D2. What alt-w does elsewhere

| Where | `alt-w` by default | Source |
|---|---|---|
| Neovim, normal mode | nothing: no default mapping | checked: `nvim --clean`, `:map <M-w>`, `:map! <M-w>` and `:tmap <M-w>` say "No mapping found" |
| Neovim, insert and command-line mode | `Esc` then `w`, when the chord is not mapped | `:help i_ALT` ("ALT (\|META\|) may act like <Esc> if the chord is not mapped. For example <A-x> acts like <Esc>x if <A-x> does not have an insert-mode mapping.") and `:help c_ALT`, in the installed runtime |
| bash, readline's emacs mode | nothing | checked with bash 5.3.9 and `INPUTRC=/dev/null`: `bind -p` binds `\eW` to `do-lowercase-version` and nothing to `\ew`; `copy-region-as-kill` and `kill-region` are not bound to any keys |
| zsh, emacs mode | `copy-region-as-kill` | zsh's `Doc/Zsh/zle.yo`: "copy-region-as-kill (ESC-W ESC-w) (unbound) (unbound)"; zsh is not installed here |
| Emacs | `kill-ring-save`, copy the region | GNU Emacs manual, "Other Kill Commands"; Emacs is not installed here |
| tmux | `copy-pipe-and-cancel` in the `copy-mode` (emacs) table, nothing in the root table | checked: `tmux -f /dev/null list-keys`; aphelion's server unbinds the copy-mode tables (`settings` in `window.go`), and the user's tmux has no root binding for it |
| Claude Code | dismisses or restores the word `ultracode` in the current prompt; lost, and accepted by the owner, because Backspace right after the word dismisses it too | code.claude.com/docs/en/keybindings and /workflows, checked 2026-12-26 |
| opencode | no default | opencode.ai/docs/keybinds and the program 2.5.1, checked 2026-12-26 |

The cost: no program in the window gets `alt-w` any more, so zsh's and Emacs's copy and a user's own `<M-w>` mapping in Neovim do not work there. As with `alt-s`, `Esc` followed by `w` within the server's escape-time of 10 ms counts as `alt-w` (draft ADR 0023, "Server"; `TestEscapeThenS` shows that a typist's `Esc` and next key are two keys).

### D3. When a Neovim has ended

Until now `End` returned when `:qa!` returned. That is also when Neovim refuses to quit: checked, with a `QuitPre` autocommand that closes the window `:qa!` would quit from (Neovim then refuses, `before_quit_autocmds` in `ex_docmd.c`), `--remote-expr "execute('qa!')"` returns 0 and Neovim keeps running. A `QuitPre` autocommand that only throws does not stop `:qa!` (checked).

So `End` first opens a plain connection of its own to the Neovim's socket, sends nothing on it, and reads it until end of file. Neovim closes a channel only as its process ends, in `os_exit` after `getout()`, which writes ShaDa first. No clock is involved (ADR 0001; requirement "The quit question waits for no clock"). When the connection fails, nothing listens on the socket: the Neovim has ended.

Checked:

- With a `VimLeavePre` autocommand that sleeps one second, the end of file comes after that second, and the ShaDa file then holds the entry added before.
- With `strace -f` on Neovim 0.11.6, the server process renames `main.shada.tmp.a` to `main.shada` before it closes the connection.
- With the refusing `QuitPre` above, the connection stays open (4 s, then the experiment gave up), both after `:qa!` as keys and as an expression.

Neovim accepts the connection with `SOCK_CLOEXEC` (seen in the same trace), so no program that Neovim starts holds it open after Neovim has ended. A plugin that calls `rpcnotify(0, …)` sends to every channel, including this one; `End` reads and drops that.

### D4. No Press-ENTER at exit

Neovim quits with `silent! qa!`: `execute('silent! qa!')` over the socket, and `<C-\><C-N>:silent! qa!<CR>` as the keys for one that did not answer the question. `getout()` writes ShaDa and then, `if (did_emsg)`, waits for a key at "Press ENTER"; under `:silent!` an error such as `E137` or `E138` is not shown, and `emsg_multiline` returns before it sets `did_emsg` (`main.c` and `message.c` of Neovim v0.11.6; `:help :silent!`).

Checked with all 26 files `main.shada.tmp.a` to `main.shada.tmp.z` in place, which makes the ShaDa write fail with `E138`: `:qa!<CR>` as keys leaves Neovim at "Press ENTER" with its socket open; `:silent! qa!<CR>` as keys, `execute('qa!')` and `execute('silent! qa!')` end it. A Neovim that refuses to quit still refuses under `silent!` (D3).

### D5. One after another, those that answered first

After `y`, the list ends the Neovims one at a time: it calls `End` for the next only once `End` for the one before has returned, so at most one of them writes the ShaDa file at any moment. First come those that answered the quit question, then those that did not, each in the question's order (the Neovim beside the list first, then those out of sight). A Neovim that answered reads its socket and ends at once; one that did not may be in a prompt, which the quit keys leave, or may hang. Putting those last means a hanging Neovim holds up only others that did not answer either.

While they end, the list names them in that order, the one being ended first, and its last line is `y ends <session> now`.

### D6. The second y ends only the one being ended

While a Neovim has not ended, `y` kills only the one being ended: by the process id it recorded (`Aphelion.record` of `editor.lua`), or by killing its tmux pane while it has recorded none. Its connection then closes, its `End` returns, and the next one ends by itself; each further `y` does the same with the next. This is a new method `Kill` of `tui.Window` and `window.Server`. A process that has ended already is no error.

When `Kill` fails, the list quits as before #111, and closing the window kills every Neovim still there (requirement "Nothing of the window runs after quitting"). This fallback is this change's own choice: an error that the quit question cannot show should not leave the user without a way out.

### D7. A Neovim the user runs outside aphelion

A Neovim that the user runs elsewhere can write the same ShaDa file at the moment aphelion ends one of its own, and the two can still collide. aphelion cannot order a process it did not start, and what Neovim writes belongs to the user's Neovim and its configuration (requirement "The TUI writes only its sockets"). What this change does guarantee: with `silent!`, aphelion's Neovim never waits at a prompt because of such a collision (D4), so the window still closes; and aphelion adds at most one writer at a time, the same as a user who quits one Neovim by hand while another runs.

## Decisions made in this change

- The help's and the key line's words for `alt-w` (D1).
- Quitting when `Kill` fails (D6).
- The e2e test of history uses four Neovims with ten entries each, the size of the owner's measurement on issue #111.

No product constant is added.

## Risks / Trade-offs

- A Neovim that never recorded its process id is ended by killing its pane. From Neovim 0.10 on, its process with the buffers may outlive the pane (`Close` in `quit.go` says why); its connection then stays open, a further `y` finds no pane, and the list quits and closes the window as in D6. Such a Neovim has not run its `--cmd` yet, so this can happen only at its very start.
- Neovim 0.7.0, the oldest version of draft ADR 0025, was not run here. D3 and D4 rest on `getout()` writing ShaDa before the process ends and on `:silent!`, both of which predate it.
- Ending one after another takes as long as the Neovims together take to end instead of the slowest; each writes its ShaDa file in milliseconds.
