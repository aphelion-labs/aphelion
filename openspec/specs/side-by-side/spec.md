# side-by-side Specification

## Purpose
Several sessions side by side in the window: each session on screen in a column of its own, its code above its agent; `ctrl-v` opens one beside the session used last; whether one more fits is the user's Neovim's to say; `alt-x` hides the area with the focus and `alt-z` undoes the latest `alt-n` or `alt-x` (owner, issue #81, 2026-12-28; draft ADR 0061). How the list, the code, the window and its keys work is in the capability `tui`, and the agents in `agents`.

## Requirements

### Requirement: Several sessions stand side by side

The window SHALL show each session on screen in a column of its own to the right of the list, its code above its agent as the agents requirement "The agent stands below its code" says, from left to right in the order in which they were put there (ADR 0022; owner decision, issue #81, 2026-12-28).

#### Scenario: Each column holds its own session

- **WHEN** sessions A and B, each with an agent of the window, are on screen
- **THEN** A's code stands above A's agent and B's code above B's agent, and no pane shows another session's code or agent

### Requirement: The sessions on screen share the width evenly

The columns SHALL share the width that the list's pane leaves, the lines between the panes included, evenly; where it does not divide evenly, the columns on the left SHALL get one column more each (draft ADR 0061, OD 3). The widths SHALL follow each list from the hub and each new size of the window without a key press (tui requirement "The widths follow the list and the window").

#### Scenario: Two sessions

- **WHEN** the window is 160 by 40, the list's pane is 40 columns wide, and sessions A and B are on screen, A put there first
- **THEN** A's column is 59 columns wide beside the list and B's column 59 columns wide to the right of A's, with one line between the panes

#### Scenario: Not divided evenly

- **WHEN** the window is 161 by 40, the list's pane is 40 columns wide, and sessions A and B are on screen in that order
- **THEN** A's column is 60 columns wide and B's 59

### Requirement: ctrl-v opens a session beside the one used last

`ctrl-v` in the list SHALL show the selected session in a new column to the right of the session used last (requirement "The session used last"), when one more session fits (requirement "One more session fits when each Neovim keeps its need"), and move the focus there as `enter` does. With no session on screen it SHALL do what `enter` does. In full screen it SHALL first bring back the whole window. It SHALL NOT be a step for `alt-z` (owner, issue #81, 2026-12-28; draft ADR 0061, OD 4).

#### Scenario: Beside the one on screen

- **WHEN** session A's code is on screen, the list has the focus, there is room for one more and the user presses `ctrl-v` on session B
- **THEN** A and B are on screen in that order, B's code has the focus, and A's Neovim has the same process id as before

#### Scenario: Right of the session used last

- **WHEN** sessions A and B are on screen in that order, A's code had the focus last, there is room for one more and the user presses `ctrl-v` on session C in the list
- **THEN** A, C and B are on screen in that order and C's code has the focus

#### Scenario: Nothing on screen

- **WHEN** no session is on screen and the user presses `ctrl-v` on session A
- **THEN** the window shows what `enter` on A would show

#### Scenario: Folder gone

- **WHEN** session A is on screen, the selected session B has no open code, its folder does not exist, and the user presses `ctrl-v`
- **THEN** the list's pane says that the folder of B is gone and names it, A is still the only session on screen, and no Neovim starts

### Requirement: ctrl-v starts what enter would start

For the session it shows, `ctrl-v` SHALL start a Neovim when the session has none, show the session's agent of the window below it, and say why when the session cannot be opened, as `enter` does (tui requirements "Enter opens the session's code in its own Neovim" and "A session that cannot be opened says why"; agents requirement "Enter shows a session's agent with its code").

#### Scenario: A session with an agent

- **WHEN** session A is on screen, session B has an agent of the window and a running Neovim, both out of sight, there is room for one more, and the user presses `ctrl-v` on B
- **THEN** B's code and B's agent below it are shown to the right of A, B's code has the focus, and no process was started

### Requirement: A session on screen is never shown twice

When the selected session has its code or its agent on screen, `enter`, `ctrl-v` and `alt-n` SHALL show nothing of it a second time: its column SHALL show again, in its place, what of it `alt-x` had hidden, the focus SHALL go where that key sends it, and nothing else on screen SHALL change (owner decision, issue #81, 2026-12-28).

#### Scenario: ctrl-v on a session on screen

- **WHEN** sessions A and B are on screen and the user presses `ctrl-v` on A in the list
- **THEN** A's code has the focus, A and B are on screen as before, and no third column is shown

#### Scenario: Enter brings back what was hidden

- **WHEN** session A's code and agent were on screen, the user hid A's agent with `alt-x`, and then presses `enter` on A in the list
- **THEN** A's agent stands below A's code again, with the same process id, and A's code has the focus

### Requirement: One more session fits when each Neovim keeps its need

Before `ctrl-v` or `alt-z` adds a column, the window SHALL ask each Neovim that would then be on screen for its need: its `winwidth` plus the columns of its current window for numbers, signs and folds, `textoff` of `getwininfo()`. One more session SHALL fit when each column would then be at least as wide as its need. aphelion SHALL use no width of its own, also not for an agent, whose needs Neovim does not know (owner, issue #81, 2026-12-28; design.md, items 1 and 2 tried).

#### Scenario: Room for a second session

- **WHEN** the window is 120 by 36, the list's pane is 40 columns wide, session A's code is on screen, A's Neovim has `winwidth` 30 and line numbers 4 columns wide in its current window, and the user presses `ctrl-v` on session B
- **THEN** A and B are on screen, 39 columns wide each

#### Scenario: No room for a third

- **WHEN** the window is 120 by 36, the list's pane is 40 columns wide, sessions A and B are on screen, each Neovim needs 34 columns, and the user presses `ctrl-v` on session C
- **THEN** the window says that there is no room for one more, that the narrowest would get 25 columns and that Neovim needs 34
- **AND** the panes, their sizes and the focus are as before, and no Neovim was started for C

### Requirement: A column without a Neovim to ask needs what the others need

A session whose Neovim does not run, and a column that shows only an agent, SHALL count as needing the most that one of the asked Neovims needs, because the window starts every Neovim with the same configuration (draft ADR 0061, OD 1). When no Neovim can be asked, one more session SHALL NOT fit.

#### Scenario: A new session takes the largest need

- **WHEN** the window is 120 by 36, the list's pane is 40 columns wide, session A's code is on screen, A's Neovim needs 40 columns, session B has no Neovim, and the user presses `ctrl-v` on B
- **THEN** the window says that there is no room for one more, and no Neovim was started for B

### Requirement: Without room nothing on screen changes

When one more session does not fit, the window SHALL say so in place of the key line, with how many columns the narrowest would get and how many Neovim needs, and nothing on screen SHALL change (owner decision, issue #81, 2026-12-28).

#### Scenario: No Neovim to ask

- **WHEN** only session A's agent is on screen, A's Neovim has ended, session B has no Neovim, and the user presses `ctrl-v` on B
- **THEN** the window says that there is no room for one more, and nothing on screen changes

### Requirement: The room question waits for no clock

While a Neovim that the window asked whether one more session fits has not answered, nothing on screen SHALL change, and the window SHALL say, in place of the key line, which session's Neovim it waits for; it SHALL wait for no fixed time (ADR 0001). The next key in the list, and a move of the focus, SHALL drop that `ctrl-v` or `alt-z`, and an answer that comes after SHALL change nothing (draft ADR 0061, OD 2).

#### Scenario: A Neovim that does not answer

- **WHEN** session A is on screen, A's Neovim runs a loop that reads no key, and the user presses `ctrl-v` on session B
- **THEN** nothing on screen changes, and the window says that it waits for A's Neovim
- **AND** when the user then presses `j`, the next session is selected, and B is not shown, also when A's Neovim answers later

#### Scenario: Away and back

- **WHEN** an `alt-z` typed in A's code waits for A's Neovim, and the user moves the focus to another session's code and back to A's without going to the list
- **THEN** the window no longer says that it waits, nothing on screen changes when A's Neovim answers, and the next `alt-z` undoes the same step

### Requirement: The session used last

The session used last SHALL be the session on screen whose column had the focus most recently. `enter` and `alt-n` SHALL replace it, and `ctrl-v` SHALL put a new column to its right (owner decision, issue #81, 2026-12-28; draft ADR 0061, OD 5). When it leaves the screen, the session on screen whose column had the focus before it SHALL be the session used last.

#### Scenario: Back in the list

- **WHEN** sessions A and B are on screen in that order, the user moved from A's code to B's code and then with `alt-w` to the list, and presses `enter` on session C
- **THEN** A and C are on screen in that order

#### Scenario: The session used last is replaced

- **WHEN** sessions A and B are on screen in that order, B's code had the focus last, the list has the focus and the user presses `enter` on session C
- **THEN** A and C are on screen in that order, C's code has the focus, and B's Neovim still runs out of sight

#### Scenario: The one used last is hidden

- **WHEN** sessions A and B are on screen, the focus was in A and then in B, the user hides B's only area with `alt-x` and presses `enter` on session C in the list
- **THEN** C is shown in A's place, and A's Neovim runs out of sight

### Requirement: alt-n replaces the session used last

When the session that `alt-n` goes to is on screen, `alt-n` SHALL move the focus to its agent, or to its code when it has no agent of the window, and replace nothing (requirement "A session on screen is never shown twice"). Otherwise it SHALL show that session in the place of the session used last, or beside the list when no session is on screen, and the session it replaced SHALL keep running out of sight (owner decision, issue #81, 2026-12-28; draft ADR 0061).

#### Scenario: The session used last is replaced by alt-n

- **WHEN** sessions A and B are on screen in that order, B's code had the focus last, session C with an agent of the window waits, and the user presses `alt-n`
- **THEN** A and C are on screen in that order, C's agent has the focus, and B's Neovim and agent still run out of sight

#### Scenario: Already on screen

- **WHEN** sessions A and B, each with an agent of the window, are on screen, A's code has the focus, only B waits, and the user presses `alt-n`
- **THEN** B's agent has the focus, and A and B are on screen as before

### Requirement: alt-x hides the area with the focus

`alt-x` SHALL hide the area with the focus, the code or the agent of a session on screen, in every mode of Neovim and also while its program does not answer, because aphelion's tmux server takes the key (ADR 0022). What it hides keeps running out of sight (requirement "What is hidden keeps running"). In full screen it SHALL hide that area and bring back the window without it. In the list it SHALL do nothing. No program SHALL receive `alt-x`. Each `alt-x` SHALL be a step for `alt-z`.

#### Scenario: A Neovim that hangs

- **WHEN** session A's code has the focus, its Neovim runs a loop that reads no key, and the user presses `alt-x`
- **THEN** A's code is no longer on screen and its Neovim still runs

#### Scenario: In full screen

- **WHEN** session A's code fills the window after `alt-s`, A's agent is below it and the user presses `alt-x`
- **THEN** the list and A's agent are side by side, the agent takes the whole height of A's column and has the focus

### Requirement: After alt-x the rest of the window closes the gap

After `alt-x`, the other area of the column, when there is one, SHALL take the column's whole height and get the focus. Otherwise the column SHALL close, the other sessions on screen SHALL share its width, and the focus SHALL go to the area on its left, the session on screen there or the list (draft ADR 0061, OD 8).

#### Scenario: Hide the agent

- **WHEN** session A's code and agent are on screen, the agent has the focus and the user presses `alt-x`
- **THEN** A's code takes the whole height of its column and has the focus, and A's agent process still runs

#### Scenario: Hide a whole session

- **WHEN** sessions A and B are on screen in that order, B shows only its code, B's code has the focus in insert mode, and the user presses `alt-x`
- **THEN** A takes the whole width beside the list and A's code has the focus, and B's Neovim still runs with its insert mode

### Requirement: alt-z undoes the latest alt-n or alt-x

`alt-z` SHALL undo the latest step that is left, a jump with `alt-n` or an area hidden with `alt-x`, and on each press again the step before it, in the list, in Neovim in every mode and in an agent (owner decisions on #112 and on #81, 2026-12-28). In full screen it SHALL first bring back the whole window. `alt-z`, `enter` and `ctrl-v` SHALL be no steps. Its messages SHALL stand in place of the key line until the next key, with no time chosen (ADR 0001).

#### Scenario: The latest step first

- **WHEN** the user hides session A's agent with `alt-x`, then presses `alt-n`, and then `alt-z` twice
- **THEN** the first `alt-z` undoes the `alt-n` and the second brings back A's agent

#### Scenario: Nothing to bring back

- **WHEN** no step for `alt-z` is left and the user presses `alt-z`
- **THEN** the window says that there is nothing to bring back, and the panes and the focus do not change

#### Scenario: Enter is no step

- **WHEN** no step for `alt-z` is left, session A is on screen, the user presses `enter` on session B and then `alt-z`
- **THEN** B is still on screen and the window says that there is nothing to bring back

### Requirement: alt-z brings back what alt-x hid in its place

For an area that `alt-x` hid, `alt-z` SHALL bring the area back in its old place, above or below in its column, or as a column in its old place among the sessions on screen, and move the focus to it. A column that `alt-z` brings back SHALL need room as for `ctrl-v`; without room `alt-z` SHALL say so, change nothing and keep the step (draft ADR 0061, OD 9).

#### Scenario: Several hidden, back in reverse order

- **WHEN** sessions A and B are on screen in that order, each with its code above its agent, A's code has an unsaved edit, and the user hides A's code, then B's agent, each with `alt-x`, and then presses `alt-z` twice
- **THEN** after the first press B's agent stands below B's code again and has the focus, and after the second A's code stands above A's agent again, with the unsaved edit, and has the focus

#### Scenario: A whole session back in its place

- **WHEN** sessions A, B and C are on screen in that order, the user hides B's only area with `alt-x` and then presses `alt-z`
- **THEN** A, B and C are on screen in that order and B has the focus

#### Scenario: No room to bring it back

- **WHEN** the user hid session B's only area with `alt-x`, then opened sessions with `ctrl-v` until no other one fits, and presses `alt-z`
- **THEN** the window says that there is no room for one more and nothing on screen changes
- **AND** after the user ends one of those sessions' Neovims with `:q` and presses `alt-z`, B is back in its place

### Requirement: alt-z goes back to what was there before alt-n

For an `alt-n`, `alt-z` SHALL bring back what was there before it: the session that `alt-n` replaced, in its column, with what of it was shown, the session that `alt-n` showed out of sight again, and the focus in the session and the area that had it before `alt-n` (owner decision, issue #81, 2026-12-28). Each `alt-n` that moved the focus or changed what is on screen SHALL be a step for `alt-z`.

#### Scenario: Back after alt-n

- **WHEN** sessions A and B are on screen in that order, B's code had the focus in insert mode, session C with an agent of the window waits, and the user presses `alt-n` and then `alt-z`
- **THEN** after `alt-n` A and C are on screen and C's agent has the focus, and after `alt-z` A and B are on screen in that order and B's code has the focus, still in insert mode, and C's agent still runs out of sight

#### Scenario: Back after alt-n moved only the focus

- **WHEN** sessions A and B, each with an agent of the window, are on screen, A's code has the focus, only B waits, and the user presses `alt-n` and then `alt-z`
- **THEN** A's code has the focus again, and A and B are on screen as before

### Requirement: alt-z skips what it cannot bring back exactly

`alt-z` SHALL skip each step whose session has ended, or whose code or agent that it would bring back has ended since, and go on to the step before it in the same press (owner decision, issue #81, 2026-12-28). A session has ended for this when the hub lists it as `exited` and no other session took over its process. It SHALL also skip a step it can no longer undo exactly: what it hid or replaced is on screen again, or the session `alt-n` showed has left its column (OD 10).

#### Scenario: A hidden agent ended

- **WHEN** the user hid session A's code and then session B's agent with `alt-x`, B's agent has ended since, and the user presses `alt-z`
- **THEN** A's code is back in its place, and B's agent is still out of sight

#### Scenario: Shown again by enter

- **WHEN** the user hid session A's agent with `alt-x`, pressed `enter` on A, which showed it again, and then presses `alt-z`
- **THEN** the window says that there is nothing to bring back, and nothing on screen changes

### Requirement: What is hidden keeps running

Code and agents that `alt-x` hid SHALL keep running out of sight, as those of a session that is not on screen do, and showing or hiding another area SHALL NOT end, restart or send a key to them. The quit question SHALL name their unsaved files and running agents as it names every other (tui requirement "The quit question names first what would be lost").

#### Scenario: Quitting finds unsaved edits in hidden code

- **WHEN** session A's Neovim has an unsaved edit in `hub.go`, the user hid A's code with `alt-x`, and presses `q` in the list
- **THEN** the question names A and `hub.go` under `Not saved, would be lost`

#### Scenario: A hidden agent still waits

- **WHEN** session A's agent waits on a question, the user hides it with `alt-x` and brings it back with `alt-z`
- **THEN** A's agent shows the same question, its process id did not change, and no key was sent to it

### Requirement: The list marks the sessions on screen

The row of each session that has its code or its agent on screen SHALL carry the icon of a session on screen of draft ADR 0061, U+F0208 (nf-md-eye), at its end, after its status, in the row's own colour, so that it is seen without colour (ADR 0053; owner decision, issue #81, 2026-12-28; OD 13). Rows of sessions that are not on screen SHALL NOT carry it. The mark SHALL follow every change of what is on screen without a key press.

#### Scenario: Two sessions on screen

- **WHEN** `NO_COLOR` is set, sessions A and B are on screen and session C is not
- **THEN** the rows of A and B end with the icon of a session on screen, and C's row does not

#### Scenario: Hidden

- **WHEN** session A shows only its code on screen and the user hides it with `alt-x`
- **THEN** A's row no longer carries the icon of a session on screen

### Requirement: A narrower window hides nothing

When the window gets narrower while sessions are on screen, the window SHALL hide none of them by itself: the list's pane SHALL keep its rule (tui requirement "The list stands beside the code"), and the sessions on screen SHALL share what is left (requirement "The sessions on screen share the width evenly"), also when that is less than their Neovims need (owner decision, issue #81, 2026-12-28; draft ADR 0061, OD 12). When the window gets wider again, they SHALL widen with it.

#### Scenario: Narrower and back

- **WHEN** the window is 160 by 40, sessions A and B are on screen, and the terminal is made 100 columns wide and then 160 again
- **THEN** at 100 columns A and B are still on screen, side by side, and at 160 columns their columns are as wide as before

### Requirement: The sessions on screen outlive the list and the terminal

Which sessions are on screen, their places, what of them is hidden, the session used last and the steps for `alt-z` SHALL be kept with the window's tmux server, so that they are the same after the terminal was closed and after the list's process was started again (tui requirement "Closing the terminal closes nothing"; OD 11). They SHALL be kept for as long as the window runs, with no number of steps chosen (ADR 0001), SHALL end when the user quits, and SHALL hold no text from a session.

#### Scenario: The list is started again

- **WHEN** sessions A and B are on screen, the user hid A's agent with `alt-x`, the list's process was killed, and the user runs `aphelion tui` again and presses `alt-z`
- **THEN** A and B are on screen as before, their rows carry the icon of a session on screen, and `alt-z` brings back A's agent below A's code

### Requirement: Moving between the sessions side by side

From the list, `ctrl-l` SHALL move the focus to the session right beside the list, to its code, or to its agent when it shows no code (tui requirement "ctrl-l moves from the list to the code"), and `alt-g` to the agent that the agents requirement "alt-g stays in its column" names (owner, issue #81, 2026-12-28; OD 7). `ctrl-h` and `ctrl-l` from Neovim's outer splits SHALL go to the session beside, to its code, or else its agent (OD 6). `alt-w` SHALL go to the list from every column.

#### Scenario: ctrl-l from the list

- **WHEN** sessions A and B are on screen in that order, B's code had the focus last, the list has the focus and the user presses `ctrl-l`
- **THEN** A's code has the focus

#### Scenario: alt-w from the right

- **WHEN** sessions A, B and C are on screen in that order, C's agent has the focus and the user presses `alt-w`
- **THEN** the list has the focus, and A, B and C are on screen as before

### Requirement: The key line names ctrl-v, alt-x and alt-z where they do something

The key line SHALL name `ctrl-v beside` in the list while a session is on screen and a session is selected, `x hide` among the `alt` keys in the code and in an agent, and `z back` among the `alt` keys while a step for `alt-z` is left, without asking whether that step would be skipped (draft ADR 0061, OD 15; tui requirement "The key line names the keys of the pane with the focus").

#### Scenario: A step left

- **WHEN** the list has the focus, a session's code and agent are shown, a step for `alt-z` is left, and the window is 120 columns wide
- **THEN** the last line reads `enter open · a new · d changes · ctrl-v beside · ctrl-l code · ? keys · q quit · alt: g agent n next s full z back`

#### Scenario: A step left at 80 columns

- **WHEN** the list has the focus, a session's code and agent are shown, a step for `alt-z` is left, and the window is 80 columns wide
- **THEN** the last line reads `enter open · a new · d changes · ? keys · alt: g agent n next s full z back`

#### Scenario: Focus in the code with a step left

- **WHEN** the code has the focus, an agent is shown below it, a step for `alt-z` is left, and the window is 80 columns wide
- **THEN** the last line reads `ctrl-h ctrl-l splits, list · alt: w list g agent n next s full x hide z back`

#### Scenario: Focus in an agent with a step left

- **WHEN** an agent has the focus, its code is shown above it and a step for `alt-z` is left
- **THEN** the last line reads `alt: w list g code n next s full x hide z back`

### Requirement: The docs name the terminals that keep ctrl-v

`docs/tui.md` SHALL name the terminals that, as they come, paste on a plain `ctrl-v` and never pass it on, as found on 2026-12-28 (design.md, "What was tried and what was read", item 3). It SHALL say that `ctrl-v` in the list then does nothing, because the list takes no pasted text, and how each of them passes the key on where its documentation or settings say so (draft ADR 0061, OD 14).

#### Scenario: The docs on ctrl-v

- **WHEN** a reader looks up `ctrl-v` in `docs/tui.md`
- **THEN** it names Windows Terminal, Visual Studio Code on Windows, JetBrains IDEs, ConEmu, Warp on Windows and the classic Windows console, says that `ctrl-v` in the list then does nothing, and says how to pass it on in each where that is known
