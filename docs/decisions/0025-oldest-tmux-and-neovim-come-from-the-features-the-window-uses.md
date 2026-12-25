---
title: "The oldest tmux and Neovim that aphelion accepts come from the features the window uses"
status: proposed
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

Chosen option: 1, because the versions then follow from the code and nobody picks them.

The table below lists the features the window of #79 uses (design.md of the change, D1 to D5). The implementation of #79 fills in each version with its source and keeps the table in one place in the code, which the check of `aphelion tui` reads and `docs/tui.md` quotes. A later ticket that uses a new feature adds a row.

| Program | Feature the window uses | First version | Source |
|---|---|---|---|
| tmux | `-S` socket path, `-f` configuration file | Open decision: filled from the changelog during #79 | upstream `CHANGES` |
| tmux | `prefix None` and `unbind -a -T root` (no prefix, no default keys) | Open decision | upstream `CHANGES` |
| tmux | `pane-border-status` and `pane-border-format` (the code's title) | Open decision | upstream `CHANGES` |
| tmux | `status-format` (the key line) | Open decision | upstream `CHANGES` |
| tmux | pane options with `set-option -p` (the kind of each pane) | Open decision | upstream `CHANGES` |
| tmux | `if-shell -F` with format comparisons (keys that depend on the pane) | Open decision | upstream `CHANGES` |
| tmux | `swap-pane`, `break-pane`, `resize-pane -Z` | Open decision | upstream `CHANGES` |
| tmux | `set-clipboard on` | Open decision | upstream `CHANGES` |
| Neovim | `--listen` and `--server` with `--remote-expr` | Open decision | Neovim `news` and `:help` |
| Neovim | `vim.keymap.set` | Open decision | Neovim `news` and `:help` |
| Neovim | `vim.schedule` and `vim.api` calls of the Lua | Open decision | Neovim `news` and `:help` |

When the implementation uses a feature that is not in the table, or does not use one that is, the table changes with it.

### Consequences

- Good, because no one picks a version, and the check and the documentation read the same table.
- Good, because a user with an old tmux or Neovim hears which version is needed before anything starts.
- Bad, because the table must be kept in step with the features the code uses; review of each change to the window checks it.
- Bad, because a version may introduce a feature with a bug that a later version fixed; such a case adds a row that names the fix.

### Confirmation

- A test runs the check of `aphelion tui` with a fake `tmux` and a fake `nvim` that report the version just below each minimum and the minimum itself.
- Review of each change to the window: a new tmux or Neovim feature has a row.
- The CI job runs the window's tests with the versions it installs; the owner decides later whether CI also runs the minimum versions.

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
- Change folder `openspec/changes/79-tui-one-window-with-the-sessions-and-your-code-in-neovim/design.md`, OD 3.
- tmux `CHANGES`: https://github.com/tmux/tmux/blob/master/CHANGES. Neovim news: https://neovim.io/doc/user/news.html (to be checked during #79).
- `tmux -V` reports `tmux 3.6` and `nvim --version` reports `NVIM v0.11.6` on megatron (checked 2026-12-25).
