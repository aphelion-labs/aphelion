---
title: "The oldest tmux and Neovim that aphelion accepts come from the features the window uses"
status: accepted
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #79, 2026-12-25
---

# 0025 The oldest tmux and Neovim that aphelion accepts come from the features the window uses

## Context and problem statement

ADR 0022 makes tmux and Neovim required for aphelion's window and leaves open "the oldest versions of tmux and Neovim that work, taken from the features the window uses". Issue #79 asks `aphelion tui` to say what is missing and not start without them. A version that is too old is as good as missing, so the check needs the oldest versions that work, and they must not be numbers someone picks (ADR 0001).

## Decision drivers

- No number that someone picks (ADR 0001).
- A user whose versions work is not turned away; one whose versions do not work hears why before anything starts.
- The versions in the code and in the documentation cannot drift apart.

## Considered options

1. The newest feature the window uses: for each tmux and Neovim feature that aphelion uses, the version that introduced it, from the upstream changelogs; the oldest version aphelion accepts is the highest of them.
2. The versions in the oldest Ubuntu LTS and Debian stable releases that are still supported.
3. Only the versions the developers test with, today tmux 3.6 and Neovim 0.11.6 on megatron.

## Decision outcome

Chosen option: 1, because the versions then follow from the code and nobody picks them. The owner chose it on 2026-12-25 (issue #79, OD 3 of the change's design.md).

**The oldest versions `aphelion tui` accepts are tmux 3.2a and Neovim 0.7.0.** Two features decided on tmux 3.2, and others need it too: it is the first tmux that draws `##` as one `#`, which the window relies on to show a session's name as text and never as a style, and the first in which `window-layout-changed` is a hook of one window, which sets the list's width once full screen ends. The letter comes from a fault: 3.2 often draws the list wrongly, so that the quit question cannot be read, and 3.2a does not: two tests of that question failed for it in 41 of 64 runs with 3.2 and in none of 64 with Ubuntu's 3.2a (owner decision, 2026-12-26). The check compares the letter too: 3.2 is refused, and 3.2a, 3.3 and `next-3.7` are accepted. Neovim 0.7.0 is set by three: `vim.keymap.set`, Lua autocommands with `vim.api.nvim_create_autocmd`, and `--server` with `--remote-expr`.

**The table is in [docs/tmux-and-neovim.md](../tmux-and-neovim.md)**: every feature, its first version and the source for it, and what tests with several versions showed. The owner agreed on 2026-12-28 to move it there from this record, so that it can change freely. When the implementation uses a feature that is not in the table, or does not use one that is, the table changes with it, and so may the oldest versions; a new oldest version is a record that amends this one. The code keeps the two versions in one place, which the check of `aphelion tui` reads and `docs/tui.md` quotes.

### Consequences

- Good, because no one picks a version, and the check and the documentation read the same table.
- Good, because a user with an old tmux or Neovim hears which version is needed before anything starts.
- Bad, because the table must be kept in step with the features the code uses; review of each change to the window checks it.
- Bad, because a version may introduce a feature with a bug that a later version fixed; such a case adds a row that names the fix.

### Confirmation

- A test runs the check of `aphelion tui` with a fake `tmux` and a fake `nvim` that report the version just below each minimum and the minimum itself.
- Review of each change to the window: a new tmux or Neovim feature has a row in `docs/tmux-and-neovim.md`.
- The CI job runs the window's tests with the versions it installs, on 2026-12-26 tmux 3.4 and Neovim 0.9.5; the owner decides later whether CI also runs the minimum versions.

## Pros and cons of the options

### The newest feature used

- Good, because the numbers follow from the code.
- Bad, because a changelog can be wrong or vague about when a feature arrived.

### Oldest supported distribution releases

- Good, because most users install tmux and Neovim from their distribution.
- Bad, because such a release may lack a feature the window needs, and the choice of distributions is itself a pick.

### Only tested versions

- Good, because they are known to work.
- Bad, because users with older versions that would work are turned away, and the minimum moves whenever a developer upgrades.

## More information

- ADR 0022, "Open decisions"; ADR 0001.
- Issue #79, "Open decisions".
- Change folder `openspec/changes/archive/2026-12-26-79-tui-one-window-with-the-sessions-and-your-code-in-neovim/design.md`, OD 3.
- `tmux -V` reports `tmux 3.6` and `nvim --version` reports `NVIM v0.11.6` on megatron (checked 2026-12-25).
