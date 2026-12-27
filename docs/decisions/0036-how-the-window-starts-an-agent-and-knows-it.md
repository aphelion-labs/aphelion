---
title: "How the window starts an agent, where, with which flags, and how it knows it afterwards"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #10, 2026-12-26
---

# 0036 How the window starts an agent, where, with which flags, and how it knows it afterwards

## Context and problem statement

ADR 0022 makes starting an agent inside aphelion the normal way, and says aphelion can show and answer only the agents it started. Issue #10 builds it. It leaves open the key, the flags of the started `claude` and starting for a ticket, and asks that how an agent starts belongs to its adapter (ADR 0009, ADR 0013). The design found two more questions: in which folder an agent starts, and how the window tells which listed session is the agent it started. Names and folders come from outside, and the command line of every process is readable by every account on the machine.

## Decision drivers

- aphelion works in any folder with nothing set up (ADR 0033).
- aphelion changes nothing of the user's setup (ADR 0022) and starts no agent without a key press (issue #10).
- The window, the hub and the feed stay agent-neutral (ADR 0009); only `cmd/aphelion` imports an adapter (ADR 0013).
- No text from outside runs as a command (draft ADR 0023).
- No number that someone picks (ADR 0001).

## Considered options

The key (OD 2): `a`; `n`; `o`; `C`.

The folder (OD 3): the selected session's at once, or the folder where `aphelion tui` opened the window with an empty list; ask each time, filled in with that folder; only for a selected session.

Starting for a ticket (OD 4): a later ticket; the ticket's existing worktree only; create the worktree and branch.

Flags (OD 5): none but the hooks; a permission mode chosen by aphelion; arguments the user sets.

Starting an ended agent again (OD 8): a new agent in the same folder; resume the conversation.

Knowing the agent's session: its process id; a session id chosen with `--session-id`; a field in the feed.

## Decision outcome

Chosen: the owner's answers of 2026-12-26 on issue #10 to OD 2, 3, 4, 5 and 8 of change `10-tui-start-an-agent-inside-aphelion-and-answer-it-there`. For the folder the owner chose to be asked each time, against the recommendation to start at once. The adapter, the process id and the text follow from the drivers.

- **Key.** `a` in the list asks for the folder, and `enter` starts the agent (OD 2, OD 3). It acts in the list only, so it takes nothing from Neovim or the agent; #82 makes it changeable.
- **Folder.** The question is filled in with the selected session's folder; with no session selected, or for a session of another machine, with the folder in which `aphelion tui` opened the window (OD 3). The user can type any other. The line is a path and never a command: `~` stands for the home folder at the start, nothing else is expanded, and a path that starts with neither `/` nor `~/` is refused, because the list shows no current folder from which it could count. No completion and no history. Before anything starts, aphelion checks that the user can enter the folder, because tmux starts a program in the home folder when it cannot (tried on tmux 3.6, 2026-12-26). A paste starts nothing. No git, branch or ticket is needed.
- **Tickets.** Starting for a ticket in its worktree is left to a later ticket (OD 4), after #60 puts tickets in the list. Creating branches in the user's repository under this project's naming would make this project's habits the product's (ADR 0033).
- **Flags.** None but aphelion's hooks (OD 5, ADR 0035) and, since ADR 0046 amended this, aphelion's agent tools with the rule that lets them run without a question: `claude --settings <json> --mcp-config <json>`, so the user's settings decide the permission mode and the rest.
- **Again.** A start on a session whose agent ended gives a new agent, in the ended one's place when the folder is kept (OD 8), below the same Neovim or, when that has ended, a new one.
- **Adapter.** `internal/session` gets an agent-neutral interface through which a source returns the program and arguments that start its agent in a folder; the Claude Code adapter implements it, and `cmd/aphelion` hands it to the window. The program is found on `PATH`; when it is missing, the question says so and starts nothing.
- **Process id.** The window starts the agent with `respawn-pane`, as an argument list with no shell, so the pane's first process is the agent and tmux's `pane_pid` is its process id. While it runs, the session of this machine with that `pid` that has not ended is the agent's; on `/clear` the process stays, so the agent and its code follow it. When the hub lists the agent's session with another process, as after resuming it in another terminal, it is no longer the running agent's, which then has a row of its own. The folder is not compared, because one typed through a symbolic link differs from the one the agent reports. The feed does not change.
- **Text.** The folder, from the hub or typed, reaches tmux only through #79's option for it; no session text is on the agent's command line, since `/proc/<pid>/cmdline` is readable by every account. Claude Code runs a `command` hook through a shell, so the hook command is the absolute path of the aphelion binary in single quotes, each `'` written `'\''`, followed by aphelion's own words. The path is read once when the list starts, because Linux adds ` (deleted)` to it after an update.

### Consequences

- Good, because a new user can `cd` into a folder, run `aphelion tui` and press `a` and `enter`.
- Good, because any folder works at any time, and the user sees where the agent will run before it does.
- Good, because the adapter boundary of ADR 0013 holds, and opencode can add its own start.
- Good, because the window knows its agents with the same rule it already uses for open code after `/clear` (draft ADR 0024).
- Bad, because each start takes a second key press, and the list gets a line of text to edit.
- Bad, because a `claude` that is a script which starts the real one as a child has another process id, so its session looks like one started elsewhere.
- Bad, because starting for a ticket waits for a later ticket.

### Confirmation

- Tests of the tui requirements "One key asks for a folder and starts an agent there", "The folder question is filled in", "The folder is edited in one line", "The list goes on behind the folder question", "Pasted text starts nothing", "The folder is taken as written", "The adapter says how its agent starts", "An ended agent is started again in its place", "aphelion starts no agent without a key press", "An agent is the session of its process" and "Nothing from outside reaches the agent's command line", with a stand-in for the agent.
- The import test of ADR 0013 still passes.

## Pros and cons of the options

### Key `a`

- Good, because it reads as "agent" and has no meaning in a list in vim.

### Key `n`

- Bad, because vim's `n` is the next match, and the list will search with `/`.

### Key `o`

- Bad, because "open" is what `enter` does for code.

### Key `C`

- Bad, because shift is one more key for the most common action.

### Folder: at once, without asking

- Good, because it is one key press and needs no new screen.
- Bad, because another folder needs a session in it or a window opened there.

### Folder: ask each time

- Good, because any folder works at any time.
- Good, because the user sees the folder before the agent starts.
- Bad, because it needs a line editor in the list and a key press more.

### Folder: only for a selected session

- Bad, because a new user cannot start an agent in aphelion.

### Tickets: later

- Good, because #60, which puts tickets in the list, is not built, and the owner allowed it.

### Tickets: existing worktree only

- Bad, because it needs #60 and a rule to find the worktree.

### Tickets: create worktree and branch

- Bad, because aphelion would write branches into the user's repository under this project's names.

### Flags: none

- Good, because the user's own setup decides.

### Flags: a permission mode

- Bad, because aphelion would widen what the agent may do without the user choosing it.

### Flags: user's arguments

- Bad, because it needs a settings file of aphelion's, which #82 decides first.

### Again: a new agent

- Good, because it is one rule for every start.

### Again: resume

- Good, because the agent goes on where it stopped.
- Bad, because it is a second start for every adapter, and surprises a user who wanted a fresh start.

### Session: process id

- Good, because tmux gives it and the feed has `pid` already.

### Session: `--session-id`

- Bad, because it puts a Claude Code flag in the window, and `/clear` changes the id.

### Session: a feed field

- Bad, because only this window can know it, and every client would carry it.

## More information

- Issue #10 and the owner's comments of 2026-12-26.
- Change `10-tui-start-an-agent-inside-aphelion-and-answer-it-there`, design.md, D1, D5, D7, D9, OD 2 to OD 5 and OD 8, and "What was tried and what was read" item 5.
- Claude Code CLI reference, `--settings`, `--session-id`, `--permission-mode`: https://code.claude.com/docs/en/cli-reference (checked 2026-12-26).
- ADR 0009, ADR 0013, ADR 0022, draft ADR 0023, draft ADR 0024, ADR 0033, draft ADR 0035.
