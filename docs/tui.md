# aphelion tui

`aphelion tui` opens one window with a keyboard-only list of the agent sessions on this machine and, beside it, the code of a session in your own Neovim, with an agent below it that you started there (ADR 0007, ADR 0022). The list takes the sessions from the [hub](daemon.md#the-hub) of `aphelion daemon` and follows every change without a key press. It reads nothing else: no transcript, no agent file and nothing from GitHub. It writes nothing except to the terminal and its sockets.

```sh
make build
./bin/aphelion daemon >/dev/null &
./bin/aphelion tui
```

The window needs tmux, Neovim and a Nerd Font ([What it needs](#what-it-needs)).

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

The window needs tmux 3.2a or newer and Neovim 0.7.0 or newer on `PATH`. These are the oldest versions that have every feature the window uses, and tmux 3.2 often draws the list wrongly ([ADR 0025](decisions/0025-oldest-tmux-and-neovim-come-from-the-features-the-window-uses.md)). `aphelion tui` checks both before anything starts, and when one is missing or older it names each with the version it needs, and starts nothing. `aphelion daemon` needs neither.

The window also needs a [Nerd Font](https://www.nerdfonts.com/) in the terminal, because it draws an icon beside each state, place and area ([ADR 0052](decisions/0052-the-window-needs-a-nerd-font.md)). Any Nerd Font will do, its "Mono" variant or its normal one. Without one, boxes or empty cells stand in place of the icons; the words beside them stay, so the window still says everything. A program cannot find out which font a terminal draws with, so `aphelion tui` does not check this and says nothing about it. `aphelion daemon` and every other command need no Nerd Font.

The window also needs `XDG_RUNTIME_DIR`: it keeps its sockets in the hub's folder, `$XDG_RUNTIME_DIR/aphelion/`. `aphelion tui` creates the folder with mode 0700 when it is missing, and refuses it when other accounts can use it.

## The window

The window is a tmux window on a tmux server of aphelion's own, with the socket `$XDG_RUNTIME_DIR/aphelion/tmux.sock` ([ADR 0023](decisions/0023-the-window-runs-its-own-tmux-server-and-drives-neovim-over-its-socket.md)). That server reads no tmux configuration file of yours and has no prefix key and none of tmux's default keys, so every key goes to the program in the pane. aphelion never contacts your own tmux server.
- **The list** is on the left. While no code is open, it takes the whole window and looks as described below.
- **The code.** `enter` opens the selected session's code beside the list, in your own Neovim, started in the session's folder with no file, as `nvim` alone would start there. Your Neovim configuration loads as usual. The line above the code names its session. Each session gets a Neovim of its own. Opening another session puts the shown Neovim out of sight, where it keeps running with its unsaved edits, cursor and undo, and opening its session again shows it as it was. When you end the shown Neovim, for example with `:qa`, its pane closes, and the list takes the whole window again; when the session's agent still runs, the agent takes the code's place, and `enter` starts a new Neovim above it.
- **The agent.** An agent you start in the window ([Starting an agent](#starting-an-agent)) stands below its session's code, as wide as the code; the two share the height evenly, the agent taking the odd line. The line above it names its session and `agent`, or the last part of its folder until the hub lists its session. The agent goes out of sight and comes back together with its code, and keeps running meanwhile; aphelion never types into it. A session started in another terminal has no agent pane: its code takes the whole height.
- **The width.** Beside code, the list is as wide as its rows need, but at most a third of the window; the code takes the rest. Past a third, names give way, each only in its own row. Beside code, the details are always below the list.
- **The key line**, the window's last line, names every key of aphelion's for the pane with the focus, in one short text that fits 80 columns, with the `alt` keys together at the end ([Keys](#keys)). It is grey, and stays in full screen. The key help (`?`) says the same in full words.
- **The focus.** The line around the pane with the focus is teal; the others are grey. Without colour, the key line shows where the focus is, because it differs between the list, the code and an agent.
- **A session that cannot be opened.** `enter` on a session of another machine says on which machine it runs and opens nothing. `enter` on a session whose folder is gone says so. The message takes the place of the details until the next key. When an agent of the window belongs to the session, `enter` then shows that agent alone and moves the focus to it.
- **Open code stays reachable**, whatever happens to its session ([ADR 0024](decisions/0024-the-windows-layout-key-line-focus-and-quitting.md)). While the daemon does not list its session, or no daemon runs, the code has a grey row at the end of the list, with the name the session had and `code open` in place of a status. `enter` shows it, also when its folder is gone. The row goes when you end that Neovim.
- **After `/clear`** in Claude Code, the process has a new session. The open code goes with it: `enter` on the new session shows the same files. aphelion knows the new session by its process and folder. When there is any doubt, for example because the new session already has code open, both keep a row of their own. An agent started in the window has no doubt: its session is the one whose `pid` is the agent's process, so after `/clear` its code and agent go to the new session.
- **An agent's row** is its session's row, with the name and status as the hub writes them ([ADR 0037](decisions/0037-the-agents-place-keys-and-end.md)). While the hub does not list the session, also without a daemon or before the agent's first listing, the agent and its code keep one grey row at the end of the list, which reads `agent open` while the agent runs and `agent ended` as soon as it has ended, without a key press. The row goes when the agent's pane closes.
- **A session that runs somewhere else now.** When you resume the session of an agent of the window in another terminal while the agent still runs, the session's row shows the one in the other terminal, and the agent and its code get a row `agent open` of their own. When the agent had ended, its last screen and its code stay with the session. When you resume a conversation in an agent of the window and that session already had code open, the session's row shows the agent with the code above it, and the other code gets a row `code open`.
- **An agent that ended** keeps its last screen, and the line above it says `ended`, so you can read why. Its row shows what the hub says, `exited`, and later `agent ended`. The pane stays until a new agent takes its place, you end the Neovim above it, or you quit. When that Neovim had ended before the agent, the last screen stays too, and `enter` starts a new Neovim above it. Nothing starts again by itself.

Closing the terminal closes nothing: the window, every Neovim and every agent in it, and the list keep running, and the next `aphelion tui` shows the same window again. An agent that waits on a question or a permission still waits, and you answer it there. Two terminals can show the window at once; it takes the size of the terminal used last.

## Starting an agent

`a` in the list asks for the folder of a new agent, in place of the details, also when the list is empty or no daemon runs. The question is filled in with the selected session's folder, or, with no session selected, with the folder in which you ran `aphelion tui`. For a session of another machine it holds the window's folder and names that machine. `enter` starts the agent there, below a new Neovim in the same folder, and moves the focus to the agent. Any folder will do, without git, a branch or a ticket. aphelion starts an agent only on that `enter`; opening the window, a session that waits and an agent that ends start none.

- **The line** is one line that scrolls with the cursor, with `…` at each end that is cut. Every key that types a character types it, `q`, `a` and `?` too. `esc` or `ctrl+c` closes the question and starts nothing. `ctrl-l`, `alt-w`, `alt-g` and `alt-n` work as ever, and the question and its text wait in the list, so you can go and copy a path and come back.
- **The folder is taken as written.** `~` alone and `~/` at the start are your home folder; nothing else is expanded: no variables, no `~name`, no wildcards, and a `;` or a space is part of the name. A path that starts with neither `/` nor `~/` is refused, because the list shows no current folder to count from. Before anything starts, `enter` checks that the folder exists, is a folder and can be entered; otherwise the question says why and keeps the text.
- **A paste** only adds text: line breaks, tabs, other control characters and bidirectional characters are left out, so a path copied with its line end is right, and a paste never starts an agent. That needs a terminal that marks pasted text (bracketed paste); in one that does not, a pasted line break arrives as `enter`, as in every program there.
- **Which agent.** Today it is Claude Code: the program `claude` on your `PATH`, looked up without a shell, so an alias or a shell function named `claude` is not found and the question says so. It gets nothing but aphelion's hooks, aphelion's agent tools with `--mcp-config`, and the rule that lets those nine tools run without a question ([agent-tools.md](agent-tools.md)), so your own settings decide the permission mode, the model and the rest, as when you type `claude` in that folder; a rule of yours that denies or asks for one of the tools still wins. To start it with the same conversation again, use Claude Code's own `claude --resume`; `a` on a session whose agent ended starts a new one, in the ended agent's place when you keep its folder.

### The hooks aphelion gives its agents

Each agent started here gets aphelion's seven hooks with `--settings`, as `command` hooks that run `aphelion hook claude-code` and send each hook to the daemon over a private socket ([docs/daemon.md](daemon.md#hooks), [ADR 0035](decisions/0035-agents-started-in-the-window-send-hooks-over-a-private-socket.md)). So its questions and permission prompts read as waiting without `aphelion install` and without pasting hooks. aphelion's hooks add to yours: no settings file of yours or of a project changes, and your own hooks still run.

- **`disableAllHooks: true`** in your Claude Code settings turns aphelion's hooks off too; aphelion does not override it, because that would turn your own hooks back on. Such an agent's session then shows what it shows without hooks: what the registry and the transcript say.
- **A `claude` that is a script** around the real program, which starts it as a child instead of becoming it with `exec`, gives the session another process id than the pane's. The session then looks like one started elsewhere, and the agent keeps its own `agent open` row; you can still reach and answer it there. Starting the real program with `exec` at the end of the script avoids that.
- **Agent teams.** With Claude Code's agent teams turned on and `teammateMode` `auto`, Claude Code opens teammates as tmux panes when it runs inside tmux, which it does in aphelion's window. They would open beside the agent. Both settings are off by default, and aphelion does not change them.

## Quitting

`q` or `ctrl+c` in the list quits. With no Neovim open and no agent running, the window closes at once. Otherwise the list asks first, in place of the details: it names each file with unsaved edits and its session, each Neovim that has not answered yet, each running agent with its session and status, and the sessions whose code is open. It asks every Neovim at once and waits for none: the answers fill in as they come. `y` quits; any other key keeps everything. A question too long for the place of the details takes the list's whole pane, and what does not fit even there is counted (`… and 12 more`), so `y` never throws away something that the question did not name or count. In a pane too small even for that, the list says so and `y` keeps everything.

Quitting throws unsaved edits away, ends every Neovim, also one that waits in a prompt or does not answer, ends every agent started in the window, and ends aphelion's tmux server. `aphelion tui` then removes its sockets. Nothing of the window runs afterwards.

After `y`, the Neovims end one after another, each once the one before has ended, so that each writes its history to Neovim's ShaDa file in turn and none is lost. Those that answered the question go first, then those that did not. A Neovim counts as ended only when its process has ended. While some have not, the list shows them under "Not ended yet", in the order they will end, and its last line, for example `y ends 9-tui-list now`, names the one being ended. If that one hangs, or refuses to quit, for example because an autocommand of yours stops `:qa!`, a second `y` ends it by its process, and the rest still end by themselves. Any other key changes nothing.

Agents do not write that file, so they do not wait their turn: after `y` every agent is asked at once to end, with the signal SIGTERM, together with the first Neovim; aphelion types nothing into an agent. On SIGTERM Claude Code documents, for `claude -p`, that it ends the commands it runs and runs its `SessionEnd` hooks before it exits. An agent that has not ended is named under "Not ended yet" too, and each further `y` ends by its process every agent not ended yet. No clock decides that an agent hangs. What an agent started itself, such as a server in the background, is the agent's to end; a second `y` ends only the agent's own process.

A Neovim that you run outside aphelion can write the same ShaDa file at the moment aphelion ends one of its own. aphelion cannot order that one, but its own Neovims never stop at "Press ENTER" because of it.

When the list itself ends with an error, `aphelion tui` ends and prints it. Code you opened stays open with its unsaved edits, and the next `aphelion tui` shows it again beside a new list. If the list was killed, only the code stays on screen; close the terminal, or run `aphelion tui` in another one, to get the list back.

To end a window that was left running, without opening it:

```sh
tmux -S "$XDG_RUNTIME_DIR/aphelion/tmux.sock" kill-server
```

This ends every Neovim in it without asking, with their unsaved edits; Neovim's swap files recover them as usual. tmux signals only each pane's first process, so an agent that handles hangup may keep running; end it by its process id.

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

The rows are ordered by need: sessions waiting for you, then `working`, then statuses aphelion does not know, then `idle 60s+`, `idle` and `exited`, and last open code or an agent of the window without its session (`code open`, `agent open`, `agent ended`). Within each group the session that started first comes first, so a new session joins the end of its group. When the rows move, the selection stays on its session.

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
| grey, one of the 24 greys of the 256-colour palette, the one closest to your terminal's background with a contrast of at least 4.5:1 | idle, `idle 60s+`, exited, `code open`, `agent open` and `agent ended` rows, the labels, the folder, the branch, the lines and the key hint. A selected row's mark and name stay teal |
| red, your terminal's red | `no daemon`, `daemon stopped` and `hub off` in the header |

Everything else, a custom status such as `? compacting` too, is drawn in your terminal's normal colour. The screen asks the terminal for its text colour and its background when it starts and when you open the window in another terminal, and counts the background as dark until the terminal answers. On a light background a waiting status is bold in the normal text colour, because yellow is hard to read there.

The grey is not faint text, because some terminals draw faint text darker, which makes it stronger than normal text on a light background ([ADR 0020](decisions/0020-tui-style-guide.md)). It looks the same in a terminal with 24-bit colour, in one with 256 colours, and inside your own tmux ([ADR 0050](decisions/0050-quiet-text-is-a-grey-of-the-256-colour-palette.md)). Quiet text is drawn in your normal text colour instead:

- until the terminal has reported both colours. The screen does not wait for the answer; it redraws in the grey when the answer arrives. Over a slow connection with tmux 3.4 or 3.5, that is with your next key press in the list;
- with tmux 3.2a to 3.3a, which never tell aphelion the terminal's colours;
- on a terminal with 16 colours;
- on a theme on which no grey has at least 4.5:1 and less than the text, such as Solarized Light and Solarized Dark.

If you changed the colours 232 to 255 of your terminal, or let it make them from your theme (`palette-generate` in Ghostty, `palette_generate` in kitty), the grey is the one you set, and its contrast may be lower.

With `NO_COLOR` set to any value that is not empty (https://no-color.org), the screen draws no colour and the same characters; bold stays.

## Keys

In the list:

| Key | Does |
|---|---|
| `j`, `↓` | select the next session |
| `k`, `↑` | select the previous session |
| `enter` | open the session's code, and its agent below it when it has one |
| `a` | ask for a folder and start an agent there ([Starting an agent](#starting-an-agent)) |
| `ctrl-l` | move to the code beside the list, from every screen of the list, also with an agent below it; to the agent only when it stands there alone; the quit question closes |
| `alt-w` | nothing in the list; listed in the key help because it comes here from the code and from an agent |
| `alt-g` | move to the agent on screen |
| `alt-n` | go to the agent of the next session that waits ([below](#alt-n)) |
| `alt-s` | show the pane with the focus over the whole window, and back |
| `?` | show or hide the key help, which lists these keys and the marks |
| `q`, `ctrl+c` | quit, asking first when code is open or an agent runs ([Quitting](#quitting)) |

No other key does anything in the list. On the screens without a list, only `?`, `q`, `ctrl+c` and `alt-s` do, and in the window `a`, `ctrl-l` and `alt-n` too.

In the code, every key is Neovim's, except:

| Key | Does |
|---|---|
| `ctrl-h`, `ctrl-l` | in normal mode, move to the split on the left or right; from the leftmost split, `ctrl-h` moves to the list, and in the rightmost split `ctrl-l` does nothing |
| `alt-w` | move to the list, in every mode and whatever Neovim does: also when it hangs or waits in a prompt |
| `alt-g` | move to the agent below the code, in every mode; with no agent below, nothing |
| `alt-n` | go to the agent of the next session that waits |
| `alt-s` | show the pane with the focus over the whole window, and back |

In an agent, every key is the agent's, `ctrl-h`, `ctrl-j`, `ctrl-k` and `ctrl-l` too, except aphelion's `alt` keys:

| Key | Does |
|---|---|
| `alt-w` | move to the list |
| `alt-g` | move to the code above the agent; when its Neovim has ended, nothing |
| `alt-n` | go to the agent of the next session that waits |
| `alt-s` | show the agent over the whole window, and back |

Moving the focus to another pane also ends full screen. In insert mode and in a terminal inside Neovim, `ctrl-h` and `ctrl-l` are Neovim's, as usual, and aphelion takes no `ctrl-j` or `ctrl-k` anywhere ([ADR 0044](decisions/0044-only-alt-keys-belong-to-aphelion-in-an-agent.md)). aphelion's tmux server takes `alt-w`, `alt-g`, `alt-n` and `alt-s` before Neovim or the agent sees them, which is why they work when Neovim does not read keys.

The key line names these keys in short words, the `alt` keys together after `alt:`, so that each line fits 80 columns:

| Focus in | Key line |
|---|---|
| the list | `enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full` |
| the code | `ctrl-h ctrl-l splits and list (normal mode) · alt: w list g agent n next s full` |
| an agent | `alt: w list g code n next s full` |

These keys are defined once, in `internal/window/keys.go`, and the key help, the key line, tmux and Neovim all take them from there.

### alt-n

`alt-n` goes through the sessions whose status begins with `waiting`, in the list's order, starting after the selected session and wrapping round, and selects the one it goes to. For a session with an agent of the window it shows the code and the agent and moves the focus to the agent. For a session started in another terminal it shows the code and says that the session is answered in its own terminal; with nobody waiting it says so. Its words stand in place of the key line until the next key. In full screen it first brings back the whole window.

### Key clashes

- **Your Neovim maps `ctrl-h` or `ctrl-l` itself**, for example with vim-tmux-navigator. In the Neovims that aphelion starts, aphelion's normal-mode mappings are made after your configuration has loaded, so they replace yours there; your mappings in other modes stay. A later version lets you change aphelion's keys (#82).
- **Your terminal takes `alt-s`, `alt-w`, `alt-g` or `alt-n`** for itself, or sends another character for it, as macOS terminals do with Option. Set the terminal to send Alt as Meta: in macOS Terminal "Use Option as Meta key", in iTerm2 the Option key as "Esc+". A later version lets you change the key (#82).
- **Programs in the window never get `alt-w`.** Neovim has no default for it; in insert mode it would act as `Esc` and then `w`. zsh's emacs mode copies the region with it and Emacs saves the region with it (`kill-ring-save`); in the window neither works with `alt-w`. As with `alt-s`, `Esc` and `w` typed within 10 ms count as `alt-w`. In Claude Code, `alt-w` dismisses or restores the word `ultracode` in a prompt; in the window Backspace right after the word dismisses it.
- **`alt-g` and `alt-n`** have no default in Claude Code, opencode, Neovim or tmux. A mapping of your own for one of them, in Neovim or in an agent, does not work in the window until you can change aphelion's keys (#82). Claude Code's keybindings page uses `meta+g` as its example of a key to bind; if you copied it, it is aphelion's in the window.

## Without a daemon

- **No daemon.** The screen says that no aphelion daemon is running and shows how to start one. Once a daemon starts, its sessions appear with no key pressed. A socket file left by a daemon that was killed counts as no daemon.
- **The daemon stopped.** The sessions are gone at once and the screen says so; nothing on screen looks live. When a daemon starts again, its sessions appear by themselves.
- **Code you opened** keeps a row without a daemon too, which reads `code open`, and an agent you started one that reads `agent open` or `agent ended` ([The window](#the-window)). `a` starts agents without a daemon too; their hooks then go nowhere, and the agent works on.
- **Hub off.** Without `XDG_RUNTIME_DIR` the daemon opens no hub, and the window has no place for its sockets, so `aphelion tui` says so and does not start. Log in through a session that sets the variable, such as a systemd login, and start `aphelion tui` again.

The list notices a daemon by watching the hub's socket path, `$XDG_RUNTIME_DIR/aphelion/hub.sock`, and tries to connect on each change to it, never on a timer (ADR 0019). A daemon that hangs but keeps its socket open still looks live, because the hub sends nothing while nothing changes.
