# Design: see what a session changed (#80)

## Context

See proposal.md for why. The owner decided the main questions on 2026-12-28 (comments on #80): what the page compares with, one page with all changes, a Neovim tab of its own, the page's keys, no clock, git only for `d`, a downloaded folder not trusted (ADR 0029), no time limit for a slow git, and the key line that shows as many keys as fit. The prototype `~/DEV/aphelion-poc/07-one-window/` (`changes.go`, `editor.lua`) showed the behaviour; it wrote the diff to a file and opened it with `:tabnew`, and ran git with the folder's own settings. Neither is kept.

What exists: the list drives each session's Neovim over its socket (ADR 0023), and the Lua that aphelion gives Neovim on its command line already reports unsaved buffers. The TUI writes only its sockets (requirement "The TUI writes only its sockets"). The key line is a tmux format made from `internal/window/keys.go`, with conditions on what is shown beside the list.

## Goals / Non-Goals

**Goals:** the requirements of the delta spec; one place that runs git for `d`, with every setting that can start a program overridden, and tested against a folder that sets each of them.

**Non-Goals:** Neovim's side-by-side diff for one file (may come later, owner decision 2); a page that follows changes by itself; the sessions of another machine (#55); reading the changes anywhere but in the list's process.

## Decisions

### D 1. git runs in the list, as a command that can be ended

`d` starts git from the list's process in the background and draws its answer when it comes, so the list keeps answering keys. Each run can be ended: `d` again on the same session ends it (OD 6), and quitting ends every run. No run waits a fixed time (ADR 0001). git runs with `GIT_OPTIONAL_LOCKS=0`, so it does not write the index (requirement "Reading the changes writes nothing"), and as an argument list, never through a shell (ADR 0023).

The steps: `rev-parse` for the working tree's top folder and whether `HEAD` has a commit; `symbolic-ref refs/remotes/origin/HEAD` and `merge-base` for the commit to compare with (D 3); `diff <commit>` for committed, uncommitted and staged changes; `ls-files --others --exclude-standard -z` for new files, and for each new regular file or link `diff --no-index /dev/null <file>`. A new file that is not a regular file or a link is named without content, because git would wait for ever on a pipe.

### D 2. How each setting that starts a program is kept from running

A folder can bring its own `.git/config`, `.gitattributes` and `.git/info/attributes` (ADR 0029). Tested with git 2.53 on 2026-12-28: a plain `git diff` in such a folder ran its `core.fsmonitor`, its `diff.external` and its filter's `clean`, and `git status` ran its `core.fsmonitor`. With the overrides below none of them ran.

| Setting | Kept from running by |
|---|---|
| `core.fsmonitor` | `-c core.fsmonitor=false` on every git command (OD 8) |
| `diff.external`, `diff.<driver>.command` | `--no-ext-diff` |
| `diff.<driver>.textconv` | `--no-textconv` |
| `filter.<driver>.clean`, `.process`, `.required` | for each filter that the folder's own configuration defines (scope `local` or `worktree` in `git config --show-scope`), `-c filter.<name>.clean= -c filter.<name>.process= -c filter.<name>.required=false`. `--attr-source` alone does not help: `.git/info/attributes` still applies, as the test showed |
| hooks, `core.hooksPath` | the commands of D 1 run no hook; a test checks it with a hook for every event |
| a transport for a missing object (partial clone), `core.sshCommand`, `remote.*` helpers | `GIT_NO_LAZY_FETCH=1` and `-c protocol.allow=never`, so no transport can start, whatever git's version |
| `core.pager`, `pager.*` | `--no-pager`; git's output goes to a pipe anyway |

Filters of the user's own configuration (`global`, `system`) stay, because without them every file that, for example, Git LFS converts would show as changed. A filter is the user's own program, which the user installed; a folder can only choose to use it.

A folder whose configuration names another working tree (`core.worktree`) is read where git says. The page's first line names that folder, so the user sees it (ADR 0029 lists the same case for projects).

### D 3. What the page compares with

One rule covers the owner's three cases. With `refs/remotes/origin/HEAD` pointing to `origin/<default>`, the commit is `merge-base HEAD origin/<default>`. On a branch of its own that is where it left the default branch; on the default branch itself it is the last pushed commit, so the page shows what is not pushed yet. Only the first line differs. Without `origin`, the commit is `HEAD`. `refs/remotes/origin/HEAD` is what `git clone` records; reading it needs no network. Without a commit, every file is new.

### D 4. The page reaches Neovim as data

The list sends the page to the session's Neovim over its socket as one call to a function of aphelion's Lua, with the lines and, for each line, the file and line number it stands for, as values of the call (msgpack strings and numbers). No text of the folder is put into a command line, a Lua chunk or an expression. The Lua makes a buffer with `buftype=nofile`, `swapfile` off, `modeline` off and `modifiable` off, in a tab of its own; a second `d` replaces its lines. The page's map from line to file comes from git's `-z` lists of names and the hunk headers' numbers, never from reading a name back out of the page's text, so quoting in git's diff headers cannot confuse it.

`enter` looks up its file in that map and opens it with `bufadd` and `nvim_win_set_buf`, which read no file name pattern, `|` or backtick, unlike `:edit`. A buffer that is already loaded is not read again, so its unsaved edits stay.

A file name's control characters, newlines included, are shown on the page as Neovim shows them in a buffer (`^J`), so a name cannot start a line of its own.

### D 5. Unsaved edits

The page is read from the disk, so it does not show what Neovim holds unsaved. The Lua already reports unsaved buffers for the quit question; the page uses the same list and names those files below its first line (OD 10).

### D 6. Several sessions in one folder

The list knows every listed session's `cwd`. Those of this machine whose `cwd` is inside the page's working tree (D 1, `rev-parse`) work there too; the page names them all and says it shows the folder's changes. No extra git runs for them.

### D 7. The key line by width

Each line is a tmux format, so it is drawn by tmux for each terminal's width without the list redrawing. The format chooses, by `#{client_width}`, the longest prefix of the items in the order they leave that fits, and keeps the fixed order on screen. `keys.go` gets, for each key, its place in the line and its rank for leaving. The code's words become `splits, list` (owner, 2026-12-28).

## Open decisions for the owner

The owner asked that anything not decided come with all workable options, a pick and the reason (comment on #80, 2026-12-28).

### OD 1. ADR 0022 and keys that leave the line

Accepted ADR 0022 says "The keys that are special to aphelion are always visible on screen". The owner's decision keeps the `alt` keys and `?` always, and lets the list's own keys leave in a narrow window.

1. Read "special to aphelion" as the keys aphelion takes from other programs, the `alt` keys, plus `?`, which names every key; no amendment. Draft ADR 0058 says so.
2. Amend ADR 0022 in draft ADR 0058.

Pick 1: the owner's reason for keeping the `alt` keys ("taken from other programs and nobody can guess them") is the reason they are special, and `?` keeps every key one press away. Draft ADR 0054 turned down an earlier drop of keys because of ADR 0022, so the owner should confirm.

### OD 2. When git cannot give the commit

When `origin` exists but `refs/remotes/origin/HEAD` does not (a remote added by hand), or `HEAD` shares no commit with it:

1. Compare with `HEAD`, as without `origin`, and say why; for the first case name `git remote set-head origin --auto`, which records it.
2. Guess `main` or `master`, as the prototype did.
3. Ask `origin` for its default branch.

Pick 1: it says what it shows. Option 2 guesses, and option 3 contacts the network and could run the folder's transport (D 2).

### OD 3. Where enter opens the file

1. In a window of that Neovim that already shows the file, in any tab; otherwise in the window that was current in the tab in front before the page, as `:edit` there would.
2. Always in a new tab.
3. In the page's own window, in place of the page.

Pick 1: no file is open twice, a file with unsaved edits is shown with them, and the page stays in its tab for the next file. Option 2 piles up tabs; option 3 loses the page after each file.

### OD 4. The key line on the page

1. The page names `]c`, `[c`, `enter` and `q` below its first line; the window's key line does not change while the page is in front.
2. Neovim tells the list when the page is in front, and the key line names the page's keys.

Pick 1: tmux does not know which tab Neovim shows; option 2 needs a new message from every Neovim for four keys that the page itself can name.

### OD 5. Order and leaving among the list's keys

The owner gave the order in which `ctrl-l code`, `q quit` and the planned keys leave, and that `enter`, `a` and `d` stay longest.

- Where `d changes` stands: after `a new` (pick), as in the owner's line at 80 columns, or after `ctrl-l code`.
- Which of `enter`, `a` and `d` leaves first: `d`, then `a`, then `enter` (pick), because `enter` is the one key that opens anything and `d` is new; or the reverse of their order on the line.
- When even `?` and the `alt` keys do not fit: cut the line at the right with `…`, as today (pick), or leave `?` out too.

### OD 6. d while git still reads

1. End that git and start a new one.
2. Say that it still reads, and do nothing.

Pick 1: git may never end, and with option 2 the user could not read that session's changes again until quitting.

### OD 7. A page that is open when there is nothing to show any more

1. Close it, and say why in the list.
2. Keep it, and say why in the list.
3. Show the message on the page.

Pick 1: a page kept open would show changes that are gone. Option 3 would start a Neovim for a folder without git.

### OD 8. core.fsmonitor from the user's own configuration

1. Always off for `d`.
2. Kept when the user's own configuration sets it, as filters are.

Pick 1: it only makes git faster, and a path in it would be read relative to the folder, which may be a download's. Option 2 would need a rule for paths.

### OD 9. The oldest git

1. As ADR 0025 does for tmux and Neovim: the oldest release that has every feature `d` uses (`--show-scope`, `protocol.allow`, `--no-textconv`, `diff --no-index`), found by running the tests against it in the build, and written into draft ADR 0060 with its source.
2. No check: an older git fails with its own message.

Pick 1: a git without `--show-scope` could not tell the user's filters from the folder's, and D 2 would then fail open or closed without saying why.

### OD 10. How the page says unsaved edits are missing

1. Only when that Neovim has unsaved edits, naming the files (pick, as in the spec).
2. Always, in one line.

Pick 1: a line that is always there is soon not read.

### OD 11. Which sessions count as working in the same folder

1. Listed sessions of this machine whose `cwd` is inside the page's working tree (pick).
2. Only those with exactly the same `cwd`.

Pick 1: an agent in a subfolder changes the same working tree.

## Risks / Trade-offs

- [A filter that the folder brings in with `include.path`] → `--show-scope` reports an included file with the scope of the file that includes it (tested with git 2.53, 2026-12-28), so a folder's include stays `local` and is overridden; a test covers it.
- [The folder redefines a filter of the user's, such as `filter.lfs.clean`] → that name is then `local` too and is overridden, so its files may show as changed, and no program of the folder runs.
- [A git setting that starts a program and is not in D 2's table] → the table follows git's documentation of 2026-12-28 for the commands of D 1; the test folder sets every setting named there, and the build checks the documentation of the oldest and newest git again.
- [A very large change makes a long page] → no limit is made up (ADR 0001); Neovim holds it as one buffer. If that is measured to be too slow, the owner decides.
- [Overriding filters makes a file that only the folder's filter converts show as changed] → that is what the file holds on the disk; the page shows git's own text.
- [The key line format grows with each key] → it is one condition per width step; tests at every width from 120 down check it.

## Migration Plan

None: a new key and a new page. The changed key line needs no setting.
