---
title: "One keyboard map, kept in step with the keys by a test and shown on GitHub Pages"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, session of 2026-12-26
---

# 0043 One keyboard map, kept in step with the keys by a test and shown on GitHub Pages

## Context and problem statement

aphelion is driven by the keyboard, and it must not take keys away from the programs in and around it (ADR 0044). An interactive map shows every key, what it does, and what other programs do with it. The owner asked on 2026-12-26 that it is updated whenever an agent adds, changes or removes a key, and how that can be enforced.

How does the map stay right, and where is it shown?

## Decision drivers

- Nobody has to remember to update it.
- One source, no copies that fall behind.
- Any agent or person can change it with a normal pull request.

## Considered options

Keeping it right:

1. A rule in the instructions for agents.
2. The reviewer bot looks for it.
3. A test compares the map with the key table and fails when they differ.

Showing it:

1. GitHub Pages, published from this repository on a merge that changes it.
2. An artifact in the owner's Claude account.
3. Only the file in the repository.

## Decision outcome

Chosen by the owner: the test, the reviewer bot for keys that are only planned, and GitHub Pages.

- The page is `docs/keyboard-map/index.html`, one file that also opens from disk. `make keymap` writes aphelion's keys into it from `internal/window/keys.go`; everything else in it is written by hand.
- A test fails when a key differs, and when a key that aphelion takes says nothing about Claude Code, opencode, Neovim, bash or zsh.
- Planned keys are not in the code, so no test can see them. Rule 13 of `CLAUDE.md` covers them, and the reviewer bot checks it.
- The workflow `pages.yml` publishes that folder and nothing else.
- The page says that it is a working tool, search engines are asked not to list it, and the README does not link to it until there is a simpler page for people who are new to aphelion (#114).

### Consequences

- Good, because a pull request with a wrong map cannot be merged.
- Good, because the published page is always the one on main.
- Bad, because a new key needs research into other programs before it can be merged. That is wanted.
- Bad, because the page is public. It holds nothing about a person or a machine, and a test checks for paths, email addresses and host names.

### Confirmation

- The tests in `internal/keymap`.
- The page after a merge that changes it.

## Pros and cons of the options

- A rule alone: good, because it costs nothing; bad, because it can be forgotten.
- The bot alone: good, because it also sees plans; bad, because it can miss a change.
- The test: good, because it cannot be forgotten; bad, because it sees only keys in the code.
- An artifact: good, because it is private; bad, because it is a copy that only one account can update.
- Only the file: good, because nothing is published; bad, because one has to have the repository to see it.

## More information

- Issues #112, #114 and #115. ADR 0001, 0022, 0044.
