# Design

## Context

See proposal.md for why. The hub (#2) runs inside `aphelion daemon`. It serves `GET /sessions/watch` on `$XDG_RUNTIME_DIR/aphelion/hub.sock`, which sends `{"sessions": [...]}` at once and again after every change, one JSON object per line, ordered by `session_id` (ADR 0017, `docs/daemon.md`). Each entry is an `aphelion.session.v0` feed event, unchanged (ADR 0009). Nothing is sent while nothing changes, so silence is normal. Without `XDG_RUNTIME_DIR` the hub is off.

The daemon creates the socket in `internal/daemon/hubsocket.go`: it creates and chmods the directory, removes a leftover file, calls `net.Listen("unix", path)` and then chmods the socket. The status words the daemon knows are the constants in `internal/session`: `waiting: ` followed by a reason, `working`, `idle 60s+`, `idle` and `exited`. The daemon spec also names bare `waiting` and `unknown`, which it passes through without a rule. The facts in `status_facts` carry UTC times, for example `registry: status "busy" since 2026-10-17T18:11:06Z` (golden fixtures in `testdata/feed/claude-code/`).

PoC 01 (`~/DEV/aphelion-poc/01-session-board/`) and PoC 06 (`~/DEV/aphelion-poc/06-exec-view-tui/`) showed more than this ticket needs: transcripts, issues, overlaps, ask, people and machines. On 2026-12-24 the owner split those out (#55, #60, #61, #62, #10, #12). The rule for what is left is the owner's: the least that does this, and where a number can be designed away, design it away (ADR 0001).

## Goals / Non-Goals

**Goals:**

- Open the list with one command. It fills at once, follows every change, and explains the selected status.
- No number that somebody had to choose: no retry interval, no redraw timer, no column widths, no minimum terminal size.
- Waiting and custom statuses are readable without colour. Session text cannot attack the terminal.

**Non-Goals:**

- Everything the split moved out: transcripts, issues and pull requests, ask, tmux jump and popup, overlaps, other machines.
- A client package shared with the MCP server (#7) or the status line (#11). They add one when they are built and can take the small decoding code from here.
- Configurable keys or colours.
- Telling a hung daemon from a quiet one. That needs a heartbeat, which moved to #55.

## The screen

These drawings use the recommended answer to every decision below, which the owner chose (see "Owner decisions"). The sessions are made up but shaped like the golden fixtures. `▸` marks the selected session, which is also drawn in reverse video. Bold, dim and colour cannot be drawn here. They are only ever added on top of a mark or word that is already there, never the only signal.

### A. The list at 80x24 (the chosen layout, owner decisions 2 to 7)

Two lines per session. The first line has the marks, the name, the status and the latest activity; the second has the folder and the branch. The name and status columns are as wide as the longest name and status on screen, and the activity takes the rest. When a line does not fit, the activity gives way first and then the name, so the marks and the status stay. On the second line the folder is shortened from the left, because the end of a path says the most, and then the branch is cut at the right. `~` stands for the home folder. The facts of the selected session sit at the bottom and wrap, and the list scrolls in the rows above them so the selected session stays in view.

```
aphelion · 6 sessions · 2 waiting                                ? keys · q quit
▸! 9-tui-list                waiting: permission  Bash go test ./internal/tui/.…
   …lion/.worktrees/9-tui-list · 9-tui-live-list-of-the-sessions-on-this-machine
 ! review-53                 waiting: question    AskUserQuestion
   ~/work/aphelion/.worktrees/53-review · 53-review-fixes
   hub-docs                  working              Edit docs/daemon.md
   ~/work/aphelion · main
   squash-fix                ? compacting         Read internal/hub/hub.go
   ~/work/aphelion/.worktrees/58-squash · 58-squash-fix
   Nightly dependency audit  idle 60s+            Bash go list -m -u -json all …
   ~/work/aphelion · main
   crashed                   exited               Bash go test ./...
   ~/work/aphelion/.worktrees/56-port · 56-pin-hook-port







── why 9-tui-list is waiting: permission ───────────────────────────────────────
hook: PermissionRequest for Bash at 2026-12-24T14:02:07Z
registry: status "waiting", waitingFor "permission prompt" since
  2026-12-24T14:02:07Z
```

### B. The same list at 120x36, with the custom status selected

The layout does not change with size; fields are only cut when they do not fit.

```
aphelion · 6 sessions · 2 waiting                                                                        ? keys · q quit
 ! 9-tui-list                waiting: permission  Bash go test ./internal/tui/...
   ~/work/aphelion/.worktrees/9-tui-list · 9-tui-live-list-of-the-sessions-on-this-machine
 ! review-53                 waiting: question    AskUserQuestion
   ~/work/aphelion/.worktrees/53-review · 53-review-fixes
   hub-docs                  working              Edit docs/daemon.md
   ~/work/aphelion · main
▸  squash-fix                ? compacting         Read internal/hub/hub.go
   ~/work/aphelion/.worktrees/58-squash · 58-squash-fix
   Nightly dependency audit  idle 60s+            Bash go list -m -u -json all | jq -r 'select(.Update != null) | …
   ~/work/aphelion · main
   crashed                   exited               Bash go test ./...
   ~/work/aphelion/.worktrees/56-port · 56-pin-hook-port





















── why squash-fix is ? compacting ──────────────────────────────────────────────────────────────────────────────────────
registry: status "compacting" since 2026-12-24T14:01:52Z
```

### C. The alternative not chosen: one line per session at 80x24 (decision 3, option b)

All five fields on one line leave a few characters each for the activity, the folder and the branch.

```
aphelion · 6 sessions · 2 waiting                                ? keys · q quit
▸! 9-tui-list               waiting: permission Bash go … …tui-list 9-tui-live-…
 ! review-53                waiting: question   AskUserQ… …3-review 53-review-f…
   hub-docs                 working             Edit doc… …aphelion main
   squash-fix               ? compacting        Read int… …8-squash 58-squash-f…
   Nightly dependency audit idle 60s+           Bash go … …aphelion main
   crashed                  exited              Bash go … …/56-port 56-pin-hook…













── why 9-tui-list is waiting: permission ───────────────────────────────────────
hook: PermissionRequest for Bash at 2026-12-24T14:02:07Z
registry: status "waiting", waitingFor "permission prompt" since
  2026-12-24T14:02:07Z
```

### D. No daemon, 80x24 (rows 11 to 24 are blank)

```
aphelion · no daemon                                             ? keys · q quit

  No aphelion daemon is running on this machine, so there are no sessions
  to show.

  Start one, for example in another terminal:

      aphelion daemon >/dev/null

  This screen shows the sessions by itself once the daemon is up.
```

The command sends the feed to `/dev/null` because the daemon stops updating the hub when nobody reads its stdout (`docs/daemon.md`, "The hub").

### E. The daemon stopped, 80x24 (rows 11 to 24 are blank)

The list is gone at once; nothing on screen looks live.

```
aphelion · daemon stopped                                        ? keys · q quit

  The aphelion daemon stopped, so the sessions it listed are no longer
  shown.

  Start it again, for example in another terminal:

      aphelion daemon >/dev/null

  This screen shows the sessions by itself once the daemon is up.
```

### F. No `XDG_RUNTIME_DIR`, 80x24 (rows 8 to 24 are blank)

Without the variable there is no socket path to watch, so this screen cannot recover by itself.

```
aphelion · hub off                                               ? keys · q quit

  XDG_RUNTIME_DIR is not set, so the aphelion daemon cannot open its hub
  and this screen cannot reach it (docs/daemon.md, "The hub").

  Log in through a session that sets it, such as a systemd login, and start
  this screen again.
```

### G. Key help, 80x24 (rows 12 to 24 are blank)

`?` replaces the list with the help and `?` again brings the list back. The keys come from the same key map that handles them, so the help cannot drift from what the keys do. On the screens without a list, the help shows only `?` and `q  ctrl+c`.

```
aphelion · keys                                                 ? close · q quit

  j  ↓       next session
  k  ↑       previous session
  ?          show or hide this help
  q  ctrl+c  quit

  Marks
  ▸          the selected session
  !          waits for you
  ? word     a status aphelion does not know, shown as the agent reported it
```

### H. No sessions, 80x24 (rows 4 to 24 are blank)

```
aphelion · 0 sessions                                            ? keys · q quit

  No agent sessions on this machine.
```

## Decisions

### D1. The TUI finds the daemon by watching the socket path (draft ADR 0019)

The TUI must connect by itself once a daemon runs, and must show a daemon that stops as gone.

| | Watch the socket path | Retry on a timer | Retry on a key | Start the daemon itself |
|---|---|---|---|---|
| A number to choose | none | the interval (ADR 0001) | none | none |
| Delay after the daemon starts | the next file event | up to one interval | until the user presses the key | none |
| Meets "connects by itself" | yes | yes | no | yes |
| Changes nothing on the machine | yes | yes | yes | no: it starts a process |

The TUI watches `$XDG_RUNTIME_DIR` until `aphelion/` exists, then that folder, with `fsnotify`, which the daemon already uses. After adding each watch it tries to connect once, so a socket created before the watch was in place is not missed; after that it tries on every event for `hub.sock`. The daemon chmods the socket after `net.Listen`, so the last event for a new socket comes after the socket accepts connections, and an attempt that raced the listen is followed by one that succeeds. A connection that is refused, as on a file left by a killed daemon, means no daemon. The end of the watch response means the daemon stopped, and the TUI goes back to watching. There is no other signal of a stopped daemon, and none is needed: the kernel ends the connection when the process exits, however it exits.

### D2. Package layout

| Package | Change |
|---|---|
| `internal/tui` | new: the Bubble Tea model, the view, the key map, the hub connection and the socket watch. It imports `internal/hub` for the `List` type, `internal/feed` for the event, and `internal/session` for the known status words. It imports no adapter (ADR 0013) |
| `cmd/aphelion` | the new command `aphelion tui` (owner decision 1), which runs `internal/tui` on the terminal |

Each list from the hub replaces the one before, so the model keeps no session state between lists (ADR 0017). It keeps only the selected `session_id` and the connection state.

## Approach

**Session text.** Every string from the hub goes through one function before it is laid out. It replaces each control character (Unicode category Cc, which covers escape, newline, tab and the C1 controls) and each bidirectional formatting character with U+FFFD, the Unicode character for a character that cannot be shown. Widths are measured in terminal cells with the Charm `ansi` package, so a double-width character counts as two. Cutting happens after the replacement, so it cannot cut an escape sequence in half. The status word goes through the same function, and the waiting and custom tests compare the original word.

**Waiting and custom.** "Waiting" means the status is `waiting` or begins with `session.StatusWaitingPrefix`. "Known" means waiting, or one of `session.StatusWorking`, `StatusIdleLong`, `StatusIdle` and `StatusExited`. Every other word is custom, including the daemon's `unknown`. A status word the daemon learns later shows as custom until it is added to `internal/session`, which is the honest default.

**No timers.** The screen redraws only when the hub sends a list, a key is pressed, the terminal is resized or the connection state changes. No age is shown (owner decision 5), so nothing ticks.

**Writes.** The program uses no log file, no cache and no state file. Bubble Tea's debug log (`tea.LogToFile`) is not used. The test for the requirement "The TUI writes only to the terminal" runs the program with `HOME`, the XDG folders, `TMPDIR` and the working folder each set to an empty folder, and checks that they are still empty apart from the hub's socket.

**Tests.** teatest drives the model at a fixed size, with the colour profile set to none, and compares the final screen with golden files in `internal/tui/testdata/`: drawings A, B, D, E, F, G and H at 80x24 (the ux persona's size, ADR 0011) and A at 120x36 (the size PoC 01's demo was recorded at). The follow and reconnect tests run a real hub (`internal/hub`) on a Unix socket in a short temporary path, because a socket path is limited to 108 bytes on Linux (`man 7 unix`) and `t.TempDir()` paths can be longer. The test "daemon starts later" runs the daemon's own socket code through `aphelion daemon` with recorded inputs in `cmd/aphelion`, so it covers the real order of listen and chmod.

## Owner decisions

The proposal listed eight open decisions (ADR 0001). On 2026-12-25 the owner approved the proposal with the recommended answer to all eight and the layout of drawing A ([issue #9 comment](https://github.com/aphelion-labs/aphelion/issues/9#issuecomment-8069094844)). Code constants cite these answers as "owner decision n, issue #9, 2026-12-25".

| # | Decision | Owner's answer | Recorded in |
|---|---|---|---|
| 1 | The command | `aphelion tui`; `aphelion` alone keeps printing its usage | requirement "One command opens the session list", scenarios "The command" and "No command" |
| 2 | Row order | by need: waiting, working, custom, `idle 60s+`, idle, exited; within a group the oldest `started_at` first; the selection follows its session | requirement "Rows are ordered by need", scenarios "Rows ordered by need" and "Oldest first within a group"; requirement "The selection stays on its session" |
| 3 | Lines per session | two, as drawing A; on the first line the activity gives way first, then the name; on the second the folder is shortened from the left, then the branch is cut | requirement "Each session takes two lines", scenarios "Two lines per session", "Activity gives way first" and "Folder gives way first" |
| 4 | Smallest terminal | no minimum; everything is shortened as needed; tests at 80x24 and 120x36 | requirement "Rows fit the terminal" (no scenario added) |
| 5 | How long ago | not shown, so nothing redraws on a timer | no requirement; "Approach", "No timers" |
| 6 | Exited sessions | in place with the word `exited`, last in the order, also dimmed | requirement "Exited sessions stay in place", scenario "Exited last" |
| 7 | Marks | `!` before a waiting session, also bold, with "N waiting" in the header; `? ` before a custom status, also dimmed | requirements "Sessions waiting for the user stand out without colour" (scenarios "Waiting count in the header", "Bare waiting") and "Statuses aphelion does not know are marked as custom" (scenario "Compacting") |
| 8 | Keys | `j`, `k`, the arrows, `?`, `q` and `ctrl+c`; no others | requirement "Keys", scenario "Other keys do nothing"; requirement "The key help lists every active key", scenario "Help is complete" |

The options the proposal weighed for each decision:

| # | Decision | Options | Recommendation (chosen) |
|---|---|---|---|
| 1 | The command that opens the list | (a) `aphelion tui`; (b) `aphelion` alone; (c) both | (a). It has the same form as `aphelion daemon`, and `aphelion` alone keeps printing its usage, as tested today. The tmux popup of #10 binds the command once, so its length matters little |
| 2 | Row order (ADR 0007) | (a) by need: waiting, working, custom, idle 60s+, idle, exited, and within each group by `started_at`, oldest first; (b) as PoC 01: live sessions first, newest start first, then exited ones by last write; (c) as the hub sends them, which is by `session_id` | (a). Sessions that wait for the user are what the screen is for, so they come first. Oldest first within a group means a new session joins the end of its group and pushes no other row down. The selection follows its session when rows move |
| 3 | Lines per session, and what gives way when the terminal is narrow | (a) two lines, as in drawing A: on the first line the activity gives way and then the name; on the second line the folder is shortened from the left and then the branch is cut; (b) one line with all five fields, as in drawing C; (c) one line on wide terminals and two on narrow ones | (a). At 80 columns every field stays readable and ten sessions fit above three lines of facts. (b) leaves a few characters per field, and (c) needs a width at which to switch, which is a number to choose |
| 4 | The smallest supported terminal (the ux persona of ADR 0011 checks 80x24) | (a) no minimum: everything is shortened as needed, and tests run at 80x24 and 120x36; (b) a minimum of 80x24, with a "terminal too small" screen below it; (c) another minimum | (a). It needs no number, and a small tmux popup (ADR 0007) still shows the marks and statuses, which come first on each line |
| 5 | Whether it shows how long ago something happened | (a) no ages; each fact already carries the time it was observed; (b) an age column redrawn every second, as in PoC 01, which needs a redraw interval and age units; (c) the clock time of the latest activity (`activity.at`, local time) on the second line, which needs no redraw | (a). It is the least, and with no timer the screen changes only when something changed. (c) is the cheap addition if the owner wants a time on the row |
| 6 | How an exited session looks (the daemon lists it for 2 more minutes, daemon requirement "Exited sessions stay listed for a retention window") | (a) in place with the word `exited`, last in the order, also dimmed; (b) hidden; (c) under a separate "exited" heading | (a). The word says it without colour, and the daemon drops the session after its window, so exited rows do not pile up. (b) hides a session that just ended, which the daemon keeps listed on purpose |
| 7 | How a waiting session and an unknown status are marked | Waiting: (a) `!` in a mark column before the name, also bold, and "N waiting" in the header; (b) a separate group at the top under the heading "waiting for you". Custom: (a) `? ` before the word, also dimmed, the owner's example `? compacting`; (b) the word in brackets, `[compacting]`; (c) a suffix, `compacting (custom)` | Waiting (a) and custom (a). Both read without colour, take one or two cells, and keep each status in its own column. `!` and `?` are explained in the key help |
| 8 | The keys beyond `j`, `k`, the arrows, `?` and `q` | (a) none, except `ctrl+c`, which also quits because a terminal program that ignores it traps the user; (b) also `gg` and `G` for top and bottom and page keys, as in PoC 01; (c) also `/` to filter and `enter`, which belongs to the tmux jump of #10 | (a). The sessions of one machine rarely fill more than one screen. The other vim keys of ADR 0007 come with the screens that need them |

How the answers changed the spec: 1 names the command in the requirement "One command opens the session list". 2, 3, 6 and 7 add scenarios with the chosen order, layout and marks. 4 and 5 are (a), so they add no requirement. 8 adds the chosen keys to the requirement "Keys".

## Risks / Trade-offs

- [teatest v2 lives under `github.com/charmbracelet/x/exp` and has no tagged release, only pseudo-versions; the newest on 2026-12-24 is `v2.0.0-20261222085323-fa93e2400dd6`] → pin that exact version. It is a test dependency only and is not linked into the binary. The acceptance criteria name it.
- [Charm v2 has moved on since the PoCs pinned bubbletea v2.1.0, bubbles v2.2.1 and lipgloss v2.0.6; the newest on 2026-12-24 are v2.4.1, v2.2.2 and v2.1.1] → pin the newest exact versions when the code is written (ADR 0002), and read the v2 notes in the PoC 06 README.
- [A daemon that hangs but keeps its socket open looks live, because the hub sends nothing while nothing changes] → accepted for one machine. A heartbeat moved to #55.
- [The watch on `$XDG_RUNTIME_DIR` sees the events of every file in it] → the TUI ignores every name but `aphelion` and `hub.sock`; the folder changes rarely.
- [If the daemon ever chmods the socket before listening, or stops chmodding it, the last file event could come before the socket accepts connections] → the "daemon starts later" test runs the daemon's real socket code, so such a change fails the test.
- [The status words are known in two places: the daemon's rules and the TUI's custom test] → both use the constants in `internal/session`, so they cannot differ in spelling.
- [Facts carry UTC times, which are less friendly than local ones] → accepted. The TUI shows facts verbatim, because consumers do not parse them (daemon requirement "Every status carries its facts").

## Migration Plan

None. Nothing changes for the daemon, its feed or its hub.
