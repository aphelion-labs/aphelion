---
title: "Several sessions side by side, each with its agent below its code; alt-x hides, alt-z undoes alt-n and alt-x"
status: proposed
date: 2026-12-28
deciders: product owner
consulted: Claude, propose run for issue #81, 2026-12-28
---

# 0061 Several sessions side by side, each with its agent below its code; alt-x hides, alt-z undoes alt-n and alt-x

## Context and problem statement

ADR 0022 says that several sessions can be shown side by side, that there is one agent pane, which belongs to the editor with the focus, that `alt-x` hides the pane with the focus and `alt-z` brings back what was hidden last, and that `ctrl-v` in the list opens a session beside the current one. It left open that `alt-n` replaces the editor used last, which can break up two sessions shown side by side. Draft ADR 0037 built one session's code and agent and `alt-n`. Issue #81 builds the rest. On 2026-12-28 the owner decided its main points on the issue and in the key review (#112); this record writes them down with the owner's answers of the same day to the points the plan had left open.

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

### The plan's points, decided

Each is in change 81's design.md with its options and the reason for the pick. The owner approved the plan on 2026-12-28 (comment on #81): OD 6 and OD 12 as picked, OD 3, 4, 8, 9, 13 and 14 as picked, OD 7 not as picked, and OD 1, 2, 5, 10, 11 and 15, which are technical, as picked. None is open.

- OD 1, whom to ask about room: every Neovim that would be on screen; a session or column without a running Neovim counts as needing the most that one of them needs; with no Neovim to ask, nothing fits.
- OD 2, a Neovim that does not answer: wait without a clock, say whose Neovim the window waits for, and drop the step on the next key or move of the focus; a late answer changes nothing.
- OD 3, how columns share the width: evenly, the columns on the left one column more where it does not divide.
- OD 4, where `ctrl-v` puts the new session: to the right of the session used last.
- OD 5, what the session used last is: the session on screen whose column had the focus most recently; when it leaves the screen, the one before it.
- OD 6, `ctrl-l` in the rightmost split of a column with one on its right: it moves to that column; Neovim's own `ctrl-l` stays only in the rightmost column. This narrows draft ADR 0058, which gave Neovim the key in every rightmost split.
- OD 7, where `ctrl-l` and `alt-g` go from the list, not as the plan picked: `ctrl-l` goes to the code of the column right beside the list, or to its agent when it shows no code; `alt-g` goes to the agent of the session used last, so that `alt-w` and then `alt-g` lead back. When that session shows no agent, `alt-g` goes to the agent of the session used before it that shows one, and with no agent on screen it does nothing.
- OD 8, the focus after `alt-x`, and `alt-x` in the list: the other area of the column, else the area on its left; nothing in the list.
- OD 9, `alt-z` would bring back a column without room: say so, change nothing, keep the step.
- OD 10, a step that can no longer be undone exactly: skip it, as an ended one.
- OD 11, where the steps are kept and how many: in aphelion's tmux server, all of them, until the user quits.
- OD 12, the window gets narrower than the Neovims need: nothing is hidden, the columns get narrower.
- OD 13, the icon of a session on screen: U+F0208 (nf-md-eye) at the end of the row, in the row's own colour.
- OD 14, terminals that keep `ctrl-v` (Windows Terminal, Visual Studio Code on Windows, JetBrains IDEs, ConEmu, Warp on Windows, the classic Windows console in some modes): `docs/tui.md` names them and how each passes the key on; no second key.
- OD 15, when the key line names `ctrl-v` and `alt-z`: `ctrl-v beside` while a session is on screen, `z back` while a step is left, without asking whether it would be skipped.

### What this changes

| Record | Part | Now |
|---|---|---|
| ADR 0022 | "There is one agent pane. It belongs to the editor that has the focus, and its title names the session." | Each session on screen keeps its own agent below its code |
| ADR 0022 | `alt-z`: "undo: bring back what was hidden last" | Undoes `alt-n` and `alt-x`, the latest first |
| ADR 0022 | Its open point: "`alt-n` replaces the editor used last, which can break up two sessions that are shown side by side." | Answered: `alt-n` replaces the session used last, and `alt-z` brings it back |
| ADR 0024 | The code takes the rest of the window, and after `:q` the list takes all of it | The sessions on screen share the rest, and `:q` closes only its own column while others are on screen |
| Draft ADR 0037 | An agent out of sight waits with its session's Neovim, and the two move together | `alt-x` hides one of them alone |
| Draft ADR 0037 | `alt-n` "shows the code and the agent and moves the focus to the agent" | The same, in the place of the session used last; a session on screen only gets the focus |
| Draft ADR 0058 | `ctrl-l` in Neovim's rightmost split does what it does without aphelion | Only in the rightmost column; elsewhere it goes to the column on the right (OD 6) |
| Draft ADR 0037 | `alt-g` "from the list it goes to the agent" | It goes to the agent of the session used last, or of the one used before it that shows one (OD 7) |
| ADR 0054 | A key that does nothing there is left out of the key line | `z back` stays while a step is left, also one that `alt-z` would skip, and `ctrl-v` is named only while a session is on screen (OD 15) |
| ADR 0053, "Each state is still an icon and a word, never a colour alone", and ADR 0052, "Each state keeps its word beside its icon" | The word beside a state's icon | In the title of an agent without room for the word, the icon alone (below, "The titles in a narrow column") |
| ADR 0053 | A title bar has the area's icon and its kind, `Code` or `Agent` | Without room for the kind, the icon alone (below) |
| ADR 0053 | The table of icons | One more: a session on screen, U+F0208 (OD 13) |
| ADRs 0022, 0024, 0037, 0052, 0053, 0054 and 0058 | Everything else | Stands |

### The titles in a narrow column

Decided by the owner on 2026-12-29 after seeing pictures (comment on #81). It amends ADR 0053, and with it ADR 0052, in one point. Where an agent's title has no room for everything, whole items leave, one after the other: the folder, as before; the word `Agent`, as the list's title bar leaves out `Sessions`; the word of the state, whose icon stays on its ground, yellow for a state that waits; and then the name is shortened with `…`. The agent's icon and the state's never leave, because which agent waits is what the title is read for. So an icon of a state stands without its word for the first time, against the rule of #125; the list has the word beside the same icon. The title of code follows the same rule without a state, so that the two titles of a column shorten in the same way. The other ways, and how tmux chooses, are in design.md, D 7.

### Consequences

- Good, because two agents can be watched and answered at once, each below its own code.
- Good, because `alt-z` has one meaning, "undo my last step", for both kinds of step.
- Good, because how many sessions fit follows the user's own Neovim, with no number of aphelion's.
- Bad, because each column is narrower, and an agent gets only its column's width; Claude Code's side panels need 110 columns.
- Bad, because in a narrow column a state stands in the agent's title without its word; the list has the word beside the same icon.
- Bad, because `ctrl-v` does nothing in several terminals on Windows until the user changes a setting (OD 14).
- Bad, because the key line has more keys, and at 80 columns some of the list's keys leave it (draft ADR 0058).

### How the window does it

- `ctrl-h` and `ctrl-l` in Neovim's outer splits read tmux's layout of the window (`#{window_layout}`) and select the pane right beside, the upper one where a column has two, so that a column with code goes to its code; with none on the right, Neovim's own `ctrl-l` runs (OD 6).
- `alt-g` within a column is tmux's `select-pane -U` or `-D`, which works from a Neovim that hangs; in the list's pane tmux hands it to the list, the only part that knows the session used last (OD 7).
- `alt-x` is tmux's in every pane but the list's: it leaves the pane with the focus in an option of the server and hands the key to the list, which arranges the panes, so that a key typed before the list reads it cannot change which pane is hidden. `alt-z` is handed to the list from every pane, as `alt-n`.
- A step for `alt-z` is the column it changed, by its place, its pane ids before and after, and the pane that had the focus, or that it was the list's, in an option of the server (D 3). `alt-z` skips a step when what it would bring back has ended, belongs to a session that the hub lists as exited, or is on screen again, or when its column no longer shows what the step left there (OD 10).
- Two `alt-x` typed before the list read the first leave the same pane twice; the second hides the area that has the focus once the first is hidden, as it would one key later. When the focus went elsewhere before the list read `alt-x`, as with `alt-w` typed right after it, it stays there.
- The order in which the panes had the focus, from which the session used last comes, is written in one place: a command that two hooks of tmux run, `window-pane-changed`, which tmux runs for every change of a window's active pane, also by `swap-pane` and when tmux itself chooses the pane, and `after-select-pane`, which runs right after each move, so that of two moves made at once the first counts too. The command also counts the moves, so that a `ctrl-v` or `alt-z` that waits is dropped when the focus moved since, also away and back, and it wakes the list. So nothing that arranges the panes has to remember to record the focus.
- Where `alt-g` goes from the list is one answer, read from tmux: the key goes there, and the details of a waiting session say `alt-g answer it` only for that session and name `enter` first for every other, because with two agents that wait side by side a wrong hint could make the user approve the wrong prompt.
- When the code with the focus ends, as with `:q`, tmux would give the focus to the pane that had it before, which can be far away. Each time the list looks at the window it keeps, in an option of the server, which pane takes the focus from each pane on screen: for an agent the code above it, otherwise the upper area of the column on its left, or the list. A hook of tmux's `pane-exited` moves the focus there at once, before any key typed after, and only when the pane that ended had the focus. An agent that takes the place of its code gets no focus, so that keys typed after `:q` never reach it. The list then gives the columns left their even widths.
- Each time the list looks at the window it also joins the code and the agent of a session that are both out of sight, each in a window of its own after `alt-x`, into one hidden window, the agent below the code (D 4). The list's rows mark the sessions on screen from the panes of the shown window (D 5).

### Confirmation

- Tests of the requirements of the capability `side-by-side` that change 81 adds ("Several sessions stand side by side", "The sessions on screen share the width evenly", "ctrl-v opens a session beside the one used last", "A session on screen is never shown twice", "One more session fits when each Neovim keeps its need", "The room question waits for no clock", "alt-x hides the area with the focus", "alt-z undoes the latest alt-n or alt-x", "alt-z skips what it cannot bring back exactly", "What is hidden keeps running", "The list marks the sessions on screen", "The sessions on screen outlive the list and the terminal" and the others it adds), of the tui and agents requirements it changes, `alt-g` from the list among them, on a tmux server of the tests' own, with a stand-in for the agent.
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
- Change `81-tui-several-sessions-side-by-side-hide-and-undo`, design.md: "What was tried and what was read", D 1 to D 7, OD 1 to OD 15.
- Prototype: `~/DEV/aphelion-poc/07-one-window/README.md` and `window.go`, `room` (2026-12-25).
- Claude Code: https://code.claude.com/docs/en/interactive-mode, /fullscreen and /statusline (read 2026-12-28).
- ADRs 0001, 0022, 0024, 0037, 0044, 0052, 0053, 0054 and 0058.
