# changes Specification

## Purpose
Seeing what a session changed: `d` in the list reads the changes in the session's folder with git and shows them on one page in that session's Neovim, says what it compares with, and keeps a folder that is not trusted from starting programs (owner, issue #80, 2026-12-28; draft ADR 0060). How the list, the code, the window and its keys work is in the capability `tui`.

## Requirements

### Requirement: d shows what changed in a session's folder

`d` in the list SHALL read what changed in the selected session's folder and show it on one page, in a Neovim tab of its own in that session's Neovim, beside the list, with the focus there; a Neovim that does not run yet SHALL start as `enter` starts it (owner, issue #80, 2026-12-28, decisions 2 and 3). Opening the page SHALL leave the Neovim's other tabs, windows, buffers, cursors and unsaved edits as they were.

#### Scenario: First d

- **WHEN** the code of session A was never opened, A's folder is a git repository with a change, and the user presses `d` on A
- **THEN** A's Neovim starts in A's folder beside the list, has the focus, and shows the page of changes in a tab of its own

#### Scenario: Open files stay as they are

- **WHEN** A's Neovim has two splits, one of them on `hub.go` with an unsaved edit and the cursor on line 12, and the user presses `d` on A in the list
- **THEN** the page is shown in a new tab, and the first tab still has the same two splits, `hub.go` still has the unsaved edit, and its cursor is still on line 12

### Requirement: d works on every row with a folder

`d` SHALL work on every row of the list that has a folder, also on a row of open code that the hub no longer lists (tui requirement "Open code keeps a row").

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

When `origin`'s default branch is not known locally, because it is not recorded or the recorded branch is gone, or `HEAD` shares no commit with it, the page SHALL compare with `HEAD`, as without a remote `origin`, and its first line SHALL say why; where the branch is not known, it SHALL name `git remote set-head origin --auto`, which records it (owner, issue #80, 2026-12-28, OD 2). A folder whose branch has no commit yet SHALL show every file as new.

#### Scenario: origin without a recorded default branch

- **WHEN** the folder has a remote `origin` but no `refs/remotes/origin/HEAD`, and the user presses `d`
- **THEN** the page shows what is not committed, and its first line says that the default branch of `origin` is not known here and names `git remote set-head origin --auto`

#### Scenario: origin renamed its default branch

- **WHEN** `refs/remotes/origin/HEAD` points to `origin/main`, which is gone since `origin` renamed the branch and the folder fetched with `--prune`, and the user presses `d`
- **THEN** the page shows what is not committed, and its first line says that the default branch of `origin` is not known here and names `git remote set-head origin --auto`

#### Scenario: No commit shared with origin

- **WHEN** `refs/remotes/origin/HEAD` points to `origin/main`, `HEAD` shares no commit with `origin/main`, and the user presses `d`
- **THEN** the page shows what is not committed, and its first line says that `HEAD` shares no commit with `origin/main`

#### Scenario: No commit yet

- **WHEN** the folder is a git repository with no commit and two files, and the user presses `d`
- **THEN** the page shows both files as new

### Requirement: The page shows committed, uncommitted and new files

The page SHALL show, as text in git's unified diff format, every file that changed since the commit the page compares with: in commits, in the folder without a commit, staged or not, deleted, and new files that git does not track yet. New files that git ignores, and pipes, sockets and devices, which git never lists, SHALL NOT be shown. A new folder that is a git repository of its own SHALL be named without its content.

#### Scenario: Committed, uncommitted and new

- **WHEN** since the commit the page compares with, `a.go` changed in a commit, `b.go` changed without a commit, `c.go` was added to the index, `d.go` is new and not tracked, and `e.go` was deleted
- **THEN** the page shows the changes of `a.go`, `b.go`, `c.go`, `d.go` and `e.go`

#### Scenario: Ignored files

- **WHEN** a new file `build.log` matches the folder's `.gitignore`
- **THEN** the page does not show `build.log`

#### Scenario: A new pipe

- **WHEN** a new file `fifo` in the folder is a named pipe, `d.go` is new too, and the user presses `d`
- **THEN** the page opens, shows `d.go`, and does not name `fifo`

#### Scenario: A repository inside the folder

- **WHEN** the new folder `inner` is a git repository of its own and the user presses `d`
- **THEN** the page names `inner` and says that it is a repository of its own, and shows none of its files

### Requirement: The page tells its lines apart by the user's colours

The page SHALL draw added lines, removed lines, the line that begins a place in a file (`@@`) and each file's heading apart, over the whole row, in the colours that the user's colour scheme, dark or light, gives highlight groups every Neovim has (owner, issue #80, 2026-12-28; design.md, D 8). They SHALL NOT need `:syntax`, treesitter or a file type, and nothing of the user's for a file type SHALL run on the page. Without colours, `+` and `-` SHALL still tell the lines apart.

#### Scenario: The scheme's colours

- **WHEN** the user's configuration sets a colour scheme and switches `:syntax` off, and the page shows an added, a removed and an unchanged line
- **THEN** the rows of the added line, the removed line, the `@@` line and the file's heading have the scheme's `DiffAdd`, `DiffDelete`, `Folded` and `Title` from their first cell to their last, and the unchanged line has none of them

#### Scenario: Nothing for a file type

- **WHEN** the user's configuration runs a function for every file type and every syntax, and the user presses `d`
- **THEN** the page is shown in its colours, and the function did not run for it

### Requirement: The page has a name of its own

The page's buffer SHALL be called `aphelion://changes`, so that the user's tab and status line say what it is and nobody takes it for a file on the disk. Neovim SHALL read and write no file by that name, and SHALL NOT keep it among the files opened last (owner, issue #80, 2026-12-28; design.md, D 9).

#### Scenario: The name

- **WHEN** the user presses `d` in a folder that holds a file `changes` in a folder `aphelion:`
- **THEN** the page's buffer is called `aphelion://changes` and shows the changes, not that file, and `:write` on the page leaves that file as it was

#### Scenario: Files opened last

- **WHEN** the page is open, Neovim quits, and the user opens Neovim again
- **THEN** its files opened last (`:help v:oldfiles`) do not hold `aphelion://changes`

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

### Requirement: The page opens in normal mode

When the page comes to the front, its Neovim SHALL be in normal mode, so that the page's keys work, in whatever mode the user left it: insert, replace, visual, select, command-line or terminal mode, or with an operator that waits. The mode SHALL end in the window that the user was in, as `esc` ends it there, and no window SHALL lose text or its place (second review of #141).

#### Scenario: From insert mode

- **WHEN** the user types `typed` into A's code in insert mode, goes to the list with `alt-w`, presses `d` on A and then `q` on the page
- **THEN** the page opens in normal mode, `q` closes it, and A's window shows `typed`, not saved, in normal mode

#### Scenario: From any other mode

- **WHEN** A's Neovim is in replace, visual, select, command-line or terminal mode or waits for the motion of an operator, and `d` shows the page
- **THEN** `]c` goes to the page's first change, and A's other windows have their text and lines as before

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

When a window of the session's Neovim already shows the file, in any tab, `enter` on the page SHALL go to that window; otherwise it SHALL open the file in the window other than the page's that had the focus last, and the page SHALL stay in its tab (owner, issue #80, 2026-12-28, OD 3). A buffer of the file with unsaved edits SHALL be shown with its edits and SHALL NOT be read again from the disk.

#### Scenario: A file with unsaved edits

- **WHEN** `hub.go` has an unsaved edit in a window of the first tab and the user presses `enter` on a line of `hub.go` on the page
- **THEN** that window shows `hub.go` with the unsaved edit, and the file was not read again

#### Scenario: A file not open yet

- **WHEN** the window that had the focus last before the page shows `a.go`, and the user presses `enter` on a line of `b.go`, which no window shows
- **THEN** that window shows `b.go`, its tab keeps its other windows, and the page's tab stays

### Requirement: d again reads the changes again

The page SHALL show the changes as they were when `d` read them. `d` again on the session SHALL read them again and replace the page in its tab, with no second page, unless a reading waits to be shown ("The page never takes the focus from where the user is"); nothing SHALL read them again on a clock (owner, issue #80, 2026-12-28). `d` while that session's changes are still being read SHALL end that reading and start a new one (design.md, OD 6).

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

When `d` finds nothing to show while a page of that session is open, that page SHALL close (design.md, OD 7). When git fails for another reason, `d` SHALL show git's own message, cleaned as the tui requirement "Text from sessions cannot control the terminal" says, and the open page SHALL close too.

#### Scenario: Nothing changed any more

- **WHEN** the page of session A is open, every change in A's folder is then committed and pushed to `origin/main` on `main`, and the user presses `d` on A
- **THEN** the list's pane says that nothing changed, and A's page is closed

#### Scenario: git fails

- **WHEN** git refuses the folder with a message that holds an escape character, and the user presses `d`
- **THEN** the list's pane shows git's message with U+FFFD where the escape character was, and no page opens

### Requirement: The window needs git only for d

`aphelion tui` SHALL NOT check for git, and every part of the window other than `d` SHALL work without it and with a git older than draft ADR 0060 says (ADR 0033; owner, issue #80, 2026-12-28, OD 9).

#### Scenario: No git on PATH

- **WHEN** `tmux` and `nvim` are on `PATH`, `git` is not, and the user runs `aphelion tui`, opens a session's code and presses `d`
- **THEN** the window opens, the code opens, and `d` says that it needs git

#### Scenario: An old git

- **WHEN** the `git` on `PATH` is older than draft ADR 0060 says, and the user runs `aphelion tui`, opens a session's code and presses `d`
- **THEN** the window opens, the code opens, and `d` says which version of git it needs and which one it found

### Requirement: d starts no program but git

A folder is not trusted (ADR 0029), and a program of the user's can run what the folder names, as Git LFS does. So reading the changes SHALL start no program but git itself, whoever names it, the folder or the user: no file system monitor, external diff, text conversion, filter, hook, transport or pager (owner, issue #80, 2026-12-28; second review of #141; draft ADR 0060). A file that a filter converts SHALL therefore show as it is on the disk.

#### Scenario: A folder that names programs

- **WHEN** the folder's git configuration sets `core.fsmonitor`, `diff.external`, `core.pager`, `core.sshCommand` and the hooks folder, defines a diff driver with `command` and `textconv` and a filter with `clean`, `process` and `required`, the user's own configuration defines a filter too, `.gitattributes` and `.git/info/attributes` give them to every file, each named program writes a file when it runs, and the user presses `d`
- **THEN** the page shows the changes as git's own text, none of those files exists, and git started no program but git

#### Scenario: A filter that reads the folder's settings

- **WHEN** the user has Git LFS installed, the folder's `.gitattributes` gives `*.bin` its filter, the folder's git configuration names a program as `lfs.extension.x.clean`, `big.bin` has changed, and the user presses `d`
- **THEN** neither Git LFS nor that program runs, and nothing is written into `.git/lfs`

#### Scenario: Files that a filter converts

- **WHEN** a filter of the user's converts `*.conv`, `same.conv` has the time and size that git's index knows, only the time of `touched.conv` changed, `changed.conv` and the binary `binary.conv` have new content, and the user presses `d`
- **THEN** the page does not show `same.conv`, shows the text of `changed.conv` as it is on the disk, names `binary.conv` without its content, and shows `touched.conv` as changed until git has looked at it, as `git status` does

#### Scenario: A missing object of a partial clone

- **WHEN** the folder is a partial clone whose changed file's old content is missing, its configuration names a program for the fetch by `core.sshCommand`, an `ext::` address, `remote.origin.uploadpack` or a protocol git does not know, and allows the protocol by `protocol.<name>.allow`, and the user presses `d` with any git from the oldest that `d` accepts
- **THEN** none of these programs runs, and no connection is made

#### Scenario: A bundle for a missing object

- **WHEN** that folder sets `fetch.bundleURI` to an `https` address or to a file, has a hook `reference-transaction`, and the user presses `d`
- **THEN** git reads no bundle, no connection is made, and the hook does not run

#### Scenario: A filter that cannot be switched off

- **WHEN** a filter's name holds `=`, which git's `-c` cannot name, and the user presses `d`
- **THEN** the list's pane says that `d` cannot switch that filter off, naming it, and no page opens

### Requirement: Reading the changes writes nothing

Reading the changes SHALL write no file, in the folder, in its git directory or elsewhere, and the page SHALL be no file: it is a buffer of Neovim's that has no file, no swap file and reads no modeline (tui requirement "The TUI writes only its sockets").

#### Scenario: Nothing written

- **WHEN** a folder has changes in tracked files and new files, a filter of the user's that writes into the git directory converts one of them, and the user presses `d` and then `q` on the page
- **THEN** no file in the folder or its git directory, its index included, has a new content or modification time, and no other file was written apart from what the tui requirement "The TUI writes only its sockets" allows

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

Reading the changes SHALL NOT keep the list or any Neovim from answering keys, however long git takes, and SHALL wait for no fixed time (ADR 0001; owner, issue #80, 2026-12-28). While it reads, the list's pane SHALL say that it reads the changes of that session. Quitting the window SHALL end every git that `d` started, and every program that git started.

#### Scenario: git that does not end

- **WHEN** a stand-in `git` on `PATH` never ends, the user presses `d` on session A, and then `j`, `enter` on session B and `ctrl-h`
- **THEN** the list says that it reads A's changes, `j` selects the next session, B's code opens and `ctrl-h` comes back to the list

#### Scenario: Quitting while git reads

- **WHEN** a stand-in `git` on `PATH` never ends, the user presses `d`, then `q` and `y`
- **THEN** the window closes, and no git process that `d` started still runs

#### Scenario: A program that git leaves behind

- **WHEN** a stand-in `git` on `PATH` starts a program that never ends and holds git's output open, the user presses `d`, then `q` and `y`, before or after that git has ended
- **THEN** the window closes, and neither that git nor that program still runs

### Requirement: The page never takes the focus from where the user is

When a reading comes back while a question or the key help is shown, or while the focus is not in the list, it SHALL change nothing in the window, so that no focus moves and no key typed there reaches Neovim (review of #141; design.md, D 10). The list SHALL then say that the changes of that session are read, and `d` on it SHALL show what the reading found, also why there is no page, without reading again.

#### Scenario: While the folder question is shown

- **WHEN** the user presses `d` on session A, then `a`, types `~/ne` into the folder question, git ends, and the user types `w`
- **THEN** the question reads `~/new`, the focus stays in the list, and once the question is closed the list says that A's changes are read and `d` shows them

#### Scenario: In another session's code

- **WHEN** the user presses `d` on session A, then `j` and `enter` to open session B's code, and git ends
- **THEN** B's code stays in front with the focus, and the list says that A's changes are read

#### Scenario: d on a reading that waits

- **WHEN** the list says that A's changes are read and the user presses `d` on A
- **THEN** A's Neovim shows the page with the focus, and git is not started again
