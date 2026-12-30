---
title: "The window's tmux passes extended keys on to the programs that ask for them, so that shift-enter reaches an agent"
status: proposed
date: 2026-12-28
deciders: product owner
consulted: Claude, propose and apply runs for issue #137, 2026-12-28
---

# 0059 The window's tmux passes extended keys on to the programs that ask for them, so that shift-enter reaches an agent

## Context and problem statement

In Claude Code `shift-enter` makes a new line and `ctrl-enter` sends the queued messages now; in opencode both make a new line; each in terminals that send them. In an agent inside aphelion's window they arrive as `enter`, and a half-written message is sent (issue #137). aphelion's tmux server causes it: `extended-keys` is `off` by default, so tmux neither asks the terminal for the long form of a key nor passes one on. The owner decided on 2026-12-28, in the key review (#112), that aphelion's tmux passes these keys on. The ways to do it differ in what they ask of terminals, what they do inside the user's own tmux, and what they do with old tmux versions.

The issue gives what the owner tried with tmux 3.6. The propose run for #137 tried on 2026-12-28 with tmux 3.2a and 3.6 inside a tmux 3.6 that stood in for the terminal; its results are in the table of design.md of the change `137-tui-shift-enter-in-an-agent-makes-a-new-line-instead-of-sending-the-message`. In short: both pass the two keys on to a program that asked, 3.2a as `ESC[13;2u` and 3.6 as `ESC[27;2;13~`; and 3.2a drops both keys for a program that did not ask, where 3.6 sends `enter`. The apply run tried every version from 3.2a to 3.6 with a terminal that sends keys as xterm does; see "What each tmux does".

### What each tmux does

Tried on 2026-12-28 by the apply run for #137. The window's tmux ran with `extended-keys on` and `terminal-features '*:extkeys'`, inside a tmux 3.6 that stood in for the terminal: it answered tmux's question for the device attributes, and each key reached the window's tmux as the bytes that xterm sends for it in the mode of `modifyOtherKeys` that the window's tmux had asked for (`send-keys -H`). The program in the pane asked for extended keys with `CSI > 4 ; 1 m`, or did not ask. Each cell is what that program read.

| tmux | Asks the terminal for | Pane asked | `shift-enter` | `ctrl-enter` | `enter` | `esc` | `ctrl-j` | `alt-enter` |
|---|---|---|---|---|---|---|---|---|
| 3.2a | mode 1 | yes | `ESC[13;2u` | `ESC[13;5u` | `\r` | `ESC` | `\n` | `ESC \r` |
| 3.2a | mode 1 | no | nothing | nothing | `\r` | `ESC` | `\n` | `ESC \r` |
| 3.3a | mode 1 | yes | `ESC[13;2u` | `ESC[13;5u` | `\r` | `ESC` | `\n` | `ESC \r` |
| 3.3a | mode 1 | no | nothing | nothing | `\r` | `ESC` | `\n` | `ESC \r` |
| 3.4 | mode 1 | yes | `ESC[13;2u` | `ESC[13;5u` | `\r` | `ESC` | `\n` | `ESC \r` |
| 3.4 | mode 1 | no | nothing | nothing | `\r` | `ESC` | `\n` | `ESC \r` |
| 3.5 | mode 2 | yes | `ESC[27;2;13~` | `ESC[27;5;13~` | `\r` | `ESC` | `\n` | `ESC \r` |
| 3.5 | mode 2 | no | `\r` | `\r` | `\r` | `ESC` | `\n` | `ESC \r` |
| 3.5a | mode 2 | yes | `ESC[27;2;13~` | `ESC[27;5;13~` | `\r` | `ESC` | `\n` | `ESC \r` |
| 3.5a | mode 2 | no | `\r` | `\r` | `\r` | `ESC` | `\n` | `ESC \r` |
| 3.6 | mode 2 | yes | `ESC[27;2;13~` | `ESC[27;5;13~` | `\r` | `ESC` | `\n` | `ESC \r` |
| 3.6 | mode 2 | no | `\r` | `\r` | `\r` | `ESC` | `\n` | `ESC \r` |

Without the two settings, every version asks the terminal for nothing, and a program reads all three of `shift-enter`, `ctrl-enter` and `enter` as `\r`, also one that asked. No version asked the terminal for the kitty keyboard protocol. So tmux 3.2a to 3.4 drop `shift-enter` and `ctrl-enter` for a program that did not ask, and 3.5 is the first that sends them as `enter` to it. But 3.5 sends `shift-backspace` and `alt-backspace`, when the terminal sends them in their long form, to every program as a character of its own, U+10E194: a program that asked read `ESC` and that character for `alt-backspace`. 3.5a and 3.6 do not (`CHANGES` "FROM 3.5 TO 3.5a", "Do not translate BSpace as Unicode with extended keys").

Real terminals, tried the same day with the window's tmux 3.5 and 3.6 and the two settings, on a virtual X display, keys typed with `xdotool`; the program in the pane asked for extended keys:

| Terminal | Without a setting | With the line of docs/tui.md |
|---|---|---|
| xterm 407 | `shift-enter` and `ctrl-enter` in their long form | no line needed |
| Kitty 0.45.0 | `\r` for both | the long form |
| Alacritty 0.16.1 | `\r` for both | the long form |
| rxvt-unicode 9.31 | `\r` for both | not tried |
| st 0.9.3 | `\r` for both | not tried |

None of them drew anything of tmux's request, `CSI > 4 ; 2 m` (a screenshot of each showed only tmux's status line), and `enter`, `esc`, `ctrl-j` and `alt-w` reached the program as before. In xterm, `alt-enter` is xterm's own key for full screen and reaches no program. Not tried, because none of them runs here: iTerm2, mintty, foot (it needs a Wayland compositor), WezTerm, Ghostty, Konsole, GNOME Terminal, Ptyxis and Windows Terminal.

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

Which terminals aphelion's tmux takes to have `extkeys` (decision 1):

- (a) Only those tmux knows by itself: mintty, iTerm2 and XTerm in 3.2a and 3.6, and foot in 3.6 (`tty-features.c`).
- (b) Every terminal: `terminal-features '*:extkeys'`.
- (c) Those tmux knows, and the user's own tmux, by a pattern on `TERM` such as `tmux*` and `screen*`.

What happens with a tmux that drops the two keys for a program that did not ask, as 3.2a does (decision 2):

- (a) Extended keys only from the first tmux version that handles them correctly, sending them as `enter` to such a program; the window decides it from the version that the check of `aphelion tui` already reads (ADR 0025). With an older tmux, `shift-enter` stays `enter` everywhere, as today.
- (b) Extended keys with every tmux; with such a tmux, `shift-enter` does nothing in the list.
- (c) That version as the oldest tmux aphelion accepts.

## Decision outcome

Chosen: option 1, `extended-keys on`, set with `set-option -s` among the window's settings, because the owner decided that the keys are passed on, and it is the only option that passes them to an agent without changing what programs that did not ask receive. `extended-keys-format`, which tmux 3.5 and later have, keeps its default, `xterm`. Option 2 sends long forms to every program. Option 3 is not wanted now: tmux 3.6 then no longer reads `esc` (owner, issue #137, tried). Option 4 is the fault.

**Decision 1: every terminal, (b), `terminal-features '*:extkeys'`** (owner, issue #137, 2026-12-28). It also covers the user's own tmux, which tmux's built-in list does not name (its entry `tmux` has no `extkeys`, in 3.2a and 3.6), and every terminal that has the mode and that tmux does not know. Its risk was a terminal that misreads tmux's request, `CSI > 4 ; 1 m` (`CSI > 4 ; 2 m` from 3.5 on); the owner's rule was to fall back to (c) if one of the common terminals did. None of those tried did (see "What each tmux does"), so (b) stands. (a) fails inside the user's tmux even when that tmux is set up as the documentation says. (c) is narrower than (b) and leaves out terminals that have the mode without tmux knowing.

**Decision 2: (a), extended keys only from tmux 3.5a on** (owner, issue #137, 2026-12-28: only from the first tmux version that sends the two keys as `enter` to a program that did not ask; with older ones everything stays as it is). That is 3.5, but its fault with backspace makes 3.5a the first that handles extended keys correctly. tmux 3.2a, 3.3a and 3.4 drop `shift-enter` and `ctrl-enter` for a program that did not ask. 3.5 sends them as `enter`, but turns `shift-backspace` and `alt-backspace` into a character of its own in every program, an agent included; 3.5a mended that (see "What each tmux does"). With tmux 3.2a to 3.5 the window keeps today's settings, so every key arrives as before, in an agent too, and `shift-enter` there is `enter`. The window decides it from the version of tmux that the check of `aphelion tui` reads (`extendedKeysTmux` in `internal/window/programs.go`). The oldest tmux aphelion accepts stays 3.2a. (b) would make `shift-enter` do nothing in the list with such a tmux, against the issue's second acceptance criterion. (c) would raise the oldest tmux for a fault, as 3.2a was raised over 3.2, where a working fallback exists.

**The list does not ask for the long form.** Bubble Tea asks every terminal for mode 2 of `modifyOtherKeys` and has no option against it. From tmux 3.5a on, the list would then get every key with `ctrl`, `alt` or `shift` in its long form: `shift-enter`, `ctrl-enter` and `ctrl-m` would no longer be `enter`, `ctrl-[`, `shift-esc` and `ctrl-esc` no longer `esc`, and `ctrl-shift-a` and `ctrl-shift-w` would do nothing in the folder question. So the list's output leaves that request out (`shortKeys` in `internal/tui/model.go`), and tmux gives the list each key as it gives it to any program that did not ask. The other way, to turn long forms back into the old keys in the list, would repeat tmux's own table there. Tried on 2026-12-28 with xterm 407, a US and a German keyboard, about 100 keys: with tmux 3.6 the list reads each as with tmux 3.4 without extended keys, except `ctrl-esc` and `ctrl-shift-backspace`, for which tmux sends such a program nothing, and `ctrl-minus`, which no longer types `-`.

### Consequences

- Good, because an agent tells `shift-enter` and `ctrl-enter` apart from `enter` in every terminal that sends them, with tmux 3.5a or newer.
- Good, because no version of tmux or Neovim is raised: `extended-keys` and `terminal-features` came with tmux 3.2 (`CHANGES` "FROM 3.1c TO 3.2"), and with tmux 3.2a to 3.5 the window uses neither.
- Neutral, because with tmux 3.2a to 3.5 an agent in the window still gets `shift-enter` as `enter`, as before this decision.
- Neutral, because from 3.5 on tmux sends a program the xterm form, `ESC[27;2;13~`, which Claude Code reads (tried 2026-12-28, see "Confirmation").
- Bad, because Neovim asks for extended keys itself (mode 2, Neovim 0.7.0 and 0.11.6 alike) and then gets keys in their long form. Tried on 2026-12-28 with tmux 3.6, a terminal like xterm and a configuration of a few lines in normal mode: a mapping of `<Tab>` alone or of `<C-i>` alone runs on both keys in Neovim 0.11.6, with or without extended keys. With both mapped, `ctrl-i` ran the mapping of `<Tab>` before and runs that of `<C-i>` now. Neovim 0.7.0 tells the two keys apart only in their long form: a mapping of `<Tab>` ran on `ctrl-i` before and no longer does, and a mapping of `<C-i>` ran on neither key before and runs on `ctrl-i` now. In both versions `ctrl-/` arrived as `<C-_>` before and arrives as `<C-/>` now, and without a mapping of `<C-/>` it starts a search; a mapping of `<C-_>` no longer runs on `ctrl-_` either (tried with xterm 407 and tmux 3.5a and 3.6). This is what Neovim does without tmux in a terminal that sends the long form.
- Bad, because Kitty and Alacritty do not answer tmux's way of asking, and their users add a line to their terminal's settings; GNOME Terminal and Ptyxis cannot send the keys at all (issue #137).
- Bad, because inside the user's tmux the keys arrive only when that tmux has the same two settings; aphelion does not change it. Tried on 2026-12-28 with the user's tmux 3.2a, 3.4, 3.5 and 3.6, each with the two settings, around the window's tmux 3.4, 3.5, 3.5a and 3.6: with the window's tmux 3.5a or 3.6 a program that asked got both keys in their long form from each of them. With the window's tmux 3.4 or 3.5, the user's tmux 3.2a and 3.4 dropped `ctrl-enter`, because the window's tmux had not asked for it, and 3.5 and 3.6 sent `enter`; the documentation says so.

### Confirmation

- The window's tests send `shift-enter` and `ctrl-enter` in their long form to a stand-in agent that asked, and every key of `internal/window/keys.go`, `esc` and `enter` in the list, in Neovim and in an agent, from a terminal that sends keys as xterm does, with tmux 3.2a, 3.4, 3.5, 3.5a and 3.6 and with Neovim 0.7.0 and 0.11.6 (`cmd/aphelion/extended_keys_test.go`, tried 2026-12-28). They also press the keys that delete, move and type in the folder question.
- Tried with a real Claude Code by the owner's session on 2026-12-28 (Claude Code 2.1.358, head 30f6ce5; definition of done of #137). aphelion's window ran inside a stand-in for the user's own tmux 3.6; the message was `… alpha`, the key, `beta`.

  | aphelion's tmux | The user's tmux has the two lines | `shift-enter` | `ctrl-enter` |
  |---|---|---|---|
  | 3.6 | yes | a new line; both lines arrived as one message | sends the message |
  | 3.6 | no | sends the message, as before | sends the message, as before |
  | 3.2a | yes | sends the message, as before | sends the message, as before |
  | none (Claude Code directly in tmux 3.6) | yes | a new line | sends the message, in both forms of the key |

  So the window does what Claude Code does without aphelion.
- Review of each change to the window's tmux settings: the table in `docs/tmux-and-neovim.md` has a row for each tmux feature used.

## More information

- Issue #137; issue #112, the owner's comment of 2026-12-28 with the key review's decisions.
- tmux `CHANGES` of 3.6: "FROM 3.1c TO 3.2" (extended keys, `terminal-features`), "FROM 3.2 TO 3.2a" (`always`), "FROM 3.4 TO 3.5" (the rework of extended keys and `extended-keys-format`), "FROM 3.5 TO 3.5a" (fixes); `tty-features.c` and `options-table.c` of 3.2a and 3.6. Read 2026-12-28.
- ADR 0001, 0022, 0023, 0025, 0044 and 0046.
