---
title: "Several sessions side by side, each with its agent below its code; alt-x hides, alt-z undoes alt-n and alt-x"
status: proposed
date: 2026-12-28
deciders: product owner
consulted: Claude, propose run for issue #81, 2026-12-28
---

# 0061 Several sessions side by side, each with its agent below its code; alt-x hides, alt-z undoes alt-n and alt-x

## Context and problem statement

ADR 0022 says that several sessions can be shown side by side, that there is one agent pane, which belongs to the editor with the focus, that `alt-x` hides the pane with the focus and `alt-z` brings back what was hidden last, and that `ctrl-v` in the list opens a session beside the current one. It left open that `alt-n` replaces the editor used last, which can break up two sessions shown side by side. Draft ADR 0037 built one session's code and agent and `alt-n`. Issue #81 builds the rest. On 2026-12-28 the owner decided its main points on the issue and in the key review (#112); this record writes them down with the points that are still open.

## Decision drivers

- ADR 0022: one window, each session's Neovim keeps running, nothing unsaved lost without asking.
- No number that someone picked (ADR 0001): room for one more comes from the user's Neovim.
- The owner's decisions of 2026-12-28 on #81 and #112.
- The key review's rule: `alt` with a letter is aphelion's and works everywhere; every other key belongs to the area the user is in (draft ADR 0058).

## Considered options

Where an agent stands with several sessions on screen:

1. Each session keeps its own agent below its code, one column per session.
2. One agent pane below all the code, for the session with the focus, as ADR 0022 says and the prototype built.

What `alt-z` undoes:

1. `alt-n` and `alt-x`, in one list, the latest first.
2. Only `alt-x`, as ADR 0022 says.
3. Every change of what is on screen, `enter` and `ctrl-v` too.

What `alt-n` replaces:

1. The session used last; a waiting session already on screen only gets the focus.
2. Always the session on screen, as with one column today.

The open decisions OD 1 to OD 15 of change 81's design.md each list their own options.

## Decision outcome

Chosen by the owner on 2026-12-28 (comments on #81 and on #112): option 1 in each of the three groups.

- **Columns.** Every session on screen has a column of its own to the right of the list, its code above its agent, as one session has today. No agent pane is shared or follows the focus. This replaces ADR 0022's "There is one agent pane. It belongs to the editor that has the focus, and its title names the session"; the issue's criterion "The agent pane follows the focus" becomes "each agent's title is always right".
- **Room for one more** is decided by the user's Neovim, its `winwidth` and its columns for numbers and signs, and by no number of aphelion's. Without room, the window says so and nothing on screen changes. What an agent needs is not known to Neovim; tried with the tests' stand-in and read in Claude Code's documentation, it gives no number either (change 81, design.md, items 1 and 2).
- **`ctrl-v`** in the list opens the selected session beside the session used last; `enter` replaces the session used last. A session already on screen gets the focus and is never shown twice.
- **`alt-x`** hides the area with the focus, code or agent; it keeps running out of sight, and the quit question still names its unsaved files.
- **`alt-z`** undoes only `alt-n` and `alt-x`, the latest step first, and again the one before. It brings back exactly what was there: a hidden area in its old place, or the session that `alt-n` replaced, with the focus where it was. Steps whose session, code or agent has ended since are skipped. `enter` and `ctrl-v` are no steps.
- **`alt-n`** replaces the session used last; a waiting session that is already on screen gets the focus and nothing is replaced. This answers ADR 0022's open decision about `alt-n` and amends draft ADR 0037's `alt-n`.
- **The list marks the sessions on screen** with an icon, so that it is seen without colour (ADR 0053).
- **`alt-w`** goes to the list from any column, as from any pane (ADR 0044).

### Open decisions

Each is in change 81's design.md with its options and the reason for the pick. Until the owner answers, each pick is a proposal, not a decision (ADR 0001).

- Open decision (OD 1): whom to ask about room; proposed: every Neovim that would be on screen, and a session or column without a running Neovim counts as needing the most that one of them needs.
- Open decision (OD 2): a Neovim that does not answer; proposed: wait without a clock, say whose Neovim the window waits for, and drop the step on the next key or move of the focus.
- Open decision (OD 3): how columns share the width; proposed: evenly, the columns on the left one column more where it does not divide.
- Open decision (OD 4): where `ctrl-v` puts the new session; proposed: to the right of the session used last.
- Open decision (OD 5): what the session used last is; proposed: the session on screen whose column had the focus most recently.
- Open decision (OD 6): `ctrl-l` in the rightmost split of a column with one on its right; proposed: it moves to that column, and does Neovim's own `ctrl-l` only in the rightmost column (draft ADR 0058 gave Neovim the key where it had nowhere to go).
- Open decision (OD 7): where `ctrl-l` and `alt-g` go from the list; proposed: to the column beside the list.
- Open decision (OD 8): the focus after `alt-x`, and `alt-x` in the list; proposed: the other area of the column, else the area on its left; nothing in the list.
- Open decision (OD 9): `alt-z` would bring back a column without room; proposed: say so, change nothing, keep the step.
- Open decision (OD 10): a step that can no longer be undone exactly; proposed: skip it, as an ended one.
- Open decision (OD 11): where the steps are kept and how many; proposed: in aphelion's tmux server, all of them, until the user quits.
- Open decision (OD 12): the window gets narrower than the Neovims need; proposed: hide nothing by itself.
- Open decision (OD 13): the icon of a session on screen; proposed: U+F0208 (nf-md-eye) at the end of the row, in the row's own colour.
- Open decision (OD 14): terminals that keep `ctrl-v` (Windows Terminal, Visual Studio Code on Windows, JetBrains IDEs, ConEmu, Warp on Windows, the classic Windows console in some modes); proposed: `docs/tui.md` names them and how each passes the key on; no second key.
- Open decision (OD 15): when the key line names `ctrl-v` and `alt-z`; proposed: `ctrl-v beside` while a session is on screen, `z back` while a step is left.

### What this changes

| Record | Part | Now |
|---|---|---|
| ADR 0022 | "There is one agent pane. It belongs to the editor that has the focus, and its title names the session." | Each session on screen keeps its own agent below its code |
| ADR 0022 | `alt-z`: "undo: bring back what was hidden last" | Undoes `alt-n` and `alt-x`, the latest first |
| ADR 0022 | Open decision: "`alt-n` replaces the editor used last, which can break up two sessions that are shown side by side." | Answered: `alt-n` replaces the session used last, and `alt-z` brings it back |
| Draft ADR 0037 | `alt-n` "shows the code and the agent and moves the focus to the agent" | The same, in the place of the session used last; a session on screen only gets the focus |
| ADR 0022, draft ADR 0037 | Everything else | Stands |

### Consequences

- Good, because two agents can be watched and answered at once, each below its own code.
- Good, because `alt-z` has one meaning, "undo my last step", for both kinds of step.
- Good, because how many sessions fit follows the user's own Neovim, with no number of aphelion's.
- Bad, because each column is narrower, and an agent gets only its column's width; Claude Code's side panels need 110 columns.
- Bad, because `ctrl-v` does nothing in several terminals on Windows until the user changes a setting (OD 14).
- Bad, because the key line has more keys, and at 80 columns some of the list's keys leave it (draft ADR 0058).

### Confirmation

- Tests of the tui requirements of change 81 ("Several sessions stand side by side", "The sessions on screen share the width evenly", "ctrl-v opens a session beside the one used last", "A session on screen is never shown twice", "One more session fits when each Neovim keeps its need", "The room question waits for no clock", "alt-x hides the area with the focus", "alt-z undoes the latest alt-n or alt-x", "alt-z skips what it cannot bring back exactly", "What is hidden keeps running", "The list marks the sessions on screen", "The sessions on screen outlive the list and the terminal" and the others it adds or changes) and of its agents requirements, on a tmux server of the tests' own, with a stand-in for the agent.
- Each tmux or Neovim feature that is new gets a row in `docs/tmux-and-neovim.md` (ADR 0025).

## Pros and cons of the options

### Agent: one column per session (chosen)

- Good, because code and agent always belong to one session, as they move together today (draft ADR 0037).
- Bad, because every agent is as narrow as its column.

### Agent: one shared pane

- Good, because the one agent gets the whole width below the code.
- Bad, because only one agent can be watched, and its pane changes session with every move of the focus.

### `alt-z`: `alt-n` and `alt-x` (chosen)

- Good, because a jump with `alt-n` that broke up a layout can be taken back.

### `alt-z`: only `alt-x`

- Bad, because `alt-n` can replace a session the user wanted to keep, with no way back but the list.

### `alt-z`: every change

- Bad, because `enter` and `ctrl-v` are chosen in the list on purpose, and undoing them would put back a layout the user just left.

### `alt-n`: the session used last (chosen)

- Good, because the other sessions on screen stay where they are.

### `alt-n`: always the session on screen

- Bad, because with several sessions on screen "the one on screen" is not one session.

## More information

- Issue #81 and the owner's comments of 2026-12-28; issue #112 and the owner's comment of 2026-12-28 (the key review).
- Change `81-tui-several-sessions-side-by-side-hide-and-undo`, design.md: "What was tried and what was read", D 1 to D 6, OD 1 to OD 15.
- Prototype: `~/DEV/aphelion-poc/07-one-window/README.md` and `window.go`, `room` (2026-12-25).
- Claude Code: https://code.claude.com/docs/en/interactive-mode, /fullscreen and /statusline (read 2026-12-28).
- ADR 0001, ADR 0022, ADR 0044, ADR 0053, draft ADRs 0024, 0037, 0054 and 0058.
