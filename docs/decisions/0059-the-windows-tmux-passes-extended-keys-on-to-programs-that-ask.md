---
title: "The window's tmux passes extended keys on to the programs that ask for them, so that shift-enter reaches an agent"
status: proposed
date: 2026-12-28
deciders: product owner
consulted: Claude, propose run for issue #137, 2026-12-28
---

# 0059 The window's tmux passes extended keys on to the programs that ask for them, so that shift-enter reaches an agent

## Context and problem statement

In Claude Code and opencode, `shift-enter` and `ctrl-enter` make a new line, in terminals that send them. In an agent inside aphelion's window they arrive as `enter`, and a half-written message is sent (issue #137). aphelion's tmux server causes it: `extended-keys` is `off` by default, so tmux neither asks the terminal for the long form of a key nor passes one on. The owner decided on 2026-12-28, in the key review (#112), that aphelion's tmux passes these keys on. The ways to do it differ in what they ask of terminals, what they do inside the user's own tmux, and what they do with old tmux versions.

The issue gives what the owner tried with tmux 3.6. The propose run for #137 tried on 2026-12-28 with tmux 3.2a and 3.6 inside a tmux 3.6 that stood in for the terminal; its results are in the table of design.md of the change `137-tui-shift-enter-in-an-agent-makes-a-new-line-instead-of-sending-the-message`. In short: both pass the two keys on to a program that asked, 3.2a as `ESC[13;2u` and 3.6 as `ESC[27;2;13~`; and 3.2a drops both keys for a program that did not ask, where 3.6 sends `enter`.

## Decision drivers

- An agent gets `shift-enter` and `ctrl-enter` when the terminal sends them (owner, #112, 2026-12-28).
- Nothing else changes: `esc`, `enter`, `ctrl-j`, `alt-enter`, every key of aphelion's and the keys of Neovim arrive as before, with the oldest and the newest tmux aphelion accepts (issue #137).
- aphelion changes no setting of the user's (ADR 0046); the documentation says what to add.
- No number or version that someone picks (ADR 0001); the oldest tmux comes from the features used (ADR 0025).

## Considered options

How tmux passes the keys on:

1. `extended-keys on`: tmux asks a terminal that has the feature `extkeys` for the long form, and passes it on to a program that asked for it.
2. `extended-keys always`: also to programs that did not ask (`CHANGES` "FROM 3.2 TO 3.2a").
3. The kitty keyboard protocol in addition.
4. Leave it off.

Which terminals aphelion's tmux takes to have `extkeys` (open decision 1):

- (a) Only those tmux knows by itself: mintty, iTerm2 and XTerm in 3.2a and 3.6, and foot in 3.6 (`tty-features.c`).
- (b) Every terminal: `terminal-features '*:extkeys'`.
- (c) Those tmux knows, and the user's own tmux, by a pattern on `TERM` such as `tmux*` and `screen*`.

What happens with a tmux that drops the two keys for a program that did not ask, as 3.2a does (open decision 2):

- (a) Extended keys only from the first tmux version that sends them as `enter` to such a program; the window decides it from the version that the check of `aphelion tui` already reads (ADR 0025). With an older tmux, `shift-enter` stays `enter` everywhere, as today.
- (b) Extended keys with every tmux; with such a tmux, `shift-enter` does nothing in the list.
- (c) That version as the oldest tmux aphelion accepts.

## Decision outcome

Chosen: option 1, `extended-keys on`, set with `set-option -s` among the window's settings, because the owner decided that the keys are passed on, and it is the only option that passes them to an agent without changing what the list and other programs that did not ask receive. `extended-keys-format`, which tmux 3.5 and later have, keeps its default, `xterm`. Option 2 sends long forms to the list. Option 3 is not wanted now: tmux 3.6 then no longer reads `esc` (owner, issue #137, tried). Option 4 is the fault.

**Open decision 1: which terminals aphelion's tmux takes to have `extkeys`.** Recommendation: (b), because it also covers the user's own tmux, which tmux's built-in list does not name (its entry `tmux` has no `extkeys`, in 3.2a and 3.6), and every terminal that has the mode and that tmux does not know. Its risk: tmux sends every terminal `CSI > 4 ; 1 m` (mode 2 from 3.5 on), which a terminal without the mode is expected to ignore; not tried. (a) fails inside the user's tmux even when that tmux is set up as the documentation says. (c) is narrower than (b) and leaves out terminals that have the mode without tmux knowing.

**Open decision 2: a tmux that drops the two keys for a program that did not ask.** Recommendation: (a), because it keeps both acceptance criteria of #137 with the oldest tmux and turns away no user. Which versions drop the keys is found out by the implementation, with 3.3a, 3.4 and 3.5 (task 1.2 of the change). (b) makes `shift-enter` do nothing in the list with such a tmux, against the issue's second acceptance criterion. (c) raises the oldest tmux for a fault, as 3.2a was raised over 3.2, but here a working fallback exists.

### Consequences

- Good, because an agent tells `shift-enter` and `ctrl-enter` apart from `enter` in every terminal that sends them.
- Good, because no version of tmux or Neovim is raised by the settings themselves: `extended-keys` and `terminal-features` came with tmux 3.2 (`CHANGES` "FROM 3.1c TO 3.2").
- Neutral, because an agent gets one form of the key with tmux 3.2 to 3.4 (CSI u, "only the latter is output", `CHANGES` "FROM 3.1c TO 3.2") and another from 3.5 on (xterm's `CSI 27 ~`), and must read both.
- Bad, because Neovim asks for extended keys itself and then gets keys in their long form, which can change what a user's mapping of keys such as `ctrl-i` and `tab` does; the implementation tries it.
- Bad, because Kitty and Alacritty do not answer tmux's way of asking, and their users add a line to their terminal's settings; GNOME Terminal and Ptyxis cannot send the keys at all (issue #137).
- Bad, because inside the user's tmux the keys arrive only when that tmux has the same two settings; aphelion does not change it.

### Confirmation

- The window's tests send `shift-enter` and `ctrl-enter` in their long form to a stand-in agent that asked, and every key of `internal/window/keys.go`, `esc` and `enter` in the list, in Neovim and in an agent, with tmux 3.2a and 3.6 (tasks of the change).
- Before the merge, the owner's session tries it with a real Claude Code (definition of done of #137).
- Review of each change to the window's tmux settings: the table in `docs/tmux-and-neovim.md` has a row for each tmux feature used.

## More information

- Issue #137; issue #112, the owner's comment of 2026-12-28 with the key review's decisions.
- tmux `CHANGES` of 3.6: "FROM 3.1c TO 3.2" (extended keys, `terminal-features`), "FROM 3.2 TO 3.2a" (`always`), "FROM 3.4 TO 3.5" (the rework of extended keys and `extended-keys-format`), "FROM 3.5 TO 3.5a" (fixes); `tty-features.c` and `options-table.c` of 3.2a and 3.6. Read 2026-12-28.
- ADR 0001, 0022, 0023, 0025, 0044 and 0046.
