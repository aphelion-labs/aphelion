# Design

## Context

See proposal.md for why. Today `aphelion tui` (`cmd/aphelion`) runs the Bubble Tea list of `internal/tui` full-screen in the user's terminal. It reads the hub's socket and nothing else, and a test checks that it writes no file (`internal/tui/writes_test.go`).

ADR 0022 decides the window: tmux arranges it, the editor is the user's own Neovim, aphelion runs a tmux server of its own with no prefix key, tmux and Neovim are required for the window only, and agents and editors keep running when the window closes. ADR 0020 (draft, #72) made the list work in a narrow column with its details below.

The prototype `~/DEV/aphelion-poc/07-one-window/` shows the behaviour the owner tried and liked. It is a reference for behaviour, not code to copy. What this design takes from it: one tmux window with the list on the left; each session's Neovim in a tmux window of its own that is swapped in when the session is opened; a Neovim `--listen` socket per editor to ask it about unsaved edits; `ctrl-h/j/k/l` that go through Neovim's splits first; a key line in tmux's status line. What it leaves: the agent pane, `alt-n`, `alt-x`, `alt-z`, `ctrl-v`, the diff, `ZQ` and all of its placeholder numbers (its README, "Placeholder numbers").

megatron has tmux 3.6 and Neovim 0.11.6 (checked 2026-12-25).

## Goals / Non-Goals

**Goals:**

- The issue's acceptance criteria, with no number that someone picked (ADR 0001). The widths come from the list's rows and from the third of the window that the owner chose (OD 1); nothing waits a fixed time.
- The window works in any folder: without git, without a branch and without tickets. aphelion is a general-purpose tool (owner, 2026-12-25).
- The least that does this ticket, shaped so that #10, #80, #81, #82 and #83 add to it without undoing it.

**Non-Goals:**

- The agent pane, `alt-n`, `alt-x`, `alt-z`, `ctrl-j` and `ctrl-k` (#10).
- What a session changed, the diff (#80). Several sessions side by side and `ctrl-v` (#81). Keys the user can change (#82). Jumping to a session started outside aphelion (#83).
- A read-only live view of a session that runs on another machine (#61, #55; OD 4).
- Anything in the daemon, the hub or the feed.
- A reduced window without tmux or Neovim (ADR 0022 rules it out).

## The window

The sessions are those of the drawings of #72. The local date is 2026-12-25. The first line is tmux's line above the panes, with the title of the code; the last line is the key line. The Neovim is the user's own, so what it shows (line numbers, its status line) is only an example.

### A. 120x36, the code of 9-tui-list open, the focus in the code

The widest row of the list needs 41 columns, and one space after the widest status makes 42, as in #72. A third of 120 columns is 40, and the list's pane takes at most a third (OD 1), so it is 40 wide and the longest name, `Nightly dependency audit`, gives way in its own row, as in drawing A of #72; every status stays whole. The line between the panes takes one column and the code the other 79. The list's pane is narrower than 80 columns, so its details are below the list, as in drawing C of #72; the header's key hint and the branch are cut at the pane's edge with `…`.

```
────────────────────────────────────────┬─ 9-tui-list ──────────────────────────────────────────────────────────────────
 aphelion  6 sessions · 2 waiting ? key…│  1 package tui
────────────────────────────────────────│  2
▸! 9-tui-list              permission   │  3 import (
 ! review-53               question     │  4     "strings"
   hub-docs                working      │  5
   squash-fix              ? compacting │  6     "charm.land/lipgloss/v2"
   Nightly dependency au…  idle 60s+    │  7 )
   old-port-test           exited       │  8
────────────────────────────────────────│  9 // screen draws the whole list pane at its size.
9-tui-list                              │ 10 func screen(m model) string {
Waiting for your permission             │ 11     var b strings.Builder
                                        │ 12     b.WriteString(header(m))
Latest action, no result yet            │ 13     b.WriteString(line(m.width))
  14:02  Bash go test ./internal/tui/...│ 14     for _, r := range rows(m) {
         -run TestScreens -count=1      │ 15         b.WriteString(r)
                                        │ 16     }
Why                                     │ 17     return b.String()
  14:02  Asked to use Bash (hook)       │ 18 }
  14:02  Waiting for permission prompt  │~
         (registry)                     │~
                                        │~
Folder                                  │~
  ~/work/aphelion/.worktrees/9-tui-list │~
                                        │~
Branch                                  │~
  9-tui-live-list-of-the-sessions-on-th…│~
                                        │~
                                        │~
                                        │~
                                        │~
                                        │~
                                        │~
                                        │ NORMAL  internal/tui/view.go                                         10:6  Top
                                        │
 ctrl-h ctrl-l move between splits and the list (normal mode) · alt-s full screen
```

### B. 200x50, the same code open, the focus in the list, review-53 selected

A third of 200 columns is 66, rounded down, so the list's pane gets the 42 columns its rows need and no name is cut. All the extra width goes to the code (157 columns). The selection has moved to review-53 without pressing `enter`, so the details show review-53 while the code and its title still belong to 9-tui-list. The key line now shows the list's keys.

```
──────────────────────────────────────────┬─ 9-tui-list ────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────
 aphelion  6 sessions · 2 waiting ? keys …│  1 package tui
──────────────────────────────────────────│  2
 ! 9-tui-list                permission   │  3 import (
▸! review-53                 question     │  4     "strings"
   hub-docs                  working      │  5
   squash-fix                ? compacting │  6     "charm.land/lipgloss/v2"
   Nightly dependency audit  idle 60s+    │  7 )
   old-port-test             exited       │  8
──────────────────────────────────────────│  9 // screen draws the whole list pane at its size.
review-53                                 │ 10 func screen(m model) string {
Waiting for your answer                   │ 11     var b strings.Builder
                                          │ 12     b.WriteString(header(m))
Latest action                             │ 13     b.WriteString(line(m.width))
  14:05  Read internal/hub/watch.go       │ 14     for _, r := range rows(m) {
                                          │ 15         b.WriteString(r)
Why                                       │ 16     }
  14:05  Asked a question (hook)          │ 17     return b.String()
                                          │ 18 }
Folder                                    │~
  ~/work/aphelion/.worktrees/53-review    │~
                                          │~
Branch                                    │~
  53-review                               │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │ NORMAL  internal/tui/view.go                                                                                                                       10:6  Top
                                          │
 enter open · ctrl-l code · alt-s full screen · ? keys · q quit
```

### Rules the drawings follow

- **Widths.** The list's pane is as wide as its rows need and one space, at most a third of the window. A third is rounded down, as #72 rounds half down, because the list takes at most a third. Past it, names give way first, each only in its own row, as the list already does (requirement "Each session takes one line"). The line between the panes takes one column and the code the rest.
- **No code open.** The list's pane takes the whole window above the key line and looks exactly as in #72: side by side from 80 columns, stacked below. No line stands above it: tmux draws one above every pane at the top, also a single one, so `pane-border-status` is `top` for the window with the list only while code is beside it, and `off` otherwise.
- **Open code without its session.** When the hub does not list the session of a running Neovim, the list keeps a row for it: last, grey, with the name the session had and `code open` in place of a status. Its details show the folder and one line that the daemon no longer lists the session; without a daemon, the text that the screen without a daemon shows stands there instead (D7).
- **Colours.** As in #72 inside the list. The lines between panes and the key line are grey, the list's grey; the line around the pane with the focus is teal (D5). With `NO_COLOR` there is no colour, and the key line shows where the focus is, because it differs between the list and the code.
- **The header's key hint** stays as #72 drew it, cut where the column is narrow. The key line below now always shows the keys, so #82 may drop the hint; this change does not.
- **The quit question** takes the place of the details in the list's pane: each unsaved file with its session, then each Neovim that has not answered yet, then the sessions whose code is open, then `y quit · any other key keeps everything`. When it does not fit there it takes the whole pane, and names that do not fit even there are counted, so that `y` never throws away something the question neither named nor counted; a pane too small for the numbers does not ask.
- **A message** such as "the folder of hub-docs is gone: ~/work/aphelion/.worktrees/hub-docs" also takes the place of the details, until the next key.

## How it works

### D1. One tmux server of aphelion's own, on a socket in the hub's folder (draft ADR 0023)

`aphelion tui` checks for `tmux` and `nvim` and their versions, at least tmux 3.2 and Neovim 0.7.0 (OD 3, draft ADR 0025), then for `XDG_RUNTIME_DIR` and its `aphelion/` folder (mode 0700, created if missing, refused if open to others). It then runs every tmux command with `-S $XDG_RUNTIME_DIR/aphelion/tmux.sock` and with `TMUX` and `TMUX_PANE` removed from the environment, so the user's own server is never contacted, also from inside it. aphelion also removes both variables from its own environment before any library is initialised (package `internal/notmux`), because lipgloss's colour detection runs `tmux info` when `TMUX` is set. When that server already has aphelion's session, `aphelion tui` attaches to it; otherwise it starts the server with `-f /dev/null`, so no configuration file of the user's is read, and gives aphelion's settings as tmux commands on the same command line. No settings file is written. The settings are: no prefix key, no default key bindings, `alt-s`, the one key of the window that tmux binds, the key line, the lines between panes, drawn without colour until the list sends its grey and teal, `set-clipboard on` (OD 5), and `focus-events on` so that Neovim notices files that change on disk.

Rejected: a server named with `-L`, whose socket goes to tmux's own folder (`$TMUX_TMPDIR` or `/tmp/tmux-UID`): that folder is also private, but the Neovim sockets would then live somewhere else, and the issue wants both in a folder only the user can read; one folder, the hub's, is easier to check. The user's own server: ruled out by ADR 0022.

### D2. The list moves every pane; editors wait in windows of their own (draft ADR 0023)

The list runs as `aphelion tui` in the first pane of the window, in a form that only the window starts. It is the only program that arranges panes, so two keys never race. Each session's Neovim runs in a tmux window of its own, out of sight. `enter` swaps that Neovim's pane into the place of the code, and the pane that was there goes to the hidden window, where its program keeps running untouched, with its size. The prototype measured about 25 ms to show a running editor and about 150 ms for a new one (ADR 0022).

The list's pane width is set by the list whenever the list from the hub or the size of its window changes (requirement "The widths follow the list and the window"). Bubble Tea already tells the list both, so there is no timer. While one pane fills the window, a new width must not end full screen, and tmux does not tell the list when full screen ends. So the list gives tmux the width in a hook of the window, `window-layout-changed`, which sets it at the first change that finds no pane in full screen, and then removes itself.

Rejected: ending a Neovim when another session is shown and restoring it later with `:mksession`, which loses unsaved edits and undo; one tmux window per session with a copy of the list in each, which runs one list per session.

### D3. Neovim gets everything on its command line (draft ADR 0023)

A session's Neovim is started in its folder as `nvim --listen <socket> --cmd <lua>` with no file (OD 2). It needs no git, branch or ticket there: any folder works. Its hidden window starts with `cat`, which waits and touches no file, because the socket's name needs the pane's number; `respawn-pane -k -c <folder>` then replaces `cat` with Neovim. The Lua is part of the aphelion binary. `--cmd` takes one command line, so the Lua goes in as one Lua string on one line, which `lua assert(loadstring(…))()` runs. It schedules the normal-mode mappings of `ctrl-h` and `ctrl-l` to run after the user's configuration, so they come after the user's own mappings, it defines the function the list asks before quitting: which buffers hold unsaved edits, and it stores Neovim's process id in a pane option (D5). At a Neovim edge the mapping runs aphelion's tmux command with `-S` and the socket of aphelion's server, so it cannot reach another server even when the user's setup changes `TMUX`. Nothing is written into the user's configuration, and Neovim writes its own swap, undo and history files where the user's setup says, as when the user runs it. aphelion's own calls of `nvim`, `--version` and those over a socket, run with `NVIM_LOG_FILE=/dev/null`, because Neovim otherwise creates its log file even for `--version` (requirement "The TUI writes only its sockets").

Each Neovim socket is named after the tmux pane that holds it, for example `nvim-12.sock` for pane `%12`. tmux chooses that number, so no socket name comes from a session's text (requirement "Socket names never come from sessions").

### D4. Text from sessions reaches tmux only as text (draft ADR 0023)

tmux expands formats in many arguments, for example in a start folder given with `-c`, which is how `-c '#{pane_current_path}'` works, and it reads `#[...]` as a style when it draws a title. So a name that tmux draws has each `#` doubled, which tmux draws as one `#`; a folder goes to tmux in an option that `-c` names, because the value of an option is not expanded again; both get a `\` before a last `;`, which would end the tmux command; and every program is started as an argument list, never through a shell. The name in the code's title is also cleaned of control and bidirectional characters, as the list already does. The three scenarios of the requirement "Text from sessions is only text to tmux" prove it against the real tmux. If one fails, the implementation changes how that value reaches tmux, and the requirement stays.

### D5. The key line, the focus, quitting (draft ADR 0024)

- **The key line** is tmux's status line at the bottom of the window. Its text depends on the kind of pane with the focus, so it changes when the focus moves, also from inside Neovim, without the list being told. It stays in full screen because tmux's status line is not part of a pane.
- **The focus** is shown by the line around the pane with the focus, in teal. ADR 0020 leaves how focus between panes looks to a later ticket and says a new use of a colour needs an ADR, so draft ADR 0024 adds this one use to teal's role "aphelion itself". Without colour, the key line shows the focus.
- **`alt-s`** is tmux's own zoom of the pane with the focus. tmux brings the whole window back when the focus moves to another pane.
- **Quitting.** `q` and `ctrl+c` in the list ask whenever a Neovim runs, and name what is open; with an unsaved edit the question names each file and its session. The issue says quitting "says what is still open and asks if an edit is unsaved"; asking whenever something is open covers both readings, costs one key, and will also cover a running agent when #10 adds them. `y` ends every Neovim with `:qa!` over its socket: as an expression for one that answered, and as the keys `<C-\><C-N>:qa!<CR>` with `--remote-send` for one that did not, which it reads also in a prompt. It then ends aphelion's tmux session with `kill-session`, so the server, which has no other session, ends too, and `aphelion tui` removes the sockets. Before the session ends, the list kills each Neovim whose pane is still there, by the process id that Neovim stored in a pane option when it started (aphelion's Lua runs `getpid()` and `tmux set-option -p`). From Neovim 0.10 on, the TUI in the pane starts the process with the buffers as one of its own, and that process can outlive its pane: told by its TUI to end, it can wait for a key that no one can send any more. Killing it also ends a Neovim busy in a loop, which reads neither the question nor the keys of `:qa!`. With nothing open, `q` closes at once, as today.
- **No clock in the question.** The list asks every Neovim at once and fills in the answers as they come; one that has not answered yet is named as not answering, and the user can answer the question anyway. The prototype's two seconds (`nvimAnswerMax`) are gone.
- **`:q` in the shown Neovim** closes its pane, and the list takes the whole window. The prototype's "closed" placeholder pane is not needed with one place for code.

### D6. What stays

The list itself, its layout, colours, keys `j`, `k`, the arrows and `?`, and its reading of the hub do not change. Inside the window the list's pane is its terminal (requirement "The list's pane is its terminal"), so every requirement of #9 and #72 that speaks of the terminal holds for the pane. The only layout change is that the details are always below the list while code is open, also when the pane is 80 columns or wider, which a long name can cause on a window of 240 columns or more, where a third is 80 (scenario "Beside code on a wide window").

### D7. Open code outlives its session (draft ADR 0024)

Decided on 2026-12-26 in the review of the pull request: code that is open can always be reached, whatever happens to its session. The source is the prototype the owner tried, whose list keeps the row of a session that left the hub while its editor is open, "so unsaved work can still be reached" (`setSessions` in `list.go`). It differs from the prototype in one word: the prototype's row says `exited`, which the hub did not say (ADR 0008), so here it reads `code open`.

- **Where it is stored.** The pane of each Neovim holds the id, the name and the folder of its session and the `pid` of its agent, in tmux pane options. On each list from the hub and each new size, the list reads them and compares them with the sessions. So the rows are right after the list was started again or the terminal came back, and nothing is written to a file. A session that gets another name or process passes it on to its pane, so the title and the quit question follow.
- **`/clear`.** Claude Code gives the same process a new session id. The daemon then lists the old session as `exited` for up to two minutes, with the same `pid`, beside the new one. When the session of open code is gone or `exited`, and exactly one listed session of this machine that has not ended has its `pid` and folder, the code goes to that session, and the selection with it.
- **Doubt.** Two sessions must never share a Neovim by mistake, so the code stays where it is, with a row of its own, when its `pid` is not known, when several sessions match, when the new session has code, and when other code had the same `pid` and folder. Claude Code rewrites the entry of a process in place, so the old and the new session come in one list; a session that reads `exited` with no successor in that list ended with its process, and its code forgets the `pid`, because another process can get the same number later.

Rejected: a row kept only in the list's memory, which a restart of the list would lose; matching by folder alone, which mixes two sessions in one folder.

## Decisions of the owner

Each had options and one recommendation. The owner answered all five on 2026-12-25 in a comment on issue #79. The delta spec, the drawings, the tasks and draft ADRs 0023 to 0025 follow the answers, and none of the five is open.

### OD 1. How the list and the code share the width

| Option | What it does | A number to choose |
|---|---|---|
| (a) | The list's pane is as wide as its rows need, at most half the window; names give way past half. Without code open, the list takes the whole window | none: half is the even split the owner chose for the list's two sides in #72 |
| (b) | As (a), at most a third of the window, as the prototype did | a third |
| (c) | A fixed width for the list | the width |
| (d) | The code gets the width the user's Neovim asks for (for example `textwidth` and its line numbers), the list the rest | none, but most configurations do not set `textwidth`, so it often asks for nothing |

**Decided by the owner on 2026-12-25: (b)**, not the recommended (a). The list's pane is as wide as its rows need, at most a third of the window; past that, names give way. The third is the owner's choice. Without code open the list takes the whole window, as proposed. The third is rounded down, as #72 rounds half down: 40 columns at 120, so the longest name of the drawings is cut there, and 66 at 200, where the list's 42 columns fit.

The recommendation was (a): no new number, and a third cuts names that fit at a half. Without code open, an empty pane beside the list would show nothing, so the list keeps the whole window as today, and the first `enter` makes room for the code.

### OD 2. Which file opens first

| Option | What it does |
|---|---|
| (a) | The files the session changed since its branch left the default branch, committed or not, and new files (the prototype) |
| (b) | No file: Neovim starts in the session's folder as `nvim` alone would there, and the user's setup decides (a start screen, a file tree, a restored session) |
| (c) | The files with changes that are not committed yet (`git status`) |

**Decided by the owner on 2026-12-25: (b), as recommended.** Neovim starts in the session's folder with no file. #80 may add the changed files later. The owner added that aphelion is a general-purpose tool: the window must work in any folder, without git, without a branch and without tickets.

Why (b): it is the least for this ticket, it is what the user's own Neovim does in that folder, and it needs no git. (a) needs the branch the session started from, which git does not record; the prototype guesses it from `origin/HEAD`, `main` and `master`. What a session changed is #80's subject, and #80 can add a way to open those files. (a) and (c) would also change the requirement "The TUI reads only the hub", because the TUI would run git in the session's folder.

### OD 3. The oldest tmux and Neovim that work

| Option | Where the versions come from |
|---|---|
| (a) | The newest feature the window uses: for each tmux and Neovim feature that aphelion uses, the version that introduced it, from the upstream changelogs; the oldest working version is the highest of them |
| (b) | The versions in the oldest Ubuntu LTS and Debian stable releases that are still supported |
| (c) | Only what the developers test with, today tmux 3.6 and Neovim 0.11.6 |

**Decided by the owner on 2026-12-25: (a), as recommended**, recorded in draft ADR 0025. No one picks a number: the versions follow from the features, and a test runs `aphelion tui`'s check against the table. The table gives each feature of D1 to D5 with the version that introduced it and its source; the highest are tmux 3.2, for drawing `##` as one `#` (3.1 until the window's tests ran with older versions on 2026-12-26), and Neovim 0.7.0, for `vim.keymap.set`, Lua autocommands and `--server` with `--remote-expr`. (b) may allow versions that lack a feature the window needs, and (c) turns away users whose older versions would work.

### OD 4. What opening a session of another machine shows (#55)

Today the hub serves only this machine's sessions, but each session already carries `machine`, the host name (daemon requirement "Session identity and context fields").

| Option | What it does |
|---|---|
| (a) | When `machine` is not this host's name, `enter` says on which machine the session runs and that its code is not here, and opens nothing |
| (b) | Open the same path on this machine if it exists |
| (c) | Nothing now; #55 decides |

**Decided by the owner on 2026-12-25: (a), for now, as recommended.** `enter` says on which machine the session runs and opens nothing. The owner wants a read-only live view of that session there. It comes with #61 and #55, so this change leaves room for it and builds none of it: the message is one branch of `enter`, which the view later replaces.

Why (a): it costs one comparison, and it prevents the worst case: a teammate's worktree path that also exists here, for example under the same user name, would otherwise open the wrong code without a word.

### OD 5. Copying from Neovim to the system clipboard inside the user's tmux

A Neovim without a clipboard tool such as `wl-copy` or `xclip` copies with OSC 52, a terminal escape sequence, or through `tmux load-buffer`. aphelion's tmux server must pass OSC 52 on, and when the window runs inside the user's tmux, the user's tmux must accept it too. tmux's default, `set-clipboard external`, ignores such copies from programs inside it (`man tmux`, `set-clipboard`). That is most likely where the prototype's copy stopped.

| Option | What it does |
|---|---|
| (a) | aphelion's server sets `set-clipboard on`, so a copy reaches the terminal outside tmux. Inside the user's tmux it gets through only if the user's tmux has `set-clipboard on`; `docs/tui.md` says so, and aphelion does not change the user's tmux |
| (b) | As (a), and aphelion also wraps OSC 52 in tmux's passthrough sequence, which needs `allow-passthrough on` in the user's tmux: another setting of theirs, and more code |
| (c) | Nothing now; a ticket of its own |

**Decided by the owner on 2026-12-25: (a), as recommended.** aphelion's server sets `set-clipboard on`, and `docs/tui.md` tells people who run the window inside their own tmux to set the same there.

Why (a): one setting, no number, and it fixes the case outside the user's tmux. A Neovim with `wl-copy` or `xclip` copies without tmux in either case. The owner's check in a real terminal, named in the pull request, confirms where the copy stops; if (a) is not enough there, the finding goes back to the owner before anything more is built.

## What later tickets need from this one

- **#10, the agent pane:** a place below the code, and the same parking in hidden windows for agents. tmux holds a window's layout as a tree of splits, so an agent below the code is one more split. `ctrl-j` and `ctrl-k` join `ctrl-h` and `ctrl-l` in the Lua of D3 and the tmux keys of D1. The quit question of D5 then also names running agents.
- **#80, changes:** the Neovim socket of D3, to open a diff in a running Neovim. OD 2 (b) leaves the question of opening changed files to #80.
- **#81, side by side:** more than one code pane between the list and the right edge. `ctrl-l` in Neovim's rightmost split then moves to the next code pane instead of doing nothing. The list's width rule of OD 1 does not change.
- **#82, changing keys:** each key of the window is defined once, in one table that the tmux settings, the Lua, the key help and the key line are made from. The key help and the key line are already built from it.
- **#83, jumping:** nothing beyond D1; jumping needs the user's own tmux, which this change never contacts.
- **#61 and #55, a session of another machine:** the read-only live view the owner wants replaces the message of OD 4 (requirement "A session that cannot be opened says why"); nothing else of this change stands in its way.

## Risks / Trade-offs

- [The user's Neovim maps `ctrl-h` or `ctrl-l` itself, for example with vim-tmux-navigator] → aphelion's mappings come after the user's configuration and win in the Neovims aphelion starts, in normal mode only. #82 lets the user change aphelion's keys. `docs/tui.md` says so.
- [In insert mode, and in a terminal inside Neovim, `ctrl-h` deletes or goes to the program] → by design: Neovim keeps its own keys there. The key line says normal mode.
- [Some terminals take `alt-s` or send another character for it] → `docs/tui.md` names the terminal setting (send Alt as Meta). #82 lets the user change the key.
- [A third of the window cuts names that would fit in half, for example `Nightly dependency audit` at 120 columns] → the owner's choice (OD 1); the selected session's name is whole in the details below the list.
- [tmux expands session text in a place D4 did not foresee] → the scenarios run against the real tmux; a new place that gets session text needs a scenario.
- [A crashed or killed tmux server takes every Neovim with it, and their unsaved edits] → Neovim's swap files, in the user's setup, recover them as usual. aphelion adds nothing.
- [A Neovim waiting in a prompt cannot say whether it has unsaved edits] → the quit question names it as not answering and does not wait (D5).
- [Two terminals on the same window show it at one size] → tmux sizes the window to the terminal used last, its default since tmux 3.1 (draft ADR 0025). Both still show one window, as the requirement says.
- [CI needs tmux and Neovim] → the CI job installs both. The window's tests skip with a message, never pass silently, where one is missing on a developer's machine, and fail instead where `CI` is set, so CI cannot skip them.
- [The version table of draft ADR 0025 and the features the code uses drift apart] → the check reads one table in the code, which the ADR quotes, and review checks that each new tmux or Neovim feature has a row.

## Migration Plan

One PR. Users who ran `aphelion tui` without tmux or Neovim now get a message that names what to install; the daemon and the hub run as before. Rollback is a revert of the PR. The window's tmux server keeps running after a revert until the user ends it with `tmux -S $XDG_RUNTIME_DIR/aphelion/tmux.sock kill-server`, which the PR's release note says.
