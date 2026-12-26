---
title: "People edit code inside aphelion, in their own Neovim, beside their agents"
status: accepted
date: 2026-12-25
deciders: product owner
consulted: Claude research and prototype 2026-12-25
---

# 0022 People edit code inside aphelion, in their own Neovim, beside their agents

## Context and problem statement

ADR 0007 made the TUI a board beside tmux: it shows the sessions, jumps to their panes and starts new ones in new tmux windows. Code is edited somewhere else. On 2026-12-25 the owner decided that this is not enough: "I can't see how constantly switching tabs between a code editor and this aphelion window can be a very enjoyable user experience." They want an editor "like neovim", vim bindings to move around the app, and little use of the mouse. Everyone who will use aphelion uses vim.

How do the sessions, the code and the agents come together in one window, without aphelion becoming an editor or a terminal multiplexer that has to be written and maintained?

A throwaway prototype of the chosen option was built and tried by the owner on the same day. They found it fine apart from the keys, which were then changed as recorded below.

## Decision drivers

- One window for the list of sessions, the code and the agent. No switching between programs.
- Users keep the editor and the setup they already know.
- What sets aphelion apart is the view of the whole team and the shared knowledge (docs/product/overview.md). The editor supports that and is not a product of its own.
- aphelion does not become a terminal multiplexer (ADR 0007), and stays one Go binary (ADR 0002).
- No numbers that someone just picked (ADR 0001).

## Considered options

1. One window in the terminal: tmux arranges the panes, and the editor is the user's own Neovim.
2. Stay with ADR 0007: code is edited elsewhere.
3. Show each session's changes in the TUI, and open files in an editor outside it.
4. An extension for Visual Studio Code.
5. A desktop IDE of our own, for example on Eclipse Theia.
6. An editor of our own inside the TUI.

## Decision outcome

Chosen option: 1, because it gives one window with the least to build, and because users keep their own Neovim instead of a copy of it.

### The window

- The list of sessions is on the left, the code of the chosen session beside it, and that session's agent below the code.
- The editor is the user's own Neovim with their own configuration. aphelion passes what it needs on the command line and changes no file of theirs.
- Each opened session has its own Neovim, started in that session's worktree. It keeps running while another session is shown, so open files, the cursor and unsaved edits stay.
- Several sessions can be shown side by side. Splits within one session are Neovim's own job.
- There is one agent pane. It belongs to the editor that has the focus, and its title names the session.
- Closing aphelion never throws unsaved edits away without asking.
- Amended by ADR 0033 (2026-12-25): a session without git has no worktree. Its folder takes that place.
- tmux does all of the pane work. aphelion tells it what to show and writes no terminal emulator, no scrollback and no window manager.

### Agents

- Starting an agent from inside aphelion is the normal way. aphelion can show an agent in its pane, and the user can answer it there, only if it started that agent.
- Sessions started elsewhere still appear in the list, as in ADR 0007. Their code can be opened. To answer such a session, the user goes to the terminal it runs in.
- Unattended runs, such as those of the pickup driver (ADR 0010), are not affected.

### Keys

Movement follows vim: `j`, `k`, `gg`, `G` and `/` in lists, `]w` and `[w` for the next and previous session that waits, and `ctrl-h/j/k/l` between panes, after Neovim's own splits. The owner chose these on 2026-12-25:

| Key | What it does |
|---|---|
| `alt-n` | go to the agent of the next session that waits for the user, from anywhere |
| `alt-x` | hide the pane with the focus, an editor or the agent; it keeps running |
| `alt-z` | undo: bring back what was hidden last |
| `alt-s` | full screen and back |
| `ctrl-v` in the list | open the session beside the current one |

- Users can change every key that aphelion claims. Terminals, desktops and tmux setups differ, so no choice avoids every clash.
- aphelion claims as few keys as it can. Each one is taken away from Neovim or from the agent.
- The keys that are special to aphelion are always visible on screen.
- Not used: `alt-w`, `alt-f` and `alt-t`, because Claude Code uses them, and `alt-c`, because `c` means copy to most people.
- Amended by the owner (2026-12-26, issue #111): `alt-w` goes to the list from anywhere, also when the pane in front hangs. Claude Code uses it only to dismiss or restore the word `ultracode` in a prompt, and Backspace right after the word dismisses it too.
- Amended by the owner (2026-12-26, issue #10): `alt-g` switches between the code and the agent, and `ctrl-j` and `ctrl-k` are not used. In an agent, every key but aphelion's `alt` keys is the agent's.

### tmux, Neovim and closing

The owner's answers of 2026-12-25 to the questions this record had left open:

- **tmux and Neovim are required for the window.** Without either, `aphelion tui` does not start and says what to install. There is no reduced version, because little of the window is left without them. This replaces the fallback of ADR 0007.
- Everything else needs neither: the daemon, the hub, and later the MCP tools. A machine that only runs agents needs only the binary.
- **aphelion runs a tmux server of its own**, with no prefix key. It works inside and outside the user's tmux, and it cannot touch the user's tmux setup or sessions. The price is that a session in the user's own tmux cannot be moved into aphelion's window.
- **Agents and editors keep running when the window closes**, and opening aphelion again returns to them. Quitting on purpose says what is still running and asks.
- **No popup.** It opened the board over other work, and that work now happens inside aphelion. It would also need a key in the user's own tmux setup, which aphelion no longer touches. For a glance from elsewhere, the status line in every Claude Code session stays.

### Open decisions

Left to the specs, each to be answered by the owner there:

- How the panes share the width and the height. The prototype's shares are placeholders.
- `ctrl-j` and `ctrl-k` move between panes, so Claude Code cannot use them for a new line and for deleting to the end of the line.
- `alt-n` replaces the editor used last, which can break up two sessions that are shown side by side.
- Where the details of a session go, now that code takes the place that the draft for #72 gave them.
- What opening a teammate's session on another machine shows.
- The oldest versions of tmux and Neovim that work, taken from the features the window uses.
- How to jump to a session that was started outside aphelion. Its pane is in the user's own tmux server, and a client cannot switch to a pane on another server. Jumping can therefore only work when aphelion itself runs inside the user's tmux, and otherwise aphelion can say where the session runs. It also needs a key other than `enter`, which now opens the session's code.
- Copying from Neovim to the system clipboard through two tmux servers. In the prototype it did not reach the outer tmux.

### What this changes in ADR 0007

| Part of ADR 0007 | Now |
|---|---|
| The board as a view beside tmux and an editor | Replaced: the board, the code and the agent share one window |
| Launch in a new tmux window | Replaced: the agent starts in aphelion's window |
| Fallback without tmux | Replaced: tmux and Neovim are required for the window |
| Popup | Dropped |
| Jump to one's own session | Only for sessions started outside aphelion. How it works across two tmux servers, and its key, are open (above) |
| tmux as a dependency for jump and popup | Extended: tmux and Neovim, for the whole window |
| Agents first, read-only issues and pull requests, ask, status line, in-session tools, vim-style keys | Stand |
| No hosting of terminals by aphelion, no pane management of its own, no ticket store | Stand: tmux hosts the terminals and splits the panes |

### Consequences

- Good, because the sessions, the code and the agents are in one window, and the user answers a waiting agent without leaving it.
- Good, because Neovim and tmux do most of the work, so little code is added.
- Good, because the daemon and the hub do not change: the window is one more client (ADR 0009).
- Good, because there is no reduced version of the window to build and test.
- Bad, because the audience is now people who use vim. The owner accepts this: everyone who will use aphelion does.
- Bad, because the window needs two programs that the user installs. The session list, which runs without them today, will need them too.
- Bad, because aphelion, tmux, Neovim and the agent compete for the same keys.
- Bad, because small terminals are tight. In the prototype, 80x24 leaves about 12 lines of code, and two editors at 120 columns get 39 columns each.
- Bad, because a session started outside aphelion cannot be answered inside it.

### Confirmation

- Tests run the window on a tmux server of their own and check: a session's unsaved edit is still there after switching to another and back, every key named in "Keys", and that quitting with unsaved edits asks first.
- A test checks that no file of the user's Neovim or tmux configuration changes.
- Tests check that without tmux or Neovim `aphelion tui` names what is missing, and that the daemon starts without both.
- Each key in the code comes from the user's settings, from "Keys" above, or from the spec of the window.

## Pros and cons of the options

### One window with tmux and the user's Neovim

- Good, because the prototype needed little code and switching sessions felt immediate: about 25 ms to a running editor and about 150 ms for a new one, measured on the owner's machine.
- Good, because Neovim can be driven from outside through its own interface (`--listen`, `--remote-expr`), so nothing is typed into it.
- Bad, because tmux cannot put one pane under several others by itself. The prototype writes tmux's layout text to do it.

### Stay with ADR 0007

- Good, because nothing changes.
- Bad, because of the switching between windows that the owner rejects.

### Show changes, open files in an outside editor

- Good, because it covers review, which is most of what people do with code that agents write.
- Bad, because editing still means leaving aphelion.

### Extension for Visual Studio Code

- Good, because the editor is complete and widely used.
- Bad, because it is a second interface in another language, and the users of aphelion work in vim.

### Desktop IDE of our own

- Good, because every part of the screen is ours to design.
- Bad, because it is by far the largest to build and keep up, and it competes with whole products. Zed runs several agents in one editor window, and Superset is a desktop app with a worktree for each agent, a diff viewer and a file editor.

### Editor of our own in the TUI

- Good, because there are no key clashes and no second program.
- Bad, because an imitation of vim annoys the people who use vim, and an editor is a product in itself.

## More information

- Owner statements, 2026-12-25, in the session that led to #77.
- Prototype: `~/DEV/aphelion-poc/07-one-window/README.md` (2026-12-25), with its key clashes and placeholder numbers.
- Zed, parallel agents: https://zed.dev/blog/parallel-agents. Superset: https://github.com/superset-sh/superset. herdr: https://github.com/herdrdev/herdr. None of the three pages mentions a view of teammates' agents or knowledge that is shared between them (checked 2026-12-25).
- Neovim's interface for other programs: https://neovim.io/doc/user/remote/, and `:help --listen` (checked 2026-12-25).
- Claude Code's keys: https://code.claude.com/docs/en/interactive-mode and https://code.claude.com/docs/en/keybindings (checked 2026-12-25).
- ADR 0007 (changed by this record), ADR 0002, ADR 0008, ADR 0009, draft ADR 0020 (style guide, #72).
