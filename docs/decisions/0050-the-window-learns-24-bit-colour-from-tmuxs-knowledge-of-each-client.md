---
title: "The window learns 24-bit colour from tmux's knowledge of each terminal attached"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, fix run for issue #123, 2026-12-26
---

# 0050 The window learns 24-bit colour from tmux's knowledge of each terminal attached

## Context and problem statement

The grey for quiet text (requirement "Grey is for what is quiet", draft ADR 0020) is drawn only with true colour; with 16 or 256 colours quiet text falls back to the normal text colour (requirement "Quiet text falls back to the normal text colour"). The list learns the colour profile from Bubble Tea, which detects it from the list's own environment with `colorprofile`.

In aphelion's window the list runs in a pane of aphelion's own tmux server (draft ADR 0023). There `TERM` is `tmux-256color` or `screen`, and aphelion removes `TMUX` on purpose (`internal/notmux`). `colorprofile` ignores `COLORTERM` for a `TERM` that starts with `tmux` or `screen` and answers "256 colours" (`env.go` of colorprofile v0.4.3). So in the window the grey never appeared, not even in a terminal with 24-bit colour, and tmux drew the key line, the titles and the lines between the panes without the grey too, because the list hands tmux its grey (issue #123). It has been so since the window exists (#88).

The list's environment cannot tell: it is the environment of the first `aphelion tui`, and it does not change when the window is closed and opened again from another terminal (requirement "Closing the terminal closes nothing"). The issue asks that what the terminal can do is found out from the terminal in which `aphelion tui` was started, for example from tmux's knowledge of the client, not from a list of names, and that it is right again when the window is opened in another terminal.

## Decision drivers

- What the terminal can do comes from the terminal and from what tmux knows of it, not from a list of terminal names (issue #123).
- It follows the terminals attached now, also after the window was opened again from another one.
- No other change of the look: a terminal without 24-bit colour shows the window as before, and `NO_COLOR` is respected.
- It works with the oldest tmux aphelion accepts, 3.2a (ADR 0025).

## Considered options

1. A list of terminal names, or of `TERM_PROGRAM` values, that have 24-bit colour.
2. Bubble Tea's renderer fixed at true colour in the window, leaving the conversion to tmux.
3. `COLORTERM` of the list's own environment, read again by the list in the window.
4. tmux's knowledge of each client: the feature `RGB` in `#{client_termfeatures}`, which `aphelion tui` makes sure tmux has when its terminal says so in `COLORTERM`.

## Decision outcome

Chosen option: 4.

- `aphelion tui` gives its tmux client the flag `-T RGB` when its own `COLORTERM` is `truecolor` or `24bit`, in any case, both when it starts the window and when it attaches. That is the terminal's own declaration, which tmux 3.6 reads by itself (`tty-term.c`, "Check for COLORTERM"; `CHANGES` "FROM 3.5a TO 3.6", "Set and check COLORTERM as a hint for RGB colour") and which `colorprofile` trusts outside tmux. tmux 3.2a to 3.5a do not read `COLORTERM`, and the terminfo entries of most terminals lack `RGB` and `Tc`, so without the flag they would not know. tmux adds `RGB` also from the `terminal-features` option and from the answers of terminals it recognises (DA2 and XTVERSION, `tty_default_features` in `tty-features.c`).
- The list asks `list-clients -t aphelion -F '#{client_termfeatures}'` when it starts and again each time a terminal attaches or leaves. It draws in true colour only when at least one terminal is attached and every one of them has `RGB`, because it draws one picture for all of them, and tmux gives a terminal without `RGB` the nearest of 256 colours instead, which the spec does not allow for the grey. Otherwise it keeps the profile Bubble Tea detected from its environment, and it never adds colour where that profile has none (`NO_COLOR`, no terminal).
- The hooks `client-attached` and `client-detached` signal a `wait-for` channel, `aphelion-clients`, on which the list waits, as it waits for `pane-exited`. tmux keeps a signal that nobody waits for yet (`cmd-wait-for.c`), and it takes a terminal that left off the list of clients before `client-detached` runs (`server_client_lost` in `server-client.c`, 3.2a and 3.6). A window started with `new-session` runs no `client-attached`; the list's first question covers it.
- The list hands the profile to Bubble Tea as a `tea.ColorProfileMsg`, so that the renderer draws with it too; otherwise the renderer turns the grey into one of 256 colours. A profile message that differs from the one the window asked for, such as Bubble Tea's own first one arriving late, is answered with the one asked for again, so the order of the messages does not matter. When the profile changes in the window the list redraws the whole screen once, because the renderer redraws only the cells that change, and the others would keep the colours of the profile before.
- When a terminal attaches or leaves, the list forgets the terminal's colours and asks for them again, so that the grey is made from the colours of the terminal attached now.

**Why not the other options.** A list of names (1) is what the issue rules out; it also misses every terminal not on it and cannot follow a new one. A renderer fixed at true colour (2) changes the look in terminals without 24-bit colour: tmux's conversion to 256 colours (`colour_find_rgb` in `colour.c`) does not pick the same colours as Bubble Tea's (`Convert256` in charmbracelet/x/ansi), and the grey would appear in place of the fallback the spec asks for. The list's own `COLORTERM` (3) is that of the first `aphelion tui` and stays the same when the window is opened again from another terminal; and tmux 3.6 sets `COLORTERM=truecolor` in every pane (`environ_for_session` in `environ.c`), whatever the terminal.

### Consequences

- Good, because the grey appears in a terminal with 24-bit colour, in the list and in tmux's key line, titles and lines, and the window falls back as before in one without it.
- Good, because the answer follows the terminals attached now, without a timer.
- Good, because it works the same from tmux 3.2a to 3.6; nothing raises the oldest version (ADR 0025).
- Bad, because a terminal that does not say so in `COLORTERM`, and that tmux recognises only from its answers to DA2 or XTVERSION, may get `RGB` only after the list has asked, because tmux runs no hook when it learns a feature later (`tty_update_features` in `tty.c`). Such a terminal shows the fallback until the window is opened again in it.
- Bad, because tmux answers the list's question for the terminal's colours only once the terminal has answered tmux, which it asks when the terminal attaches (`tty_send_requests` in `tty.c`). If the list asks first, tmux does not answer, and quiet text keeps its fallback until the next attach. It did not happen in the tests (below).
- Bad, because in a terminal with 24-bit colour the teal of the window is now drawn in 24 bits, as outside the window, where it was the nearest of 256 colours before.
- **Open decision:** tmux 3.2a to 3.3a do not give a pane the colours of the terminal that shows it (`input_osc_colour_reply` in `input.c` of 3.2a answers nothing for the default colours; `CHANGES` "FROM 3.3a TO 3.4": "Query the client terminal for foreground and background colours and if OSC 10 or 11 is received but no colour has been set inside tmux, return the colour from the first attached client"). There the list never learns them, and quiet text keeps its fallback in every terminal. Whether aphelion should ask the terminal itself is for the owner.

### Confirmation

- A test with the real tmux attaches terminals of the test's own, which answer none of tmux's questions, with and without `COLORTERM`, and checks what `TrueColour` says after each attach and each departure (`internal/window/colour_test.go`).
- A test runs `aphelion tui` in stand-in terminals with the colours of Nord, which hide from tmux what they are, and checks the grey in the list and in the key line with `COLORTERM=truecolor`, the fallback without it, and both after the window was closed and opened again from a terminal of the other kind (`cmd/aphelion/colour_test.go`). With tmux before 3.4 it expects the fallback in both kinds, and the teal in 24 bits where `COLORTERM` says so.
- Tests of the list check that the profile settles in either order of the messages, the fallback with a terminal without 24-bit colour, `NO_COLOR` and no terminal, the change when terminals attach and leave, and that nothing changes outside the window (`internal/tui/truecolour_test.go`).

## Pros and cons of the options

### A list of terminal names

- Bad, because the issue rules it out, and it is wrong for every terminal it does not name.

### The renderer fixed at true colour

- Good, because it needs no question to tmux.
- Bad, because it changes the look in terminals without 24-bit colour, against the issue and the requirement "Quiet text falls back to the normal text colour".

### The list's own COLORTERM

- Good, because it needs nothing from tmux.
- Bad, because it does not change when the window is opened from another terminal, and tmux 3.6 sets it in every pane.

### tmux's knowledge of each client

- Good, because it is the terminal's own declaration and what tmux itself goes by when it draws.
- Bad, because it needs the flag `-T` for tmux before 3.6, two hooks, and a question to tmux on each attach.

## More information

- Issue #123; requirements "Grey is for what is quiet", "Quiet text falls back to the normal text colour", "The screen works without colour" and "Closing the terminal closes nothing".
- Draft ADR 0020, ADR 0022, draft ADR 0023, draft ADR 0025.
- tmux source tarballs 3.2a and 3.6: `tmux.c` (`-T`), `tty-term.c`, `tty-features.c`, `tty-keys.c`, `tty.c`, `format.c` (`client_termfeatures`), `cmd-list-clients.c`, `cmd-attach-session.c`, `server-client.c`, `notify.c`, `cmd-wait-for.c`, `input.c`, `environ.c`, `colour.c` and `CHANGES`; `format.c` and `tmux.c` at tags 3.1c and 3.2 (read 2026-12-26).
- charmbracelet/colorprofile v0.4.3, `env.go`; Bubble Tea v2.4.1, `tea.go` (the first `ColorProfileMsg` and `renderer.setColorProfile`) and `cursed_renderer.go` (read 2026-12-26).
- Tests on 2026-12-26 with tmux 3.6 on the developer's machine and with Ubuntu 22.04's tmux 3.2a-4ubuntu0.4 in a container: an outer tmux as the stand-in terminal is recognised by the inner tmux from its answer to XTVERSION and gets `RGB` whatever `COLORTERM` says, which is why the tests hide those answers. Without `-T RGB`, tmux 3.2a did not know a terminal with `COLORTERM=truecolor` had 24-bit colour, and 3.6 did.
