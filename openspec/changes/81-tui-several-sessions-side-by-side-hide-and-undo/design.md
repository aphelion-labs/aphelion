# Design

## Context

See proposal.md for why. The window today (#79, #10, #125): aphelion's own tmux server; the list in pane `aphelion:0.0`; the shown session's Neovim in `aphelion:0.1` and its agent of the window below it in `aphelion:0.2`; every other session's Neovim, with its agent below it, in a hidden tmux window of its own (`internal/window/code.go`, `arrange`; draft ADR 0037). `enter` and `alt-n` swap the shown pair with a hidden pair. Keys come from one table (`internal/window/keys.go`). The list keeps no session state of its own between lists; what outlives it is stored in tmux pane options (draft ADR 0024). Asking a Neovim something waits for its answer with no clock of its own (`internal/window/quit.go`).

Order: #137 (draft ADR 0059), #138 (draft ADR 0058) and #80 (draft ADR 0060) change the same files and several of the same requirements and are built first (owner, 2026-12-28). #138 changes `ctrl-l` in Neovim's rightmost split and `alt-g` in full screen; #80 builds the key line that shows as many keys as fit. All three are archived, and the MODIFIED blocks of this change were copied again from the living specs as they left them, with every scenario of theirs kept (tasks.md, 1.1).

The added requirements about sessions side by side, hiding and undoing are a capability of their own, `side-by-side`, because in `tui` they would take the spec over 1,500 lines (ADR 0012; owner, 2026-12-28, as #110 did with `agents`). The changed requirements stay in `tui` and `agents`.

The owner's decisions of 2026-12-28 on #81 are taken as given here and are not open: each session keeps its own agent below its code; `alt-n` replaces the session used last and `alt-z` brings back exactly what was there; `alt-z` undoes only `alt-n` and `alt-x`, the latest first, and skips steps whose session, code or agent has ended; `enter` and `ctrl-v` are no steps; room for one more comes from the user's Neovim; the list marks the sessions on screen with an icon; `alt-w` goes to the list from any column.

## Goals / Non-Goals

**Goals:**

- The issue's acceptance criteria as the owner amended them on 2026-12-28, with no number that someone picked (ADR 0001).
- Every case the owner listed for the plan has an answer (D 6).
- Nothing that is hidden or replaced stops running or loses an edit.

**Non-Goals:**

- Splits within one session: Neovim's own job (ADR 0022).
- Several sessions above each other, or a column with two sessions.
- Keys the user can change (#82): the new keys go into the one key table, which #82 makes changeable.
- A second key for "beside" for terminals that keep `ctrl-v` (OD 14).
- Any change to the feed, the hub or the daemon.

## What was tried and what was read

1. **A narrow agent, with the stand-in.** The tests' stand-in for Claude Code (`withStandIn`, `cmd/aphelion/agent_helpers_test.go`) is a `/bin/sh` script that prints one line, `Allow edit of main.go? [y/n]` (28 columns), and reads lines. A faithful copy ran in tmux 3.6 panes 80, 40, 30, 27, 20 and 12 columns wide, and in one pane made 12, then 1, then 80 columns wide with `resize-pane -x` (2026-12-28). It wrapped and never cut: at 27 columns the question broke before its last `]`, at 12 words broke inside (`Allow edit o` / `f main.go? [` / `y/n]`). At every width it still read the whole typed line, and after the pane was one column wide it still answered. Back at 80 columns tmux joined the wrapped line again. The stand-in draws nothing of its own, so this shows what tmux does, not what a real agent does.
2. **A narrow agent, from Claude Code's documentation** (read 2026-12-28; the installed Claude Code is 2.1.358). No page names a smallest width: interactive-mode, terminal-config, troubleshooting, statusline, settings, setup and fullscreen were read. The only widths are for optional panels: the diff panel needs "A terminal at least 110 columns wide" and "opens on its own ... if your terminal is at least 144 columns wide" (code.claude.com/docs/en/interactive-mode); a file beside the conversation needs "a terminal at least 110 columns wide" (/docs/en/fullscreen). The fullscreen page says that "On a terminal too narrow for the full label, the button shortens the hint instead of wrapping". The status line gets the width in `COLUMNS` (/docs/en/statusline). One issue reports that the screen rearranges when the terminal narrows (anthropics/claude-code#120533, 2026-12-25), with no number. So nothing gives a width below which an agent stops working, and the window uses none; a column narrower than 110 columns simply does not open Claude Code's side panels. tmux itself lays out a pane down to one column; a split with no room fails with `no space for new pane` (tmux 3.6, tried).
3. **Terminals that keep `ctrl-v`** (default key bindings read from each project's source or documentation, 2026-12-28). Plain `ctrl-v` pastes and does not reach the program in: Windows Terminal (the `settings.json` it writes binds `ctrl+v`; `userDefaults.json`), Visual Studio Code's terminal on Windows (`terminal.clipboard.contribution.ts`; `terminal.integrated.sendKeybindingsToShell` passes it on), the terminal of JetBrains IDEs on Windows and Linux (`intellij.terminal.frontend.xml`; the keymap's `Terminal.Paste`), ConEmu (`HotkeyList.cpp`, `ClipboardVkAllLines`), Warp on Windows (`app/src/terminal/view/init.rs`), Windows OpenSSH inside Windows Terminal, and the classic Windows console only while the program uses processed input, which `ssh.exe` turns off ("Enable Ctrl key shortcuts"). It reaches the program in Visual Studio Code on Linux and macOS, GNOME Terminal, Konsole, xfce4-terminal, kitty, Alacritty, WezTerm, foot, Ghostty, mintty, Tabby, Hyper, Warp on Linux and macOS, and xterm.js; Terminal.app and iTerm2 were not confirmed from source. **What the user sees** where the terminal keeps it: the terminal pastes the clipboard as a marked paste; tmux passes it on, and Bubble Tea gives the list a paste and never the key, so `ctrl-v` in the list does nothing (the list takes no pasted text outside the folder question, `internal/tui/model.go`). What a terminal sends with an empty clipboard was not confirmed.
4. **The prototype's rule for room** (`~/DEV/aphelion-poc/07-one-window/window.go`, `room`): it asks the Neovim with the focus for `&winwidth + getwininfo(win_getid())[0].textoff` and lets one more editor open when each would keep that many columns; with the owner's configuration that was 27 columns, so one editor at 80 columns, two at 120, five at 200. It waited for the answer for at most 2 seconds, a placeholder that ADR 0001 forbids here (OD 2).

## The window

160 by 40, the list 40 columns wide, two sessions on screen, the focus in the code of `review-53`. The first line of each area is its title bar, the last line the key line. The shares follow OD 3 and draft ADR 0037; the agent's screen is only an example.

```
 Sessions 6 ▌2 waiting           │ Code  review-53                   │ Code  9-tui-list
▌ review-53     question       ◉ │  1 package hub                    │  1 package tui
  9-tui-list    permission     ◉ │  2                                │  2
  hub-docs      working          │  3 import (                       │  3 import "strings"
  squash-fix    compacting       │ …                                 │ …
  …                              │ Agent  review-53  question        │ Agent  9-tui-list  permission
                                 │ Which file should I read first?   │ Allow edit of main.go? [y/n]
 (details of review-53)          │ > _                               │
ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide z back
```

`◉` stands for the icon of a session on screen (OD 13).

## Decisions

### D 1. Columns are tmux panes beside the list

Each column is the pair of panes that a session has today, its Neovim above its agent; a session started elsewhere, or one whose Neovim ended, has one pane. A new column joins to the right of the column of the session used last (`join-pane -h`), and replacing a session swaps its pair with a hidden pair as `arrange` does today, per column. The widths are set after every change (`resize-pane -x`, or a layout text as the prototype wrote it); the list keeps its rule and the full screen keeps waiting as today (`onceWhole`). The fixed targets `aphelion:0.1` and `aphelion:0.2` give way to the pane ids that each column's panes carry in their options. Every tmux feature that is new here gets a row in `docs/tmux-and-neovim.md` (ADR 0025).

### D 2. Room is asked of each Neovim over its socket, without a clock

`ctrl-v`, and an `alt-z` that would add a column, ask each Neovim that would then be on screen for `&winwidth + getwininfo(win_getid())[0].textoff`, the way the quit question asks for unsaved files: over its socket, waiting until the answer comes or the step is dropped (OD 2). The step goes on only once every Neovim asked has answered. Whether the focus moved since the key says a count in an option of the server, which the command that records the focus raises (D 3), so that a move away and back drops it too, and news of a move from before the key does not. Neovim 0.11.6's help documents `textoff` as the "number of columns occupied by any 'foldcolumn', 'signcolumn' and line number in front of the text" (`vimfn.txt`, `getwininfo()`); in which version it came was not checked here, so the row in `docs/tmux-and-neovim.md` checks it against 0.7.0, the oldest the window accepts, before it is used.

### D 3. The steps and the session used last are kept in tmux

The steps for `alt-z` are a list in an option of aphelion's tmux server: for each step its kind (`alt-n` or `alt-x`), the ids of the panes it moved, their places (the column's position among the columns, above or below) and the pane that had the focus before, or that it was the list's, whose pane is another one once the list was started again. Pane ids are tmux's own (`%12`), so no text from a session is stored (requirement "Socket names never come from sessions" and "Text from sessions is only text to tmux"). The order in which the columns had the focus, from which the session used last comes, is kept the same way. Both outlive the list and the terminal and end with the server when the user quits (OD 11).

The order of the focus is recorded in one place, a command that tmux's hooks `window-pane-changed` and `after-select-pane` run. It counts the moves too, and wakes the list, which then looks again where the session used last is: where `alt-g` goes from the list is one function on what tmux says (`Screen.AltG`), which the key follows and the details of a waiting session name.

### D 4. Hiding is moving a pane to a hidden window of its own

`alt-x` moves the pane with the focus to a hidden window, as an out-of-sight session's panes are kept today; Neovim and the agent keep running and are not resized more than tmux does on any move. When the focus went elsewhere before the list read the key, as with `alt-w` typed right after `alt-x`, it stays there. A session whose code and agent are both out of sight waits as today, its agent below its Neovim in one hidden window; when only one of them was hidden by `alt-x`, it waits in a window of its own until `alt-z`, `enter`, `ctrl-v` or `alt-n` brings it back (requirement "A session on screen is never shown twice") or its session leaves the screen, when it joins its pair again.

### D 5. The mark of a session on screen comes from tmux

The list learns which sessions are on screen from the panes of the shown window, as it learns of open code today, so the mark needs no state in the list and is right after the list started again.

### D 6. Every case the owner named

| Case | What happens | Requirement |
|---|---|---|
| The window gets narrower with several sessions on screen | Nothing is hidden by itself; the list keeps its rule, the columns share what is left, also below their Neovims' needs; wider again, they widen. `ctrl-v` and `alt-z` then ask for room at the new width (OD 12) | "A narrower window hides nothing" |
| Full screen | `alt-s` fills the window with the area with the focus, as today; leaving it brings every column back with its widths. `ctrl-v`, `alt-n` and `alt-z` first bring back the whole window; `alt-x` hides the full-screen area and brings back the window without it; `alt-g` keeps the full screen in its column (#138) | "ctrl-v opens a session beside the one used last", "alt-x hides the area with the focus", "alt-z undoes the latest alt-n or alt-x" |
| `alt-g` | Moves only within the column with the focus; from the list to the agent of the session used last, or, when it shows none, of the one used before it that shows one, so that `alt-w` and then `alt-g` lead back (OD 7) | agents "alt-g stays in its column" |
| `:q` | The Neovim ends; its agent, when it still runs, takes the code's place in its column; otherwise the column closes, the others widen, the focus goes to the area on its left. A step that would bring that Neovim back is skipped | "An editor the user ends leaves its place", "alt-z skips what it cannot bring back exactly" |
| An agent ends | Its pane keeps its last screen in its column, its title says `ended` (draft ADR 0037); nothing else moves. A step that would bring it back is skipped | agents "An agent that ended keeps its last screen" |
| `/clear` | The agent's process gets a new session; the column, its panes and the steps stay, because they name panes and not sessions; the titles and the mark of a session on screen move to the new session | agents "Each agent's title names its own session", "The list marks the sessions on screen" |
| The list is started again | The columns are tmux's panes and stay; the mark is read from them; the steps and the session used last are read from the server's options | "The sessions on screen outlive the list and the terminal" |
| The terminal closes | Nothing changes; `aphelion tui` attaches to the same window, columns, steps and all | "Closing the terminal closes nothing" |
| Quitting with unsaved edits in hidden code | Hidden code is a running Neovim like any other; the quit question names its unsaved files first and ends it as every other | "What is hidden keeps running", "The quit question names first what would be lost" |
| `ctrl-v` in a terminal that keeps it | The terminal pastes instead; the list takes no pasted text, so nothing happens; `docs/tui.md` names those terminals and how each passes the key on (OD 14) | "The docs name the terminals that keep ctrl-v" |
| A Neovim that hangs | `alt-x`, `alt-z`, `alt-n`, `alt-g` and `alt-w` are tmux's keys and work; `ctrl-v` waits for its answer about room until the next key (OD 2) | "The room question waits for no clock" |

### D 7. In a narrow column a title keeps its icons

Side by side, columns of 26 to 40 columns are common, and there the agent's title had no room for the session's name and its state: tmux cut the state inside its word, or it was missing, also of an agent that waits. The owner decided it on 2026-12-29 after seeing pictures (https://github.com/aphelion-labs/aphelion/issues/81#issuecomment-8193929213). Whole items leave, one after the other:

1. the folder, as before;
2. the word `Agent`; its icon stays, as in the list's title bar without `Sessions`;
3. the state's word; its icon stays on its ground, yellow for a state that waits;
4. then the name is shortened with `…`.

The agent's icon and the state's never leave. The other ways were to keep the whole state and shorten the name, of which `permission` leaves nothing at 26 columns, and to leave it as it was.

tmux chooses, because a pane gets another width also without the list, as with `alt-s`. The list gives each pane of code or of an agent one short format, used where the whole bar has no room. Each item of it has a condition on the title's room (`#{e|>=:…}`), whose numbers are the widths of the items themselves, and the name is shortened with `#{=/…/…:…}` to the room that the others leave. How much of a pane's width tmux takes for the edge around a title depends on its version (four cells up to 3.5a, two from 3.6 on), so the window tells the format. The name and the state's word stand in options of their own, which tmux reads as text.

The title of code is the same format without a state, so it leaves out `Code` before it shortens the name, and the two titles of a column shorten in the same way. The list's title already leaves out whole items and stays as it is.

## The owner's decisions on the plan

Each came with every workable option, a pick and the reason (owner, 2026-12-28: "Anything that is not decided here comes to the owner with all workable options, a pick and the reason"). All are decided: the owner approved the plan on 2026-12-28 (comment on #81) with OD 6 and OD 12 as picked, OD 3, 4, 8, 9, 13 and 14 as picked, OD 7 not as picked, and OD 1, 2, 5, 10, 11 and 15, which are technical, as picked. Each section below ends with its decision; draft ADR 0061 records them.

### OD 1. Whom to ask about room for a session or column without a running Neovim

1. Ask every Neovim that would be on screen; a session without a running Neovim, and a column that shows only an agent, count as needing the most that one of them needs. With no Neovim to ask, nothing fits.
2. Ask only the Neovim with the focus, as the prototype did.
3. Start the new session's Neovim out of sight first and ask it too.

Pick: 1. Every Neovim on screen keeps what it needs, not only the one with the focus; every Neovim of the window starts with the same configuration and command line, so the largest need is the best guess for one that does not run yet without starting a process the user may not get to see. 3 is exact but starts a Neovim also when there is no room, which then runs out of sight unasked.

Decided: 1, the pick (owner, 2026-12-28).

### OD 2. A Neovim that does not answer the question about room

1. Wait without a clock; say in place of the key line whose Neovim it waits for; the next key in the list or a move of the focus drops the step, and a late answer changes nothing.
2. Wait a fixed time, as the prototype's 2 seconds.
3. Count a Neovim that has not answered at once as needing nothing, or as leaving no room.

Pick: 1. ADR 0001 rules out 2; 3 needs a moment at which "not answered" is decided, which is a clock again. The quit question already waits this way (draft ADR 0024).

Decided: 1, the pick (owner, 2026-12-28).

### OD 3. How the columns share the width

1. Evenly, the columns on the left one column more each where it does not divide.
2. Each column its Neovim's need, and what is left evenly.
3. The column with the focus wider, as Neovim's own `winwidth` does for its windows.

Pick: 1. It has no number, and the owner chose evenly for the code and the agent (draft ADR 0037). 2 makes columns change width when the user changes files with other number columns; 3 makes them change with every move of the focus.

Decided: 1, the pick (owner, 2026-12-28).

### OD 4. Where `ctrl-v` puts the new session

1. To the right of the session used last.
2. At the right end, after every column.
3. To the left of the session used last.

Pick: 1. The issue says "beside the current one", and the session used last is the current one when the user is in the list.

Decided: 1, the pick (owner, 2026-12-28).

### OD 5. What "the session used last" is

1. The session on screen whose column had the focus most recently; when it leaves the screen, the one before it.
2. The session shown most recently, whether or not the user went into it.
3. Always the rightmost column.

Pick: 1. It is the one the user worked in, and it is what `enter` replaces today with one column.

Decided: 1, the pick (owner, 2026-12-28).

### OD 6. `ctrl-l` in the rightmost split of a column that has one on its right

1. It moves to the session on the right; only in the rightmost column it does Neovim's own `ctrl-l` (#138).
2. It always does Neovim's own `ctrl-l` there, as #138 decided for Neovim's rightmost split; going right needs the list (`alt-w`, then `ctrl-l` goes only to the first column).

Pick: 1. The acceptance criterion asks that `ctrl-h` and `ctrl-l` move between the sessions; the key review gave `ctrl-l` back to Neovim where it had nowhere to go, and with a column on the right it has somewhere. The price: in a column with one on its right, Neovim's own `ctrl-l` (redraw, which also clears the search highlighting) is lost in the rightmost split.

Decided: 1, the pick (owner, 2026-12-28): `ctrl-l` goes to the session on the right; Neovim's own `ctrl-l` stays only in the rightmost session. This narrows the decision of #138 (draft ADR 0058). The key help's texts of `ctrl-h` and `ctrl-l` in the code say so.

### OD 7. Where `ctrl-l` and `alt-g` go from the list

1. To the column beside the list: its code, or its agent.
2. To the session used last.

Pick: 1. `ctrl-l` and "the agent beside it" are directions today, and stay so; the user who wants the session used last comes back with `ctrl-l` and then `ctrl-l` in Neovim.

Decided (owner, 2026-12-28), not the pick: `ctrl-l` from the list goes to the code of the column right beside the list, or to its agent when it shows no code (option 1); `alt-g` from the list goes to the agent of the session used last, so that `alt-w` and then `alt-g` lead back (option 2). When the session used last shows no agent, `alt-g` goes to the agent of the session used before it that shows one; when no session on screen shows an agent, it does nothing. The key help's text of `alt-g` reads "to the agent; from the list, the one used last; back to the code".

### OD 8. Where the focus goes after `alt-x`, and `alt-x` in the list

1. To the other area of the column; with none, to the area on the left, the column there or the list. In the list `alt-x` does nothing.
2. To the area that had the focus before (tmux's last pane).
3. In the list, `alt-x` hides the selected session's area, as the prototype did.

Pick: 1. It always lands next to what went away; 2 can land in the list or far away. 3 is against ADR 0022, which hides "the pane with the focus".

Decided: 1, the pick (owner, 2026-12-28).

### OD 9. `alt-z` brings back a column but there is no room

1. Say so, change nothing, keep the step.
2. Drop the step.
3. Bring it back narrower than its Neovim needs.

Pick: 1. Nothing is lost and the user can make room; 3 breaks the rule of room that `ctrl-v` keeps.

Decided: 1, the pick (owner, 2026-12-28).

### OD 10. A step that can no longer be undone exactly

1. Skip it, as a step whose session, code or agent ended: when what it hid or replaced is on screen again, or the session `alt-n` showed has left its column.
2. Undo what can be undone, for example only the focus.

Pick: 1. The owner asked that `alt-z` bring back exactly what was there; half an undo is a new state that nobody asked for.

Decided: 1, the pick (owner, 2026-12-28).

### OD 11. Where the steps are kept and how many

1. In aphelion's tmux server, every step for as long as the window runs, gone when the user quits.
2. In the list's memory: gone when the list is started again.
3. A fixed number of steps.

Pick: 1. The window outlives its list and its terminal (requirement "Closing the terminal closes nothing"), and 3 is a number nobody can justify (ADR 0001). A step is a few pane ids, so even thousands cost nothing.

Decided: 1, the pick (owner, 2026-12-28).

### OD 12. The window gets narrower than the Neovims need

1. Hide nothing by itself; the columns get narrower.
2. Hide the session used longest ago, as a step that `alt-z` brings back.
3. Say so once in place of the key line, and hide nothing.

Pick: 1. A narrower terminal is often brief, for example while a window is moved; aphelion hides nothing the user put there, and tmux handles narrow panes (item 1). 3 can be added if narrow columns surprise users.

Decided: 1, the pick (owner, 2026-12-28): nothing is hidden, the columns get narrower.

### OD 13. The icon of a session on screen, where it stands and its colour

1. Material Design's eye, U+F0208 (nf-md-eye), after the status at the end of the row, in the row's own colour.
2. The same icon before the name.
3. Material Design's monitor, U+F0379 (nf-md-monitor), at the end.

Pick: 1. "Seen" reads at a glance; at the end of the row it keeps names and states in their columns, and the row's own colour gives no colour a second meaning (ADR 0053, "one meaning per colour"). Both icons are in 0xProto Nerd Font Mono and Propo (`fc-list ':charset=f0208'`, 2026-12-28); the test of every icon (window-look requirement "Each icon takes one cell and a space") checks that it is one cell wide in both variants.

Decided: 1, the pick (owner, 2026-12-28).

### OD 14. `ctrl-v` in terminals that keep it

1. Say it in `docs/tui.md`, with how each terminal passes the key on; nothing else (#82 later lets the user change the key).
2. Also, when the list receives a paste, say that the list takes no text and that the terminal may have kept `ctrl-v`.
3. Also give "beside" a second key in the list, for example `v`.

Pick: 1. The owner asked to say which terminals and what the user sees, and every terminal named has a setting that passes the key on. 2 is cheap if the owner wants a hint on screen; 3 claims one more key, which ADR 0022 asks to avoid.

Decided: 1, the pick (owner, 2026-12-28).

### OD 15. When the key line names `ctrl-v` and `alt-z`

1. `ctrl-v beside` while at least one session is on screen; `z back` while a step is left, without checking whether it would be skipped.
2. Both always.

Pick: 1. With nothing on screen `ctrl-v` does what `enter` does, and with no step `alt-z` only says so: neither does anything of its own there (draft ADR 0054). Whether a step would be skipped is known only when `alt-z` looks, so the line does not ask every Neovim and agent for it.

Decided: 1, the pick (owner, 2026-12-28).

## Risks / Trade-offs

- [A Neovim with vertical splits needs more than `winwidth` and its numbers] → Neovim gives its splits the room it has, as in any narrow terminal; the rule is the one the owner chose.
- [A narrow column makes an agent hard to read; Claude Code's side panels need 110 columns] → Documented here; the user hides a column with `alt-x` or uses `alt-s`.
- [In a narrow agent title a state is only an icon, the first exception to "an icon never stands without its word" (window-look; owner, #125)] → The owner allowed it (D 7). The row of the session in the list has the word beside the same icon; D 7 keeps the exception to that title.
- [Windows terminals keep `ctrl-v`] → `docs/tui.md` says which and how to pass it on (OD 14); #82 lets the user change the key.
- [The MODIFIED blocks were first written before #138 and #80 were archived] → tasks.md 1.1 copied them again from the living specs before anything is built.
- [`ctrl-l` in a column with one on its right loses Neovim's own `ctrl-l` in the rightmost split] → The owner chose this (OD 6).
- [Three more keys make the key help at 80x24 23 rows of content for 22] → By the rule of #138 the empty rows leave first; every key stays, and the heights of the tui requirement "The key help leaves out empty rows first, then the states, then the rule" follow.
- [Many columns mean many layout changes per key] → Each key changes at most two columns; widths are set once per key.

## Migration Plan

Nothing to migrate: nothing new is written to disk, and what is new lives in the window's tmux server, which ends when the user quits. Rolling back is reverting the pull request.
