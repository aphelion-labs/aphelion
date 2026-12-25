# aphelion tui

`aphelion tui` opens a full-screen, keyboard-only list of the agent sessions on this machine (ADR 0007). It takes them from the [hub](daemon.md#the-hub) of `aphelion daemon` and follows every change without a key press. It reads nothing else: no transcript, no agent file and nothing from GitHub. It writes nothing except to the terminal.

```sh
make build
./bin/aphelion daemon >/dev/null &
./bin/aphelion tui
```

The daemon's stdout goes to `/dev/null` because the daemon stops updating the hub when nobody reads its stdout ([docs/daemon.md](daemon.md#the-hub)).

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

## What each row shows

Each session takes two lines. The first has the marks, the name, the status word exactly as the hub serves it, and the latest activity: the tool and its target. The second has the folder, with `~` for your home folder, and the branch. A session with no activity yet shows none.

The rows are ordered by need: sessions waiting for you, then `working`, then statuses aphelion does not know, then `idle 60s+`, `idle` and `exited`. Within each group the session that started first comes first, so a new session joins the end of its group. When the rows move, the selection stays on its session.

When a line does not fit, the activity is shortened first and then the name, so the marks and the status stay whole. On the second line the folder is shortened from the left, because the end of a path says the most, and then the branch is cut. A shortened field ends or starts with `…`. There is no smallest terminal size.

Below the list, the selected session's facts (`status_facts`) say why it has its status, each naming where it was observed. They wrap and are never cut. Their times are UTC, as the daemon recorded them. The screen shows no ages and redraws only when something changed.

Text from a session cannot control the terminal: control characters and bidirectional formatting characters are shown as `�`.

## Marks

| Mark | Meaning |
|---|---|
| `▸` | the selected session, also drawn in reverse video |
| `!` | the session waits for you: its status is `waiting` or starts with `waiting: `. The row is also bold, and the header counts these sessions as "N waiting" |
| `? word` | a status aphelion does not know, shown as the agent reported it, for example `? compacting` or `? unknown`. The word is also dimmed |

An exited session stays in place with the word `exited`, last in the order and dimmed, for as long as the daemon lists it ([docs/daemon.md](daemon.md#fixed-values)). Bold, dim and reverse video only ever add to a mark or word that is already there, so the screen reads the same without colour.

## Keys

| Key | Does |
|---|---|
| `j`, `↓` | select the next session |
| `k`, `↑` | select the previous session |
| `?` | show or hide the key help, which lists these keys and the marks |
| `q`, `ctrl+c` | quit and give the terminal back as it was |

No other key does anything. On the screens without a list, only `?`, `q` and `ctrl+c` do.

## Without a daemon

- **No daemon.** The screen says that no aphelion daemon is running and shows how to start one. Once a daemon starts, its sessions appear with no key pressed. A socket file left by a daemon that was killed counts as no daemon.
- **The daemon stopped.** The list is gone at once and the screen says so; nothing on screen looks live. When a daemon starts again, its sessions appear by themselves.
- **Hub off.** Without `XDG_RUNTIME_DIR` the daemon opens no hub, and the screen says so. This screen cannot recover by itself: log in through a session that sets the variable, such as a systemd login, and start `aphelion tui` again.

The list notices a daemon by watching the hub's socket path, `$XDG_RUNTIME_DIR/aphelion/hub.sock`, and tries to connect on each change to it, never on a timer (ADR 0019). A daemon that hangs but keeps its socket open still looks live, because the hub sends nothing while nothing changes.
