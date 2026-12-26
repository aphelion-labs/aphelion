---
title: "The agent's place below its code, its keys, alt-n, and how an agent ends"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #10, 2026-12-26
---

# 0037 The agent's place below its code, its keys, alt-n, and how an agent ends

## Context and problem statement

ADR 0022 puts the agent below its session's code, gives `alt-n` to go to the next session that waits, and leaves to the specs how the code and the agent share the height, and that `ctrl-j` and `ctrl-k` move between panes although Claude Code uses them for a new line and to delete to the end of the line. Issue #10 builds the agent's pane. It also asks that an agent survives the window closing, that quitting on purpose asks, and that an agent that ended is shown as ended and can be started again.

## Decision drivers

- ADR 0022: one agent pane below the code, keys always visible, as few keys claimed as possible.
- No number that someone picks, also no time (ADR 0001).
- aphelion makes up no status (ADR 0008) and types nothing into an agent (issue #10).
- Nothing of the window runs after quitting (tui requirement "Nothing of the window runs after quitting").

## Considered options

Height (OD 7): evenly; 30 % for the agent, as the prototype; a fixed number of lines.

`ctrl-j` and `ctrl-k` in the agent (OD 6): both move, as the prototype; only `ctrl-k` moves; no `ctrl` key moves, another key leaves the agent.

Where a hidden agent waits: with its session's Neovim in one hidden tmux window; in a hidden window of its own.

An agent whose session the hub does not list: a row `agent open`; no row.

An ended agent: its pane keeps its last screen; its pane closes.

Ending agents on quit: by process id after `kill-session`'s hangup; by hangup alone.

## Decision outcome

Proposed, each the recommendation of the design of change `10-tui-start-an-agent-inside-aphelion-and-answer-it-there`; OD 6 and OD 7 are open decisions until the owner answers on the pull request of #10.

- **Height.** The code and the agent share the height above the key line evenly, the agent taking the odd line (OD 7). At 80x24 each gets about eleven lines. `alt-s` gives either the whole window.
- **Keys.** In Neovim's normal mode, `ctrl-j` moves down through splits and then to the agent, and `ctrl-k` up, added after the user's configuration as `ctrl-h` and `ctrl-l` are (draft ADR 0023). In the agent only `ctrl-k` moves, up to the code; `ctrl-j` stays Claude Code's new line and `ctrl-h` its backspace (OD 6). Claude Code loses only delete to the end of the line.
- **`alt-n`.** A key of aphelion's tmux server, so it works in every pane and every Neovim mode. It takes the sessions whose status begins with `waiting`, in the list's order, after the shown or selected session, and wraps round. It shows the code and the agent and moves the focus to the agent; for a session started elsewhere it shows the code and says that the session is answered in its own terminal; with nobody waiting it says so. Messages stand in place of the key line until the next key (`display-message -d 0`), so no time is chosen.
- **Hidden agents.** An agent waits in the hidden tmux window of its session's Neovim, below it, and the two move together, so code and agent always belong to one session. When the Neovim ends, the agent takes its place.
- **Rows.** An agent of the window whose session the hub does not list, also without a daemon, keeps a grey row reading `agent open`, as open code reads `code open` (draft ADR 0024).
- **Ended.** The pane keeps the agent's last screen (`remain-on-exit`) and its title says `ended`; the row says what the hub says. `a` starts a new agent there (draft ADR 0036).
- **Quitting.** The question names each running agent with its session and status; `y` ends each by its process id after the Neovims and before `kill-session`. Tried on 2026-12-26: `kill-session` signals only a pane's first process, and a stand-in that handled SIGHUP kept running with its child. How it fits #105's change to quitting follows #105.
- **Closing the terminal.** Nothing to build: tried on 2026-12-26, a stand-in waiting on a question kept running when the tmux client got SIGHUP, when the terminal's pty closed and on `detach-client`, and a new `attach-session` showed the question and passed the answer.

### Consequences

- Good, because the agent keeps its new line and backspace, and the user moves with the same keys as in Neovim.
- Good, because a waiting agent is one key away from anywhere, and a session started elsewhere says where to answer it.
- Good, because an ended agent shows why it ended.
- Bad, because `ctrl-k` no longer deletes to the end of the line in Claude Code inside the window.
- Bad, because half the height is little for code on a small terminal.
- Bad, because a dead pane stays until the user starts a new agent or quits.

### Confirmation

- Tests of the tui requirements "The agent stands below its code", "The agent's title names its session", "Each started agent keeps running out of sight", "A started agent keeps a row", "alt-n goes to the next agent that waits", "alt-n on a session started elsewhere says where it is answered", "ctrl-j and ctrl-k move between the code and the agent", "An agent that ended keeps its last screen", "Closing the terminal closes nothing" and "Quitting asks and closes everything", with a stand-in for the agent.
- `display-message -d` is checked against draft ADR 0025's table of the oldest tmux.

## Pros and cons of the options

### Height: evenly

- Good, because no new number.
- Bad, because the code gets half.

### Height: 30 %

- Bad, because it is the prototype's placeholder, and a tall prompt is cut at 24 lines.

### Height: fixed lines

- Bad, because it is a new number, wrong for every size but one.

### Keys: both move

- Good, because the keys are the same in every pane.
- Bad, because Claude Code loses its new line and delete to the end of the line.

### Keys: only `ctrl-k` moves

- Good, because nothing is below the agent, so `ctrl-j` costs nothing to leave.
- Bad, because delete to the end of the line is lost.

### Keys: another key leaves the agent

- Good, because Claude Code loses nothing.
- Bad, because one more key is claimed and learned.

### Hidden agent: with its Neovim

- Good, because one swap moves both, and they cannot be split between sessions.

### Hidden agent: a window of its own

- Bad, because two swaps per switch, and two panes to keep together.

### Row `agent open`

- Good, because the agent can always be reached, and the row claims no status.

### No row

- Bad, because an agent without a listed session could not be reached or answered.

### Ended: keep the last screen

- Good, because the user sees why it ended.
- Bad, because a dead pane stays.

### Ended: close the pane

- Bad, because what the agent said last is gone.

### Quit: by process id

- Good, because nothing is left running.

### Quit: hangup alone

- Bad, because an agent that handles hangup survives, tried with a stand-in.

## More information

- Issue #10 and the owner's comment of 2026-12-26.
- Change `10-tui-start-an-agent-inside-aphelion-and-answer-it-there`, design.md, D2 to D6, OD 6 and OD 7, and "What was tried and what was read" item 2.
- Claude Code keys: https://code.claude.com/docs/en/keybindings and https://code.claude.com/docs/en/interactive-mode (checked 2026-12-26).
- Prototype: `~/DEV/aphelion-poc/07-one-window/README.md`, "Placeholder numbers".
- `man tmux` (tmux 3.6): `remain-on-exit`, `display-message -d`.
- ADR 0008, ADR 0022, draft ADRs 0023 to 0025, draft ADR 0036.
