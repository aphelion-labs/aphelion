# Design

## Context

See proposal.md for why. #79 built the window (draft ADRs 0023 and 0024): aphelion's own tmux server on `$XDG_RUNTIME_DIR/aphelion/tmux.sock`, the list in pane `aphelion:0.0`, the opened session's Neovim beside it, and each other Neovim parked in a hidden tmux window. Keys come from one table (`internal/window/keys.go`). The list reads only the hub, and matches open code to a session by `pid`, folder and machine (`internal/tui/code.go`, `successor`).

#109 changed quitting: after `y` every Neovim is told to end, and the window closes once each has. One that has not ended is named as "Not ended yet", and a second `y` ends it by its process id. The person decides, not a clock (draft ADR 0024).

The daemon receives Claude Code `http` hooks on `127.0.0.1:18787` with no authentication (ADR 0014), checks the `Host` header (draft ADR 0027) and the hook log folder (draft ADR 0026). No `aphelion install` exists yet (#11); `docs/daemon.md` tells users to paste seven hooks by hand: `PreToolUse`, `PermissionRequest`, `PostToolUse` and `PostToolUseFailure` for every tool, `Notification` for `permission_prompt|idle_prompt|agent_needs_input`, `Stop` and `UserPromptSubmit`. Nothing in the feed says who started a session, and nothing needs to: the window knows its own panes.

Order: #94, the hook log folder checked while the daemon runs, and #111 are merged before this is built. #111 adds `alt-w`, which goes to the list from anywhere, also from an agent. It is specified there and only named here.

## Goals / Non-Goals

**Goals:**

- The issue's acceptance criteria, with no number that someone picked (ADR 0001).
- Starting an agent works in any folder, without git, a branch or a ticket (ADR 0033).
- The agents aphelion starts never send hook data to a program that is not aphelion's daemon.
- aphelion takes no function away from the programs in the window (owner, issue #10, 2026-12-26).
- How an agent is started belongs to its adapter; the window and the hub stay agent-neutral (ADR 0009, ADR 0013).

**Non-Goals:**

- Starting for a ticket in its worktree (OD 4: a later ticket; it needs #60).
- Jumping to a session started in another terminal (#83).
- Several sessions side by side, `alt-x` and `alt-z` (#81). Keys the user can change (#82): every new key goes into the one key table, which #82 makes changeable.
- `aphelion install` and hooks for sessions started elsewhere (#11).
- Completion or a history in the folder question.
- Any change to the feed or the hub.

## What was tried and what was read

The owner asked that the uncertain parts be tried with a stand-in program before they are written down, and that this work start no real agent. It started none. The one real run, in item 1, was made for the owner outside this work.

1. **Do hooks given with `--settings` add to the user's own?** Tried on 2026-12-26 with Claude Code 2.1.358 in a throwaway folder: hooks of the project's settings and hooks given with `--settings` both ran, for `PreToolUse` and for `Stop` (issue #10, comment of 2026-12-26). Hooks of the user's own settings (`~/.claude/settings.json`) were not tried. For them there is only the documentation: "Hook entries merge across settings levels rather than replacing each other", one handler defined in several files runs once, and "command line arguments" (`--settings`) stand between managed and local settings (code.claude.com/docs/en/hooks, "Hook locations"; /settings, "Settings precedence"; read 2026-12-26). The owner's check, named in tasks.md, covers the user's own hooks before merging. What can stop aphelion's hooks: a user `disableAllHooks: true` (the value after precedence wins), managed `allowManagedHooksOnly`, and `--bare` or `--safe-mode`. `allowedHttpHookUrls` would also apply to `http` hooks, but not to `command` hooks (OD 1).
2. **What happens to a waiting question when the window closes?** Tried with a stand-in that prints `Allow edit of main.go? [y/n]` and reads a line, in a tmux server started the way `internal/window` starts it, on tmux 3.6. A SIGHUP to the tmux client, closing the terminal's pty, and `detach-client` each left the server and the stand-in running, with the question on screen; the pane got no SIGHUP, because its terminal belongs to the server. A new `attach-session` showed the question, and `y` answered it. `kill-session`, the last step of quitting, ended a plain `read` but left a stand-in that handles SIGHUP running, with its child: tmux signals only the pane's first process. Quitting therefore ends agents by themselves or by process id, as it does Neovims (D6).
3. **How can aphelion tell that the listener on the port is its own daemon?** Tried on Linux: `/proc/net/tcp` gives the listening socket's owner `uid` for every account, and for the user's own processes the inode leads to `/proc/<pid>/exe`; for another account's listener the `uid` is visible and the process is not. Any check made before starting is a check at one moment: the daemon can stop later, and any account may then bind 18787 (Linux lets unprivileged accounts bind ports from 1024). Claude Code would then send every later hook body, with prompts and tool input, to that program. A `command` hook that runs the aphelion binary, which connects to a Unix socket in the hub's folder (mode 0700), cannot reach another account at all. A static Go program that connects to such a socket, sends a JSON body and reads the answer took about 1.6 ms per run, and the real `aphelion --version` about 2.3 ms (20 runs each, megatron, 2026-12-26). OD 1 builds on this.
4. **What a second account or program on the machine could do.** The TCP port: send forged hooks to the daemon (no authentication, ADR 0014), or receive every hook while the daemon is down. The sockets: nothing, while their folder is the user's with mode 0700, which the window checks when it opens (draft ADR 0023), the daemon when it starts, and the hook command each time (D8). The started command line: `/proc/<pid>/cmdline` of every process is readable by every account on megatron (`/proc` has no `hidepid`), so nothing secret and no text of the user's goes on an agent's command line; aphelion's `--settings` holds only the hook command. Names and folders come from outside: given to `tmux new-window -c` as an argument, a folder named `a;rm -rf x` was safe, and given as a shell string it ran `rm`; a folder containing `#{pane_id}` was expanded by `-c`, which #79's option for the folder already avoids (D7).
5. **What does tmux do with a folder it cannot enter?** Tried on tmux 3.6: `new-window -c` and `respawn-pane -c`, given a folder that does not exist or has mode 0000, start the program in the home folder without a word. An agent would then work in the wrong folder, so the list checks the folder first (D9).
6. **What does tmux do with a name in a message?** Tried on tmux 3.6: `display-message` expands its text, so `#(…)` disappeared and `%H` became the hour. Read from an option that the message names, a name such as `#(touch pwned)%H` was drawn as it is and no command ran. With `-d 0` the message stayed until the next key, and that key still reached the pane (D4).
7. **Does an ended program's pane keep its screen?** Tried on tmux 3.6 with `remain-on-exit on`: tmux adds a line `Pane is dead (…)` and moves the screen up by one line, so the first line, the only one of a stand-in that printed `bye`, was gone. With an empty `remain-on-exit-format` the screen stayed as it was. That option came with 3.3 (tmux `CHANGES`, "FROM 3.2a TO 3.3"), and the window accepts 3.2 (D5).
8. **Is a paste ever `enter`, and does `alt-g` leave a program that hangs?** Tried on tmux 3.6 with stand-ins and a terminal of the test's own: a paste with a line break reached a program that asks for marked pastes between the marks `ESC[200~` and `ESC[201~` (D9), and `alt-g`, bound in tmux, moved the focus away from a program that reads no key (OD 6).

## The window

The sessions are those of the drawings of #79. A is 120x36, the code and the agent of `review-53` are open, the focus is in the agent, which asks a question. The first line is tmux's line above the code, the line above the agent is the agent's title, and the last line is the key line. The code and the agent share the height above the key line evenly (OD 7). The agent's screen is Claude Code's own; this is only an example.

```
────────────────────────────────────────┬─ review-53 ──────────────────────────────────────────────────────────────────
 aphelion  6 sessions · 2 waiting ? key…│  1 package hub
────────────────────────────────────────│  2
 ! 9-tui-list              permission   │  3 import (
▸! review-53               question     │  4     "context"
   hub-docs                working      │  5     "net/http"
   squash-fix              ? compacting │  6 )
   Nightly dependency au…  idle 60s+    │  7
   old-port-test           exited       │  8 // Serve answers the hub's clients until ctx ends.
────────────────────────────────────────│  9 func Serve(ctx context.Context, l net.Listener) error {
review-53                               │ 10     srv := &http.Server{Handler: mux()}
Waiting for your answer                 │ 11     go func() { <-ctx.Done(); srv.Close() }()
                                        │ 12     return srv.Serve(l)
Latest action, no result yet            │ 13 }
  14:05  AskUserQuestion                │ 14
                                        │ 15
Why                                     │ 16
  14:05  Asked a question (hook)        ├─ review-53 · agent ──────────────────────────────────────────────────────────
                                        │ ☐ Review
Folder                                  │
  ~/src/aphelion/.worktrees/review-53   │ Keep the 10 MB limit for hook bodies?
                                        │
                                        │ ❯ 1. Yes
                                        │   2. No, lower it
                                        │   3. Type something
                                        │
                                        │ Enter to select · ↑/↓ to navigate · Esc to cancel
                                        │
                                        │
                                        │
                                        │
                                        │
                                        │
                                        │
                                        │
 alt: w list g code n next s full
```

B is the list's pane of the same window after `a`, with the folder question in place of the details:

```
 aphelion  6 sessions · 2 waiting ? key…
────────────────────────────────────────
 ! 9-tui-list              permission
▸! review-53               question
   hub-docs                working
   squash-fix              ? compacting
   Nightly dependency au…  idle 60s+
   old-port-test           exited
────────────────────────────────────────
Start an agent in
  ~/src/aphelion/.worktrees/review-53▏

enter start · esc cancel
```

C is the question alone, with a folder that is too long for the pane and does not exist, after `enter`:

```
Start an agent in
  …tart-an-agent-inside-aphelion-and-an▏

There is no such folder.

enter start · esc cancel
```

Rules the drawings follow: the list's width and details are #79's; the agent's title is the session's name and the word `agent`, cleaned and with `#` doubled as the code's title is; the agent's place is as wide as the code; the key line is grey and names only what aphelion claims in the agent's pane.

## Decisions

### D1. The adapter says how its agent starts; the window knows its agents by process id (draft ADR 0036)

`internal/session` gets an agent-neutral interface through which a source offers to start its agent: given the path of the hook command, it returns the program and its arguments. The Claude Code adapter implements it; `cmd/aphelion` hands it to the window, so no window or TUI package imports an adapter (ADR 0013). The window starts the program in a new tmux pane, as an argument list with no shell, with `respawn-pane` as it starts Neovim, so the pane's first process is the agent. tmux's own `pane_pid` and `pane_dead` say which process that is and whether it runs, so aphelion stores no copy of them; the pane's options hold the session and the folder, as code panes do.

While that process runs, the agent's session is the one of this machine that has not ended and has its `pid`. On `/clear` the process stays, so the agent goes to the new session, and its code goes with it. For code with an agent the folder is not compared, as #79's rule for open code does: the window started the process itself, so there is no doubt, and a folder typed through a symbolic link differs from the `cwd` the agent reports. After the process has ended, its number is not compared any more, because it can go to another process. The feed gets no new field.

Rejected: choosing the session id with `--session-id` (a Claude Code flag in the window, and `/clear` changes the id); a feed field that marks sessions aphelion started (the hub and every client would carry it, and only this window can know it).

### D2. An agent waits with its code (draft ADR 0037)

A started agent's pane lives in the same hidden tmux window as its session's Neovim, below it. Showing a session moves both, so code and agent never belong to different sessions; the list still arranges every pane (draft ADR 0023). A session started elsewhere has no agent pane: its code fills the right side as today. When the user ends the Neovim of a session whose agent runs, the agent takes the code's place, and `enter` starts a new Neovim above it.

The panes have their place and their size before a program starts in them, as in #79. So a new pane gets its session before its place, because the list tells the code and the agent apart by their panes' options; and the list's width counts the new agent's row before the agent exists, because the row can be the longest. When the terminal changes its size, the list shares the height again: tmux gives each single line to the first pane, the code. While a pane fills the window, the new height waits in a hook of the window until full screen ends, as the list's width does (tried on tmux 3.2 to 3.6 on 2026-12-26; draft ADR 0025, "What tests with several versions showed").

`ctrl-l` in the list keeps its one meaning: it goes to the code, also with an agent below it, and whichever of the two had the focus last. Only when the agent stands there alone does it go to the agent. The agent is one more key away with `alt-g`, which also works from the list.

### D3. A started agent keeps a row (draft ADR 0037)

As open code does (draft ADR 0024), an agent of the window whose session the hub does not list, also when no daemon runs or before its first registry entry, keeps a row, grey and after every session. It reads `agent open` while the process runs and `agent ended` afterwards, because aphelion knows only that and makes up no status (ADR 0008). Without the second word an ended agent would be lost after two minutes, when the daemon drops its session (daemon requirement "Exited sessions stay listed for a retention window"). The agent and its code have one row, not one each. Its name is the last element of its folder until a session takes it.

### D4. `alt-n` and its messages (draft ADR 0037)

`alt-n` is a key of aphelion's tmux server, so it works in every pane and every Neovim mode; Claude Code has no default for it (keybindings page, read 2026-12-26). tmux hands it to the list, which alone knows the order of the sessions and arranges the panes. The list takes the sessions whose status begins with `waiting`, starts after the selected one, wraps round and selects the one it goes to. It starts at the selection, not at the session on screen, because a session whose code cannot be opened (another machine, a folder that is gone) never comes on screen, and `alt-n` would return to it for ever.

For a session with an agent of the window, it shows the code and the agent and moves the focus to the agent. For a waiting session started elsewhere, it shows the code and says that the session is answered in its own terminal. With no session waiting it says so. In full screen it first brings back the whole window.

Messages go in place of the key line until the next key, with tmux's `display-message -d 0`, so no time is chosen (`-d` came with 3.2, tmux `CHANGES`, "FROM 3.1c TO 3.2"). `display-message` expands its text (item 6 above), so a session's name reaches it through an option, with `#` doubled, as the code's title does.

### D5. An agent that ended keeps its last screen (draft ADR 0037)

The agent's pane keeps its last screen after the agent ends (tmux's `remain-on-exit`, for this pane), and its title adds `ended`, so the user can read why it ended. tmux's own line about the dead pane would push the first line out (item 7 above), so `remain-on-exit-format` is set empty, with `set-option -q`, which tmux 3.2a ignores. On 3.2a that one line is lost.

The pane goes when a new agent takes its place, when the user ends the Neovim above it after the agent ended, or on quitting. So `:q` clears the place of a session that is done. A Neovim that ended before the agent takes nothing with it: the agent then stands alone, and its last screen stays (review of #110, 2026-12-26). The list knows the order because it looks at the window at each end, and remembers the ended agents that it saw below their code; it reads the agents before the Neovims, so code that it finds then still ran after the agent had ended. When both ended between two looks, or while no list ran, the order is in doubt and the pane stays.

The list hears of each end by itself, with no daemon, no key press and no clock. That a Neovim has ended comes from tmux's global hook `pane-exited`, which signals a channel the list waits on with `wait-for`: above an agent or out of sight, the end of a Neovim changes nothing about the list's own pane, so nothing else tells it. For an agent that hook never runs, because its pane stays, and `pane-died`, which would, can be missed by tmux up to 3.5a built with utempter (draft ADR 0025). So the list waits on the process of each running agent, as quitting does (D6), and also asks the process, not only tmux, whether an agent has ended. Only where the system gives no handle to wait on, as macOS, `pane-died` tells.

`a` on that session asks for the folder like any other start; with the folder kept, the new agent runs in the ended one's place, below the same Neovim (OD 8), or below a new one when that has ended. Nothing starts by itself.

### D6. Quitting lets each agent end by itself (draft ADR 0037)

The quit question names each running agent with its session and status, after the unsaved files and the Neovims that have not answered, and before open code. After `y` the rule of #109 holds for agents too: each is asked to end, and the window closes once every one has. One that has not is named as "Not ended yet", and a further `y` ends it by its process id. No time limit decides that an agent hangs.

Since #111 the Neovims end one after another, each once the one before has ended, so that no two write Neovim's history file at once, and a further `y` ends only the Neovim being ended at that moment. That reason does not hold for agents, which do not write that file. So every agent is asked at once, together with the first Neovim, and waits for no Neovim; no Neovim waits for an agent. Every agent is therefore being ended from the first `y` on, and each further `y` ends, by process id, the Neovim being ended at that moment and every agent that has not ended. The person decides with `y`, as for Neovims, never a clock; and an agent that hangs does not keep the Neovims from ending, as a hanging Neovim does not keep the others (#111).

An agent is asked with SIGTERM, because aphelion types nothing into it. Claude Code documents what it does on SIGTERM only for `claude -p`: it ends the commands it runs, runs its `SessionEnd` hooks and exits (code.claude.com/docs/en/headless, "Stop a run with SIGTERM", read 2026-12-26). That it does the same in a terminal is part of the owner's check. aphelion waits on the process itself, through the handle that Linux gives for it (a pidfd), so nothing polls. It does not wait for tmux's hook `pane-died`, because tmux up to 3.5a, built with utempter as Ubuntu builds it, can miss that a program has ended; quitting then never finished (tried with Ubuntu's tmux 3.4 on 2026-12-26; draft ADR 0025). Only where the system gives no such handle, as macOS, the hook tells. After the last end comes `kill-session`, as today.

What an agent started itself, such as a server in the background, is the agent's to end. A second `y` ends only the agent's own process.

### D7. Nothing from outside goes through a shell or onto the agent's command line (draft ADR 0036)

The agent is started as an argument list after `--`, and no session name, folder or id is on its command line. The folder, from the hub or typed, reaches tmux as one argument through the option of #79's `respawn-pane -c`, so that neither a shell nor tmux's formats read it. The `--settings` value is JSON made by aphelion with the hook command in it. Claude Code runs a `command` hook through a shell, so the hook command is the absolute path of the aphelion binary in single quotes, each `'` in it written `'\''`, followed by aphelion's own words.

The list reads the path of its binary once, when it starts. On Linux a running program whose file was replaced, for example by an update, is told a path that ends in ` (deleted)`, and every hook of an agent started then would fail without a word.

The program to start is looked up on `PATH` with no shell, so an alias or a shell function named `claude` is not found; the question then says that `claude` was not found and starts nothing.

### D8. What the hook command does without a private folder (draft ADR 0035)

`aphelion hook` finds the socket through `XDG_RUNTIME_DIR`. An agent of the window has it, because it inherits the environment of the window's tmux server (tried with a stand-in on tmux 3.6), and `aphelion tui` does not start without it. Claude Code passes its environment on to its hooks, without its credentials (code.claude.com/docs/en/hooks and /env-vars, read 2026-12-26). It can still be missing or point elsewhere, for example through `env` in the user's settings. The command then sends nothing, tries no temporary folder and no TCP port, prints nothing and exits 0. The agent works on, and its questions show as they do without hooks.

Before it sends, the command checks that `$XDG_RUNTIME_DIR/aphelion/` is the user's own folder with mode 0700. Without that check, the promise that no other account receives a hook would hold only while nobody changes the variable.

### D9. The folder question (OD 3, draft ADR 0036)

`a` opens a question in place of the details, as the quit question stands there; in a pane that is too small for both, the question takes the list's whole pane, and the line with the folder is the last to give way. The line is the text field of the library the list already uses (`charm.land/bubbles/v2/textinput`), which brings the usual keys for moving and deleting. Two of its features are turned off: its `ctrl-v`, which would run a clipboard program such as `xclip`, because the terminal's own paste does the job; and its cursor drawn on a timer, because nothing in the list redraws on a clock (owner decision 5, issue #9), so the terminal's own cursor is shown instead.

- **Filled in** with the selected session's folder, also for a grey row. With no session selected it is the window's folder, in which `aphelion tui` was called. A session of another machine has no folder here, even if one with the same path exists, so the window's folder is filled in and a line names the machine. The home folder reads `~`, as in the details. A folder whose name holds a control character or a bidirectional one cannot be shown as it is, and the field would silently change it to another name, so the line stays empty and says why.
- **Long folders.** One line that moves with the cursor, with `…` at each end that is cut. The cursor starts at the end, because the end of a path says the most.
- **Taken as written.** `~` alone and `~/` at the start are the home folder. Nothing else is expanded: no variables, no `~name`, no wildcards. A path that starts with neither `/` nor `~/` is refused with a line that says so. The alternative, counting from the window's folder, would start agents in a folder the user does not see, because the list shows no current folder. The line is filled in with a whole path, so there is something to edit.
- **Checked on `enter`,** before anything starts: it exists, is a folder, and the user may enter it. Otherwise the reason stands under the line, and the text stays. The check matters, because tmux starts a program in the home folder when it cannot enter the one it is given (item 5 above).
- **Pasted text** loses its control characters, line breaks and tabs too, and bidirectional ones. So a path copied with its line end is right, and what the line shows is what `enter` uses. A paste is never `enter`: the terminal marks pasted text (bracketed paste), and tmux passes the marks on (item 8 above).
- **Leaving.** `esc` and `ctrl+c` close it and start nothing. `alt-g`, `alt-n`, `alt-w` and `ctrl-l` work as ever, and the question and its text wait in the list. So a user can go to the code, copy a path and come back.
- **Meanwhile** the rows stay on screen and follow the hub. A new list changes neither the text nor the question, also when the session it was filled in from is gone.

The question's own last line names its keys. The window's key line stays as it is for the list, as during the quit question.

### D10. Every situation in which code or agent is missing, has ended or is another process's

The review of #110 found four faults in situations with only one of the two, code or agent. They are one family, so this section goes through all of them for one session: what became of its code and its agent and in which order, what the hub says of the session, and whether its folder is there. Tests go through the same table: `internal/tui/situations_test.go` through every combination with a stand-in for the window, `cmd/aphelion/situations_test.go` through those in which tmux decides.

What the window has decides what the keys do. "Alone" means as high as the window, beside the list.

| Code and agent | `enter` | `enter`, folder gone | `a`, folder kept | `:q` | the agent ends |
|---|---|---|---|---|---|
| neither, or only ended ones that are put away | a new Neovim | says so, starts nothing | a new agent below a new Neovim | | |
| code, no agent | the code | the code | a new agent below a new Neovim | the list takes the window | |
| code above a running agent | both | both | a new agent in a place of its own | the agent alone | its last screen stays below the code |
| a running agent, its code ended | a new Neovim above it | says so, the agent alone with the focus | a new agent in a place of its own | | its last screen stays, alone |
| code above an ended agent | both | both | again in its place, below the same code | the ended agent goes too | |
| an ended agent, its code ended before it | a new Neovim above it | says so, the ended agent alone with the focus | again in its place, below a new Neovim | | |

With the folder gone, `a` says so in its question and starts nothing. `alt-g` moves between what stands beside the list, also to an agent that has ended. `q` asks while a Neovim or an agent runs, and a pane that only holds a last screen does not hold it up.

What the hub says decides the row and `alt-n`.

| The hub | Row | `alt-n`, when it waits |
|---|---|---|
| lists the session in the agent's process | what the hub says | the agent, with the focus, also when it has just ended and the hub does not know yet |
| lists it as exited | `exited` | |
| does not list it, or there is no daemon | one grey row: `code open`, `agent open` or `agent ended` | |
| lists it in another process, the agent runs | what the hub says, and a grey row `agent open` for the agent and its code | what `enter` does on the hub's row, and "answered in its own terminal" |
| lists it in another process, the agent has ended | what the hub says; code and last screen stay with it | what `enter` does, and "answered in its own terminal" |

The requirements left these points open or said two things. Each choice loses nothing of the user's and follows the rule next to it:

1. **Folder gone, no Neovim, but an agent.** "Start nothing" and "`enter` SHALL reach it" both hold: the list says that the folder is gone, and the agent is shown alone with the focus, as `ctrl-l` goes to an agent that stands alone. The same holds for an ended agent whose session was resumed on another machine.
2. **A running agent whose session the hub gives to another process.** The agent's session is the one with its `pid`, so this one is not. The agent and its code get a row of their own, and the selection stays on the session.
3. **A running agent whose session reads `exited`.** It keeps that session until another one has its `pid`. The hub can hear of an agent's end before tmux does, and taking the session away in that moment would part the ended agent from it.
4. **An ended agent whose session runs elsewhere.** The two stay together, so `enter` still reaches the last screen; the title says that this agent has ended, and only `alt-n` tells the difference.
5. **An agent that takes over a session that has code, or another agent, of its own,** as after resuming a conversation in it. "The code above the agent SHALL belong to the same session" and "two sessions never share a Neovim" leave one Neovim too many. The code above the agent goes with it, because it is on screen with it; the other keeps a row `code open`. Before, one of the two Neovims could be reached from no row.
6. **`a` on an ended agent whose Neovim has ended.** It starts a new Neovim above it, because `a` always gives an agent below code.
7. **An agent that ends while the quit question names it** leaves the question, which names the agents that run.
8. **Why a grey row has no status.** For an agent that the hub never listed, "no longer lists this session" was wrong; the details then say that the daemon lists no session for it.

Which pane has the focus after `:q` stays tmux's choice: the one that had it before.

## The owner's answers

The owner answered all nine on 2026-12-26 (issue #10, comments; OD 9 came up while building), and no decision of this change is open. The options that were considered stay here with what they mean for the user.

### OD 1. How aphelion checks that the listener is its own daemon, and what happens when it is not

**Owner: (c).** (Draft ADR 0035.)

| Option | What it means for the user |
|---|---|
| (a) Before starting, ask the hub over its socket for the daemon's hook address; start with `http` hooks only when the daemon says that it holds it, otherwise start without hooks and say so | Nothing new to run. A daemon that stops later leaves the port free, and a program that takes it gets every later prompt and tool input of that agent |
| (b) Before starting, read who listens on the port (`/proc/net/tcp`, `lsof` on macOS); start with `http` hooks only when the listener is the user's own aphelion daemon | The same gap as (a), Linux and macOS each need their own code, and the window reads the system's sockets |
| (c) No port for these agents: a `command` hook runs `aphelion hook claude-code`, which sends the hook to the daemon over a Unix socket in the hub's folder. Without a daemon the hook goes nowhere and the agent works on | No program of another account can ever receive a hook, and there is nothing to check before starting. Each hook starts the aphelion binary, about 2 ms (tried). Hooks sent while no daemon runs are lost, as today (ADR 0014). Amends ADR 0014 for these agents, and #11 can use the same command |
| (d) As (a) or (b), and the hooks carry a secret token in a header | Stops forged hooks reaching the daemon, but not a stranger receiving prompts: the stranger gets the token too, and the agent's own tools can read it from its environment |

(c) is the only option that closes the gap rather than narrowing it, and it needs no check whose answer can go stale. The cost, a process per hook, was the reason ADR 0014 gave against command hooks; 2 ms per hook is small next to a tool call. The issue's other question, what happens when the listener is not the daemon, has no case left.

### OD 2. The key that starts an agent

**Owner: (a), `a`.** (Draft ADR 0036.) It works in the list only, so it takes nothing from Neovim or the agent. #82 lets the user change it.

| Option | What it means for the user |
|---|---|
| (a) `a`, for agent | Easy to remember; vim's "append" has no meaning in a list |
| (b) `n`, for new | Clashes with vim's next match once `/` searches the list |
| (c) `o`, as vim opens a new line | Reads as "open", which `enter` already does for code |
| (d) `C`, as the prototype | Shift is one more key for the most common action |

### OD 3. Where an agent starts

**Owner: (b)**, against the recommendation of (a): `a` shows the folder first, filled in with the selected session's folder, or with the window's when the list is empty. `enter` starts there, or the user types another one. (D9, draft ADR 0036.)

| Option | What it means for the user |
|---|---|
| (a) The selected session's folder at once; with an empty list the folder in which `aphelion tui` opened the window | One key press. Another folder needs a session there or a window opened there |
| (b) Ask for the folder each time, filled in | Any folder at any time, and the user sees where the agent will run before it does, at the cost of a second key press and a line editor in the list |
| (c) Only for a selected session; an empty list says to start one in a terminal | Nothing to build, but a new user cannot start an agent in aphelion at all |

### OD 4. Starting for a ticket: a missing worktree and branch, and their names

**Owner: (a), a later ticket.** (Draft ADR 0036.)

| Option | What it means for the user |
|---|---|
| (a) Leave starting for a ticket to a later ticket | This change stays smaller; #60 puts tickets in the list first. Starting in a ticket's existing worktree already works by its folder |
| (b) Start in the ticket's worktree only when it exists | Needs the tickets in the list (#60) and a rule to find the worktree |
| (c) Create the worktree and branch, `<issue>-<slug>` under `.worktrees/` from `origin/main`, as proposed in the issue | aphelion writes branches and folders into the user's repository, and the names are this project's habits, which ADR 0033 keeps out of the product unless the user chooses them |

### OD 5. Flags for the started `claude`

**Owner: (a), nothing but the hooks.** (Draft ADR 0036.)

| Option | What it means for the user |
|---|---|
| (a) None but aphelion's hooks: `claude --settings <hooks>` in the folder, as the user would type `claude` there | The user's settings decide the permission mode, the model and the rest |
| (b) A permission mode chosen by aphelion, for example `acceptEdits` | Fewer prompts, but aphelion overrides the user's choice and widens what the agent may do |
| (c) Arguments the user sets for aphelion | Flexible, but needs a settings file of aphelion's, which #82 decides first |

### OD 6. The keys between the code and the agent

**Owner: (1), `alt-g`.** (Draft ADR 0037.) The owner first turned down (5), the recommendation of the first version: aphelion does not take one key of a pair and leave the other, and takes no function away from the programs in the window. So:

> **In an agent every key but aphelion's `alt` keys is the agent's.**

| Option | What it means for the user |
|---|---|
| (1) `alt-g` switches between the code and the agent, from either side. `ctrl-j` and `ctrl-k` are not used at all | One key, the same in both directions and in every mode. It works from a hanging Neovim too, because aphelion's tmux takes it before Neovim. Neovim and the agent lose `alt-g`, which none of them uses by default |
| (2) `alt-h`, `alt-j`, `alt-k` and `alt-l` move everywhere, between panes and splits | One way to move for the whole window. But people who bind these in their own tmux and run aphelion inside it lose them to that tmux, which takes them first. Neovim's own help suggests them for moving between windows (`:help terminal-input`), so users have them there as well. Four keys claimed instead of one |
| (3) No new key: `alt-w` to the list, and `ctrl-l` from there | Nothing to claim, but two presses each time. `ctrl-l` would also have to choose between two panes. It would go to the one that did not have the focus last, so where it goes would depend on where the user came from |
| (4) `ctrl-j` and `ctrl-k` both move, as in the prototype | The same keys in every pane, but Claude Code loses its new line and deleting to the end of the line |
| (5) Only `ctrl-k` moves, up to the code | Claude Code loses only deleting to the end of the line, but the keys no longer match |

What `alt-g` does in the other cases, so that it never needs a message:

- From the list it goes to the agent on screen. `ctrl-l` goes to the code.
- With no agent on screen, for example for a session started elsewhere, it does nothing.
- In an agent with no code above it, because its Neovim has ended, it does nothing. `enter` in the list opens the code again.
- In full screen it brings back the whole window and moves, as every change of the focus does.

**What the new keys take away.** #112 reviews all keys together once most of the window is built. Until then it asks each change to say what its keys do elsewhere. `a` works in the list only and takes nothing away. The two `alt` keys that this change adds have no default in the programs of the window (all checked on 2026-12-26):

| Program | Source | `alt-g` | `alt-n` |
|---|---|---|---|
| Claude Code | code.claude.com/docs/en/keybindings and /interactive-mode | No default. The keybindings page uses `meta+g` as its example of a key the user may bind to a command, so a user who copied it loses that. `ctrl-g`, a different key, opens the editor | No default |
| opencode | opencode.ai/docs/keybinds | No default. `ctrl+alt+g`, a different key, goes to the last message | No default. `ctrl+alt+n`, a different key, scrolls its key help |
| Neovim | `:help index` and the default mappings of 0.11.6 | No default. `<M-g>` appears only as an example of a mapping in `:help map-examples` | No default |
| tmux | `key-bindings.c` on master, and `list-keys` of 3.6 | Not bound in any table | Only after the prefix (next window with an alert), so nothing is lost |

aphelion's own tmux server has none of tmux's defaults; the last row is about the user's own tmux around it. A mapping that users made themselves for one of the two keys, in Neovim or in an agent, does not work in the window until #82 lets them move aphelion's.

ADR 0044, which the owner accepted on 2026-12-26 and which amends ADR 0022, decides the keys that move: `alt-w` to the list, `alt-g` between the code and the agent, and no `ctrl-j` or `ctrl-k`. `ctrl-h` and `ctrl-l` stay as #79 built them, in the list and in Neovim's normal mode.

### OD 7. How the code and the agent share the height

**Owner: (a), half each.** (Draft ADR 0037.)

| Option | What it means for the user |
|---|---|
| (a) Evenly: half each of the height above the key line, the agent getting the odd line | No new number. At 120x36 the code gets 16 lines and the agent 17, at 80x24 10 and 11 (tried on tmux 3.6). `alt-s` gives either the whole window |
| (b) 30 % for the agent, as in the prototype | A number picked for the prototype (its README, "Placeholder numbers"); a tall prompt is cut at 24 lines |
| (c) A fixed number of lines for the agent | A new number, wrong for every size but one |

### OD 8. What starting an ended agent again does

**Owner: (a), a new agent.** (D5, draft ADR 0036.) Resuming can come later with a key of its own.

| Option | What it means for the user |
|---|---|
| (a) A new agent, in the ended agent's place when the folder is kept | One rule for every start; the old conversation stays in Claude Code's history (`claude --resume`) |
| (b) Resume the ended conversation (`claude --resume <id>`) | The agent goes on where it stopped, but a second adapter-specific start, and resuming can surprise when the user wanted a fresh start |

### OD 9. Key lines that fit 80 columns

**Owner: one short text for every width of the terminal** (issue #10, comment of 2026-12-26 17:24; draft ADR 0037). No second, longer version, no cut line, no second line, and the smallest supported terminal stays 80 columns. With the new keys and #79's words, the list's line needed 108 columns and the code's 112.

| Focus in | Key line | Columns, with tmux's space |
|---|---|---|
| the list | `enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full` | 80 |
| the code | `ctrl-h ctrl-l splits and list (normal mode) · alt: w list g agent n next s full` | 80 |
| an agent | `alt: w list g code n next s full` | 33 |

aphelion's `alt` keys stand together at the end, after `alt:`, each as its letter and one word, which also shows the rule of ADR 0044. Every key of the pane is named, as ADR 0022 asks, and the key help (`?`) keeps the full words. The lines still come from the one key table through `KeyLine`, so the keyboard map shows the same, and the test for 80 columns holds for all three.

| Option | What it means for the user |
|---|---|
| (a) Name every key and let tmux cut the line with `…` | Below about 110 columns the last keys are hidden, against ADR 0022 |
| (b) Leave `alt-g` and `alt-n` out of the list's and the code's lines | Every line fits, but two keys are visible only in the key help or the agent's line |
| (c) Two lines while the focus is in the list or the code | Every key named, one line less for the panes |
| (d) A full text where it fits and a short one below | Two texts to keep right, and the line changes with the width |
| (e) One short text for every width (chosen) | Every key named in 80 columns; the words are shorter than before |

Both long lines are now full at 80 columns. The keys that #80 and #81 add (`d`, `alt-x`, `alt-z`, `ctrl-v`) find no room in them, so each needs a decision of its own then, which belongs to the review of all keys (#112).

## Risks / Trade-offs

- [Hooks from `--settings` stop the user's own hooks in `~/.claude/settings.json`, which was not tried] → tried for the project's settings (item 1 above); the owner's check with a real agent, named in tasks.md, covers the user's own before merging; no test may start one.
- [A user who sets `disableAllHooks` gets no hooks in aphelion's agents either] → aphelion does not override it, which would turn the user's own hooks back on; such sessions show what the registry and transcript say, and `docs/tui.md` says so.
- [A user who also pasted aphelion's `http` hooks gets each hook twice in the log] → both are recorded; the status rules read facts and repeat no state. `docs/daemon.md` says that agents started in the window need no pasted hooks.
- [A stalled daemon holds every hook of the agent until Claude Code's own hook timeout] → the same as for `http` hooks today; the daemon answers at once and writes one line.
- [`claude` on `PATH` is a script that starts the real program as a child instead of becoming it] → the session's `pid` is then not the pane's, so the session looks like one started elsewhere and the agent keeps its `agent open` row. The user can still reach and answer it. `docs/tui.md` says so.
- [A user turned on Claude Code's agent teams with `teammateMode` `auto`, which open teammates as tmux panes when Claude Code runs inside tmux (code.claude.com/docs/en/agent-teams, read 2026-12-26)] → the panes would open in aphelion's window beside the agent. Both settings are off by default. aphelion does not override them; `docs/tui.md` says so, and a fix is a ticket of its own.
- [The folder goes away between the check and the start] → tmux then starts the agent in the home folder (item 5 above). The moment is short, it needs the user's own folder to vanish in it, and Neovim has the same gap since #79. The agent's own screen shows its folder.
- [A terminal that does not mark pasted text] → a pasted line break arrives as `enter`, as in every program in that terminal, and can start one agent in the folder on the line.
- [The key line names `q` and `?` while letters are typed into the folder question] → as during the quit question; the question's last line names its own keys.
- [`alt-w` of #111 is a default key of Claude Code: it dismisses or restores the `ultracode` keyword in the prompt (code.claude.com/docs/en/keybindings, `chat:workflowKeywordToggle`, read 2026-12-26). The owner knows and accepts that (ADR 0044)] → inside the window Claude Code does not get it; Backspace right after the word dismisses it too.
- [`alt-g` in Neovim: Esc and a fast `g` could be taken for `alt-g`] → as with `alt-s`; tmux waits only 10 ms for the rest of a key (draft ADR 0023, "Server").
- [A small terminal leaves little room for code and agent] → OD 7, and `alt-s`.

## Migration Plan

One PR. Nothing changes for sessions started elsewhere or for pasted `http` hooks. Rollback is a revert; agents started by the window keep running in its tmux server until the user quits it.
