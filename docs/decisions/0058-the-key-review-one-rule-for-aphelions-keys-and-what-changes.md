---
title: "The key review: alt with a letter is aphelion's everywhere, every other key belongs to its area, and what changes"
status: proposed
date: 2026-12-28
deciders: product owner
consulted: Claude, owner's session of 2026-12-28 (key review, #112) and propose run for issue #138
---

# 0058 The key review: alt with a letter is aphelion's everywhere, every other key belongs to its area, and what changes

> Amended by ADR 0061 (2026-12-28, issue #81): with several sessions on screen, `ctrl-l` in Neovim's rightmost split goes to the session on its right, and is Neovim's own only in the rightmost one.

## Context and problem statement

aphelion is driven by the keyboard and runs inside programs that have keys of their own: Claude Code, opencode, Neovim, tmux, shells, terminals and desktops. Every key aphelion takes is taken from one of them (ADR 0022: "aphelion claims as few keys as it can"). ADR 0044 asked for a review of all keys together, with what each takes away, once the window was built (#112). The owner's session made it on 2026-12-28: every key of aphelion compared with what it does in those programs and in well-known configurations of Neovim, read from their documentation or tried (comment on #112, 2026-12-28; the interactive keyboard map, `docs/keyboard-map/index.html`, holds the facts with their sources). Most keys are fine as they are.

Which rule do aphelion's keys follow, which keys change, and how does the key help teach them?

## Decision drivers

- One rule that can be said in a sentence (ADR 0044).
- What an agent or Neovim does with a key is not taken away without the owner's agreement (ADR 0044; #112, "Until then").
- The key help and the key line show only keys that work (draft ADR 0054); the help shows every key whole at 80x24 (the size of ADR 0020).
- Moving around is fluid: list to code, code to agent, to the next waiting agent, back (#112, "How it feels").

## Considered options

The rule:

1. **`alt` with a letter is aphelion's and works everywhere; every other key belongs to the area you are in**, with one exception: `ctrl-h` and `ctrl-l` in Neovim's normal mode stay, because well-known Neovim configurations use them for the same thing.
2. ADR 0044's rule only in an agent, and no rule for the rest.

What each result changes is listed in the outcome; for each the option of keeping today's key was considered and turned down by the owner where the outcome says so.

## Decision outcome

Chosen option: 1, because the owner decided it (comment on #112, 2026-12-28).

| | Decided | Where |
|---|---|---|
| `shift-enter` in an agent | aphelion's tmux passes it on, from 3.5a on (ADR 0059) | #137 |
| Back after `alt-n` | `alt-z` goes back to the session and area before it; it also brings back what `alt-x` hid | #81 |
| Key help | the look of the picture the owner chose for the new look (`moonfly/07-key-help.png` of #125), grouped by where a key works, over the whole window; `esc`, `q` and `?` close it | #138 |
| `ctrl-l` in Neovim | goes right if there is a split, or a session (ADR 0061); otherwise Neovim's own use of it | #138 |
| `alt-g` in full screen | keeps the full screen | #138 |
| Planned list keys | `]w` and `[w` are dropped; asking a session gets `m`, because `a` starts an agent; `gg`, `G`, `/`, `ctrl-v`, `d` and `o` stay as planned | #62, #60, #80, #81 |

- No new key uses `alt` with `h`, `j`, `k` or `l`: they are common in people's own tmux setups, which take them first when aphelion runs inside them.
- The `alt` key on a Mac belongs to #92.
- The key line shows as many keys as fit, the most important first (owner's comment on #138, 2026-12-28). There is one fixed order; when the window is too narrow, whole items leave the line, the least important first, and no word is cut. The `alt` keys that do something there and `?` always stay. The list's own keys leave in this order: `ctrl-l code`, `ctrl-v beside`, `/ find`, `q quit`, `m ask`; `enter`, `a` and `d` stay longest. The line in the code gets shorter words so that it fits 80 columns with every planned key: `ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide z back`. A key that does nothing where the user is stays out (draft ADR 0054). This replaces "one short text for every width" of 2026-12-26. How it fits ADR 0022's "always visible on screen" is in ADR 0060. #80 built it.
- Not checked: a real Mac, KDE and i3, and people who did not build aphelion.

### How #138 builds its three (design.md of change 138)

- **The help over the whole window:** the list zooms its own pane while the help is shown and puts it back as it was when the help closes; whatever else ends the zoom closes the help (D 1). Rejected: a tmux popup, a tmux window of its own, a wider list pane.
- **The help's first line is the rule**, and its groups are `Everywhere` (the `alt` keys), `In the list` and `In your code (normal mode)`, with the picture's short texts where the picture has the key. What a session does, the states with their icons, stands beside the keys where both fit unwrapped, else below; short of rows the empty rows go first, then the states, whole, then the rule, and never a key (D 4; owner's comment on #138, 2026-12-28, because #80, #81, #60 and #62 add keys and a key matters more than the sentence). Rejected: the groups without the rule; states cut one by one.
- **The help takes the list's keys, like a question:** `esc`, `q` and `?` close it, `ctrl-l` closes it and moves, `ctrl+c` quits, the other list keys do nothing, and the key line reads `esc q ? close` (D 2, D 3). Rejected: every list key but `q` working as before, which would act behind the help and end its full screen.
- **`ctrl-l` in Neovim's rightmost split**, with no session on its right (ADR 0061), runs the normal-mode mapping that aphelion's replaced, the user's own or Neovim's default, which redraws and clears the search highlighting; without one, Neovim's own `ctrl-l`. Neovim runs it itself: aphelion puts it back in its place for that one key (D 5). Rejected: aphelion evaluating the mapping and typing its keys, which went wrong for some kinds of mapping (review of #140); mapping the key only while a split is on the right.
- **`alt-g` between the code and the agent** runs `select-pane -Z`, which moves the full screen to the other pane (tmux 3.1 and later). From the list it still ends the full screen, as `alt-w`, `alt-n` and `ctrl-h` to the list do (D 6).

### What this changes in other decisions

- ADR 0022 (accepted): `]w` and `[w` are no longer planned; `ctrl-l` after Neovim's last split on the right gives the key back to Neovim. Everything else about keys stays, also that users can change every key.
- ADR 0044 (accepted): its rule for an agent becomes the rule for the whole window. Of "`ctrl-h` and `ctrl-l` stay as they are", `ctrl-l` changes as said for ADR 0022. Nothing else it decided changes.
- Draft ADR 0024: the key help is no longer drawn in the list's pane beside the code, and `q` in it no longer quits.
- Draft ADR 0037: `alt-g` keeps the full screen between the code and the agent, and the key lines of OD 9 are replaced.
- Draft ADR 0054: while the key help is shown, the key line names only its keys, as for a question. The one text for every width is replaced, and with it the code's words and the table of lines.

### Consequences

- Good, because one sentence says whose a key is, and the help says it and is grouped by it.
- Good, because Neovim gets its `ctrl-l` back wherever aphelion does not need it, and a user's own mapping of it works there.
- Good, because the code and the agent can be read large one after the other without pressing `alt-s` each time.
- Good, because the help is whole at 80x24 also with code and an agent open.
- Bad, because `q` does two things now: in the help it closes, in the list it quits.
- Bad, because at 80x24 the help has no room for the states; the list's rows still show them with their icons and words.
- Bad, because the exception for `ctrl-h` and `ctrl-l` in Neovim is still an exception to the rule.

### Confirmation

- The tests of the tui requirements of change 138 ("The key help lists every active key", "The key help starts with the rule of its groups", "The key help explains what a session does", "The key help tells headings, keys and texts apart", "The key help fills the window", "Closing the key help brings back the window as it was", "The key help takes the list's keys", "The window's own keys still work from the key help", "The states stand beside the keys where there is room", "The key help leaves out empty rows first, then the states, then the rule", "A key help cut by the height ends with a sign", "ctrl-h and ctrl-l in Neovim go through its splits first", "ctrl-l in Neovim's rightmost split works as without aphelion") and of the agents requirement "alt-g between the code and the agent keeps the full screen", with tmux 3.2a and the newest tmux the tests use.
- A test fails when a key of `internal/window/keys.go` has no group or text in the help.
- The keyboard map shows the changed keys, through `make keymap` and in its hand-written rows (CLAUDE.md, rule 13).

## Pros and cons of the options

### 1. alt is aphelion's everywhere, the rest belongs to its area (chosen)

- Good, because it can be said in a sentence and holds in every area.
- Good, because it matches what aphelion already does: every key of an agent is the agent's except aphelion's `alt` keys (ADR 0044).
- Bad, because `alt` keys are taken from shells inside Neovim's terminal (zsh has a default on all six, bash on `alt-g`, `alt-n` and `alt-x`; #112, comment of 2026-12-26).

### 2. ADR 0044's rule only in an agent

- Good, because it changes nothing.
- Bad, because the list and Neovim follow no rule that the help could teach.

## More information

- Issue #112, the owner's comments of 2026-12-26, 2026-12-27 and 2026-12-28; issue #138.
- The keyboard map, `docs/keyboard-map/index.html`, and its sources.
- Neovim's default mapping of `<C-L>`: `:help default-mappings` (Neovim 0.6 and later).
- tmux: `select-pane -Z` and `resize-pane -Z`, `CHANGES` and `cmd-select-pane.c` as cited in `docs/tmux-and-neovim.md`, which gets a row for each feature the build of #138 newly uses (ADR 0025).
- ADRs 0001, 0020, 0022, 0024, 0025, 0037, 0043, 0044, 0053, 0054, 0060 and 0061.
