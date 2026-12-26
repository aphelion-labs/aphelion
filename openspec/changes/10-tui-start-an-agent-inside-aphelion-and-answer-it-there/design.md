# Design

## Context

See proposal.md for why. #79 built the window (draft ADRs 0023 and 0024): aphelion's own tmux server on `$XDG_RUNTIME_DIR/aphelion/tmux.sock`, the list in pane `aphelion:0.0`, the opened session's Neovim beside it, and each other Neovim parked in a hidden tmux window. Keys come from one table (`internal/window/keys.go`). Quitting asks every Neovim for unsaved files, then ends each by `:qa!` and by its process id, then the tmux session. The list reads only the hub, and matches open code to a session by `pid`, folder and machine (`internal/tui/code.go`, `successor`).

The daemon receives Claude Code `http` hooks on `127.0.0.1:18787` with no authentication (ADR 0014), checks the `Host` header (draft ADR 0027) and the hook log folder (draft ADR 0026). No `aphelion install` exists yet (#11); `docs/daemon.md` tells users to paste seven hooks by hand: `PreToolUse`, `PermissionRequest`, `PostToolUse` and `PostToolUseFailure` for every tool, `Notification` for `permission_prompt|idle_prompt|agent_needs_input`, `Stop` and `UserPromptSubmit`. Nothing in the feed says who started a session, and nothing needs to: the window knows its own panes.

Order (owner, issue #10): #94, the hook log folder checked while the daemon runs, is merged before this is built. #105 changes quitting, and the quit question of this change builds on it.

## Goals / Non-Goals

**Goals:**

- The issue's acceptance criteria, with no number that someone picked (ADR 0001).
- Starting an agent works in any folder, without git, a branch or a ticket (ADR 0033).
- The agents aphelion starts never send hook data to a program that is not aphelion's daemon.
- How an agent is started belongs to its adapter; the window and the hub stay agent-neutral (ADR 0009, ADR 0013).

**Non-Goals:**

- Starting for a ticket in its worktree (OD 4 recommends a later ticket; it needs #60).
- Jumping to a session started in another terminal (#83).
- Several sessions side by side, `alt-x` and `alt-z` (#81). Keys the user can change (#82): every new key goes into the one key table, which #82 makes changeable.
- `aphelion install` and hooks for sessions started elsewhere (#11). OD 1's answer shapes #11 too.
- Any change to the feed or the hub.

## What was tried and what was read

The owner asked that the uncertain parts be tried with a stand-in program before they are written down, and that no real agent be started. None was.

1. **Do hooks given with `--settings` add to the user's own?** Read, not tried: only Claude Code itself could show it, and starting it would start a real agent. Claude Code's hooks reference says "Hook entries merge across settings levels rather than replacing each other" and that one handler defined in several files runs once; its settings page puts "command line arguments" (`--settings`) between managed and local settings and says lists merge (code.claude.com/docs/en/hooks, "Hook locations"; /settings, "Settings precedence"; checked 2026-12-26). The hooks text names user, project and local settings, not `--settings` by name. What can stop aphelion's hooks: a user `disableAllHooks: true` (the value after precedence wins), managed `allowManagedHooksOnly`, and `--bare` or `--safe-mode`. `allowedHttpHookUrls` would also apply to `http` hooks, but not to the `command` hooks recommended in OD 1. The owner's check with a real agent, named in tasks.md, confirms it before merging.
2. **What happens to a waiting question when the window closes?** Tried with a stand-in that prints `Allow edit of main.go? [y/n]` and reads a line, in a tmux server started the way `internal/window` starts it, on tmux 3.6. A SIGHUP to the tmux client, closing the terminal's pty, and `detach-client` each left the server and the stand-in running, with the question on screen; the pane got no SIGHUP, because its terminal belongs to the server. A new `attach-session` showed the question, and `y` answered it. `kill-session`, the window's quit, ended a plain `read` but left a stand-in that handles SIGHUP running, with its child: tmux signals only the pane's first process. Quitting therefore ends agents by process id, as it already does Neovims (D6).
3. **How can aphelion tell that the listener on the port is its own daemon?** Tried on Linux: `/proc/net/tcp` gives the listening socket's owner `uid` for every account, and for the user's own processes the inode leads to `/proc/<pid>/exe`; for another account's listener the `uid` is visible and the process is not. Any check made before starting is a check at one moment: the daemon can stop later, and any account may then bind 18787 (Linux lets unprivileged accounts bind ports from 1024). Claude Code would then send every later hook body, with prompts and tool input, to that program. A `command` hook that runs the aphelion binary, which connects to a Unix socket in the hub's folder (mode 0700, checked by the window and the daemon), cannot reach another account at all; `SO_PEERCRED` on that socket gave the caller's `uid` and `pid`. A static Go program that connects to such a socket, sends a JSON body and reads the answer took about 1.6 ms per run, and the real `aphelion --version` about 2.3 ms (20 runs each, megatron, 2026-12-26). OD 1 builds on this.
4. **What a second account or program on the machine could do.** The TCP port: send forged hooks to the daemon (no authentication, ADR 0014), or receive every hook while the daemon is down. The sockets: none, while their folder is the user's with mode 0700, which the window checks (draft ADR 0023) and tmux before 3.3 relies on. The started command line: `/proc/<pid>/cmdline` of every process is readable by every account on megatron (`/proc` has no `hidepid`), so nothing secret and no text of the user's goes on an agent's command line; aphelion's `--settings` holds only the hook command. Names and folders come from outside: given to `tmux new-window -c` as an argument, a folder named `a;rm -rf x` was safe, and given as a shell string it ran `rm`; a folder containing `#{pane_id}` was expanded by `-c`, which #79's option for the folder already avoids. The agent is therefore started as an argument list with no shell, its folder through that option, and no session text on its command line (D7).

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
 ctrl-k code · alt-n next waiting · alt-s full screen
```

Rules the drawing follows: the list's width and details are #79's; the agent's title is the session's name and the word `agent`, cleaned and with `#` doubled as the code's title is; the agent's place is as wide as the code; the key line is grey and names only what aphelion claims in the agent's pane.

## Decisions

### D1. The adapter says how its agent starts; the window knows its agents by process id (draft ADR 0036)

`internal/session` gets an agent-neutral interface through which a source offers to start its agent: given a folder and the path of the hook command, it returns the program and its arguments. The Claude Code adapter implements it; `cmd/aphelion` hands it to the window, so no window or TUI package imports an adapter (ADR 0013). The window starts the program in a new tmux pane, as an argument list with no shell, with `respawn-pane` as it starts Neovim, so the pane's first process is the agent and tmux's `pane_pid` is the agent's process id. The pane stores that id and the folder in pane options, as code panes do. A session of this machine whose `pid` is the agent's process id is that agent's session; on `/clear` the process stays, so the agent follows it without a rule of its own, and the code follows by #79's rule. The feed gets no new field.

Rejected: choosing the session id with `--session-id` (a Claude Code flag in the window, and `/clear` changes the id); a feed field that marks sessions aphelion started (the hub and every client would carry it, and only this window can know it).

### D2. An agent waits with its code (draft ADR 0037)

A started agent's pane lives in the same hidden tmux window as its session's Neovim, below it. Showing a session moves both, so code and agent never belong to different sessions; the list still moves every pane (draft ADR 0023). A session started elsewhere has no agent pane: its code fills the right side as today. When the user ends the Neovim of a session whose agent runs, the agent takes the code's place, and `enter` starts a new Neovim above it.

### D3. A started agent keeps a row (draft ADR 0037)

As open code does (draft ADR 0024), an agent of the window whose session the hub does not list, also when no daemon runs or before its first registry entry, keeps a row, grey and after every session. It reads `agent open`, because aphelion knows only that the process runs and makes up no status (ADR 0008); its name is the last element of its folder until a session takes it. `enter` and `alt-n` reach it.

### D4. `alt-n` and its messages (draft ADR 0037)

`alt-n` is a key of aphelion's tmux server, so it works in every pane and every Neovim mode; Claude Code has no default for it (keybindings page, checked 2026-12-26). It takes the sessions in the list's order whose status begins with `waiting`, starts after the session whose code is on screen, else after the selected one, and wraps round. For a session with an agent of the window, it shows the code and the agent and moves the focus to the agent. For a waiting session started elsewhere, it shows the code and says that the session is answered in its own terminal. With no session waiting it says so. In full screen it first brings back the whole window. Messages go in place of the key line until the next key, with tmux's `display-message -d 0`, so no time is chosen (whether 3.2, the oldest tmux, has `-d` is checked against draft ADR 0025's table in task 4.4).

### D5. An agent that ended keeps its last screen (draft ADR 0037)

The agent's pane keeps its last screen after the agent ends (tmux's `remain-on-exit`), and its title adds `ended`, so the user can read why it ended. The row says what the hub says, `exited` while the daemon lists it. The start key on that session starts a new agent in the same place (OD 8). Nothing starts by itself.

### D6. Quitting ends agents by process id (draft ADR 0037)

The quit question names each running agent with its session and status, after the unsaved files and before open code. `y` ends each agent by its process id after the Neovims, then the tmux session, so nothing of the window runs afterwards (tried: `kill-session` alone leaves an agent that handles SIGHUP). How it is ended, and in which order with #105's change to Neovims, follows #105.

### D7. Nothing from outside goes through a shell or onto a command line (draft ADR 0036)

The agent is started as an argument list after `--`, its folder through the pane option of #79's `respawn-pane -c`, and no session name, folder or id on its command line. The `--settings` value is JSON made by aphelion with the hook command in it. Claude Code runs a `command` hook through a shell, so the hook command is the absolute path of the running aphelion binary in single quotes, each `'` in it written `'\''`, followed by aphelion's own words. The program to start is found on `PATH` as the user's shell would; when it is missing, the list says so and starts nothing.

## Open decisions

Each lists the workable options with what they mean for the user, and one recommendation. The owner decides on the pull request. Until then, the delta specs follow each recommendation and say so.

### OD 1. How aphelion checks that the listener is its own daemon, and what happens when it is not

| Option | What it means for the user |
|---|---|
| (a) Before starting, ask the hub over its socket for the daemon's hook address; start with `http` hooks only when the daemon says that it holds it, otherwise start without hooks and say so | Nothing new to run. A daemon that stops later leaves the port free, and a program that takes it gets every later prompt and tool input of that agent |
| (b) Before starting, read who listens on the port (`/proc/net/tcp`, `lsof` on macOS); start with `http` hooks only when the listener is the user's own aphelion daemon | The same gap as (a), Linux and macOS each need their own code, and the window reads the system's sockets |
| (c) No port for these agents: a `command` hook runs `aphelion hook claude-code`, which sends the hook to the daemon over a Unix socket in the hub's folder. Without a daemon the hook goes nowhere and the agent works on | No program of another account can ever receive a hook, and there is nothing to check before starting. Each hook starts the aphelion binary, about 2 ms (tried). Hooks sent while no daemon runs are lost, as today (ADR 0014). Amends ADR 0014 for these agents, and #11 can use the same command |
| (d) As (a) or (b), and the hooks carry a secret token in a header | Stops forged hooks reaching the daemon, but not a stranger receiving prompts: the stranger gets the token too, and the agent's own tools can read it from its environment |

**Recommendation: (c)** (draft ADR 0035). It is the only option that closes the gap rather than narrowing it, and it needs no check whose answer can go stale. The cost, a process per hook, was the reason ADR 0014 gave against command hooks; 2 ms per hook is small next to a tool call. The issue's other question, what happens when the listener is not the daemon, has no case left: a Unix socket in a folder of mode 0700 can only be the user's own.

### OD 2. The key that starts an agent

Taken: `enter`, `j`, `k`, `g`, `G`, `/`, `?`, `q`, `d`, `ctrl-v`, `ctrl-h/j/k/l`, `alt-n`, `alt-s`, `alt-x`, `alt-z` (#79, #80, #81). The key works in the list only, so it takes nothing from Neovim or the agent.

| Option | What it means for the user |
|---|---|
| (a) `a`, for agent | Easy to remember; vim's "append" has no meaning in a list |
| (b) `n`, for new | Clashes with vim's next match once `/` searches the list |
| (c) `o`, as vim opens a new line | Reads as "open", which `enter` already does for code |
| (d) `C`, as the prototype | Shift is one more key for the most common action |

**Recommendation: (a) `a`.** #82 lets the user change it.

### OD 3. Where an agent starts when no session is selected

Found while designing: the issue names the selected session's folder, but a first start has no session.

| Option | What it means for the user |
|---|---|
| (a) The folder in which `aphelion tui` opened the window | `cd project && aphelion tui`, then `a`, works with nothing listed. A window opened elsewhere starts there |
| (b) Ask for a folder each time, filled in with the selected session's folder | Any folder at any time, at the cost of a line editor in the list and a key press more |
| (c) Only for a selected session; an empty list says to start one in a terminal | Nothing to build, but a new user cannot start an agent in aphelion at all |

**Recommendation: (a)** for an empty list, and the selected session's folder otherwise; (b) can follow with its own key if people need other folders.

### OD 4. Starting for a ticket: a missing worktree and branch, and their names

| Option | What it means for the user |
|---|---|
| (a) Leave starting for a ticket to a later ticket | This change stays smaller; #60 puts tickets in the list first. Starting in a ticket's existing worktree already works from a session in that folder |
| (b) Start in the ticket's worktree only when it exists | Needs the tickets in the list (#60) and a rule to find the worktree |
| (c) Create the worktree and branch, `<issue>-<slug>` under `.worktrees/` from `origin/main`, as proposed in the issue | aphelion writes branches and folders into the user's repository, and the names are this project's habits, which ADR 0033 keeps out of the product unless the user chooses them |

**Recommendation: (a).** The owner allowed it on the issue ("may be its own later ticket if that keeps this one small"), and #60 is open.

### OD 5. Flags for the started `claude`

| Option | What it means for the user |
|---|---|
| (a) None but aphelion's hooks: `claude --settings <hooks>` in the folder, as the user would type `claude` there | The user's settings decide the permission mode, the model and the rest |
| (b) A permission mode chosen by aphelion, for example `acceptEdits` | Fewer prompts, but aphelion overrides the user's choice and widens what the agent may do |
| (c) Arguments the user sets for aphelion | Flexible, but needs a settings file of aphelion's, which #82 decides first |

**Recommendation: (a).** aphelion changes nothing of the user's setup (ADR 0022), and (c) can come with #82.

### OD 6. `ctrl-j` and `ctrl-k` in the agent

Claude Code uses `ctrl-j` for a new line and `ctrl-k` to delete to the end of the line; `ctrl-h` is its backspace in terminals that send `^H` (code.claude.com/docs/en/keybindings and /interactive-mode, checked 2026-12-26). In Neovim, aphelion's `ctrl-j` and `ctrl-k` act in normal mode only, as `ctrl-h` and `ctrl-l` do, so Neovim loses nothing that matters there.

| Option | What it means for the user |
|---|---|
| (a) In the agent, `ctrl-j` and `ctrl-k` move, as in the prototype | Claude Code loses both: a new line then needs `\` and enter, or shift-enter where the terminal sends it; delete to the end of the line is gone |
| (b) In the agent, only `ctrl-k` moves, up to the code; `ctrl-j`, `ctrl-h` and `ctrl-l` stay Claude Code's | The agent is the lowest pane, so nothing is lost by leaving `ctrl-j`. Claude Code loses only delete to the end of the line. The list is reached by `ctrl-k` and then `ctrl-h` |
| (c) No `ctrl` key in the agent; another key leaves it, for example an `alt` key | Claude Code loses nothing, at the cost of one more key to claim and learn |

**Recommendation: (b).** It keeps the new line and the backspace, and costs one editing key that has no other binding in Claude Code.

### OD 7. How the code and the agent share the height

| Option | What it means for the user |
|---|---|
| (a) Evenly: half each of the height above the key line, the agent getting the odd line | No new number. At 80x24 each gets about eleven lines, enough for a Claude Code permission prompt |
| (b) 30 % for the agent, as in the prototype | A number picked for the prototype (its README, "Placeholder numbers"); a tall prompt is cut at 24 lines |
| (c) A fixed number of lines for the agent | A new number, wrong for every size but one |

**Recommendation: (a).** `alt-s` gives either the whole window when one needs more.

### OD 8. What starting an ended agent again does

| Option | What it means for the user |
|---|---|
| (a) A new agent in the same folder, in the ended agent's place | One rule for every start; the old conversation stays in Claude Code's history (`claude --resume`) |
| (b) Resume the ended conversation (`claude --resume <id>`) | The agent goes on where it stopped, but a second adapter-specific start, and resuming can surprise when the user wanted a fresh start |

**Recommendation: (a).** Resuming can come later with a key of its own.

## Risks / Trade-offs

- [Claude Code does not merge `--settings` hooks as its documentation says, and the user's own hooks stop running] → the owner's check with a real agent, named in tasks.md, before merging; no test may start one.
- [A user who sets `disableAllHooks` gets no hooks in aphelion's agents either] → aphelion does not override it, which would turn the user's own hooks back on; such sessions show what the registry and transcript say, and `docs/tui.md` says so.
- [A user who also pasted aphelion's `http` hooks gets each hook twice in the log] → both are recorded; the status rules read facts and repeat no state. `docs/daemon.md` says that agents started in the window need no pasted hooks.
- [A stalled daemon holds every hook of the agent until Claude Code's own hook timeout] → the same as for `http` hooks today; the daemon answers at once and writes one line.
- [The agent outlives quitting when it handles SIGHUP] → ended by process id (D6), tried with a stand-in.
- [`ctrl-k` no longer deletes to the end of the line in Claude Code] → OD 6; #82 lets the user move the key.
- [A small terminal leaves little room for code and agent] → OD 7, and `alt-s`.

## Migration Plan

One PR. Nothing changes for sessions started elsewhere or for pasted `http` hooks. Rollback is a revert; agents started by the window keep running in its tmux server until the user quits it.
