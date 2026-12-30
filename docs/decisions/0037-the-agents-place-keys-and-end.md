---
title: "The agent's place below its code, its keys, alt-n, and how an agent ends"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #10, 2026-12-26
---

# 0037 The agent's place below its code, its keys, alt-n, and how an agent ends

> Amended by ADRs 0053 and 0054 (issue #125), ADR 0058 (issue #112) and ADR 0061 (issue #81). What is marked "replaced" below is no longer a rule. The key lines name only the keys that do something there, and while a question is shown only its keys (0054); in a narrow window whole items leave them (0058). `alt-g` keeps the full screen between the code and the agent (0058). Several sessions can be on screen, each with its agent below its own code; `alt-g` stays in its column, and `alt-n` takes the place of the session used last (0061). The rows `agent open` and `agent ended` are in the scheme's quiet text, not grey, and the line above the agent is a title bar with its icon, `Agent`, the session's name and status (0053). The agent's height, that every other key is its own, which session `alt-n` goes to and how an agent ends stay.

## Context and problem statement

ADR 0022 puts the agent below its session's code, gives `alt-n` to go to the next session that waits, and leaves to the specs how the code and the agent share the height, and that `ctrl-j` and `ctrl-k` move between panes although Claude Code uses them for a new line and to delete to the end of the line. Issue #10 builds the agent's pane. It also asks that an agent survives the window closing, that quitting on purpose asks, and that an agent that ended is shown as ended and can be started again.

## Decision drivers

- ADR 0022: one agent pane below the code (ADR 0061: one for each session on screen), keys always visible, as few keys claimed as possible.
- aphelion takes no function away from the programs in the window (owner, issue #10, 2026-12-26).
- No number that someone picks, also no time (ADR 0001).
- aphelion makes up no status (ADR 0008) and types nothing into an agent (issue #10).
- Nothing of the window runs after quitting (tui requirement "Nothing of the window runs after quitting").

## Considered options

Height (OD 7): evenly; 30 % for the agent, as the prototype; a fixed number of lines.

Key lines that fit 80 columns (OD 9): every key named and the line cut with `…`; `alt-g` and `alt-n` left out of the list's and the code's lines; two lines; a full text where it fits and a short one below; one short text for every width.

The keys between the code and the agent (OD 6): `alt-g` switches between them; `alt-h/j/k/l` move everywhere; no new key, `alt-w` (#111) to the list and `ctrl-l` from there; `ctrl-j` and `ctrl-k` both move, as the prototype; only `ctrl-k` moves.

Where a hidden agent waits: with its session's Neovim in one hidden tmux window; in a hidden window of its own.

An agent whose session the hub does not list: a row `agent open`; no row.

An ended agent: its pane keeps its last screen; its pane closes.

Ending agents on quit: ask each with SIGTERM, wait without a clock, and end by process id on a second `y`; by process id at once; by `kill-session`'s hangup alone.

## Decision outcome

Chosen: the owner's answers of 2026-12-26 on issue #10 for the height, the keys and the key lines (OD 7, OD 6 and OD 9 of change `10-tui-start-an-agent-inside-aphelion-and-answer-it-there`). The owner turned down the first recommendation for the keys, that only `ctrl-k` moves, and then chose `alt-g`. The rest follows from the drivers.

- **Height.** The code and the agent share the height above the key line evenly, the agent taking the odd line (OD 7). At 80x24 the code gets 10 lines and the agent 11 (tried on tmux 3.6). `alt-s` gives either the whole window.
- **Keys (OD 6).** In an agent every key but aphelion's `alt` keys is the agent's. `alt-g` switches between the code and the agent, from either side and in every mode, and keeps the full screen (ADR 0058); from the list it goes to the agent, with several on screen to the one ADR 0061 names. It is a key of aphelion's tmux server, so a hanging Neovim cannot hold it back. With no agent on screen, or no code above the agent, it does nothing. It has no default in Claude Code, opencode, Neovim and tmux (sources and dates in the change's design.md, OD 6); the key review (#112, ADR 0058) kept it. `ctrl-l` in the list goes to the code beside the list, and to the agent only when it stands there alone.
- **Keys that move.** ADR 0044, which amends ADR 0022, decides them: `alt-w` to the list, `alt-g` between the code and the agent, and no `ctrl-j` or `ctrl-k`. `ctrl-h` and `ctrl-l` stay in the list and in Neovim's normal mode (what they do in its outer splits: ADRs 0058 and 0061), and no `ctrl` key of aphelion's works in an agent.
- **Key lines (OD 9).** (Replaced by ADRs 0054 and 0058. What stays: the smallest supported terminal, the `alt` keys together after `alt:`, the full words in the key help, and the one key table.) One short text for every width of the terminal: no longer version, no cut line, no second line, and the smallest supported terminal stays 80 columns. aphelion's `alt` keys stand together at the end, after `alt:`, each as its letter and one word, which also shows the rule of ADR 0044. The list reads `enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full` and the code `ctrl-h ctrl-l splits and list (normal mode) · alt: w list g agent n next s full`, 80 columns each with tmux's space; an agent reads `alt: w list g code n next s full`. Every key of the pane is named, as ADR 0022 asks; the key help keeps the full words. The lines come from the one key table through `KeyLine`, so the keyboard map shows the same. Both long lines are full, so the keys of #80 and #81 needed a decision of their own, ADR 0058.
- **`alt-n`.** A key of aphelion's tmux server, so it works in every pane and every Neovim mode. It takes the sessions whose status begins with `waiting`, in the list's order, after the selected session, wraps round and selects the one it goes to, so a session whose code cannot be opened does not hold it up. It shows the code and the agent, in the place of the session used last (ADR 0061), and moves the focus to the agent; for a session started elsewhere it shows the code and says that the session is answered in its own terminal; with nobody waiting it says so. Messages stand in place of the key line until the next key (`display-message -d 0`), so no time is chosen; a session's name reaches them through an option, because `display-message` expands its text.
- **Hidden agents.** An agent waits in the hidden tmux window of its session's Neovim, below it, and the two move together, so code and agent always belong to one session. Only `alt-x` hides one of them without the other (ADR 0061). When the Neovim ends, the agent takes its place.
- **Rows.** An agent of the window whose session the hub does not list, also without a daemon, keeps one row in quiet text with its code, reading `agent open`, and `agent ended` after its process has ended, as open code reads `code open` (draft ADR 0024). The daemon drops an ended session after two minutes, so without that row nobody could reach an ended agent. An agent, or code, of a session that another process has taken over keeps such a row too, so whatever the window holds is reached from some row.
- **Ended.** The pane keeps the agent's last screen (`remain-on-exit`) and its title says `ended`; the row says what the hub says. A new agent can take its place (ADR 0036), and ending the Neovim above it closes it. When the Neovim ended before the agent, or the order is in doubt, the pane stays, so that nobody loses why an agent crashed (review of #110). The list hears of the end by waiting on the agent's process, without a daemon, because tmux up to 3.5a can miss it (`docs/tmux-and-neovim.md`). tmux's own line about a dead pane pushes the first line of the screen out, so it is turned off where tmux can (`remain-on-exit-format`, from 3.3).
- **Quitting.** The question names each running agent with its session and status. After `y` the rule of draft ADR 0024 for Neovims holds for agents too, except that they do not wait their turn: all are asked to end at once, with the first Neovim, because they do not write its ShaDa file. The window closes once every one has, one that has not is named as not ended yet, and a second `y` ends it by its process id. No time limit decides. An agent is asked with SIGTERM, because aphelion types nothing into it. Tried on 2026-12-26: `kill-session` alone signals only a pane's first process, and a stand-in that handled SIGHUP kept running with its child.
- **Closing the terminal.** Nothing to build: tried on 2026-12-26, a stand-in waiting on a question kept running when the tmux client got SIGHUP, when the terminal's pty closed and on `detach-client`, and a new `attach-session` showed the question and passed the answer.

### Consequences

- Good, because the agent keeps every key it has by default, `alt-w` aside, which is #111's.
- Good, because a waiting agent is one key away from anywhere, and a session started elsewhere says where to answer it.
- Good, because an ended agent shows why it ended.
- Good, because an agent can write down its state before it ends.
- Bad, because `alt-g` is one more key to learn, and a user's own mapping of it in Neovim or the agent does not work in the window.
- (Replaced by ADRs 0054 and 0058.) Good, because every key line names every key of its pane in 80 columns. Bad, because its words are terse, and the list's and the code's lines have no room left for another key.
- Bad, because an agent that hangs costs a second `y`.
- Bad, because half the height is little for code on a small terminal.
- Bad, because an ended agent's pane stays until the user starts a new one there, ends the Neovim above it or quits.

### Confirmation

- Tests of the tui requirements "The agent stands below its code", "The agent's title names its session", "Each started agent keeps running out of sight", "A started agent keeps a row", "alt-n goes to the next agent that waits", "alt-n on a session started elsewhere says where it is answered", "alt-g switches between the code and the agent", "In an agent every other key is the agent's", "An agent that ended keeps its last screen", "Closing the terminal closes nothing", "Quitting asks and closes everything", "Quitting lets each agent end by itself" and "The key line names the keys of the pane with the focus", with a stand-in for the agent.
- Each tmux feature that is new here gets a row in `docs/tmux-and-neovim.md` (ADR 0025).

## Pros and cons of the options

### Height: evenly

- Good, because no new number.
- Bad, because the code gets half.

### Height: 30 %

- Bad, because it is the prototype's placeholder, and a tall prompt is cut at 24 lines.

### Height: fixed lines

- Bad, because it is a new number, wrong for every size but one.

### Keys: `alt-g` switches

- Good, because one key works in both directions, in every mode and from a hanging Neovim.
- Good, because no program in the window uses it by default.
- Bad, because one more key is claimed and learned.

### Keys: `alt-h/j/k/l` move everywhere

- Good, because it is one way to move for the whole window.
- Bad, because many people bind these in their own tmux, which takes them first when aphelion runs inside it, and Neovim's own help suggests them for its windows (`:help terminal-input`).
- Bad, because it claims four keys.

### Keys: no new key, through the list

- Good, because nothing is claimed.
- Bad, because it takes two presses, and `ctrl-l` would go to one pane or the other depending on where the user came from.

### Keys: `ctrl-j` and `ctrl-k` both move

- Good, because the keys are the same in every pane.
- Bad, because Claude Code loses its new line and delete to the end of the line.

### Keys: only `ctrl-k` moves

- Bad, because delete to the end of the line is lost, and taking one key of the pair and leaving the other is confusing. The owner turned it down for that (2026-12-26).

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

### Quit: ask, then by process id on a second `y`

- Good, because an agent can end in its own way, and nothing is left running.
- Good, because it is the rule Neovim already has, with no time limit that somebody picked.

### Quit: by process id at once

- Good, because one `y` is always enough.
- Bad, because an agent cannot end the commands it runs or call its last hooks.

### Quit: hangup alone

- Bad, because an agent that handles hangup survives, tried with a stand-in.

## More information

- Issue #10 and the owner's comments of 2026-12-26; issue #111 (`alt-w`).
- Change `10-tui-start-an-agent-inside-aphelion-and-answer-it-there`, design.md, D2 to D6, D10 (every situation of code and agent), OD 6, OD 7 and OD 9, and "What was tried and what was read" items 2, 6, 7 and 8.
- Claude Code keys: https://code.claude.com/docs/en/keybindings and https://code.claude.com/docs/en/interactive-mode (checked 2026-12-26).
- Prototype: `~/DEV/aphelion-poc/07-one-window/README.md`, "Placeholder numbers".
- What Claude Code does on SIGTERM, documented for `claude -p`: https://code.claude.com/docs/en/headless, "Stop a run with SIGTERM" (checked 2026-12-26).
- `man tmux` (tmux 3.6): `remain-on-exit`, `remain-on-exit-format`, `display-message -d`.
- ADRs 0008, 0022, 0023, 0024, 0025, 0036, 0044, 0053, 0054, 0058 and 0061.
