---
title: "The panes keep drawing while the window says something: -C from tmux 3.6 on, and a new Neovim draws the window again once it has drawn its first screen"
status: proposed
date: 2026-12-27
deciders: product owner
consulted: Claude, fix run for issue #132, 2026-12-27
---

# 0057 The panes keep drawing while the window says something: -C from tmux 3.6 on, and a new Neovim draws the window again once it has drawn its first screen

## Context and problem statement

On a session started in another terminal, `alt-n` shows the session's code and says, in place of the key line, that the session is answered in its own terminal; the words stand until the next key, with no time chosen (requirement "alt-n on a session started elsewhere says where it is answered"; ADR 0001). The window says this with tmux's `display-message -d 0` (design.md of change 10, D4).

While tmux shows a message it draws nothing that a pane writes: `status_message_set` sets `TTY_FREEZE` on the terminal, and `tty_write` skips a frozen terminal (`status.c` and `tty.c` of tmux 3.2a and 3.6, read 2026-12-27). Only a redraw of the whole window, or the end of the message, draws the panes again. The Neovim that `alt-n` starts for the code draws its first screen after the message is shown, so the code stays blank until the next key (issue #132). Every other pane is frozen as well, an agent's too.

tmux 3.6 added `display-message -C`, which keeps drawing the panes while the message stands (`no_freeze` in `status_message_set`). tmux 3.2a, 3.3a, 3.4 and 3.5 refuse the flag, and the oldest tmux aphelion accepts is 3.2a (draft ADR 0025). CI runs 3.4.

## Decision drivers

- The code is drawn at once, with the message in the key line, on every tmux aphelion accepts (issue #132, acceptance criteria).
- The message stays until the next key, with no time chosen, and that key reaches the pane with the focus as before.
- No version list to keep: what tmux can do is found out from tmux.

## Considered options

1. `-C` where tmux takes it; and a Neovim that the window starts asks tmux to draw the window again once it has drawn its first screen.
2. `-C` only, which leaves the code blank on tmux before 3.6.
3. The message drawn by the key line's own format, from an option, instead of a tmux message, and gone at the next key through a key table that the client is switched to.
4. A message with a time on tmux before 3.6.
5. tmux 3.6 as the oldest tmux aphelion accepts.

## Decision outcome

Chosen option: 1, because it is the only one that draws the code on every tmux aphelion accepts without changing what the requirement promises.

- **`-C`.** `Server.Say` runs `display-message -d 0 -C`. When tmux refuses it, as every tmux before 3.6 does, it runs the same command without `-C`. From 3.6 on, every pane keeps drawing while the message stands.
- **The first screen.** Each Neovim that the window starts runs `tmux refresh-client` once, after every other `VimEnter` handler and a `:redraw` (`Aphelion.drawn` of `editor.lua`). A redraw of the whole window draws the panes also while a message stands, and draws the message again, so the code's first screen appears and the message stays. With tmux 3.6 it is not needed and costs one redraw of the window when a Neovim starts.

Option 3 fails on tmux before 3.6: a key that the client's key table does not bind falls back to the root table, and a key that neither binds is dropped rather than passed to the pane (`server_client_key_callback` of tmux 3.2a), and `send-keys` there cannot send on the key that ran a binding. Options 4 and 5 change what the owner decided (a message with no time; the oldest tmux of draft ADR 0025).

### Consequences

- Good, because from tmux 3.6 on nothing a pane draws waits for the next key, also an agent's output while "No session waits." stands.
- Neutral, because the version is never parsed: tmux says whether it takes `-C`. On tmux before 3.6 each message costs one more tmux command.
- Bad, because before tmux 3.6 only the first screen of a new Neovim is drawn while a message stands. What a pane draws after that, such as a user's plugin that draws later or an agent's output, still shows only at the next key.
- Bad, because the first screen can in principle reach tmux after the redraw: since Neovim 0.10 its screen is written by a process of its own, which runs beside the one that asks for the redraw. The test passes on 3.2a and 3.6; no case where the redraw came first was seen.

### Confirmation

`TestAltNDrawsCodeWhileItSays` (cmd/aphelion) starts a Neovim whose first screen comes a second after `alt-n`, and checks that the user's terminal shows it while the message stands; from tmux 3.6 on, it also checks a line that Neovim writes a second later. It fails on tmux 3.2a without `Aphelion.drawn` and on tmux 3.6 without `-C`, and passes on both with them (run 2026-12-27).

## More information

- Requirement "alt-n on a session started elsewhere says where it is answered", `openspec/specs/agents/spec.md`.
- tmux sources of 3.2a and 3.6: `status_message_set` and `status_message_clear` in `status.c`, `tty_client_ready` in `tty.c`, `server_client_check_redraw` and `server_client_key_callback` in `server-client.c`, `cmd_send_keys_exec` in `cmd-send-keys.c`.
- Draft ADR 0025, the oldest tmux and Neovim.
