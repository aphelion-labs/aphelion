# aphelion tui

`aphelion tui` opens one window with a keyboard-only list of the agent sessions on this machine and, beside it, the code of a session in your own Neovim (ADR 0007, ADR 0022). The list takes the sessions from the [hub](daemon.md#the-hub) of `aphelion daemon` and follows every change without a key press. It reads nothing else: no transcript, no agent file and nothing from GitHub. It writes nothing except to the terminal and its sockets.

```sh
make build
./bin/aphelion daemon >/dev/null &
./bin/aphelion tui
```

The window needs tmux and Neovim ([What it needs](#what-it-needs)).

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

## What it needs

The window needs tmux 3.2 or newer and Neovim 0.7.0 or newer on `PATH`. These are the oldest versions that have every feature the window uses ([ADR 0025](decisions/0025-oldest-tmux-and-neovim-come-from-the-features-the-window-uses.md)). `aphelion tui` checks both before anything starts, and when one is missing or older it names each with the version it needs, and starts nothing. `aphelion daemon` needs neither.

The window also needs `XDG_RUNTIME_DIR`: it keeps its sockets in the hub's folder, `$XDG_RUNTIME_DIR/aphelion/`. `aphelion tui` creates the folder with mode 0700 when it is missing, and refuses it when other accounts can use it.

## The window

The window is a tmux window on a tmux server of aphelion's own, with the socket `$XDG_RUNTIME_DIR/aphelion/tmux.sock` ([ADR 0023](decisions/0023-the-window-runs-its-own-tmux-server-and-drives-neovim-over-its-socket.md)). That server reads no tmux configuration file of yours and has no prefix key and none of tmux's default keys, so every key goes to the program in the pane. aphelion never contacts your own tmux server.
- **The list** is on the left. While no code is open, it takes the whole window and looks as described below.
- **The code.** `enter` opens the selected session's code beside the list, in your own Neovim, started in the session's folder with no file, as `nvim` alone would start there. Your Neovim configuration loads as usual. The line above the code names its session. Each session gets a Neovim of its own. Opening another session puts the shown Neovim out of sight, where it keeps running with its unsaved edits, cursor and undo, and opening its session again shows it as it was. When you end the shown Neovim, for example with `:qa`, its pane closes, and the list takes the whole window again.
- **The width.** Beside code, the list is as wide as its rows need, but at most a third of the window; the code takes the rest. Past a third, names give way, each only in its own row. Beside code, the details are always below the list.
- **The key line**, the window's last line, names aphelion's keys for the pane with the focus. It is grey, and stays in full screen.
- **The focus.** The line around the pane with the focus is teal; the others are grey. Without colour, the key line shows where the focus is, because it differs between the list and the code.
- **A session that cannot be opened.** `enter` on a session of another machine says on which machine it runs and opens nothing. `enter` on a session whose folder is gone says so. The message takes the place of the details until the next key.
- **Open code stays reachable**, whatever happens to its session ([ADR 0024](decisions/0024-the-windows-layout-key-line-focus-and-quitting.md)). While the daemon does not list its session, or no daemon runs, the code has a grey row at the end of the list, with the name the session had and `code open` in place of a status. `enter` shows it, also when its folder is gone. The row goes when you end that Neovim.
- **After `/clear`** in Claude Code, the process has a new session. The open code goes with it: `enter` on the new session shows the same files. aphelion knows the new session by its process and folder. When there is any doubt, for example because the new session already has code open, both keep a row of their own.

Closing the terminal closes nothing: the window, every Neovim in it and the list keep running, and the next `aphelion tui` shows the same window again. Two terminals can show the window at once; it takes the size of the terminal used last.

## Quitting

`q` or `ctrl+c` in the list quits. With no Neovim open, the window closes at once. Otherwise the list asks first, in place of the details: it names each file with unsaved edits and its session, each Neovim that has not answered yet, and the sessions whose code is open. It asks every Neovim at once and waits for none: the answers fill in as they come. `y` quits; any other key keeps everything. A question too long for the place of the details takes the list's whole pane, and what does not fit even there is counted (`… and 12 more`), so `y` never throws away something that the question did not name or count. In a pane too small even for that, the list says so and `y` keeps everything.

Quitting throws unsaved edits away, ends every Neovim, also one that waits in a prompt or does not answer, and ends aphelion's tmux server. `aphelion tui` then removes its sockets. Nothing of the window runs afterwards.

After `y`, the Neovims end one after another, each once the one before has ended, so that each writes its history to Neovim's ShaDa file in turn and none is lost. Those that answered the question go first, then those that did not. A Neovim counts as ended only when its process has ended. While some have not, the list shows them under "Not ended yet", in the order they will end, and its last line, for example `y ends 9-tui-list now`, names the one being ended. If that one hangs, or refuses to quit, for example because an autocommand of yours stops `:qa!`, a second `y` ends it by its process, and the rest still end by themselves. Any other key changes nothing.

A Neovim that you run outside aphelion can write the same ShaDa file at the moment aphelion ends one of its own. aphelion cannot order that one, but its own Neovims never stop at "Press ENTER" because of it.

When the list itself ends with an error, `aphelion tui` ends and prints it. Code you opened stays open with its unsaved edits, and the next `aphelion tui` shows it again beside a new list. If the list was killed, only the code stays on screen; close the terminal, or run `aphelion tui` in another one, to get the list back.

To end a window that was left running, without opening it:

```sh
tmux -S "$XDG_RUNTIME_DIR/aphelion/tmux.sock" kill-server
```

This ends every Neovim in it without asking, with their unsaved edits; Neovim's swap files recover them as usual.

## Inside your own tmux

`aphelion tui` also runs inside your own tmux. aphelion's server then runs inside a pane of yours and never contacts your server. aphelion has no prefix key, so your prefix and its keys still go to your tmux.

Copying from Neovim to the system clipboard: a Neovim without a clipboard tool such as `wl-copy` or `xclip` copies with OSC 52, a terminal escape sequence. aphelion's tmux server passes such copies on to the terminal (`set-clipboard on`). Inside your own tmux, a copy reaches the terminal only when your tmux passes it on too, so add this to your tmux configuration:

```
set -g set-clipboard on
```

tmux's default, `external`, drops copies from programs inside it. aphelion does not change your tmux. A Neovim with `wl-copy` or `xclip` copies without tmux either way.

## The screen

The list's pane is the list's terminal: what this page says about the terminal and its size holds for the pane.

Every screen starts with a header line, ` aphelion` and what the screen shows on the left and the key hint on the right, and a line under it.

The list has one line per session: its marks, its name and its status. A waiting status drops its `waiting: ` prefix there, because `!` already says it, so `waiting: question` reads `! question`. The details of the selected session stand beside the list, after a vertical line, and follow the selection.

On a terminal of 80 columns or more, the list side is as wide as its rows need, but at most half the screen; the details take the rest. Narrower than 80 columns, for example in a column beside your editor, the details go below the list, after a line. The list then takes the rows it needs, but at most half of the rows below the header, and the details take the rest. Changing the terminal's size switches between the two at once. There is no smallest terminal size.

The rows are ordered by need: sessions waiting for you, then `working`, then statuses aphelion does not know, then `idle 60s+`, `idle` and `exited`, and last open code without its session (`code open`). Within each group the session that started first comes first, so a new session joins the end of its group. When the rows move, the selection stays on its session.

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
| grey, a colour between your terminal's text colour and its background, as close to the background as a contrast of 4.5:1 allows | idle, `idle 60s+`, exited and `code open` rows, the labels, the folder, the branch, the lines and the key hint. A selected row's mark and name stay teal |
| red, your terminal's red | `no daemon`, `daemon stopped` and `hub off` in the header |

Everything else, a custom status such as `? compacting` too, is drawn in your terminal's normal colour. The screen asks the terminal for its text colour and its background when it starts, and counts the background as dark until the terminal answers. On a light background a waiting status is bold in the normal text colour, because yellow is hard to read there.

The grey is not faint text, because some terminals draw faint text darker, which makes it stronger than normal text on a light background ([ADR 0020](decisions/0020-tui-style-guide.md)). Quiet text is drawn in your normal text colour until the terminal has reported both colours, on a terminal with 16 or 256 colours, and on a theme whose text colour already has less than 4.5:1 with its background, such as Solarized Light. The screen does not wait for the answer; it redraws in the grey when the answer arrives.

With `NO_COLOR` set to any value that is not empty (https://no-color.org), the screen draws no colour and the same characters; bold stays.

## Keys

In the list:

| Key | Does |
|---|---|
| `j`, `↓` | select the next session |
| `k`, `↑` | select the previous session |
| `enter` | open the session's code |
| `ctrl-l` | move to the code beside the list, from every screen of the list; the quit question closes |
| `alt-w` | nothing in the list; listed in the key help because it comes here from the code |
| `alt-s` | show the pane with the focus over the whole window, and back |
| `?` | show or hide the key help, which lists these keys and the marks |
| `q`, `ctrl+c` | quit, asking first when code is open ([Quitting](#quitting)) |

No other key does anything in the list. On the screens without a list, only `?`, `q`, `ctrl+c` and `alt-s` do.

In the code, every key is Neovim's, except:

| Key | Does |
|---|---|
| `ctrl-h`, `ctrl-l` | in normal mode, move to the split on the left or right; from the leftmost split, `ctrl-h` moves to the list, and in the rightmost split `ctrl-l` does nothing |
| `alt-w` | move to the list, in every mode and whatever Neovim does: also when it hangs or waits in a prompt |
| `alt-s` | show the pane with the focus over the whole window, and back |

Moving the focus to the other pane also ends full screen. In insert mode and in a terminal inside Neovim, `ctrl-h` and `ctrl-l` are Neovim's, as usual. aphelion's tmux server takes `alt-w` and `alt-s` before Neovim sees them, which is why they work when Neovim does not read keys.

These keys are defined once, in `internal/window/keys.go`, and the key help, the key line, tmux and Neovim all take them from there.

### Key clashes

- **Your Neovim maps `ctrl-h` or `ctrl-l` itself**, for example with vim-tmux-navigator. In the Neovims that aphelion starts, aphelion's normal-mode mappings are made after your configuration has loaded, so they replace yours there; your mappings in other modes stay. A later version lets you change aphelion's keys (#82).
- **Your terminal takes `alt-s` or `alt-w`** for itself, or sends another character for it, as macOS terminals do with Option. Set the terminal to send Alt as Meta: in macOS Terminal "Use Option as Meta key", in iTerm2 the Option key as "Esc+". A later version lets you change the key (#82).
- **Programs in the window never get `alt-w`.** Neovim has no default for it; in insert mode it would act as `Esc` and then `w`. zsh's emacs mode copies the region with it and Emacs saves the region with it (`kill-ring-save`); in the window neither works with `alt-w`. As with `alt-s`, `Esc` and `w` typed within 10 ms count as `alt-w`.

## Without a daemon

- **No daemon.** The screen says that no aphelion daemon is running and shows how to start one. Once a daemon starts, its sessions appear with no key pressed. A socket file left by a daemon that was killed counts as no daemon.
- **The daemon stopped.** The sessions are gone at once and the screen says so; nothing on screen looks live. When a daemon starts again, its sessions appear by themselves.
- **Code you opened** keeps a row without a daemon too, which reads `code open` ([The window](#the-window)).
- **Hub off.** Without `XDG_RUNTIME_DIR` the daemon opens no hub, and the window has no place for its sockets, so `aphelion tui` says so and does not start. Log in through a session that sets the variable, such as a systemd login, and start `aphelion tui` again.

The list notices a daemon by watching the hub's socket path, `$XDG_RUNTIME_DIR/aphelion/hub.sock`, and tries to connect on each change to it, never on a timer (ADR 0019). A daemon that hangs but keeps its socket open still looks live, because the hub sends nothing while nothing changes.
