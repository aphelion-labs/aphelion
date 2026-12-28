## ADDED Requirements

### Requirement: d shows what changed in a session's folder

`d` in the list SHALL read what changed in the selected session's folder and show it on one page, in a Neovim tab of its own in that session's Neovim, beside the list, with the focus there; a Neovim that does not run yet SHALL start as `enter` starts it (owner, issue #80, 2026-12-28, decisions 2 and 3). Opening the page SHALL leave the Neovim's other tabs, windows, buffers, cursors and unsaved edits as they were.

#### Scenario: First d

- **WHEN** the code of session A was never opened, A's folder is a git repository with a change, and the user presses `d` on A
- **THEN** A's Neovim starts in A's folder beside the list, has the focus, and shows the page of changes in a tab of its own

#### Scenario: Open files stay as they are

- **WHEN** A's Neovim has two splits, one of them on `hub.go` with an unsaved edit and the cursor on line 12, and the user presses `d` on A in the list
- **THEN** the page is shown in a new tab, and the first tab still has the same two splits, `hub.go` still has the unsaved edit, and its cursor is still on line 12

### Requirement: d works on every row with a folder

`d` SHALL work on every row of the list that has a folder, also on a row of open code that the hub no longer lists (requirement "Open code keeps a row").

#### Scenario: A row of open code

- **WHEN** the hub no longer lists session A, whose code is open, and the user presses `d` on its row `code open`
- **THEN** A's Neovim shows the page of the changes in A's folder

### Requirement: The page compares with where the branch left origin's default branch

The page SHALL compare the folder with the last commit that its `HEAD` shares with the default branch of `origin` (`refs/remotes/origin/HEAD`); on that branch itself this shows what is not pushed yet. Without a remote `origin`, it SHALL compare with `HEAD`, which shows what is not committed. The page's first line SHALL say what it compares with, naming the branch and the commit where there is one (owner, issue #80, 2026-12-28, decision 1).

#### Scenario: A branch of its own

- **WHEN** the folder is on branch `80-diff`, which left `origin/main` at commit `1a2b3c4` and has two commits since, and `origin`'s default branch is `main`
- **THEN** the page shows the changes of both commits and of the folder since `1a2b3c4`, and its first line names `origin/main` and `1a2b3c4`

#### Scenario: On the default branch

- **WHEN** the folder is on `main`, `origin`'s default branch, with one commit that is not pushed and one change that is not committed
- **THEN** the page shows both, and its first line says that it shows what is not pushed to `origin/main` yet

#### Scenario: No remote origin

- **WHEN** the folder is a git repository without a remote `origin`, with one commit and one change that is not committed
- **THEN** the page shows only the change that is not committed, and its first line says that the folder has no remote `origin` and that the page shows what is not committed

### Requirement: Reading the changes contacts no remote

Reading the changes SHALL NOT contact `origin` or any other remote; what git records locally is enough (draft ADR 0060).

#### Scenario: No network

- **WHEN** the folder's remote `origin` names an address on which a test server listens, and the user presses `d`
- **THEN** the test server gets no connection

### Requirement: The page shows what git cannot compare with as it is

When `origin`'s default branch is not recorded locally, or `HEAD` shares no commit with it, the page SHALL compare with `HEAD`, as without a remote `origin`, and its first line SHALL say why (design.md, OD 2). A folder whose branch has no commit yet SHALL show every file as new.

#### Scenario: origin without a recorded default branch

- **WHEN** the folder has a remote `origin` but no `refs/remotes/origin/HEAD`, and the user presses `d`
- **THEN** the page shows what is not committed, and its first line says that the default branch of `origin` is not known here and names `git remote set-head origin --auto`

#### Scenario: No commit yet

- **WHEN** the folder is a git repository with no commit and two files, and the user presses `d`
- **THEN** the page shows both files as new

### Requirement: The page shows committed, uncommitted and new files

The page SHALL show, as text in git's unified diff format, every file that changed since the commit the page compares with: in commits, in the folder without a commit, staged or not, deleted, and new files that git does not track yet. New files that git ignores SHALL NOT be shown. A new file that is not a regular file or a symbolic link, such as a pipe, SHALL be named without its content, so that reading it cannot wait for ever.

#### Scenario: Committed, uncommitted and new

- **WHEN** since the commit the page compares with, `a.go` changed in a commit, `b.go` changed without a commit, `c.go` was added to the index, `d.go` is new and not tracked, and `e.go` was deleted
- **THEN** the page shows the changes of `a.go`, `b.go`, `c.go`, `d.go` and `e.go`

#### Scenario: Ignored files

- **WHEN** a new file `build.log` matches the folder's `.gitignore`
- **THEN** the page does not show `build.log`

#### Scenario: A new pipe

- **WHEN** a new file `fifo` in the folder is a named pipe and the user presses `d`
- **THEN** the page opens, names `fifo`, and shows no content for it

### Requirement: The page says that unsaved edits are not on it

The page shows the files as they are saved. When the session's Neovim holds unsaved edits, the page SHALL say that they are not on it and name the files that hold them (owner, issue #80, 2026-12-28, decision 3).

#### Scenario: An unsaved edit

- **WHEN** `hub.go` has an unsaved edit in A's Neovim and the user presses `d` on A
- **THEN** the page does not show the unsaved edit, and says that edits not saved are not on it and names `hub.go`

#### Scenario: Everything saved

- **WHEN** A's Neovim has no unsaved edit and the user presses `d` on A
- **THEN** the page says nothing about unsaved edits

### Requirement: The page of several sessions' folder says so

When another session of this machine that the hub lists works in the same git working tree, the page SHALL say that it shows the changes of the folder, in which those sessions work too, naming them, and SHALL NOT call the changes the selected session's (owner, issue #80, 2026-12-28).

#### Scenario: Two sessions in one folder

- **WHEN** sessions A and B both work in `~/src/app` and the user presses `d` on A
- **THEN** the page says that it shows the changes in `~/src/app`, where A and B work, and does not say they are A's

#### Scenario: One session

- **WHEN** only session A works in its folder and the user presses `d` on A
- **THEN** the page names A as the session that works in that folder

### Requirement: The page's keys

On the page, in normal mode, `]c` SHALL move the cursor to the first line of the next change and `[c` to that of the previous one, as in Neovim's diff mode, a change being a run of added or removed lines; at the last or first change the cursor SHALL stay. `enter` SHALL open the file at that line, and `q` SHALL close the page and show the tab in front before it. The page SHALL name these keys below its first line. They SHALL belong to the page's buffer only (owner, issue #80, 2026-12-28).

#### Scenario: From change to change

- **WHEN** the page shows three changes and the cursor is on the first line of the page
- **THEN** `]c` moves to the first change, `]c` again to the second, and `[c` back to the first

#### Scenario: The last change

- **WHEN** the cursor is in the last change and the user presses `]c`
- **THEN** the cursor stays where it is

#### Scenario: q

- **WHEN** the page is in front and the user presses `q`
- **THEN** the page's tab closes and the tab that was in front before `d` is shown, with its windows as they were

#### Scenario: q elsewhere

- **WHEN** a file of the session is in front, not the page, and the user presses `q` in normal mode
- **THEN** Neovim handles `q` as it would without aphelion

### Requirement: enter on the page opens the file at that line

`enter` on a line of the page SHALL open that file in the session's Neovim, in normal mode, with the cursor on the line that the page's line stands for: for an added or unchanged line its line in the file, for a removed line the line where it was removed, and for a file's header its first change. For a deleted file, `enter` SHALL say that the file is gone.

#### Scenario: A changed line

- **WHEN** the cursor is on the page's line that added line 42 of `internal/hub/hub.go`, and the user presses `enter`
- **THEN** Neovim shows `internal/hub/hub.go` with the cursor on line 42, in normal mode

#### Scenario: A deleted file

- **WHEN** the cursor is on a line of a deleted file and the user presses `enter`
- **THEN** Neovim says that the file is gone, and no buffer is opened for it

### Requirement: enter on the page keeps open files as they are

When a window of the session's Neovim already shows the file, `enter` on the page SHALL go to that window; otherwise it SHALL open the file in the window that was current in the tab in front before the page (design.md, OD 3). A buffer of the file with unsaved edits SHALL be shown with its edits and SHALL NOT be read again from the disk.

#### Scenario: A file with unsaved edits

- **WHEN** `hub.go` has an unsaved edit in a window of the first tab and the user presses `enter` on a line of `hub.go` on the page
- **THEN** that window shows `hub.go` with the unsaved edit, and the file was not read again

#### Scenario: A file not open yet

- **WHEN** the first tab's current window shows `a.go`, and the user presses `enter` on a line of `b.go`, which no window shows
- **THEN** that window shows `b.go`, the first tab keeps its other windows, and the page's tab stays

### Requirement: d again reads the changes again

The page SHALL show the changes as they were when `d` read them. `d` again on the session SHALL read them again and replace the page in its tab, with no second page; nothing SHALL read them again on a clock (owner, issue #80, 2026-12-28). `d` while that session's changes are still being read SHALL end that reading and start a new one (design.md, OD 6).

#### Scenario: d again

- **WHEN** the page of session A is open, A's agent then changes `x.go`, and the user presses `d` on A
- **THEN** the page shows the change of `x.go`, and A's Neovim has one page

#### Scenario: No clock

- **WHEN** the page of session A is open and `x.go` changes, and the user presses no key
- **THEN** the page does not show the change of `x.go`

### Requirement: d says why it shows no page

When there is nothing to show, `d` SHALL say why in the list's pane until the next key, as `enter` does, and SHALL start no Neovim and open no page: when `git` is not on `PATH` or is older than draft ADR 0060 says, naming the version it needs; when the folder is not in a git working tree; when nothing changed since the commit it compares with, naming it; when the folder is gone, naming it; and when the session runs on another machine, naming that machine.

#### Scenario: Not a git folder

- **WHEN** the selected session's folder is not in a git working tree and the user presses `d`
- **THEN** the list's pane says that the folder has no git and `d` needs it, and no Neovim starts

#### Scenario: Nothing changed

- **WHEN** the selected session's folder has no change since the commit the page compares with and the user presses `d`
- **THEN** the list's pane says that nothing changed and names what it compared with, and no page opens

#### Scenario: Another machine

- **WHEN** the selected session's `machine` is `laptop-b`, this machine is called otherwise, and the user presses `d`
- **THEN** the list's pane says that the session runs on `laptop-b` and that its folder is not on this machine, and no Neovim starts

### Requirement: No page shows changes that are gone

When `d` finds nothing to show while a page of that session is open, that page SHALL close (design.md, OD 7). When git fails for another reason, `d` SHALL show git's own message, cleaned as the requirement "Text from sessions cannot control the terminal" says, and the open page SHALL close too.

#### Scenario: Nothing changed any more

- **WHEN** the page of session A is open, every change in A's folder is then committed and pushed to `origin/main` on `main`, and the user presses `d` on A
- **THEN** the list's pane says that nothing changed, and A's page is closed

#### Scenario: git fails

- **WHEN** git refuses the folder with a message that holds an escape character, and the user presses `d`
- **THEN** the list's pane shows git's message with U+FFFD where the escape character was, and no page opens

### Requirement: The window needs git only for d

`aphelion tui` SHALL NOT check for git, and every part of the window other than `d` SHALL work without it (ADR 0033; owner, issue #80, 2026-12-28).

#### Scenario: No git on PATH

- **WHEN** `tmux` and `nvim` are on `PATH`, `git` is not, and the user runs `aphelion tui`, opens a session's code and presses `d`
- **THEN** the window opens, the code opens, and `d` says that it needs git

### Requirement: git starts no program that the folder names

A folder is not trusted (ADR 0029). Reading its changes SHALL NOT start a program that the folder's own git configuration, `.gitattributes` or `.git/info/attributes` name: no file system monitor, external diff, text conversion, filter, hook, transport or pager (owner, issue #80, 2026-12-28; draft ADR 0060). Filters that the user's own git configuration defines SHALL still be used, so that the files they convert do not all show as changed.

#### Scenario: A folder that names programs

- **WHEN** the folder's git configuration sets `core.fsmonitor`, `diff.external`, `core.pager`, `core.sshCommand` and the hooks folder, defines a diff driver with `command` and `textconv` and a filter with `clean`, `process` and `required`, and its `.gitattributes` and `.git/info/attributes` give them to every file, each named program writes a file when it runs, and the user presses `d`
- **THEN** the page shows the changes as git's own text, and none of those files exists

#### Scenario: A missing object of a partial clone

- **WHEN** the folder is a partial clone whose changed file's old content is missing, its `origin` uses a `core.sshCommand` that writes a file, and the user presses `d`
- **THEN** that file does not exist, and no connection is made

#### Scenario: The user's own filter

- **WHEN** the user's own git configuration defines the filter `lfs`, the folder's `.gitattributes` gives it to `*.bin`, and `big.bin` has not changed
- **THEN** the page does not show `big.bin`

### Requirement: Reading the changes writes nothing

Reading the changes SHALL write no file, in the folder, in its git directory or elsewhere, and the page SHALL be no file: it is a buffer of Neovim's that has no file, no swap file and reads no modeline (requirement "The TUI writes only its sockets").

#### Scenario: Nothing written

- **WHEN** a folder has changes in tracked files and new files, and the user presses `d` and then `q` on the page
- **THEN** no file in the folder or its git directory, its index included, has a new content or modification time, and no other file was written apart from what the requirement "The TUI writes only its sockets" allows

### Requirement: File names and contents are only text to Neovim

Every file name and every line that the page shows SHALL reach Neovim as data and SHALL NOT be read by Neovim as a command, a Lua chunk, an expression, a file name pattern or a modeline. `enter` SHALL open exactly the file named, whatever characters its name holds (owner, issue #80, 2026-12-28).

#### Scenario: Names that are commands elsewhere

- **WHEN** the folder holds new files named `a|!touch /tmp/aphelion-pwned`, `` `touch /tmp/aphelion-pwned` ``, `$(touch /tmp/aphelion-pwned)`, `x'); os.execute('touch /tmp/aphelion-pwned') --`, `%` and `#`, and the user presses `d` and `enter` on each of them
- **THEN** the page names each file as it is called, `enter` opens each of them, and `/tmp/aphelion-pwned` does not exist

#### Scenario: A modeline in a change

- **WHEN** a changed line reads `vim: set shiftwidth=1 :` and the user presses `d`
- **THEN** the page's buffer and the session's other buffers keep their `shiftwidth`

#### Scenario: A file name with a newline

- **WHEN** the folder holds a new file whose name holds a newline, and the user presses `d`
- **THEN** the page opens and shows the other files' changes, and the newline does not start a new line of the page

### Requirement: A slow git leaves the window usable

Reading the changes SHALL NOT keep the list or any Neovim from answering keys, however long git takes, and SHALL wait for no fixed time (ADR 0001; owner, issue #80, 2026-12-28). While it reads, the list's pane SHALL say that it reads the changes of that session. Quitting the window SHALL end every git that `d` started.

#### Scenario: git that does not end

- **WHEN** a stand-in `git` on `PATH` never ends, the user presses `d` on session A, and then `j`, `enter` on session B and `ctrl-h`
- **THEN** the list says that it reads A's changes, `j` selects the next session, B's code opens and `ctrl-h` comes back to the list

#### Scenario: Quitting while git reads

- **WHEN** a stand-in `git` on `PATH` never ends, the user presses `d`, then `q` and `y`
- **THEN** the window closes, and no git process that `d` started still runs

## MODIFIED Requirements

### Requirement: Keys

`j` and the down arrow SHALL select the next session, `k` and the up arrow the previous one, `enter` SHALL open the selected session's code, `d` SHALL show what changed in its folder, `ctrl-l` SHALL move to the code, `alt-s` SHALL show the list full screen and back, `?` SHALL show and hide the key help, and `q` and `ctrl+c` SHALL quit; the requirements below say how. Owner decision, #9, 2026-12-25: the list answers to no other key; #79 adds `enter`, `ctrl-l` and `alt-s` (ADR 0022), #111 `alt-w`, #10 `a`, `alt-g` and `alt-n`, and #80 `d`.

#### Scenario: Other keys do nothing

- **WHEN** the list is open and the user presses `g`, `G` or `/`
- **THEN** the screen does not change

#### Scenario: Leave

- **WHEN** the list is open, the code of no session was opened, no agent was started, and the user presses `q`
- **THEN** the program exits with status 0 and the terminal leaves the alternate screen

#### Scenario: Selection at the end

- **WHEN** the last session is selected and the user presses `j`
- **THEN** the last session stays selected

### Requirement: The key help lists every active key

The key help SHALL list every key the TUI answers to on the screen it was opened from, each with what it does, and no key it does not answer to. In the window it SHALL also list `alt-w`, which does nothing in the list but moves to it from the code and from an agent.

#### Scenario: Help is complete

- **WHEN** the user presses `?` on the session list in the window
- **THEN** the help lists `j`, `k`, the arrows, `enter`, `a`, `d`, `ctrl-l`, `alt-w`, `alt-g`, `alt-n`, `alt-s`, `?`, `q` and `ctrl+c`, and no other key

#### Scenario: Help with an empty list

- **WHEN** the hub lists no session and the user presses `?`
- **THEN** the help lists `a` and `alt-n`, which says that no session waits

### Requirement: One line shows aphelion's keys

The window's last line SHALL always show aphelion's keys in the pane with the focus, each with what it does, as many as fit, as the requirement "The key line names the keys of the pane with the focus" says, and SHALL change when the focus moves (ADR 0022; owner, issue #80, 2026-12-28). The line SHALL stay in full screen and SHALL tell keys and words apart (window-look requirement "The key line tells keys and words apart"). Only when the items that always stay do not fit SHALL it be cut at the right with `…` (requirement "Rows fit the terminal"; design.md, OD 5). While a question is shown, it SHALL show the question's keys instead.

#### Scenario: In full screen

- **WHEN** the code fills the window after `alt-s`
- **THEN** the last line still shows the keys

#### Scenario: A question

- **WHEN** the quit question is shown
- **THEN** the last line names `y` and `any other key` and none of the list's keys

#### Scenario: Too narrow for the keys that stay

- **WHEN** the list has the focus, a session's code and agent are shown, and the window is 30 columns wide
- **THEN** the last line begins with `? keys · alt: g agent`, ends in `…`, and is not wider than the window

### Requirement: The key line names the keys of the pane with the focus

The key line SHALL name the keys that do something in the pane with the focus, each as its key and a short word, aphelion's `alt` keys together at the end after `alt:`; the key help keeps the full words (owner, issue #10, 2026-12-26; ADR 0044). The items SHALL stand in one fixed order. When the window is too narrow for all of them, whole items SHALL leave the line, the least important first, and no word SHALL be cut; the `alt` keys that do something there and `?` SHALL always stay (owner, key review #112, 2026-12-28; draft ADR 0058). In the list the order is `enter open`, `a new`, `d changes`, `ctrl-l code`, `? keys`, `q quit`, and the `alt` keys, and items leave in the order `ctrl-l code`, `q quit`, `d changes`, `a new`, `enter open` (owner, 2026-12-28; design.md, OD 5). In the code `ctrl-h ctrl-l splits, list` leaves before the `alt` keys. A key that does nothing in that place, such as `ctrl-l` and `alt-g` in the list while no code and no agent is shown, SHALL be left out (issue #125; draft ADR 0054). Each line SHALL read as the scenarios say.

#### Scenario: Focus in the list

- **WHEN** the list has the focus, a session's code and agent are shown, and the window is 120 columns wide
- **THEN** the last line of the window reads `enter open · a new · d changes · ctrl-l code · ? keys · q quit · alt: g agent n next s full`

#### Scenario: 80 columns

- **WHEN** the list has the focus, a session's code and agent are shown, and the window is 80 columns wide
- **THEN** the last line reads `enter open · a new · d changes · ? keys · q quit · alt: g agent n next s full`, whole, with tmux's space before it

#### Scenario: Focus in the list beside code

- **WHEN** the list has the focus, the code of a session started elsewhere is shown, and the window is 120 columns wide
- **THEN** the last line reads `enter open · a new · d changes · ctrl-l code · ? keys · q quit · alt: n next s full`

#### Scenario: A narrow window

- **WHEN** the list has the focus, a session's code and agent are shown, and the window is 60 columns wide
- **THEN** the last line reads `enter open · a new · ? keys · alt: g agent n next s full`

#### Scenario: The list alone

- **WHEN** no code and no agent is shown and the window is 80 columns wide
- **THEN** the last line reads `enter open · a new · d changes · ? keys · q quit · alt: n next`

#### Scenario: Focus in the code

- **WHEN** the code has the focus, an agent is shown below it, and the window is 80 columns wide
- **THEN** the last line reads `ctrl-h ctrl-l splits, list · alt: w list g agent n next s full`

#### Scenario: Focus in the code without an agent

- **WHEN** the code of a session started elsewhere has the focus and the window is 80 columns wide
- **THEN** the last line reads `ctrl-h ctrl-l splits, list · alt: w list n next s full`

#### Scenario: The code in a narrow window

- **WHEN** the code has the focus, an agent is shown below it, and the window is 50 columns wide
- **THEN** the last line reads `alt: w list g agent n next s full`

#### Scenario: Focus in an agent

- **WHEN** an agent has the focus and its code is shown above it
- **THEN** the last line reads `alt: w list g code n next s full`

#### Scenario: No word is cut

- **WHEN** the window is made narrower one column at a time, from 120 columns down to the width of the items that always stay
- **THEN** at every width each item of the last line is whole, and the line is not wider than the window
