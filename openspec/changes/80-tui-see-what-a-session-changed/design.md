# Design: see what a session changed (#80)

## Context

See proposal.md for why. The owner decided the main questions on 2026-12-28 (comments on #80): what the page compares with, one page with all changes, a Neovim tab of its own, the page's keys, no clock, git only for `d`, a downloaded folder not trusted (ADR 0029), no time limit for a slow git, and the key line that shows as many keys as fit. Later that day the owner approved the plan and answered its open decisions (section "Decisions answered by the owner"). The prototype `~/DEV/aphelion-poc/07-one-window/` (`changes.go`, `editor.lua`) showed the behaviour; it wrote the diff to a file and opened it with `:tabnew`, and ran git with the folder's own settings. Neither is kept.

What exists: the list drives each session's Neovim over its socket (ADR 0023), and the Lua that aphelion gives Neovim on its command line already reports unsaved buffers. The TUI writes only its sockets (requirement "The TUI writes only its sockets"). The key line is a tmux format made from `internal/window/keys.go`, with conditions on what is shown beside the list.

## Goals / Non-Goals

**Goals:** the requirements of the delta spec; one place that runs git for `d`, with every setting that can start a program overridden, and tested against a folder that sets each of them.

**Non-Goals:** Neovim's side-by-side diff for one file (may come later, owner decision 2); a page that follows changes by itself; the sessions of another machine (#55); reading the changes anywhere but in the list's process.

## Decisions

### D 1. git runs in the list, as a command that can be ended

`d` starts git from the list's process in the background and draws its answer when it comes, so the list keeps answering keys. Each run can be ended: `d` again on the same session ends it (OD 6), and quitting ends every run. A child of git, such as the git that a wrapper script called `git` starts, can outlive a killed git and hold its output open, so that quitting would wait for it; so each git runs in a session of its own (`setsid`), whose whole process group is ended, also when git itself has ended by then (review of #141). No run waits a fixed time (ADR 0001). git runs with `GIT_OPTIONAL_LOCKS=0`, so it does not write the index (requirement "Reading the changes writes nothing"), and as an argument list, never through a shell (ADR 0023).

The steps: `rev-parse` for the working tree's top folder and whether `HEAD` has a commit; `symbolic-ref refs/remotes/origin/HEAD` and `merge-base` for the commit to compare with (D 3); `diff <commit>` for committed, uncommitted and staged changes; `ls-files --others --exclude-standard -z` for new files, and for each new regular file or link `diff --no-index /dev/null <file>`. A new folder that is a git repository of its own, which git names with a `/` at the end, is named without content.

Found in the build (task 3.3, 2026-12-28): git lists no pipe, socket or device as a new file (`ls-files --others`, `status`; git 2.26, 2.36 and 2.53). The first build therefore looked through the working tree itself to name them. The owner took that out the same day: walking the whole folder only for that is not worth it, so the page does not name them. `GIT_OPTIONAL_LOCKS=0` alone does not keep `git diff` from writing the index; see D 2.

### D 2. d starts no program but git

A folder can bring its own `.git/config`, `.gitattributes` and `.git/info/attributes` (ADR 0029). The rule is that `d` starts no program but git itself, neither one that the folder names nor one of the user's: a program of the user's can read the folder's settings and run what they name, as Git LFS runs `lfs.extension.<name>.clean` (second review of #141; the extension ran with git-lfs 3.7.1 on 2026-12-28), and a list of such programs can never be complete. The tests show the rule without naming programs: they trace every program that git starts for `d`, as git tells of it (`GIT_TRACE2_EVENT`) and, where `strace` is there, as the kernel sees it, over every hostile folder of the suite. Tested with git 2.53 on 2026-12-28: a plain `git diff` in such a folder ran its `core.fsmonitor`, its `diff.external` and its filter's `clean`, and `git status` ran its `core.fsmonitor`. With the overrides below none of them ran.

| Setting | Kept from running by |
|---|---|
| `core.fsmonitor` | `-c core.fsmonitor=` on every git command (OD 8). Empty, not `false`: a git older than 2.36 reads `false` as the path of a hook and runs a program called `false` from `PATH`, which the tests showed with 2.26.3 to 2.35.8; every git from 2.26.0 to 2.98.0 reads the empty value as off (build, 2026-12-28) |
| `diff.external`, `diff.<driver>.command` | `--no-ext-diff` |
| `diff.<driver>.textconv` | `--no-textconv` |
| `filter.<driver>.clean`, `.smudge`, `.process`, `.required` | for each filter that git's configuration defines, wherever it does, the user's and the system's too (`git config --get-regexp '^filter\.'`), `-c filter.<name>.clean= -c filter.<name>.smudge= -c filter.<name>.process= -c filter.<name>.required=false`. `--attr-source` alone does not help: `.git/info/attributes` still applies, as the test showed |
| a filter whose name holds `=` | `-c` ends the name at the first `=`, so it cannot be overridden; `d` refuses such a folder and says why (build, 2026-12-28) |
| hooks, `core.hooksPath` | the commands of D 1 run no hook; a test checks it with a hook for every event. `git diff` writes the index when a file's time changed but its content did not, also with `GIT_OPTIONAL_LOCKS=0`, and then runs `post-index-change`; `-c diff.autoRefreshIndex=false` keeps it from both, and such a file's empty diff is left out (git 2.53, build, 2026-12-28) |
| a submodule's own configuration | `--ignore-submodules=dirty --submodule=short` on every diff: otherwise git runs `git status` in a submodule to see whether it changed, and `git diff` in it for `diff.submodule=diff`, and those read the submodule's own filters and settings without the overrides (git 2.53, build, 2026-12-28). A submodule shows as its commit |
| a transport for a missing object (partial clone), `core.sshCommand`, `remote.*` helpers, `protocol.<name>.allow` | `GIT_NO_LAZY_FETCH=1`, and for a git that ignores it `GIT_ALLOW_PROTOCOL` with no protocol, so no transport can start, whatever git's version. The first build used `-c protocol.allow=never`, which gives way to the folder's `protocol.<name>.allow`: with git 2.26.0, 2.36.6 and 2.43.0 the folder's program ran (review of #141, tried on 2026-12-28) |
| `fetch.bundleURI` (git 2.40.0 and later) | `-c fetch.bundleURI=`. The fetch of a missing object reads the bundle before it looks at any protocol, over https with `git-remote-https`, or from a file, whose refs run the hook `reference-transaction`; both ran with git 2.43.0 (found on 2026-12-28, after the review) |
| `core.pager`, `pager.*` | `--no-pager`; git's output goes to a pipe anyway |

Draft ADR 0060, "Settings that name a program", lists every setting and variable that was checked, also those that cannot start a program for `d`.

What this means for a file that a filter converts, as those of Git LFS and git-crypt (tried with git-lfs 3.7.1 and with a stand-in, 2026-12-28): git compares such a file by the time and size that its index knows, so an unchanged one does not show up. A changed one shows its text as it is on the disk, against the converted text that git keeps, or only its name when either side is binary. One that git has not looked at since its time changed shows up too, although its content is the same: after `touch`, and all those files right after a clone, because git trusts no file as new as its index. `git status` in the folder, a second or more later, makes git look, and the next `d` leaves them out.

The first two builds kept the filters of the user's own configuration, so that such files do not show up without a change, and called a filter the user's own program, which a folder can only choose to use. That was wrong: the program reads the folder. Git LFS also writes into `.git/lfs` when it converts, against the requirement "Reading the changes writes nothing". Turned down: refusing a folder that sets `lfs.extension.*`, or switching only Git LFS off for it, which knows one such program and not the next.

A folder whose configuration names another working tree (`core.worktree`) is read where git says. The page's first line names that folder, so the user sees it (ADR 0029 lists the same case for projects).

### D 3. What the page compares with

One rule covers the owner's three cases. With `refs/remotes/origin/HEAD` pointing to `origin/<default>`, the commit is `merge-base HEAD origin/<default>`. On a branch of its own that is where it left the default branch; on the default branch itself it is the last pushed commit, so the page shows what is not pushed yet. Only the first line differs. Without `origin`, the commit is `HEAD`; so it is when `refs/remotes/origin/HEAD` is missing, when it names a branch that is gone, as after `origin` renamed its default branch (review of #141), or when `HEAD` shares no commit with it, and the first line says why (OD 2). `refs/remotes/origin/HEAD` is what `git clone` records; reading it needs no network. Without a commit, every file is new.

### D 4. The page reaches Neovim as data

The list sends the page to the session's Neovim over its socket as one call to a function of aphelion's Lua, with the lines and, for each line, the file and line number it stands for and its kind (D 8), as values of the call (msgpack strings and numbers). No text of the folder is put into a command line, a Lua chunk or an expression. The Lua makes a buffer with `buftype=nofile`, `swapfile` off, `modeline` off and `modifiable` off, in a tab of its own; a second `d` replaces its lines. The page's map from line to file comes from git's `-z` lists of names and the hunk headers' numbers, never from reading a name back out of the page's text, so quoting in git's diff headers cannot confuse it.

`enter` looks up its file in that map and opens it, in the window of OD 3, with `bufadd` and `nvim_win_set_buf`, which read no file name pattern, `|` or backtick, unlike `:edit`. A buffer that is already loaded is not read again, so its unsaved edits stay.

The user may have left that Neovim in insert mode, or in any other, and gone to the list with `alt-w`; then the page's keys, which are those of normal mode, would not work (second review of #141). A call over the socket cannot end insert mode itself, as Neovim is still in it when the call returns. So in any other mode than normal mode the Lua types `<C-\><C-n>`, which goes to normal mode from every mode, and after it the command that shows the page. The mode so ends in the user's own window, as with `esc` there, with the autocommands for it, and the page opens afterwards. Turned down: `:stopinsert`, which is not for the other modes, and ends insert mode only once the page is in front, so that the user's autocommands for leaving insert mode would run on the page.

A file name's control characters, newlines included, are shown on the page as Neovim shows them in a buffer (`^J`), so a name cannot start a line of its own.

### D 5. Unsaved edits

The page is read from the disk, so it does not show what Neovim holds unsaved. The Lua already reports unsaved buffers for the quit question; the page uses the same list and names those files below its first line (OD 10).

### D 6. Several sessions in one folder

The list knows every listed session's `cwd`. Those of this machine whose `cwd` is inside the page's working tree (D 1, `rev-parse`) work there too; the page names them all and says it shows the folder's changes. No extra git runs for them.

### D 7. The key line by width

Each line is a tmux format, so it is drawn by tmux for each terminal's width without the list redrawing. The format chooses, by `#{client_width}`, the longest prefix of the items in the order they leave that fits, and keeps the fixed order on screen. `keys.go` gets, for each key, its place in the line and its rank for leaving. The code's words become `splits, list` (owner, 2026-12-28).

`enter open` and `d changes` need a selected row, so without one, as without a daemon, the line leaves them out (draft ADR 0054; owner, 2026-12-28). The list tells tmux with an option of its pane whether a row is selected, as it does for a question's keys, and the format reads it.

### D 8. The page's colours

The owner tried the page on 2026-12-28 and could not tell added and removed lines apart. `internal/changes` knows what each line is, as it reads git's diff to find its file and line, so it says so with a word for each line; aphelion's Lua gives each of those lines a mark (`nvim_buf_set_extmark` with `hl_eol`) over the whole row in one of Neovim's own highlight groups. A group is named, not a colour, so the page has the colours of the user's scheme, dark or light, also when the scheme changes while the page is open.

| Line | Group | Why this one |
|---|---|---|
| added | `DiffAdd` | what Neovim's own diff mode uses |
| removed | `DiffDelete` | the same |
| a place in a file (`@@`) | `Folded` | git left unchanged lines out there, which is what a closed fold stands for. `Directory` was tried first and looks like `Title` in every NvChad theme and in `retrobox` |
| a file's heading, all its lines | `Title` | git's own colours mark all its lines the same way too |

These groups exist without `:syntax on` (`:help highlight-groups`). In every scheme that Neovim 0.7.0, 0.9.5 and 0.11.6 ship, dark and light, the four look different, except where a scheme gives one of them no look: `Folded` in 0.11.6's own scheme in a terminal without 24-bit colours, and `Title` in three others. A scheme decides whether a group has a background; Neovim's own `DiffDelete` since 0.10 has only a red text colour, so in a plain Neovim a removed line has no background.

Turned down: the file type `diff`, which needs `:syntax` or a treesitter parser, switched off in the owner's configuration, and runs the user's file type plugins on a page that is no file; `:syntax` rules or `matchadd()` of aphelion's own, which would read back from the text what is known; colours of aphelion's own, which would not fit the user's scheme. Measured on 2026-12-28: the call that shows a page of 6,000 lines takes 7 ms with the colours and 4 ms without, with Neovim 0.7.0 and 0.11.6.

### D 9. The page's name

The buffer is called `aphelion://changes`. Without a name, the user's status line called it "Empty" (owner, 2026-12-28). With the form of an address Neovim makes no path of the folder of it, as it would of `Changes`, and a tab or status line that shows only the last part says `changes`. The buffer keeps `buftype=nofile`, set before the name, so Neovim neither reads nor writes a file by it. Neovim writes the marks of every buffer with a name to its ShaDa file, from which it later fills `v:oldfiles`, so the page is wiped out on `VimLeavePre`.

Turned down: the session's name in it, which can hold any character and is on the page's second line; the variable `b:term_title` or a status line of aphelion's own, which would replace the user's.

### D 10. A page that comes late

`d` answers when git has ended, which may be long after the key. Showing the page moves the focus to Neovim, so a user who has gone on would type into it (review of #141, for the folder question). So when a reading comes back, the list looks whether the user is still there: no question and no key help is shown, and tmux says that the list's pane has the focus. If not, nothing in the window changes; the list keeps what the reading found, says `The changes of … are read: d shows them.`, and the next `d` on that session shows it, without git. This holds for a reading that found no page too.

It asks tmux for the focus rather than using the focus events the list gets, because those also say that the whole terminal lost the focus, and then the page can be shown.

Turned down: throwing the page away and reading again on the next `d`, which a slow git makes long; showing it by itself once the user is back in the list, which moves the focus without a key; opening it out of sight in the session's Neovim, which would change the tab under a user who types there, and needs a Neovim that may not run.

## Decisions answered by the owner

The plan asked the owner for each point not decided yet, with all workable options, a pick and the reason. The owner approved the plan on 2026-12-28 (comment on #80) and answered OD 2, OD 3 and OD 9 one by one; OD 4 to OD 7, OD 10 and OD 11 were shown as small points and their picks stand; OD 1 and OD 8 were not shown one by one, and the owner's session confirmed their picks. No decision of this change is open. Options turned down are named with each answer.

### OD 1. ADR 0022 and keys that leave the line

Answer: ADR 0022's "The keys that are special to aphelion are always visible on screen" means the keys aphelion takes from other programs, the `alt` keys, plus `?`, which names every key; ADR 0022 is not amended. Draft ADR 0060 records this reading.

Reason: it follows from the owner's rule for the key line, which keeps the `alt` keys because "they are taken from other programs and nobody can guess them", and `?` keeps every key one press away. Turned down: amending ADR 0022.

### OD 2. When git cannot give the commit

Answer: when `origin` exists but `refs/remotes/origin/HEAD` does not (a remote added by hand), or `HEAD` shares no commit with it, the page compares with `HEAD`, as without `origin`, and its first line says why. Where it helps, in the first case, it names `git remote set-head origin --auto`, which records the default branch.

Reason: the page says what it shows. Turned down: guessing `main` or `master`, as the prototype did, which is a guess; asking `origin` for its default branch, which contacts the network and could run the folder's transport (D 2).

### OD 3. Where enter opens the file

Answer: in a window of that Neovim that already shows the file, in any tab; otherwise in the window, other than the page's, that had the focus last. The page stays in its tab.

Reason: no file is open twice, a file with unsaved edits is shown with them, the file opens where the user worked last, and the page is still there for the next file. Turned down: always in a new tab, which piles up tabs; in the page's own window, which loses the page after each file.

### OD 4. The key line on the page

Answer: the page names `]c`, `[c`, `enter` and `q` below its first line; the window's key line does not change while the page is in front.

Reason: tmux does not know which tab Neovim shows. Turned down: Neovim telling the list when the page is in front, which needs a new message from every Neovim for four keys that the page itself can name.

### OD 5. Order and leaving among the list's keys

Answer, within the owner's order in which `ctrl-l code`, `q quit` and the planned keys leave, and that `enter`, `a` and `d` stay longest:

- `d changes` stands after `a new`, as in the owner's line at 80 columns.
- Of `enter`, `a` and `d`, `d` leaves first, then `a`, then `enter`, because `enter` is the one key that opens anything and `d` is new.
- When even `?` and the `alt` keys do not fit, the line is cut at the right with `…`, as today.

Turned down: `d changes` after `ctrl-l code`; the reverse of their order on the line; leaving `?` out too.

### OD 6. d while git still reads

Answer: `d` again ends that git and starts a new one.

Reason: git may never end; if `d` only said that it still reads, the user could not read that session's changes again until quitting.

### OD 7. A page that is open when there is nothing to show any more

Answer: the page closes, and the list says why.

Reason: a page kept open would show changes that are gone. Turned down: keeping it; showing the message on the page, which would start a Neovim for a folder without git.

### OD 8. core.fsmonitor from the user's own configuration

Answer: `core.fsmonitor` is always off for `d`.

Reason: it only makes git faster, and a path in it would be read relative to the folder, which may be a download's. Turned down: keeping it when the user's own configuration sets it, which would need a rule for paths.

### OD 9. The oldest git

Answer: as ADR 0025 does for tmux and Neovim, the oldest git is the oldest release that has every feature `d` uses (`--show-scope`, `protocol.allow`, `--no-textconv`, `diff --no-index`), found by running the tests against it in the build (task 1.3), and written into draft ADR 0060 with its source. With an older git, `d` says which version it needs and which it found, and only `d` is unavailable; the rest of the window works.

Reason: a git without `--show-scope` could not tell the user's filters from the folder's, and D 2 would then fail open or closed without saying why. Turned down: no check, where an older git fails with its own message.

Found by task 1.3 (2026-12-28): **git 2.26.0**. The tests of group 3 (`go test ./internal/changes/`) pass with git 2.26.0, 2.26.3, 2.30.9, 2.31.8, 2.35.8, 2.36.6, 2.43.7, 2.44.4, 2.53.0 and 2.98.0, the newest release, each built from the kernel.org tarball. With 2.25.5, the last release before 2.26, every test that reads a repository fails with `error: unknown option 'show-scope'` (with the version check lowered for that run); with the check, `d` refuses it. After the fixes of the review of #141 they pass with the same releases, 2.39.0 and 2.43.0. git knows `GIT_NO_LAZY_FETCH` from 2.45.0, and in later releases of 2.39 to 2.44; an older git ignores it (D 2). The oldest is named once, as `changes.MinGit`.

Since D 2 switches off every filter, `d` needs no `--show-scope` any more, and the oldest git could be older: with the version check lowered, the tests pass with 2.25.5 and 2.22.5, apart from the two about the check itself. What decides then is the test of what git starts, because git writes `GIT_TRACE2_EVENT` only from 2.22 on; 2.21.4 also leaves a repository without a commit out of the new files. 2.26.0 stays, because an older one makes nothing in the code simpler (2026-12-28).

### OD 10. How the page says unsaved edits are missing

Answer: only when that Neovim has unsaved edits, naming the files.

Reason: a line that is always there is soon not read. Turned down: always, in one line.

### OD 11. Which sessions count as working in the same folder

Answer: the listed sessions of this machine whose `cwd` is inside the page's working tree.

Reason: an agent in a subfolder changes the same working tree. Turned down: only those with exactly the same `cwd`.

## Risks / Trade-offs

- [A git setting that starts a program and is not in D 2's table] → the table follows git's documentation of 2026-12-28 for the commands of D 1; the test folder sets every setting named there, and the trace of what git starts fails the test for any other.
- [A very large change makes a long page] → no limit is made up (ADR 0001); Neovim holds it as one buffer. If that is measured to be too slow, the owner decides.
- [A user of Git LFS or git-crypt sees unchanged files that git has not looked at since their time changed, all of them right after a clone] → `git status` makes git look; `docs/tui.md` says so (D 2).
- [git in a session of its own gets no signal when the window's terminal goes away] → quitting ends it (D 1); if the list itself is killed, a git still running ends when it next writes, as nothing reads its output any more.
- [A user's scheme gives one of the page's groups no look] → `+`, `-`, `@@` and `diff --git` still say what each line is.
- [The key line format grows with each key] → it is one condition per width step; tests at every width from 120 down check it.

## Migration Plan

None: a new key and a new page. The changed key line needs no setting.
