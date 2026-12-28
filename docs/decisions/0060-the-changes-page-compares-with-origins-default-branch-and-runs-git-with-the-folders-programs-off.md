---
title: "The changes page compares with where the branch left origin's default branch, runs git with the folder's programs off, and reaches Neovim as data"
status: proposed
date: 2026-12-28
deciders: product owner
consulted: Claude, propose run for issue #80, 2026-12-28
---

# 0060 The changes page compares with where the branch left origin's default branch, runs git with the folder's programs off, and reaches Neovim as data

## Context and problem statement

Issue #80 adds `d`: it shows what a session changed, in that session's Neovim. git does not record which branch another one started from. A folder is not trusted (ADR 0029): its git configuration and attributes can name programs that git starts. The product is general purpose (ADR 0033), so only `d` may need git. The owner decided on 2026-12-28 what the page compares with, that it is one page in a Neovim tab of its own, that nothing reads it again on a clock, that no time limit is made up for a slow git, and that each setting that starts a program is kept from running and tested (comments on #80). Later that day the owner approved the plan of change 80 and answered its open decisions (comment on #80, 2026-12-28; design.md of change 80, "Decisions answered by the owner"). This record decides how.

## Decision drivers

- The owner's decisions on #80 of 2026-12-28.
- ADR 0029: a downloaded folder is not trusted.
- ADR 0033: `d` needs git; nothing else may come to need it.
- ADR 0001: no number that someone picks, also no timeout.
- ADR 0023: programs start as argument lists; text from outside is never read as a command.
- Tui requirement "The TUI writes only its sockets".

## Considered options

What to compare with:

1. The last commit that `HEAD` shares with `origin`'s default branch as recorded in `refs/remotes/origin/HEAD`; `HEAD` without `origin`.
2. The same, but guessing `main` or `master` when nothing is recorded (the prototype).
3. The upstream of the current branch.

How to keep the folder's programs from running:

1. Override each setting on git's command line for `d` (`-c`, `--no-ext-diff`, `--no-textconv`) or in its environment (`GIT_NO_LAZY_FETCH`, `GIT_ALLOW_PROTOCOL`), every filter by name as `git config` reports them.
2. `--attr-source` with the empty tree, so no attributes apply.
3. Compare the files in aphelion's own code and ask git only for commits.

How the page reaches Neovim:

1. As values of one call over the Neovim's socket, into a buffer that has no file.
2. As a file that Neovim opens, as in the prototype.

## Decision outcome

Chosen: option 1 in each group.

- **Compared with.** `merge-base HEAD origin/<default>`, where `<default>` comes from `refs/remotes/origin/HEAD`. On a branch of its own that is where it left the default branch; on the default branch it is the last pushed commit, so the page shows what is not pushed. Without `origin`, or when `origin`'s default branch is not known here or shares no commit with `HEAD`, the page compares with `HEAD` and its first line says why; where `origin`'s default branch is not known here, because it is not recorded or the recorded branch is gone, as after `origin` renamed it, it names `git remote set-head origin --auto`, which records it (owner's answer to OD 2 of change 80). Without a commit, every file is new. Nothing contacts a remote.
- **No program but git.** `d` starts no program but git itself, neither one that the folder names nor one of the user's. A program of the user's can read the folder's settings and run what they name: with Git LFS installed, `git diff` ran the program that the folder set as `lfs.extension.<name>.clean` (second review of #141; git-lfs 3.7.1, 2026-12-28), and Git LFS wrote into `.git/lfs`. A list of such programs can never be complete, so the user's own filters are switched off too, which the first builds kept. A test traces every program that git starts for `d`, over every hostile folder of the suite, by git's own `GIT_TRACE2_EVENT` and by `strace` where it is there, and allows only git.
- **git's settings.** Every git command of `d` runs with `GIT_OPTIONAL_LOCKS=0`, `GIT_NO_LAZY_FETCH=1`, `GIT_ALLOW_PROTOCOL` with no protocol, `-c fetch.bundleURI=`, `-c core.fsmonitor=` (empty, which every git from 2.26.0 reads as off, always, also when the user's own configuration sets it; OD 8), `-c diff.autoRefreshIndex=false` and `--no-pager`; every diff with `--no-ext-diff`, `--no-textconv`, `--ignore-submodules=dirty` and `--submodule=short`; and each filter that git's configuration defines, wherever it does, with its `clean`, `smudge` and `process` emptied and `required` false. With a filter whose name holds `=`, which `-c` cannot name, `d` shows no page. Tested with git 2.53 on 2026-12-28: without these, `git diff` ran the folder's `core.fsmonitor`, `diff.external` and filter, and `git status` its `core.fsmonitor`; with them, none ran. `--attr-source` alone did not stop a filter named in `.git/info/attributes`. Found while building `internal/changes` (2026-12-28): `-c core.fsmonitor=false` makes a git older than 2.36 run a program called `false`, as it reads the value as a hook's path; `git diff` writes the index and runs the hook `post-index-change` when a file's time changed but not its content, also with `GIT_OPTIONAL_LOCKS=0`, which `diff.autoRefreshIndex=false` stops; and git runs `git status` and, for `diff.submodule=diff`, `git diff` inside a submodule, which read the submodule's own filters without the overrides, which the two submodule switches stop. The tests of `internal/changes` set each setting and show, by a run of git without the overrides, that the folder's programs would run. "Settings that name a program" below lists what was checked.
- **The page in Neovim.** The lines, and the file, line and kind of each, go as values of one call to aphelion's Lua (ADR 0023), into a buffer with no file, no swap file and no modeline, in a tab of its own. `enter` opens its file with `bufadd` and `nvim_win_set_buf`, which read no pattern, `|` or backtick: in a window that already shows the file, in any tab, otherwise in the window, other than the page's, that had the focus last; the page stays in its tab (owner's answer to OD 3). No file is written. The page opens in normal mode, whatever mode the user left the Neovim in: the Lua types `<C-\><C-n>` there first (second review of #141; design.md of change 80, D 4).
- **The page's look.** Added and removed lines, the line that begins a place in a file and a file's heading are drawn in the groups `DiffAdd`, `DiffDelete`, `Folded` and `Title`, which Neovim itself has, so the user's colour scheme sets them and neither `:syntax`, treesitter nor a file type is needed. The buffer is called `aphelion://changes`, which names no file (owner, 2026-12-28; design.md of change 80, D 8 and D 9, with the other choices).
- **No clock.** git runs in the background, in a session of its own that the list's process ends with every program git started; `d` again ends a reading that has not finished and starts a new one, and quitting ends every one (OD 6). Nothing waits a fixed time.
- **A folder that changes while `d` reads it.** An agent often writes while the user presses `d`, and there is a page all the same (review of #154, 2026-12-28). What git tracks is one `git diff --patch-with-raw -z`, so the names and the text are of one git, and the commit to compare with is named by its object once it is found. A file that goes or is cut short while git reads it ends git; git then runs once more, and when files changed again and end that run too, the page shows what git had read, says that files changed, and names the files that git did not come to. It is once and no number of tries, so that a folder that never stands still gets a page as well. When git fails twice although those files stood still, `d` shows git's message and no page, as before.
- **No focus taken.** A page that comes back while the user answers a question, reads the key help or is in another area waits in the list, which says so; `d` then shows it (design.md of change 80, D 10).
- **Oldest git.** Found by running the tests against older releases, as ADR 0025 found tmux's and Neovim's (owner's answer to OD 9). With an older git, `d` says which version it needs and which it found, and only `d` is unavailable; the rest of the window works. **The oldest git is 2.26.0** (task 1.3 of change 80, 2026-12-28), from test runs, not release notes: the tests of `internal/changes` pass with git 2.26.0, 2.26.3, 2.30.9, 2.31.8, 2.35.8, 2.36.6, 2.43.7, 2.44.4, 2.53.0 and 2.98.0, the newest release, each built from its kernel.org tarball. What decided it was `git config --show-scope`, new in 2.26, by which `d` told the folder's filters from the user's. `d` no longer needs it, and with the version check lowered the tests pass with 2.25.5 and 2.22.5 too, apart from the two about the check; below 2.22 git writes no `GIT_TRACE2_EVENT`, by which the test sees what git starts. 2.26.0 stays, because an older one makes nothing simpler (2026-12-28). The code names the version once, as `changes.MinGit`.
- **Keys that leave the key line.** ADR 0022's "The keys that are special to aphelion are always visible on screen" is read as the keys aphelion takes from other programs, the `alt` keys, plus `?`, which names every key; those always stay on the key line, and ADR 0022 is not amended (OD 1, confirmed by the owner's session, 2026-12-28). The key line itself follows the owner's decision that draft ADR 0058 records.

### Settings that name a program

The review of #141 found that `-c protocol.allow=never`, which `d` used at first, gives way to a folder's `protocol.<name>.allow`. With git 2.26.0, 2.36.6 and 2.43.0 a partial clone with a missing object then ran the folder's program for `ssh`, `ext`, `file`, `git` and an unknown protocol (tried on 2026-12-28; with 2.53.0 and 2.98.0 `GIT_NO_LAZY_FETCH` stops the fetch before). So on the same day git's documentation was read again for every setting whose special form wins over a general one, and for every environment variable that git reads: `git-config` and `git` of 2.26.0, 2.36.6 and 2.98.0, and each place in the source of these releases that starts a program. It found one more way: `fetch.bundleURI`, from 2.40.0 on.

| Setting or variable | Can start a program in a command of `d` | Kept from it by |
|---|---|---|
| `core.fsmonitor` | yes | `-c core.fsmonitor=`; it has no special form |
| `diff.external`, `diff.<driver>.command`, `GIT_EXTERNAL_DIFF` | yes | `--no-ext-diff`, which wins over all three |
| `diff.<driver>.textconv` | yes | `--no-textconv` |
| `filter.<name>.clean`, `.smudge`, `.process`, and what such a filter runs itself, as `lfs.extension.<name>.clean` | yes | emptied by name for each name that git's configuration defines: the system's, the user's, the folder's, a worktree's, the environment's or an included file's, and the empty name |
| `.git/hooks`, `core.hooksPath`, `hook.<name>.command` | only `post-index-change`, when git writes the index, and `reference-transaction`, when a fetch writes a ref | `-c diff.autoRefreshIndex=false`, and no fetch |
| `submodule.<name>.ignore`, `diff.submodule`, a submodule's own configuration | yes, inside the submodule | `--ignore-submodules=dirty --submodule=short`, which win over both settings |
| `protocol.<name>.allow` with `core.sshCommand`, `core.gitProxy`, `remote.<name>.uploadpack`, `remote.<name>.vcs`, `url.<base>.insteadOf`, a remote helper such as `ext::`, `credential.<url>.helper`, `core.askPass`, `core.alternateRefsCommand`, or `GIT_SSH`, `GIT_SSH_COMMAND`, `GIT_PROXY_COMMAND`, `GIT_ASKPASS`, `SSH_ASKPASS` | yes, in the fetch of a partial clone's missing object | `GIT_NO_LAZY_FETCH=1`, which git knows from 2.45.0 and in the later releases of 2.39 to 2.44 (2.39.4, 2.43.4, 2.44.1); before, the fetch starts and ends at `GIT_ALLOW_PROTOCOL` with no protocol, which wins over every `protocol.*` setting. `-c protocol.allow=never` is dropped, as the variable does the same for good |
| `fetch.bundleURI` | yes, in that same fetch, before it looks at a protocol: over https it starts `git-remote-https`, and so `credential.helper`; from a file it writes refs, and so runs the hook `reference-transaction` | `-c fetch.bundleURI=`, which git reads as none; it has no special form |
| `core.pager`, `pager.<command>`, `GIT_PAGER`, `PAGER` | only at a terminal, which git does not have here | `--no-pager` |
| `alias.*` | no: git runs its own command where one has the name | nothing |
| `core.editor`, `sequence.editor`, `gpg.*`, `merge.<driver>.driver`, `trailer.<name>.command`, `difftool.*`, `mergetool.*`, `interactive.diffFilter`, `submodule.<name>.update`, `uploadpack.packObjectsHook`, `gc.recentObjectsHook`, `tar.<format>.command`, `man.*`, `browser.*`, `sendemail.*`, `imap.tunnel`, `GIT_EDITOR` and the like | no: only other commands read them | nothing; the test folder sets them and shows that none runs |
| `GIT_CONFIG_*`, `GIT_EXEC_PATH`, `PATH` | they choose the user's configuration and git | nothing: they are the user's own, and a folder cannot set them. `GIT_DIR` and the like, which name another repository, are taken out |

### Consequences

- Good, because a downloaded folder can make `d` start no program at all, neither directly nor through a program of the user's, and the page shows git's own text.
- Good, because the window still needs no git; only `d` does.
- Good, because the TUI still writes only its sockets.
- Bad, because a file that a filter converts, as those of Git LFS and git-crypt, shows as it is on the disk, and shows as changed also when only its time changed, or right after a clone, until git has looked at it, as `git status` does. An unchanged file that git's index knows does not show.
- Bad, because a new setting in a later git that starts a program needs a new override; the trace of what git starts finds it once the test folder sets it.
- Bad, because a remote added by hand without `git remote set-head` shows only what is not committed, until the user records the default branch.
- Bad, because `d` does not work with a git older than the release named above.
- Bad, because a submodule shows only as its commit, not with the changes inside it.
- Bad, because git lists no pipe, socket or device as a new file, so the page does not name them; looking through the whole working tree for them only is not worth its time (owner, 2026-12-28).

### Confirmation

- Tests of the changes requirements "d starts no program but git", "The page opens in normal mode", "Reading the changes writes nothing", "File names and contents are only text to Neovim", "A slow git leaves the window usable", "The page compares with where the branch left origin's default branch", "The page shows what git cannot compare with as it is", "enter on the page keeps open files as they are" and "The window needs git only for d", with real git, tmux and Neovim, and with the oldest git named above and the newest.
- Review: every git command of `d` goes through one function that adds the overrides, apart from `git version`, which reads no repository; no other code starts git for `d`, which a test of `internal/changes` checks.

## Pros and cons of the options

### Compared with: origin's default branch as recorded

- Good, because it is the owner's decision, and one rule covers a branch and the default branch.
- Bad, because `refs/remotes/origin/HEAD` is missing when a remote was added by hand.

### Compared with: guess main or master

- Good, because it works for most remotes added by hand.
- Bad, because it is a guess, and a branch called `main` that is not the default would be compared with silently.

### Compared with: the upstream

- Good, because git records it.
- Bad, because a new branch's upstream is often itself, which shows only what is not pushed, not what the branch changed.

### Settings: override each on the command line

- Good, because each override is one documented switch.
- Bad, because it relies on knowing every setting of git's that starts a program.
- Bad, because git shows a converted file as changed until it has looked at it.

### Settings: --attr-source with the empty tree

- Good, because it is one switch for attributes.
- Bad, because `.git/info/attributes` still applies (tested), and it needs a newer git.

### Settings: compare in aphelion's own code

- Good, because git's settings for the working tree would not matter.
- Bad, because it rebuilds git's diff, ignore rules and index handling.

### Page: values over the socket

- Good, because no text of the folder is read as a command, and no file is written.
- Bad, because a very large page goes over the socket in one call.

### Page: a file

- Good, because it is what the prototype did.
- Bad, because the TUI would write a file, against the tui requirement "The TUI writes only its sockets", and its name would be read by `:tabnew`.

## More information

- Issue #80, the owner's comments of 2026-12-28.
- Change folder `openspec/changes/80-tui-see-what-a-session-changed/`, design.md D 1 to D 10 and the owner's answers to OD 1 to OD 11.
- Prototype `~/DEV/aphelion-poc/07-one-window/changes.go` and `editor.lua` (2026-12-25).
- git 2.53 documentation: `git-config` (`core.fsmonitor`, `diff.external`, `filter.<driver>.*`, `protocol.allow`, `--show-scope`), `gitattributes` (`diff`, `filter`, `textconv`), `git` (`GIT_OPTIONAL_LOCKS`, `GIT_NO_LAZY_FETCH`, `--attr-source`), checked 2026-12-28.
- ADR 0001, ADR 0023, ADR 0025, ADR 0029, ADR 0033.
