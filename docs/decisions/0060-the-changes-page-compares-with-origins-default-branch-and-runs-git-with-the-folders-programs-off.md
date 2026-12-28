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

1. Override each setting on git's command line for `d` (`-c`, `--no-ext-diff`, `--no-textconv`, `GIT_NO_LAZY_FETCH`, `protocol.allow=never`), the folder's filters by name as `git config --show-scope` reports them.
2. `--attr-source` with the empty tree, so no attributes apply.
3. Compare the files in aphelion's own code and ask git only for commits.

How the page reaches Neovim:

1. As values of one call over the Neovim's socket, into a buffer that has no file.
2. As a file that Neovim opens, as in the prototype.

## Decision outcome

Chosen: option 1 in each group.

- **Compared with.** `merge-base HEAD origin/<default>`, where `<default>` comes from `refs/remotes/origin/HEAD`. On a branch of its own that is where it left the default branch; on the default branch it is the last pushed commit, so the page shows what is not pushed. Without `origin`, or when `origin`'s default branch is not recorded or shares no commit with `HEAD`, the page compares with `HEAD` and its first line says why; where `origin`'s default branch is not recorded, it names `git remote set-head origin --auto`, which records it (owner's answer to OD 2 of change 80). Without a commit, every file is new. Nothing contacts a remote.
- **git's settings.** Every git command of `d` runs with `GIT_OPTIONAL_LOCKS=0`, `GIT_NO_LAZY_FETCH=1`, `-c core.fsmonitor=` (empty, which every git from 2.26.0 reads as off, always, also when the user's own configuration sets it; OD 8), `-c protocol.allow=never`, `-c diff.autoRefreshIndex=false` and `--no-pager`; every diff with `--no-ext-diff`, `--no-textconv`, `--ignore-submodules=dirty` and `--submodule=short`; and each filter that the folder's own configuration defines (scope `local` or `worktree`, includes inherit their scope) with its `clean` and `process` emptied and `required` false. A folder whose filter's name holds `=`, which `-c` cannot name, is refused. Filters of the user's own configuration stay. Tested with git 2.53 on 2026-12-28: without these, `git diff` ran the folder's `core.fsmonitor`, `diff.external` and filter, and `git status` its `core.fsmonitor`; with them, none ran. `--attr-source` alone did not stop a filter named in `.git/info/attributes`. Found while building `internal/changes` (2026-12-28): `-c core.fsmonitor=false` makes a git older than 2.36 run a program called `false`, as it reads the value as a hook's path; `git diff` writes the index and runs the hook `post-index-change` when a file's time changed but not its content, also with `GIT_OPTIONAL_LOCKS=0`, which `diff.autoRefreshIndex=false` stops; and git runs `git status` and, for `diff.submodule=diff`, `git diff` inside a submodule, which read the submodule's own filters without the overrides, which the two submodule switches stop. The tests of `internal/changes` set each setting and show, by a run of git without the overrides, that the folder's programs would run.
- **The page in Neovim.** The lines, and the file and line each stands for, go as values of one call to aphelion's Lua (ADR 0023), into a buffer with no file, no swap file and no modeline, in a tab of its own. `enter` opens its file with `bufadd` and `nvim_win_set_buf`, which read no pattern, `|` or backtick: in a window that already shows the file, in any tab, otherwise in the window, other than the page's, that had the focus last; the page stays in its tab (owner's answer to OD 3). No file is written.
- **No clock.** git runs in the list's process in the background; `d` again ends a reading that has not finished and starts a new one, and quitting ends every one (OD 6). Nothing waits a fixed time.
- **Oldest git.** The oldest release that has every feature `d` uses (`--show-scope`, `protocol.allow`, `--no-textconv`, `diff --no-index`), found by running the tests against older releases, as ADR 0025 found tmux's and Neovim's (owner's answer to OD 9). With an older git, `d` says which version it needs and which it found, and only `d` is unavailable; the rest of the window works. **The oldest git is 2.26.0** (task 1.3 of change 80, 2026-12-28), from test runs, not release notes: the tests of `internal/changes` pass with git 2.26.0, 2.26.3, 2.30.9, 2.31.8, 2.35.8, 2.36.6, 2.43.7, 2.44.4, 2.53.0 and 2.98.0, the newest release, each built from its kernel.org tarball; with 2.25.5, the last release before 2.26, they fail, because its `git config` knows no `--show-scope` (`error: unknown option 'show-scope'`, in a run with the version check lowered), and with the check `d` refuses it. `GIT_NO_LAZY_FETCH` is in the source of 2.43.7 and 2.44.4 but not of 2.36.6; an older git ignores it, and `-c protocol.allow=never` alone kept a partial clone with a missing object from connecting, with every release from 2.26.0. The code names the version once, as `changes.MinGit`.
- **Keys that leave the key line.** ADR 0022's "The keys that are special to aphelion are always visible on screen" is read as the keys aphelion takes from other programs, the `alt` keys, plus `?`, which names every key; those always stay on the key line, and ADR 0022 is not amended (OD 1, confirmed by the owner's session, 2026-12-28). The key line itself follows the owner's decision that draft ADR 0058 records.

### Consequences

- Good, because a downloaded folder can make `d` start none of its programs, and the page shows git's own text.
- Good, because the window still needs no git; only `d` does.
- Good, because the TUI still writes only its sockets.
- Bad, because a file that only the folder's own filter converts shows as it is on the disk, so it may show as changed.
- Bad, because a new setting in a later git that starts a program needs a new override; the test folder must follow git's documentation.
- Bad, because a remote added by hand without `git remote set-head` shows only what is not committed, until the user records the default branch.
- Bad, because `d` does not work with a git older than the release named above.
- Bad, because a submodule shows only as its commit, not with the changes inside it.
- Bad, because git lists no pipe as a new file, so `d` looks through the working tree itself for files that are not regular files or links, which takes longer in a large tree.

### Confirmation

- Tests of the changes requirements "git starts no program that the folder names", "Reading the changes writes nothing", "File names and contents are only text to Neovim", "A slow git leaves the window usable", "The page compares with where the branch left origin's default branch", "The page shows what git cannot compare with as it is", "enter on the page keeps open files as they are" and "The window needs git only for d", with real git, tmux and Neovim, and with the oldest git named above and the newest.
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

- Good, because each override is one documented switch, and the user's own filters still work.
- Bad, because it relies on knowing every setting that starts a program.

### Settings: --attr-source with the empty tree

- Good, because it is one switch for attributes.
- Bad, because `.git/info/attributes` still applies (tested), it needs a newer git, and the user's own filters stop too.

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
- Change folder `openspec/changes/80-tui-see-what-a-session-changed/`, design.md D 1 to D 7 and the owner's answers to OD 1 to OD 11.
- Prototype `~/DEV/aphelion-poc/07-one-window/changes.go` and `editor.lua` (2026-12-25).
- git 2.53 documentation: `git-config` (`core.fsmonitor`, `diff.external`, `filter.<driver>.*`, `protocol.allow`, `--show-scope`), `gitattributes` (`diff`, `filter`, `textconv`), `git` (`GIT_OPTIONAL_LOCKS`, `GIT_NO_LAZY_FETCH`, `--attr-source`), checked 2026-12-28.
- ADR 0001, ADR 0023, ADR 0025, ADR 0029, ADR 0033.
