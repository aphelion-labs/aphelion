# Design

## Context

See proposal.md for why. Today `aphelion tui` (`cmd/aphelion`) runs the Bubble Tea list of `internal/tui` full-screen in the user's terminal. It reads the hub's socket and nothing else, and a test checks that it writes no file (`internal/tui/writes_test.go`).

ADR 0022 decides the window: tmux arranges it, the editor is the user's own Neovim, aphelion runs a tmux server of its own with no prefix key, tmux and Neovim are required for the window only, and agents and editors keep running when the window closes. ADR 0020 (draft, #72) made the list work in a narrow column with its details below.

The prototype `~/DEV/aphelion-poc/07-one-window/` shows the behaviour the owner tried and liked. It is a reference for behaviour, not code to copy. What this design takes from it: one tmux window with the list on the left; each session's Neovim in a tmux window of its own that is swapped in when the session is opened; a Neovim `--listen` socket per editor to ask it about unsaved edits; `ctrl-h/j/k/l` that go through Neovim's splits first; a key line in tmux's status line. What it leaves: the agent pane, `alt-n`, `alt-x`, `alt-z`, `ctrl-v`, the diff, `ZQ` and all of its placeholder numbers (its README, "Placeholder numbers").

megatron has tmux 3.6 and Neovim 0.11.6 (checked 2026-12-25).

## Goals / Non-Goals

**Goals:**

- The issue's acceptance criteria, with no number that someone picked (ADR 0001). The two widths come from the list's rows and from the even split the owner chose in #72; nothing waits a fixed time.
- The least that does this ticket, shaped so that #10, #80, #81, #82 and #83 add to it without undoing it.

**Non-Goals:**

- The agent pane, `alt-n`, `alt-x`, `alt-z`, `ctrl-j` and `ctrl-k` (#10).
- What a session changed, the diff (#80). Several sessions side by side and `ctrl-v` (#81). Keys the user can change (#82). Jumping to a session started outside aphelion (#83).
- Anything in the daemon, the hub or the feed.
- A reduced window without tmux or Neovim (ADR 0022 rules it out).

## The window

The sessions are those of the drawings of #72. The local date is 2026-12-25. The first line is tmux's line above the panes, with the title of the code; the last line is the key line. The Neovim is the user's own, so what it shows (line numbers, its status line) is only an example.

### A. 120x36, the code of 9-tui-list open, the focus in the code

The widest row of the list needs 41 columns, so the list's pane is 42 wide, one space after the widest status as in #72, and the code takes the other 77 (OD 1). The list's pane is narrower than 80 columns, so its details are below the list, as in drawing C of #72.

```
──────────────────────────────────────────┬─ 9-tui-list ────────────────────────────────────────────────────────────────
 aphelion  6 sessions · 2 waiting ? keys …│  1 package tui
──────────────────────────────────────────│  2
▸! 9-tui-list                permission   │  3 import (
 ! review-53                 question     │  4     "strings"
   hub-docs                  working      │  5
   squash-fix                ? compacting │  6     "charm.land/lipgloss/v2"
   Nightly dependency audit  idle 60s+    │  7 )
   old-port-test             exited       │  8
──────────────────────────────────────────│  9 // screen draws the whole list pane at its size.
9-tui-list                                │ 10 func screen(m model) string {
Waiting for your permission               │ 11     var b strings.Builder
                                          │ 12     b.WriteString(header(m))
Latest action, no result yet              │ 13     b.WriteString(line(m.width))
  14:02  Bash go test ./internal/tui/...  │ 14     for _, r := range rows(m) {
         -run TestScreens -count=1        │ 15         b.WriteString(r)
                                          │ 16     }
Why                                       │ 17     return b.String()
  14:02  Asked to use Bash (hook)         │ 18 }
  14:02  Waiting for permission prompt    │~
         (registry)                       │~
                                          │~
Folder                                    │~
  ~/work/aphelion/.worktrees/9-tui-list   │~
                                          │~
Branch                                    │~
  9-tui-live-list-of-the-sessions-on-this…│~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │~
                                          │ NORMAL  internal/tui/view.go                                      10:6  Top
                                          │
 ctrl-h list (normal mode) · alt-s full screen
```

### B. 200x50, the same code open, the focus in the list, review-53 selected

The list needs the same 42 columns at 200 as at 120, so all the extra width goes to the code (156 columns). The selection has moved to review-53 without pressing `enter`, so the details show review-53 while the code and its title still belong to 9-tui-list. The key line now shows the list's keys.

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
                                          │ NORMAL  internal/tui/view.go                                                                                                                      10:6  Top
                                          │
 enter open · ctrl-l code · alt-s full screen · ? keys · q quit
```

### Rules the drawings follow

- **No code open.** The list's pane takes the whole window above the key line and looks exactly as in #72: side by side from 80 columns, stacked below. tmux draws no line above a window with one pane.
- **Colours.** As in #72 inside the list. The lines between panes and the key line are grey (faint); the line around the pane with the focus is teal (D5). With `NO_COLOR` there is no colour, and the key line shows where the focus is, because it differs between the list and the code.
- **The header's key hint** stays as #72 drew it, cut where the column is narrow. The key line below now always shows the keys, so #82 may drop the hint; this change does not.
- **The quit question** takes the place of the details in the list's pane: the sessions whose code is open, then each unsaved file with its session, then each Neovim that has not answered yet, then `y quit · any other key keeps everything`.
- **A message** such as "the folder of hub-docs is gone: ~/work/aphelion/.worktrees/hub-docs" also takes the place of the details, until the next key.

## How it works

### D1. One tmux server of aphelion's own, on a socket in the hub's folder (draft ADR 0023)

`aphelion tui` checks for `tmux` and `nvim` and their versions (OD 3), then for `XDG_RUNTIME_DIR` and its `aphelion/` folder (mode 0700, created if missing, refused if open to others). It then runs every tmux command with `-S $XDG_RUNTIME_DIR/aphelion/tmux.sock` and with `TMUX` and `TMUX_PANE` removed from the environment, so the user's own server is never contacted, also from inside it. When that server already has aphelion's session, `aphelion tui` attaches to it; otherwise it starts the server with `-f /dev/null`, so no configuration file of the user's is read, and gives aphelion's settings as tmux commands on the same command line. No settings file is written. The settings are: no prefix key, no default key bindings, the four keys of the window, the key line, the lines between panes and their colours, `set-clipboard on` (OD 5), and `focus-events on` so that Neovim notices files that change on disk.

Rejected: a server named with `-L`, whose socket goes to tmux's own folder (`$TMUX_TMPDIR` or `/tmp/tmux-UID`): that folder is also private, but the Neovim sockets would then live somewhere else, and the issue wants both in a folder only the user can read; one folder, the hub's, is easier to check. The user's own server: ruled out by ADR 0022.

### D2. The list moves every pane; editors wait in windows of their own (draft ADR 0023)

The list runs as `aphelion tui` in the first pane of the window, in a form that only the window starts. It is the only program that arranges panes, so two keys never race. Each session's Neovim runs in a tmux window of its own, out of sight. `enter` swaps that Neovim's pane into the place of the code, and the pane that was there goes to the hidden window, where its program keeps running untouched, with its size. The prototype measured about 25 ms to show a running editor and about 150 ms for a new one (ADR 0022).

The list's pane width is set by the list whenever the list from the hub or the size of its window changes (requirement "The widths follow the list and the window"). Bubble Tea already tells the list both, so there is no timer.

Rejected: ending a Neovim when another session is shown and restoring it later with `:mksession`, which loses unsaved edits and undo; one tmux window per session with a copy of the list in each, which runs one list per session.

### D3. Neovim gets everything on its command line (draft ADR 0023)

A session's Neovim is started in its folder as `nvim --listen <socket> --cmd <lua>` with no file (OD 2). The Lua is part of the aphelion binary. It schedules the normal-mode mappings of `ctrl-h` and `ctrl-l` to run after the user's configuration, so they come after the user's own mappings, and it defines the function the list asks before quitting: which buffers hold unsaved edits. At a Neovim edge the mapping runs aphelion's tmux command through the `TMUX` variable that aphelion's server sets in the pane. Nothing is written into the user's configuration, and Neovim writes its own swap, undo and history files where the user's setup says, as when the user runs it.

Each Neovim socket is named after the tmux pane that holds it, for example `nvim-12.sock` for pane `%12`. tmux chooses that number, so no socket name comes from a session's text (requirement "Socket names never come from sessions").

### D4. Text from sessions reaches tmux only as text (draft ADR 0023)

tmux expands formats in many arguments, for example in a start folder given with `-c`, which is how `-c '#{pane_current_path}'` works, and it reads `#[...]` as a style when it draws a title. So every value from the hub that aphelion gives to tmux has each `#` doubled, which tmux draws as one `#`, and every program is started as an argument list, never through a shell. The name in the code's title is also cleaned of control and bidirectional characters, as the list already does. The three scenarios of the requirement "Text from sessions is only text to tmux" prove it against the real tmux. If one fails, the implementation changes how that value reaches tmux, and the requirement stays.

### D5. The key line, the focus, quitting (draft ADR 0024)

- **The key line** is tmux's status line at the bottom of the window. Its text depends on the kind of pane with the focus, so it changes when the focus moves, also from inside Neovim, without the list being told. It stays in full screen because tmux's status line is not part of a pane.
- **The focus** is shown by the line around the pane with the focus, in teal. ADR 0020 leaves how focus between panes looks to a later ticket and says a new use of a colour needs an ADR, so draft ADR 0024 adds this one use to teal's role "aphelion itself". Without colour, the key line shows the focus.
- **`alt-s`** is tmux's own zoom of the pane with the focus. tmux brings the whole window back when the focus moves to another pane.
- **Quitting.** `q` and `ctrl+c` in the list ask whenever a Neovim runs, and name what is open; with an unsaved edit the question names each file and its session. The issue says quitting "says what is still open and asks if an edit is unsaved"; asking whenever something is open covers both readings, costs one key, and will also cover a running agent when #10 adds them. `y` ends every Neovim with `:qa!` over its socket and then ends the tmux server, and `aphelion tui` removes the sockets. With nothing open, `q` closes at once, as today.
- **No clock in the question.** The list asks every Neovim at once and fills in the answers as they come; one that has not answered yet is named as not answering, and the user can answer the question anyway. The prototype's two seconds (`nvimAnswerMax`) are gone.
- **`:q` in the shown Neovim** closes its pane, and the list takes the whole window. The prototype's "closed" placeholder pane is not needed with one place for code.

### D6. What stays

The list itself, its layout, colours, keys `j`, `k`, the arrows and `?`, and its reading of the hub do not change. Inside the window the list's pane is its terminal (requirement "The list's pane is its terminal"), so every requirement of #9 and #72 that speaks of the terminal holds for the pane. The only layout change is that the details are always below the list while code is open, also when the pane is 80 columns or wider, which a long name can cause on a wide window (scenario "Beside code on a wide window").

## Decisions for the owner

Each has options and one recommendation. The delta spec follows the recommendations and names the decision where it does.

### OD 1. How the list and the code share the width

| Option | What it does | A number to choose |
|---|---|---|
| (a) | The list's pane is as wide as its rows need, at most half the window; names give way past half. Without code open, the list takes the whole window | none: half is the even split the owner chose for the list's two sides in #72 |
| (b) | As (a), at most a third of the window, as the prototype did | a third |
| (c) | A fixed width for the list | the width |
| (d) | The code gets the width the user's Neovim asks for (for example `textwidth` and its line numbers), the list the rest | none, but most configurations do not set `textwidth`, so it often asks for nothing |

**Recommendation: (a).** No new number, and the list takes only what its rows need: 42 columns for the sessions of the drawings at 120 and at 200. A third (b) would cut names that fit at a half; it would matter only when names are long, and then the owner's rule of #72 already says names give way. Without code open, an empty pane beside the list would show nothing, so the list keeps the whole window as today, and the first `enter` makes room for the code.

### OD 2. Which file opens first

| Option | What it does |
|---|---|
| (a) | The files the session changed since its branch left the default branch, committed or not, and new files (the prototype) |
| (b) | No file: Neovim starts in the session's folder as `nvim` alone would there, and the user's setup decides (a start screen, a file tree, a restored session) |
| (c) | The files with changes that are not committed yet (`git status`) |

**Recommendation: (b).** It is the least for this ticket, it is what the user's own Neovim does in that folder, and it needs no git. (a) needs the branch the session started from, which git does not record; the prototype guesses it from `origin/HEAD`, `main` and `master`. What a session changed is #80's subject, and #80 can add a way to open those files. (a) and (c) would also change the requirement "The TUI reads only the hub", because the TUI would run git in the session's folder.

### OD 3. The oldest tmux and Neovim that work

| Option | Where the versions come from |
|---|---|
| (a) | The newest feature the window uses: for each tmux and Neovim feature that aphelion uses, the version that introduced it, from the upstream changelogs; the oldest working version is the highest of them |
| (b) | The versions in the oldest Ubuntu LTS and Debian stable releases that are still supported |
| (c) | Only what the developers test with, today tmux 3.6 and Neovim 0.11.6 |

**Recommendation: (a)**, recorded in draft ADR 0025. No one picks a number: the versions follow from the code, and a test runs `aphelion tui`'s check against the table. The implementation fills the table with a source for each row; until then the ADR names the features and leaves the versions as "Open decision". (b) may allow versions that lack a feature the window needs, and (c) turns away users whose older versions would work.

### OD 4. What opening a session of another machine shows (#55)

Today the hub serves only this machine's sessions, but each session already carries `machine`, the host name (daemon requirement "Session identity and context fields").

| Option | What it does |
|---|---|
| (a) | When `machine` is not this host's name, `enter` says on which machine the session runs and that its code is not here, and opens nothing |
| (b) | Open the same path on this machine if it exists |
| (c) | Nothing now; #55 decides |

**Recommendation: (a).** It costs one comparison, and it prevents the worst case: a teammate's worktree path that also exists here, for example under the same user name, would otherwise open the wrong code without a word. What #55 later shows for remote code replaces this message.

### OD 5. Copying from Neovim to the system clipboard inside the user's tmux

A Neovim without a clipboard tool such as `wl-copy` or `xclip` copies with OSC 52, a terminal escape sequence, or through `tmux load-buffer`. aphelion's tmux server must pass OSC 52 on, and when the window runs inside the user's tmux, the user's tmux must accept it too. tmux's default, `set-clipboard external`, ignores such copies from programs inside it (`man tmux`, `set-clipboard`). That is most likely where the prototype's copy stopped.

| Option | What it does |
|---|---|
| (a) | aphelion's server sets `set-clipboard on`, so a copy reaches the terminal outside tmux. Inside the user's tmux it gets through only if the user's tmux has `set-clipboard on`; `docs/tui.md` says so, and aphelion does not change the user's tmux |
| (b) | As (a), and aphelion also wraps OSC 52 in tmux's passthrough sequence, which needs `allow-passthrough on` in the user's tmux: another setting of theirs, and more code |
| (c) | Nothing now; a ticket of its own |

**Recommendation: (a).** One setting, no number, and it fixes the case outside the user's tmux. A Neovim with `wl-copy` or `xclip` copies without tmux in either case. The implementation confirms in the owner's setup where the copy stops; if (a) is not enough there, the finding goes back to the owner before anything more is built.

## What later tickets need from this one

- **#10, the agent pane:** a place below the code, and the same parking in hidden windows for agents. tmux holds a window's layout as a tree of splits, so an agent below the code is one more split. `ctrl-j` and `ctrl-k` join `ctrl-h` and `ctrl-l` in the Lua of D3 and the tmux keys of D1. The quit question of D5 then also names running agents.
- **#80, changes:** the Neovim socket of D3, to open a diff in a running Neovim. OD 2 (b) leaves the question of opening changed files to #80.
- **#81, side by side:** more than one code pane between the list and the right edge. `ctrl-l` in Neovim's rightmost split then moves to the next code pane instead of doing nothing. The list's width rule of OD 1 does not change.
- **#82, changing keys:** each key of the window is defined once, in one table that the tmux settings, the Lua, the key help and the key line are made from. The key help and the key line are already built from it.
- **#83, jumping:** nothing beyond D1; jumping needs the user's own tmux, which this change never contacts.

## Risks / Trade-offs

- [The user's Neovim maps `ctrl-h` or `ctrl-l` itself, for example with vim-tmux-navigator] → aphelion's mappings come after the user's configuration and win in the Neovims aphelion starts, in normal mode only. #82 lets the user change aphelion's keys. `docs/tui.md` says so.
- [In insert mode, and in a terminal inside Neovim, `ctrl-h` deletes or goes to the program] → by design: Neovim keeps its own keys there. The key line says normal mode.
- [Some terminals take `alt-s` or send it as Escape and `s`] → `docs/tui.md` names the terminal setting (send Alt as Meta). #82 lets the user change the key.
- [tmux expands session text in a place D4 did not foresee] → the scenarios run against the real tmux; a new place that gets session text needs a scenario.
- [A crashed or killed tmux server takes every Neovim with it, and their unsaved edits] → Neovim's swap files, in the user's setup, recover them as usual. aphelion adds nothing.
- [A Neovim waiting in a prompt cannot say whether it has unsaved edits] → the quit question names it as not answering and does not wait (D5).
- [Two terminals on the same window show it at one size] → tmux sizes the window to the terminal used last, its default. Both still show one window, as the requirement says.
- [CI needs tmux and Neovim] → the CI job installs both. The window's tests skip with a message, never pass silently, where one is missing on a developer's machine.
- [The version table of draft ADR 0025 is filled during the implementation] → the check reads the table, so the versions in the code and in the ADR cannot drift apart.

## Migration Plan

One PR. Users who ran `aphelion tui` without tmux or Neovim now get a message that names what to install; the daemon and the hub run as before. Rollback is a revert of the PR. The window's tmux server keeps running after a revert until the user ends it with `tmux -S $XDG_RUNTIME_DIR/aphelion/tmux.sock kill-server`, which the PR's release note says.
