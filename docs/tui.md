# aphelion tui

`aphelion tui` opens a full-screen, keyboard-only list of the agent sessions on this machine (ADR 0007). It takes them from the [hub](daemon.md#the-hub) of `aphelion daemon` and follows every change without a key press. It reads nothing else: no transcript, no agent file and nothing from GitHub. It writes nothing except to the terminal.

```sh
make build
./bin/aphelion daemon >/dev/null &
./bin/aphelion tui
```

The daemon's stdout goes to `/dev/null` because the daemon stops updating the hub when nobody reads its stdout ([docs/daemon.md](daemon.md#the-hub)).

```
 aphelion  6 sessions · 2 waiting                                ? keys · q quit
────────────────────────────────────────┬───────────────────────────────────────
▸! 9-tui-list              permission   │ 9-tui-list
 ! review-53               question     │ Waiting for your permission
   hub-docs                working      │
   squash-fix              ? compacting │ Latest action, no result yet
   Nightly dependency au…  idle 60s+    │   14:02  Bash go test
   old-port-test           exited       │          ./internal/tui/... -run
                                        │          TestScreens -count=1
                                        │
                                        │ Why
                                        │   14:02  Asked to use Bash (hook)
                                        │   14:02  Waiting for permission prompt
                                        │          (registry)
                                        │
                                        │ Folder
                                        │   …work/aphelion/.worktrees/9-tui-list
                                        │
                                        │ Branch
                                        │   9-tui-live-list-of-the-sessions-on-…
```

The look follows the TUI style guide, [ADR 0020](decisions/0020-tui-style-guide.md).

## The screen

Every screen starts with a header line, ` aphelion` and what the screen shows on the left and the key hint on the right, and a line under it.

The list has one line per session: its marks, its name and its status. A waiting status drops its `waiting: ` prefix there, because `!` already says it, so `waiting: question` reads `! question`. The details of the selected session stand beside the list, after a vertical line, and follow the selection.

On a terminal of 80 columns or more, the list side is as wide as its rows need, but at most half the screen; the details take the rest. Narrower than 80 columns, for example in a column beside your editor, the details go below the list, after a line. The list then takes the rows it needs, but at most half of the rows below the header, and the details take the rest. Changing the terminal's size switches between the two at once. There is no smallest terminal size.

The rows are ordered by need: sessions waiting for you, then `working`, then statuses aphelion does not know, then `idle 60s+`, `idle` and `exited`. Within each group the session that started first comes first, so a new session joins the end of its group. When the rows move, the selection stays on its session.

When a row does not fit, the name gives way first, so the marks and the status stay whole. A long name is cut only in its own row and shortens no other row.

## The details

The details show, from top to bottom:

- the session's name;
- its status. Two statuses that aphelion itself defines are written out: `waiting: permission` reads `Waiting for your permission` and `waiting: question` reads `Waiting for your answer`. Every other status is shown as the hub serves it;
- `Latest action`: the tool and its target. While the action has no result yet, the label reads `Latest action, no result yet`. It does not say that this is the action a permission is for, because no source reports that;
- `Why`: the session's facts (`status_facts`), which say why it has its status, each ending with where it was observed in brackets, for example `Busy (registry)`;
- `Folder`, with `~` for your home folder;
- `Branch`.

A group with nothing to show, such as a session with no activity yet, is left out with its label.

The latest action and each fact carry their time before the text, in your local time zone: `14:02` on the current day and `24 Dec 09:12` on another. A fact the source recorded no time for has none. The day is read when the screen is drawn; the screen redraws only when something changed, so a screen left open over midnight shows yesterday's times without a date until the next change, key or resize. The screen shows no ages and reads nothing inside a fact's text.

The latest action and the facts wrap, and their later lines start under the text. The folder is shortened from the left, because the end of a path says the most, and the branch is cut at the right. A shortened field starts or ends with `…`.

## Nothing hidden without a sign

- When the list has more sessions than rows, its first row is `…` when sessions above are hidden, and its last row is `…` when sessions below are hidden. The list scrolls no further than it must, and the selected session is always visible, even when that leaves no row for a sign.
- When the details are taller than their room, their last line is `…`. The folder and the branch come last, so they go first.
- No line is wider than the terminal.

Text from a session cannot control the terminal: control characters and bidirectional formatting characters are shown as `�`.

## Marks and colours

| Mark | Meaning |
|---|---|
| `▸` | the selected session |
| `!` | the session waits for you: its status is `waiting` or starts with `waiting: `. The row is also bold, and the header counts these sessions as "N waiting" |
| `? word` | a status aphelion does not know, shown as the agent reported it, for example `? compacting` or `? unknown` |

An exited session stays in place with the word `exited`, last in the order, for as long as the daemon lists it ([docs/daemon.md](daemon.md#fixed-values)).

Colour only ever adds to a mark or word that is already there, so the screen reads the same without it:

| Colour | Used for |
|---|---|
| teal | `aphelion` in the header, the selected session's `▸` and name, and the name atop the details: `#26CEB4` on a dark background, `#167969` on a light one |
| amber, your terminal's yellow | `!` and the waiting count; on a dark background also the status of a waiting session, which is bold on any background |
| grey, a colour between your terminal's text colour and its background, as close to the background as a contrast of 4.5:1 allows | idle, `idle 60s+` and exited rows, the labels, the folder, the branch, the lines and the key hint. A selected row's mark and name stay teal |
| red, your terminal's red | `no daemon`, `daemon stopped` and `hub off` in the header |

Everything else, a custom status such as `? compacting` too, is drawn in your terminal's normal colour. The screen asks the terminal for its text colour and its background when it starts, and counts the background as dark until the terminal answers. On a light background a waiting status is bold in the normal text colour, because yellow is hard to read there.

The grey is not faint text, because some terminals draw faint text darker, which makes it stronger than normal text on a light background ([ADR 0020](decisions/0020-tui-style-guide.md)). Quiet text is drawn in your normal text colour until the terminal has reported both colours, on a terminal with 16 or 256 colours, and on a theme whose text colour already has less than 4.5:1 with its background, such as Solarized Light. The screen does not wait for the answer; it redraws in the grey when the answer arrives.

With `NO_COLOR` set to any value that is not empty (https://no-color.org), the screen draws no colour and the same characters; bold stays.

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
