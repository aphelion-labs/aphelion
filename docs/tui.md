# aphelion tui

`aphelion tui` opens one window with a keyboard-only list of the agent sessions on this machine and, beside it, the code of one or more sessions side by side in your own Neovim, each with an agent below it that you started there (ADR 0007, ADR 0022). The list takes the sessions from the [hub](daemon.md#the-hub) of `aphelion daemon` and follows every change without a key press. It reads nothing else: no transcript, no agent file and nothing from GitHub; only `d` reads what changed in a session's folder, with git ([What a session changed](#what-a-session-changed)). It writes nothing except to the terminal and its sockets.

```sh
make build
./bin/aphelion daemon >/dev/null &
./bin/aphelion tui
```

The window needs tmux, Neovim and a Nerd Font ([What it needs](#what-it-needs)).

The daemon's stdout goes to `/dev/null` because the daemon stops updating the hub when nobody reads its stdout ([docs/daemon.md](daemon.md#the-hub)).

```
 󰕲 Sessions   6   2 waiting

▌󰌾 9-tui-list                permission  󰌾 9-tui-list
 󰆆 review-53                   question    Waiting for your permission

 󰒓 hub-docs                     working  󰣪 Bash go test ./internal/tui/... -run
 󰔟 squash-fix                compacting    TestScreens -count=1
                                           14:02  no result yet
 󰤄 Nightly dependency audit   idle 60s+
 󰅖 old-port-test                 exited  Answer it in the terminal it runs in.

                                         󰉋 …work/aphelion/.worktrees/9-tui-list
                                         󰘬 9-tui-live-list-of-the-sessions-on-…

                                         󰋽 14:02  Asked to use Bash (hook)
                                         󰋽 14:02  Waiting for permission prompt
                                                  (registry)
```

This is the list alone at 80 columns, without its colours. The icons need a Nerd Font here too; without one they show as boxes, and the columns may not line up. [The look](#the-look) says how the window is drawn.

## What it needs

The window needs tmux 3.2a or newer and Neovim 0.7.0 or newer on `PATH`. These are the oldest versions that have every feature the window uses ([the table](tmux-and-neovim.md)), and tmux 3.2 often draws the list wrongly ([ADR 0025](decisions/0025-oldest-tmux-and-neovim-come-from-the-features-the-window-uses.md)). `aphelion tui` checks both before anything starts, and when one is missing or older it names each with the version it needs, and starts nothing. `aphelion daemon` needs neither. Only `d` needs git, 2.26.0 or newer; the rest of the window works without it ([d needs git](#d-needs-git)).

The window also needs a [Nerd Font](https://www.nerdfonts.com/) in the terminal, because it draws an icon beside each state, place and area ([ADR 0052](decisions/0052-the-window-needs-a-nerd-font.md)). Any Nerd Font will do, its "Mono" variant or its normal one. Without one, boxes or empty cells stand in place of the icons; the words beside them stay, so the window still says everything. A program cannot find out which font a terminal draws with, so `aphelion tui` does not check this and says nothing about it. `aphelion daemon` and every other command need no Nerd Font.

The window also needs `XDG_RUNTIME_DIR`: it keeps its sockets in the hub's folder, `$XDG_RUNTIME_DIR/aphelion/`. `aphelion tui` creates the folder with mode 0700 when it is missing, and refuses it when other accounts can use it.

## The window

The window is a tmux window on a tmux server of aphelion's own, with the socket `$XDG_RUNTIME_DIR/aphelion/tmux.sock` ([ADR 0023](decisions/0023-the-window-runs-its-own-tmux-server-and-drives-neovim-over-its-socket.md)). That server reads no tmux configuration file of yours and has no prefix key and none of tmux's default keys, so every key goes to the program in the pane. aphelion never contacts your own tmux server.
- **The list** is on the left. While no code is open, it takes the whole window and looks as described below.
- **The code.** `enter` opens the selected session's code beside the list, in your own Neovim, started in the session's folder with no file, as `nvim` alone would start there. Your Neovim configuration loads as usual. The code's title bar names its session and, where there is room, its folder. Each session gets a Neovim of its own. `enter` on another session shows it in place of the session used last ([Several sessions side by side](#several-sessions-side-by-side)) and puts that one's Neovim out of sight, where it keeps running with its unsaved edits, cursor and undo; opening its session again shows it as it was. When you end a Neovim on screen, for example with `:qa`, its pane closes: when the session's agent still runs, the agent takes the code's place, and `enter` starts a new Neovim above it; otherwise its column closes, and with no session left on screen the list takes the whole window again.
- **The agent.** An agent you start in the window ([Starting an agent](#starting-an-agent)) stands below its session's code, as wide as the code; the two share the height evenly, the agent taking the odd line. Its title bar names its session and the session's status, and, where there is room, its folder; in a narrow column the word `Agent` leaves first, then the status keeps only its icon, and then the name is shortened. Until the hub lists its session, it shows the last part of its folder. The agent goes out of sight and comes back together with its code, and keeps running meanwhile; aphelion never types into it. A session started in another terminal has no agent pane: its code takes the whole height.
- **The width.** Beside code, the list is as wide as its rows need, but at most a third of the window, however many sessions are on screen; the sessions take the rest. Past a third, names give way, each only in its own row. Beside code, the details are always below the list.
- **The key line**, the window's last line, names as many of aphelion's keys that do something in the pane with the focus as fit the window's width, in short words, with the `alt` keys together at the end ([Keys](#keys)). It stays in full screen. The key help (`?`) says the same in full words.
- **The focus.** The area with the focus has its title bar on the focus surface, its kind in blue, and its edge on the same surface ([The look](#the-look)). Without colour, the kind in its title bar is bold.
- **A session that cannot be opened.** `enter` on a session of another machine says on which machine it runs and opens nothing. `enter` on a session whose folder is gone says so. The message takes the place of the details until the next key. When an agent of the window belongs to the session, `enter` then shows that agent alone and moves the focus to it.
- **Open code stays reachable**, whatever happens to its session ([ADR 0024](decisions/0024-the-windows-layout-key-line-focus-and-quitting.md)). While the daemon does not list its session, or no daemon runs, the code has a quiet row at the end of the list, with the name the session had and `code open` in place of a status. `enter` shows it, also when its folder is gone. The row goes when you end that Neovim.
- **After `/clear`** in Claude Code, the process has a new session. The open code goes with it: `enter` on the new session shows the same files. aphelion knows the new session by its process and folder. When there is any doubt, for example because the new session already has code open, both keep a row of their own. An agent started in the window has no doubt: its session is the one whose `pid` is the agent's process, so after `/clear` its code and agent go to the new session.
- **An agent's row** is its session's row, with the name and status as the hub writes them ([ADR 0037](decisions/0037-the-agents-place-keys-and-end.md)). While the hub does not list the session, also without a daemon or before the agent's first listing, the agent and its code keep one quiet row at the end of the list, which reads `agent open` while the agent runs and `agent ended` as soon as it has ended, without a key press. The row goes when the agent's pane closes.
- **A session that runs somewhere else now.** When you resume the session of an agent of the window in another terminal while the agent still runs, the session's row shows the one in the other terminal, and the agent and its code get a row `agent open` of their own. When the agent had ended, its last screen and its code stay with the session. When you resume a conversation in an agent of the window and that session already had code open, the session's row shows the agent with the code above it, and the other code gets a row `code open`.
- **An agent that ended** keeps its last screen, and its title bar says `ended`, so you can read why. Its row shows what the hub says, `exited`, and later `agent ended`. The pane stays until a new agent takes its place, you end the Neovim above it, or you quit. When that Neovim had ended before the agent, the last screen stays too, and `enter` starts a new Neovim above it. Nothing starts again by itself.

Closing the terminal closes nothing: the window, every Neovim and every agent in it, and the list keep running, and the next `aphelion tui` shows the same window again, with the same sessions on screen, what `alt-x` hid and the steps for `alt-z`. An agent that waits on a question or a permission still waits, and you answer it there. Two terminals can show the window at once; it takes the size of the terminal used last.

## Several sessions side by side

Each session on screen has a column of its own right of the list, its code above its agent, from left to right in the order you put them there ([draft ADR 0061](decisions/0061-several-sessions-side-by-side-each-with-its-agent-and-alt-z-undoes-alt-n-and-alt-x.md)). The columns share the width the list leaves evenly; where it does not divide evenly, the columns on the left get one column more each.

- **The session used last** is the session on screen whose column had the focus most recently. `enter` and `alt-n` show a session in its place, and `ctrl-v` opens a new column right of it. When it leaves the screen, the one used before it takes its role.
- **`ctrl-v`** in the list shows the selected session in a new column right of the session used last, starts what `enter` would start, and moves the focus there. With no session on screen it does what `enter` does; in full screen it first brings back the whole window. A session that is on screen is never shown twice: `enter`, `ctrl-v` and `alt-n` on it move the focus there and bring back what of it `alt-x` hid.
- **Room.** Before `ctrl-v`, or an `alt-z` that brings back a column, adds a column, the window asks each Neovim that would then be on screen how many columns it needs: its `'winwidth'` and its columns for numbers, signs and folds. A column without a Neovim to ask counts as needing the most that one of the others needs. When one would get fewer, the key line says so, with the narrowest width and the need, and nothing changes. aphelion uses no width of its own, also not for an agent. While a Neovim has not answered, the key line names the session it waits for; there is no clock, and the next key or a move of the focus drops the `ctrl-v` or `alt-z`.
- **`alt-x`** hides the code or the agent you are in, in every mode and also from a Neovim that hangs; what it hides keeps running out of sight, and no program gets the key. The other area of its session takes the whole column and the focus; when there is none, the column closes, the others share its width, and the focus goes to the session on its left or to the list. In full screen it brings back the window without what it hid. In the list it does nothing.
- **`alt-z`** undoes the latest `alt-x` or `alt-n`, and each press after that the one before. For `alt-x` it brings the area back in its place, in its column or as a column in its old place, with the focus in it; a column it brings back needs room as for `ctrl-v`, and without room it says so and keeps the step. For `alt-n` it brings back the session that `alt-n` replaced and the focus where it was, in the same mode of Neovim. It skips a step whose session, code or agent has ended, or that it can no longer undo exactly, and says when nothing is left. `enter` and `ctrl-v` are no steps. The steps are kept with the window as long as it runs, hold no text from a session, and end when you quit.
- **The list marks** the row of each session on screen with an eye icon at its end, after its status.
- **A narrower window hides nothing.** The sessions on screen share what is left, also when that is less than their Neovims need, and widen again with the window.
- **Moving between them.** From the list `ctrl-l` goes to the session right beside the list, and `alt-g` to the agent of the session used last, or of the one used before it that shows one. In Neovim's normal mode, `ctrl-h` and `ctrl-l` go through its splits first and then to the session beside, its code or else its agent; `ctrl-h` from the leftmost session goes to the list. `alt-g` moves only within its column, and `alt-w` goes to the list from every column.
- **`:q`** in one of several sessions ends only its Neovim: its agent takes the column, or else the column closes and the others share its width.

`ctrl-v` in the list does nothing in a terminal that keeps the key for pasting ([Key clashes](#key-clashes)).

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

## What a session changed

`d` in the list shows what changed in the selected session's folder, on one page in that session's Neovim. The page has a tab of its own, beside the list, and gets the focus. A Neovim that does not run yet starts, as `enter` starts it. The Neovim's other tabs, windows, cursors and unsaved edits stay as they were. `d` works on every row with a folder, also on a row `code open`.

- **Its name.** The page is called `aphelion://changes`, which your tab line and status line show. It is no file: Neovim reads and writes none by that name, and does not keep it among the files opened last.
- **Its colours.** Added and removed lines, the line that begins a place in a file (`@@`) and each file's heading stand apart over the whole row, in the colours that your own colour scheme gives Neovim's groups `DiffAdd`, `DiffDelete`, `Folded` and `Title`. Where a scheme gives a group only a text colour, as Neovim's own does for `DiffDelete`, only the text has it. The colours need neither `:syntax` nor treesitter, and the page has no file type, so nothing of yours for a file type runs on it. Without colours, `+` and `-` still say what each line is.
- **What it compares with.** The page shows the changes since the last commit that `HEAD` shares with `origin`'s default branch, as `refs/remotes/origin/HEAD` records it. On a branch of its own, that is where the branch left the default branch; on the default branch itself, the page shows what is not pushed yet. Its first line says which, naming the branch and the commit.
- **When there is no such commit.** Without a remote `origin`, the page compares with `HEAD`, so it shows what is not committed. So it does when `HEAD` shares no commit with `origin`'s default branch, and when that branch is not known here: not recorded, as with a remote added by hand, or gone, as after `origin` renamed it. The first line then says why. `git remote set-head origin --auto` records the default branch; `git clone` records it already. On a branch with no commit yet, every file is new.
- **No network.** Reading the changes contacts no remote. It uses only what git records here.
- **What it shows.** Every file that changed since that commit, as git's unified diff: in commits, not committed, staged or not, deleted, and new files that git does not track yet. Files that git ignores are left out. So are named pipes, sockets and devices, which git never lists. A folder that is a git repository of its own is named without its content. A renamed file shows as deleted and new, and a submodule as its commit.
- **Saved files only.** The page shows the files as they are saved. When the session's Neovim holds unsaved edits, the page says that they are not on it and names those files.
- **Several sessions in one folder.** The page's second line names the working tree and the session that works there. When other sessions of this machine work in the same working tree, also in a folder inside it, it names them too, and does not call the changes the selected session's.
- **No clock.** The page shows the changes as they were when `d` read them. `d` again reads them again and replaces the page; there is never a second page. Nothing reads them again by itself.
- **No page.** When there is nothing to show, the list's pane says why until the next key, and no Neovim starts: without git or with a git that is too old, in a folder that is not in a git working tree, when nothing changed, naming what it compared with, when the folder is gone, and for a session of another machine. When git fails for another reason, the list shows git's own message. In each case a page of that session that is open closes, so that no page shows changes that are gone.
- **A slow git.** git runs in the background, so the list and every Neovim keep answering keys, and the list says that it reads that session's changes. `d` again ends that git and starts a new one, and quitting ends every git that `d` started, with the programs that git started. No clock ends a slow git.
- **A page that comes late.** When git is done while you answer a question of the list, read the key help or are in the code or an agent, the page takes neither the focus nor your keys. The list then says `The changes of … are read: d shows them.`, and `d` on that session shows them without reading again.
- **Only text.** The page is a Neovim buffer with no file, no swap file and no modelines, and `d` writes no file. Every file name and line reaches Neovim as data, never as a command, so a name such as `` `touch x` ``, `a|b` or `%` is only text, and `enter` opens exactly that file. A name with a newline or another control character starts no line of its own: git writes it in quotes with escapes, such as `"b/new\nline"`.

The page names its keys below its first line. They work in normal mode, on the page only, and the page opens in normal mode, also when you left that Neovim in insert mode or any other:

| Key | Does |
|---|---|
| `]c` | move to the first line of the next change, as in Neovim's diff mode; at the last change the cursor stays |
| `[c` | move to the first line of the previous change; at the first change the cursor stays |
| `enter` | open the file at that line, in normal mode: an added or unchanged line at its line, a removed line where it was removed, a file's header at its first change. A window that shows the file already, in any tab, shows it there, with its unsaved edits; otherwise it opens in the window other than the page's that had the focus last. The page stays in its tab. For a deleted file it says that the file is gone |
| `q` | close the page and show the tab that was in front before `d` |

Elsewhere `q` is Neovim's own. The window's key line does not change while the page is in front, because tmux cannot see which tab Neovim shows.

### d needs git

Only `d` needs git: git 2.26.0 or newer on `PATH`, the oldest release it is tested with ([draft ADR 0060](decisions/0060-the-changes-page-compares-with-origins-default-branch-and-runs-git-with-the-folders-programs-off.md)). `aphelion tui` does not check for git, and the rest of the window works without it. With no git, or an older one, `d` says which version it needs and which it found.

A folder is not trusted ([ADR 0029](decisions/0029-projects-of-one-or-more-repositories.md)): its own git configuration, `.gitattributes` and `.git/info/attributes` can name programs that git would start, and a program of your own, such as Git LFS, can run what the folder names. So `d` starts no program but git, neither the folder's nor yours. It runs git with these settings overridden, whoever set them:

| Setting | Overridden by |
|---|---|
| `core.fsmonitor` | `-c core.fsmonitor=`. Empty, not `false`: a git older than 2.36 runs a program called `false` |
| `diff.external`, `diff.<driver>.command` | `--no-ext-diff` |
| `diff.<driver>.textconv` | `--no-textconv` |
| `filter.<name>.clean`, `.smudge`, `.process` and `.required`, for each filter that git's configuration defines, the folder's, yours or the system's | `-c filter.<name>.clean= -c filter.<name>.smudge= -c filter.<name>.process= -c filter.<name>.required=false` |
| hooks, `core.hooksPath`, `hook.<name>.command` | the commands of `d` run no hook; `-c diff.autoRefreshIndex=false` keeps `git diff` from writing the index, and so from running `post-index-change` |
| a submodule's own configuration | `--ignore-submodules=dirty --submodule=short` on every diff, so git runs nothing inside a submodule |
| a transport that fetches a missing object of a partial clone, and with it `core.sshCommand`, `core.gitProxy`, `remote.<name>.uploadpack` and `.vcs`, `url.<base>.insteadOf`, `credential.helper` and every remote helper, also when the folder sets `protocol.<name>.allow` | `GIT_NO_LAZY_FETCH=1`, and for a git that does not know it `GIT_ALLOW_PROTOCOL` with no protocol, which wins over every `protocol.*` setting |
| `fetch.bundleURI`, which such a fetch reads first, without a look at the allowed protocols | `-c fetch.bundleURI=` |
| `core.pager`, `pager.*` | `--no-pager` |

Each git runs as an argument list, never through a shell, with `GIT_OPTIONAL_LOCKS=0`, so that it writes no index, and without the variables that point git at another repository, such as `GIT_DIR`. Its diffs have no colour and no renames (`--no-color --no-renames`).

**With Git LFS or git-crypt**, a changed file shows on the page as it is on your disk, or only by its name when it is binary, and an unchanged one does not show. A file that was only touched, and every such file right after a clone, shows as changed too, until you run `git status` in the folder.

When a filter's name holds `=`, `-c` cannot override it, so `d` shows no page and says why. A folder whose configuration names another working tree (`core.worktree`) is read where git says, and the page's second line names that folder.

## Quitting

`q` or `ctrl+c` in the list quits; in the key help, `q` only closes the help. With no Neovim open and no agent running, the window closes at once. Otherwise the list asks first, in place of the details: it names each file with unsaved edits and its session, also in code that `alt-x` hid, each Neovim that has not answered yet, each running agent with its session and status, and the sessions whose code is open. It asks every Neovim at once and waits for none: the answers fill in as they come. `y` quits; any other key keeps everything. A question too long for the place of the details takes the list's whole pane, and what does not fit even there is counted (`… and 12 more`), so `y` never throws away something that the question did not name or count. In a pane too small even for that, the list says so and `y` keeps everything.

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

`shift-enter` and `ctrl-enter` in an agent ([shift-enter and ctrl-enter](#shift-enter-and-ctrl-enter)): inside your own tmux they reach the agent only when your tmux passes them on too, so add these two lines to your tmux configuration:

```
set -s extended-keys on
set -as terminal-features '*:extkeys'
```

The first passes the keys on to a program that asks for them, the second lets your tmux ask your terminal for them. This works with your tmux 3.2a or newer, when aphelion's window runs with tmux 3.5a or newer. With your tmux 3.2a to 3.4 and these lines, `ctrl-enter` does nothing in a program that does not ask for it, aphelion's window with tmux 3.2a to 3.5 included. With your tmux 3.5 and these lines, `shift-backspace` and `alt-backspace` can type a character of tmux's own in every program; tmux 3.5a mended that.

## The screen

The list's pane is the list's terminal: what this page says about the terminal and its size holds for the pane.

tmux draws the list's title bar above it: the list's icon and `Sessions`, the number of sessions and, as a yellow badge, how many of them wait for you. When something is wrong, a red badge says `no daemon`, `daemon stopped` or `hub off` instead. In a narrow pane the number goes first, then `Sessions`, and the badge last; nothing is cut inside an item. While the key help is shown, the bar reads `Keys`.

The list has one line per session: the icon of its state, its name and its status. A waiting status drops its `waiting: ` prefix there, because its icon already says it, so `waiting: question` reads `question` after the icon of a question. The selected session's row starts with `▌`. The details of the selected session stand beside the list, on a surface of their own, and follow the selection.

On a terminal of 80 columns or more, the list side is as wide as its rows need, but at most half the screen; the details take the rest. Narrower than 80 columns, for example in a column beside your editor, the details go below the list. The list then takes the rows it needs, but at most half of the pane's rows, and the details take the rest. Changing the terminal's size switches between the two at once. There is no smallest terminal size.

The rows are ordered by need: sessions waiting for you, then `working`, then statuses aphelion does not know, then `idle 60s+`, `idle` and `exited`, and last open code or an agent of the window without its session (`code open`, `agent open`, `agent ended`). Within each group the session that started first comes first, so a new session joins the end of its group. When the rows move, the selection stays on its session. Where every session and the empty rows fit, an empty row sets apart the sessions that wait, those that work or are busy, and those that rest, and one stands above the first session and one below the last. Where the height gets short, the ones between the groups and above the first session go first, together. The one below the last session goes only where it would hide a session. The details begin with an empty row too. The facts give way before it, and it goes only where it would hide a line above them.

When a row does not fit, the name gives way first, so the icon and the status stay whole. A long name is cut only in its own row and shortens no other row.

## The details

The details show, from top to bottom, with no labels:

- the icon of the session's state and its name;
- its status. Two statuses that aphelion itself defines are written out: `waiting: permission` reads `Waiting for your permission` and `waiting: question` reads `Waiting for your answer`. Every other status is shown as the hub serves it;
- the latest action: the tool and its target, and below them, in quiet text, its time and `latest action`, or `no result yet` while the action has no result. While the session waits, the latest action stands on a surface of its own, so that what the agent asks for is found first. It does not say that this is the action a permission is for, because no source reports that;
- for a session that waits, how to answer it: `alt-g answer it` when `alt-g` goes to its agent, that of the session used last; `enter show it, then alt-g answer it` when it has another agent of the window, on screen or not; and `Answer it in the terminal it runs in.` for a session started elsewhere;
- the folder, with `~` for your home folder;
- the branch;
- the session's facts (`status_facts`), which say why it has its status, each ending with where it was observed in brackets, for example `Busy (registry)`. Each fact is shown whole, as the hub serves it.

Something with nothing to show, such as a session with no activity yet, is left out.

Each fact carries its time before its text, and the latest action below it, in your local time zone: `14:02` on the current day and `24 Dec 09:12` on another. A fact the source recorded no time for has none. The day is read when the screen is drawn; the screen redraws only when something changed, so a screen left open over midnight shows yesterday's times without a date until the next change, key or resize. The screen shows no ages and reads nothing inside a fact's text.

The latest action and the facts wrap, and their later lines start under the text. The folder is shortened from the left, because the end of a path says the most, and the branch is cut at the right. A shortened field starts or ends with `…`.

## Nothing hidden without a sign

- When the list has more sessions than rows, its first row is `…` when sessions above are hidden, and its last row is `…` when sessions below are hidden. The list scrolls no further than it must, and the selected session is always visible, even when that leaves no row for a sign.
- When the details are taller than their room, their last line is `…`. The facts come last, so they go first.
- No line is wider than the terminal.

Text from a session cannot control the terminal: control characters and bidirectional formatting characters are shown as `�`.

## The look

Each part of the window that aphelion draws lies on a background of its own, a surface: the list, the details, the title bars, the key line and a question. No two neighbours share one, so the parts are told apart without lines between them ([ADR 0053](decisions/0053-the-windows-look-surfaces-icons-and-one-meaning-per-colour.md)).

- **Title bars.** The list, the code and the agent each have a title bar at the top, which begins with the area's icon and its kind, `Sessions`, `Code` or `Agent`, on a chip with a slanted end. In a narrow pane the word leaves and the icon stays.
- **The focus.** The area with the focus has its title bar on the focus surface, with its kind in blue, and its edge that faces another area on the same surface over its whole height. Code above an agent has no such edge, only its title bar. Exactly one area is marked, the list like the others. The other title bars stay on the bar surface.
- **The selection.** The selected session's row starts with `▌` and lies on the selection surface. While another area has the focus or a question is shown, the row lies on a quieter surface and `▌` is quiet.
- **The details** keep a margin at their left and right as wide as the list's own margin, the column of `▌`, so that the details and the list line up: below the list, the details' icons stand in the column of the list's icons.
- **The questions.** The folder question and the quit question stand in place of the details on a surface of their own, under a heading in blue: `Start an agent in which folder?` and `Quit aphelion?`. The folder lies on a surface of its own below it, like a field, and what is wrong with it stands below that in red. The quit question names first, in red, the files that would be lost.
- **The key line** draws each key bold and blue and its words soft, with ` · ` between the items, on the bar surface.

### Icons

Each state has an icon beside its word, and so do the folder, the branch, the latest action, each fact, what goes wrong or gets lost, an unsaved file, and each area in its title bar. An icon never stands without its word, except in a title bar without room for the word. The latest action has one icon whatever the tool, because aphelion reads no agent's tool names. The icons come from the Material Design set of the Nerd Fonts ([What it needs](#what-it-needs)); ADR 0053 lists them. Each takes one cell, and a space follows it, so an icon that a font draws wider than its cell covers only its own space.

- A session that waits for you, whose status is `waiting` or starts with `waiting: `, has the icon of its waiting status, and its row is bold. The list's title bar counts these sessions as "N waiting".
- A status aphelion does not know is shown as the agent reported it, such as `compacting` or `unknown`, after an icon of its own.
- An exited session stays in place with the word `exited`, last in the order, for as long as the daemon lists it ([docs/daemon.md](daemon.md#fixed-values)).

### Colours

Each colour has one meaning:

| Colour | Means | Used for |
|---|---|---|
| yellow | waits for you | the icon and word of a waiting state, the phrase in the details, the waiting count in the list's title bar, the state in the agent's title bar while it waits |
| green | works | the icon and word of `working` |
| magenta | busy with something else | the icon and word of every status aphelion does not know, such as `compacting` |
| blue | where your keys go, and the keys | the kind in the title bar of the area with the focus, `▌` with the focus, key names in the key line, the key help, the details and the questions, a question's heading |
| cyan | where the work is | folders and branches, and their icons |
| red | goes wrong or gets lost | `no daemon`, `daemon stopped` and `hub off` in the list's title bar, a question's error, unsaved files in the quit question |

Text comes in four kinds, from loud to quiet: strong for the name and phrase of a session that waits and the name atop the details; normal for names and values; soft for the names of resting sessions, the words of the key line and the facts; quiet for times, `latest action` and `no result yet`, and resting states: `idle`, `idle 60s+`, `exited`, `code open`, `agent open` and `agent ended`. Bold is the only text attribute besides colour; aphelion draws no faint text and no reverse video.

Colour only ever adds to an icon or word that is already there, so the window reads the same without it.

Every text has a contrast of at least 4.5:1 with its surface, and every icon at least 3:1 (WCAG 2.2, 1.4.3 and 1.4.11), in both schemes, which tests measure for every pair the window draws. Where a kind of text or a colour falls short on a surface, the next louder kind of text is drawn there instead; on Moonfly's selected row with the focus, for example, the name and the state's word are strong. No colour of a scheme is changed.

### The two schemes

The colours come from two established colour schemes that aphelion brings along: Moonfly on a dark background and GitHub Light on a light one ([ADR 0051](decisions/0051-the-window-takes-its-colours-from-moonfly-and-github-light.md)). They do not follow your terminal's theme: on another dark theme, the window is Moonfly beside a Neovim in your own colours.

| Scheme | Project | Taken from | Licence |
|---|---|---|---|
| Moonfly | [vim-moonfly-colors](https://github.com/bluz71/vim-moonfly-colors) | commit 2b11ac6 | MIT, Copyright (c) 2017-present vim-moonfly-colors authors |
| GitHub Light | [Primer Primitives](https://github.com/primer/primitives) | 11.10.1, commit 4f2d11b | MIT, Copyright (c) 2018 GitHub Inc. |

Both licence texts are kept beside the scheme tables, in `internal/tui/LICENSE.moonfly` and `internal/tui/LICENSE.github-light`.

The list asks the terminal for its background, through aphelion's tmux, when it starts and again whenever a terminal shows the window or leaves it. A dark background gets Moonfly, a light one GitHub Light, with no key pressed. Over a slow connection the answer can reach tmux only after the list asked: tmux 3.6 then tells the list, and the window changes by itself; with tmux 3.4 and 3.5 it changes with your next key press in the list. Inside your own tmux 3.6, the window also changes by itself when you take that tmux from a dark terminal to a light one. Two terminals that show the window at once get one scheme, by the background tmux reports for the first.

**While the background is not known**, and always with tmux 3.2a to 3.3a, which never report it, the whole window is drawn in Moonfly, the agent's pane too. On a light terminal, an agent with a light theme of its own can then be hard to read. tmux 3.4 or newer reports the background, and solves it.

**The agent's pane.** While a scheme is drawn, tmux gives the agent's pane the scheme's pane surface as its background and the scheme's normal text as its text colour, so that the window matches and text without a colour of its own stays readable. The agent's own colours reach the terminal unchanged. aphelion gives Neovim no colour scheme, option or highlight: your configuration decides how the code looks.

### Colour depth

- **24-bit colour.** Each colour reaches the terminal as written.
- **256 colours.** aphelion still sends each colour as 24-bit colour, and tmux rounds it to the nearest colour of the 256-colour palette, by the same rule in aphelion's tmux and in your own. The contrast after that rounding is measured in the tests too. If you changed your terminal's 256-colour palette, or let it make the palette from your theme (`palette-generate` in Ghostty, `palette_generate` in kitty), the colours are the ones you set, and their contrast may be lower.
- **Fewer than 256 colours.** While tmux reports fewer than 256 colours for any terminal that shows the window, the window draws no colour, as with `NO_COLOR`, because the contrast of a terminal's own 16 colours cannot be known. When that terminal leaves, the colours come back with no key pressed.

With `NO_COLOR` set to any value that is not empty (https://no-color.org), the window draws no colour and no background, and the same characters but for the slanted ends in the title bars. Bold stays: a waiting row is bold, and so is the kind in the title bar of the area with the focus. tmux's lines then stand between the areas, since there are no surfaces to tell them apart.

### Icons in an East Asian locale

The list counts each icon as one cell wide, as most terminals draw them. Unicode leaves the width of these icons open ("ambiguous"), and a terminal that draws such characters two cells wide, as some do in an East Asian locale or with a setting for it, draws the icons wider, and the rows of the list no longer line up.

## Keys

In the list:

| Key | Does |
|---|---|
| `j`, `↓` | select the next session |
| `k`, `↑` | select the previous session |
| `enter` | open the session's code, and its agent below it when it has one, in place of the session used last |
| `ctrl-v` | open the session's code, and its agent, in a new column right of the session used last ([Several sessions side by side](#several-sessions-side-by-side)) |
| `a` | ask for a folder and start an agent there ([Starting an agent](#starting-an-agent)) |
| `d` | show what changed in the session's folder, on a page in its Neovim ([What a session changed](#what-a-session-changed)) |
| `ctrl-l` | move to the session right beside the list, from every screen of the list: to its code, also with an agent below it, or to its agent where it shows no code; the quit question closes |
| `alt-w` | nothing in the list; listed in the key help because it comes here from the code and from an agent |
| `alt-g` | move to the agent of the session used last, or of the one used before it that shows an agent; when the list fills the window, the whole window comes back |
| `alt-n` | go to the agent of the next session that waits ([below](#alt-n)) |
| `alt-s` | show the pane with the focus over the whole window, and back |
| `alt-x` | nothing in the list |
| `alt-z` | undo the latest `alt-x` or `alt-n` |
| `?` | show the key help ([below](#the-key-help)) |
| `q`, `ctrl+c` | quit, asking first when code is open or an agent runs ([Quitting](#quitting)); in the key help `q` closes the help instead |

No other key does anything in the list. On the screens without a list, only `?`, `q`, `ctrl+c` and `alt-s` do, and in the window `a`, `ctrl-l` and `alt-n` too.

In the code, every key is Neovim's, except:

| Key | Does |
|---|---|
| `ctrl-h`, `ctrl-l` | in normal mode, move to the split on the left or right; from the leftmost or rightmost split, to the session on screen on that side, its code or else its agent; from the leftmost session `ctrl-h` moves to the list, and in the rightmost split of the rightmost session `ctrl-l` does what it does in Neovim without aphelion: your own normal-mode mapping of `ctrl-l`, or else Neovim's own, which redraws the screen and, by Neovim's default mapping, clears the search highlighting |
| `alt-w` | move to the list, in every mode and whatever Neovim does: also when it hangs or waits in a prompt |
| `alt-g` | move to the agent below the code, in every mode; when the code fills the window, the agent fills it instead; with no agent below, nothing |
| `alt-n` | go to the agent of the next session that waits |
| `alt-s` | show the pane with the focus over the whole window, and back |
| `alt-x` | hide the code, in every mode and also when Neovim hangs |
| `alt-z` | undo the latest `alt-x` or `alt-n` |

In an agent, every key is the agent's, `ctrl-h`, `ctrl-j`, `ctrl-k` and `ctrl-l` too, except aphelion's `alt` keys:

| Key | Does |
|---|---|
| `alt-w` | move to the list |
| `alt-g` | move to the code above the agent; when the agent fills the window, the code fills it instead; when its Neovim has ended, nothing |
| `alt-n` | go to the agent of the next session that waits |
| `alt-s` | show the agent over the whole window, and back |
| `alt-x` | hide the agent; it keeps running out of sight |
| `alt-z` | undo the latest `alt-x` or `alt-n` |

Moving the focus to another pane also ends full screen, except `alt-g` between the code and the agent, which keeps it; when it ends, every pane has the size it would have had without it. In insert mode and in a terminal inside Neovim, `ctrl-h` and `ctrl-l` are Neovim's, as usual, and aphelion takes no `ctrl-j` or `ctrl-k` anywhere ([ADR 0044](decisions/0044-only-alt-keys-belong-to-aphelion-in-an-agent.md)). aphelion's tmux server takes `alt-w`, `alt-g`, `alt-n`, `alt-s`, `alt-x` and `alt-z` before Neovim or the agent sees them, which is why they work when Neovim does not read keys.

The key line names these keys in short words, the `alt` keys together after `alt:`. In a window too narrow for a whole line, whole items leave it, the least important first, and the `alt` keys and `?` stay; in the list `ctrl-l code` leaves first, then `ctrl-v beside`, `q quit`, `d changes`, `a new` and `enter open`, so at 80 columns beside code and an agent the line reads `enter open · a new · d changes · ? keys · q quit · alt: g agent n next s full` ([draft ADR 0058](decisions/0058-the-key-review-one-rule-for-aphelions-keys-and-what-changes.md)). It leaves out a key that does nothing there, such as `ctrl-l` and `alt-g` in the list while no code and no agent is shown, or `enter` and `d` while the list has no session, and while a question or the key help is shown it names only its keys ([ADR 0054](decisions/0054-the-key-line-names-only-keys-that-do-something-there.md)). It names `ctrl-v beside` only while a session is on screen, since without one `ctrl-v` does what `enter` does. `z back` stands among the `alt` keys while a step for `alt-z` is left, without asking first whether `alt-z` would skip it; in the list at 80 columns it pushes out `q quit`:

| Where | Key line |
|---|---|
| the list, with code and an agent | `enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: g agent n next s full` |
| the list, with code | `enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: n next s full` |
| the list alone | `enter open · a new · d changes · ? keys · q quit · alt: n next` |
| the list at 80 columns, with code, an agent and a step left | `enter open · a new · d changes · ? keys · alt: g agent n next s full z back` |
| the code, with an agent | `ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide` |
| the code, without an agent | `ctrl-h ctrl-l splits, list · alt: w list n next s full x hide` |
| the code, with an agent and a step left | `ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide z back` |
| an agent, with code | `alt: w list g code n next s full x hide` |
| an agent alone | `alt: w list n next s full x hide` |
| the quit question | `y quit · any other key stay` |
| the folder question | `enter start · esc cancel` |
| the key help | `esc q ? close` |

These keys are defined once, in `internal/window/keys.go`, and the key help, the key line, tmux and Neovim all take them from there.

### alt-n

`alt-n` goes through the sessions whose status begins with `waiting`, in the list's order, starting after the selected session and wrapping round, and selects the one it goes to. When that session is on screen, it only moves the focus to its agent, or to its code when it has no agent of the window. Otherwise it shows the session in place of the session used last, which keeps running out of sight, and `alt-z` brings that one back with the focus where it was. For a session with an agent of the window it shows the code and the agent and moves the focus to the agent. For a session started in another terminal it shows the code and says that the session is answered in its own terminal; with nobody waiting it says so. Its words stand in place of the key line until the next key. In full screen it first brings back the whole window. With tmux older than 3.6, tmux draws nothing that a pane writes while the words stand, except the first screen of the code that `alt-n` opens; the rest shows at the next key.

### shift-enter and ctrl-enter

In Claude Code `shift-enter` makes a new line and `ctrl-enter` sends the queued messages now; in opencode both make a new line; each where the terminal sends them. With tmux 3.5a or newer, aphelion's tmux asks every terminal for keys in their long form, never in the kitty keyboard protocol, and passes them on to a program that asks for them; so the two keys reach an agent in the window that asks for them ([ADR 0059](decisions/0059-the-windows-tmux-passes-extended-keys-on-to-programs-that-ask.md)). In the list they open the code, as `enter` does. Neovim asks for keys in their long form itself, so it gets them too. With tmux 3.2a to 3.5 the window passes no key on in its long form, because 3.2a to 3.4 would drop the two keys for a program that does not ask and 3.5 would spoil `shift-backspace` and `alt-backspace`; there the two keys arrive as `enter` everywhere, and in an agent they send the message.

With tmux 3.5a or newer and a terminal that sends keys in their long form, `ctrl-esc` and `ctrl-shift-backspace` do nothing in the list, where they were `esc` and backspace, and `ctrl-minus` no longer types `-` in the folder question.

Whether your terminal sends them:

| Terminal | `shift-enter` and `ctrl-enter` |
|---|---|
| xterm | sent, without a setting (xterm 407) |
| iTerm2, foot, mintty | sent, without a setting, tmux says; not checked |
| Kitty | sent once you add `map shift+enter send_text all \x1b[13;2u` and `map ctrl+enter send_text all \x1b[13;5u` to `kitty.conf` (Kitty 0.45.0) |
| Alacritty | sent once you add the lines below to `alacritty.toml` (Alacritty 0.16.1) |
| rxvt-unicode, st | not sent: the agent gets `enter` (rxvt-unicode 9.31, st 0.9.3) |
| GNOME Terminal, Ptyxis | cannot send them: the agent gets `enter`; not checked |

```toml
[keyboard]
bindings = [
  { key = "Enter", mods = "Shift", chars = "\u001b[13;2u" },
  { key = "Enter", mods = "Control", chars = "\u001b[13;5u" },
]
```

With these lines Kitty and Alacritty always send the long form, also to programs that never asked for it, such as a plain shell, where the two keys then no longer work as `enter`.

The versions in the table are those tried, on 2026-12-28. Terminals not in the table were not checked. Inside your own tmux, it needs two settings too ([Inside your own tmux](#inside-your-own-tmux)).

Neovim tells `ctrl-i` apart from `tab` once it gets keys in their long form, so with tmux 3.5a or newer a mapping of yours can change. With mappings of both `<Tab>` and `<C-i>`, `ctrl-i` runs the one of `<C-i>` in the window. With Neovim 0.7.0, a mapping of `<Tab>` alone no longer runs on `ctrl-i`, which then does what Neovim's own `ctrl-i` does, and a mapping of `<C-i>` alone now runs on it. `ctrl-/` then arrives in Neovim as `<C-/>` and no longer as `<C-_>`, so a mapping of `<C-_>` for it needs one of `<C-/>` too; without one it starts a search, as in xterm without aphelion.

### The key help

`?` shows the key help over the whole window, also while code and an agent are open; the panes beside the list keep running and get no key. Its first line is the rule: `alt` with a letter is aphelion's and works everywhere; every other key belongs to the area you are in. Then every key of the window follows, grouped by where it works, `Everywhere`, `In the list` and `In your code (normal mode)`, with what it does there, and `What a session does`: each state with its icon, its word and what it means. The states stand beside the keys where both fit without wrapping, else below them. Short of rows the help leaves out empty rows first, the one at the top before those between its parts, and of those the lowest first, then the states, then the rule, and never a key; at 80x24 it shows the rule and every key, with an empty row above each group. In a terminal too short even for the keys, the last row ends in `…`.

While it is shown the help takes the list's keys, as a question does: `esc`, `q` and `?` close it and bring back the window as it was, `ctrl-l` closes it and moves to the code, `ctrl+c` quits as in the list, and the list's other keys, `j`, `k`, `enter`, `a` and `d` among them, do nothing. The `alt` keys work as everywhere; those that move the focus or end the full screen close the help. The key line reads `esc q ? close`.

### Key clashes

- **Your Neovim maps `ctrl-h` or `ctrl-l` itself**, for example with vim-tmux-navigator. In the Neovims that aphelion starts, aphelion's normal-mode mappings are made after your configuration has loaded, so they replace yours there, except that `ctrl-l` in the rightmost split still runs your normal-mode mapping of it; your mappings in other modes stay. A mapping of `ctrl-h` or `ctrl-l` for one buffer only, or one that a plugin makes later, replaces aphelion's, and the key then does what yours does in every split. A later version lets you change aphelion's keys (#82).
- **Your terminal takes `alt-s`, `alt-w`, `alt-g`, `alt-n`, `alt-x` or `alt-z`** for itself, or sends another character for it, as macOS terminals do with Option. Set the terminal to send Alt as Meta: in macOS Terminal "Use Option as Meta key", in iTerm2 the Option key as "Esc+". A later version lets you change the key (#82).
- **Your terminal keeps `ctrl-v`** for pasting. As they come, these terminals paste on a plain `ctrl-v` and never pass the key on (their default key bindings, read in each project's source or documentation on 2026-12-28): the terminal pastes the clipboard as marked text, tmux passes the paste on, and the list takes no pasted text outside the folder question, so `ctrl-v` in the list does nothing there. How each passes the key on:
  - **Windows Terminal**, also with Windows OpenSSH inside it: the `settings.json` it writes binds `ctrl+v` to paste; remove that binding.
  - **Visual Studio Code's terminal on Windows**: set `terminal.integrated.sendKeybindingsToShell` to `true`.
  - **The terminal of JetBrains IDEs** on Windows and Linux: remove `ctrl-v` from the action `Terminal.Paste` in the IDE's keymap.
  - **The classic Windows console**: it keeps the key only while "Enable Ctrl key shortcuts" is on in its properties and the program in it reads processed input; turn the setting off. Windows OpenSSH's `ssh.exe` turns processed input off, so through it the key is passed on.
  - **ConEmu** and **Warp on Windows**: how to pass it on was not looked up.

  `ctrl-v` reaches the window in Visual Studio Code on Linux and macOS, GNOME Terminal, Konsole, xfce4-terminal, kitty, Alacritty, WezTerm, foot, Ghostty, mintty, Tabby, Hyper, Warp on Linux and macOS, and xterm.js. Terminal.app and iTerm2 were not checked.
- **Programs in the window never get `alt-w`.** Neovim has no default for it; in insert mode it would act as `Esc` and then `w`. zsh's emacs mode copies the region with it and Emacs saves the region with it (`kill-ring-save`); in the window neither works with `alt-w`. As with `alt-s`, `Esc` and `w` typed within 10 ms count as `alt-w`. In Claude Code, `alt-w` dismisses or restores the word `ultracode` in a prompt; in the window Backspace right after the word dismisses it.
- **`alt-g` and `alt-n`** have no default in Claude Code, opencode, Neovim or tmux. A mapping of your own for one of them, in Neovim or in an agent, does not work in the window until you can change aphelion's keys (#82). Claude Code's keybindings page uses `meta+g` as its example of a key to bind; if you copied it, it is aphelion's in the window.
- **`alt-x` and `alt-z`** have no default in Claude Code, opencode or Neovim. In a shell in a terminal inside Neovim, bash's and zsh's `alt-x`, which runs a command by its name, and zsh's `alt-z`, which runs the last one again, do not work in the window ([the keyboard map](keyboard-map/index.html)).

## Without a daemon

- **No daemon.** The screen says that no aphelion daemon is running and shows how to start one. Once a daemon starts, its sessions appear with no key pressed. A socket file left by a daemon that was killed counts as no daemon.
- **The daemon stopped.** The sessions are gone at once and the screen says so; nothing on screen looks live. When a daemon starts again, its sessions appear by themselves.
- **Code you opened** keeps a row without a daemon too, which reads `code open`, and an agent you started one that reads `agent open` or `agent ended` ([The window](#the-window)). `a` starts agents without a daemon too; their hooks then go nowhere, and the agent works on.
- **Hub off.** Without `XDG_RUNTIME_DIR` the daemon opens no hub, and the window has no place for its sockets, so `aphelion tui` says so and does not start. Log in through a session that sets the variable, such as a systemd login, and start `aphelion tui` again.

The list notices a daemon by watching the hub's socket path, `$XDG_RUNTIME_DIR/aphelion/hub.sock`, and tries to connect on each change to it, never on a timer (ADR 0019). A daemon that hangs but keeps its socket open still looks live, because the hub sends nothing while nothing changes.
