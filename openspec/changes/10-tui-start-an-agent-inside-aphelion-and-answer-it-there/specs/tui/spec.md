## ADDED Requirements

### Requirement: One key starts an agent

`a` in the list SHALL start an agent in the selected session's folder `cwd`, or, when the list has no session, in the folder in which `aphelion tui` opened the window (Open decisions OD 2 and OD 3, design.md: this text follows their recommendations). Starting SHALL work in any folder, without git, a branch or a ticket (ADR 0033). Starting for a ticket in that ticket's worktree is not part of this change (Open decision OD 4, design.md: this text follows its recommendation).

#### Scenario: Start in a session's folder

- **WHEN** session A with `cwd` `/src/app` is selected and the user presses `a`
- **THEN** a new `claude` process runs with `/src/app` as its working folder, in a pane below a Neovim in `/src/app`, and the focus is in the agent

#### Scenario: Start with an empty list

- **WHEN** the user ran `aphelion tui` in `/src/new`, the hub lists no session and the user presses `a`
- **THEN** a new `claude` process runs with `/src/new` as its working folder

#### Scenario: A folder without git

- **WHEN** the selected session's `cwd` is a folder that is not in a git repository and the user presses `a`
- **THEN** the agent starts in that folder, and the window names no missing repository, branch or ticket

### Requirement: The adapter says how its agent starts

The agent SHALL be the one of the selected session's adapter, Claude Code for every session today and for an empty list, and SHALL start as that adapter says (ADR 0009, ADR 0013). It SHALL get no flag other than aphelion's hooks, so the user's own settings decide the rest (Open decision OD 5, design.md: this text follows its recommendation).

#### Scenario: Only the hooks

- **WHEN** the user starts an agent with `a`
- **THEN** the stand-in for `claude` receives `--settings` with aphelion's hooks as its only flag, and no other argument

### Requirement: A start that cannot happen says why

When the selected session runs on another machine, its folder does not exist or the agent's program is not on `PATH`, `a` SHALL say so, naming the machine, the folder or the program, and start nothing. The message SHALL stay in the list's pane until the next key.

#### Scenario: No agent program

- **WHEN** `claude` is not on `PATH` and the user presses `a`
- **THEN** the list's pane says that `claude` was not found, and no process and no pane is started

#### Scenario: Folder gone

- **WHEN** the selected session's `cwd` does not exist and the user presses `a`
- **THEN** the list's pane names the folder and says that it is gone, and nothing is started

### Requirement: aphelion starts no agent without a key press

The window SHALL start an agent only when the user presses the start key. Opening the window, attaching to it again, the hub's lists, a session that waits or ends, and an agent that ends SHALL NOT start one.

#### Scenario: Nothing starts by itself

- **WHEN** the window is opened, closed and opened again, the hub sends lists in which sessions start, wait and end, an agent of the window ends, and the user presses no key
- **THEN** the window started no agent process

### Requirement: The agent stands below its code

While a session with an agent of the window is shown, its agent SHALL stand below its code, as wide as the code. The code and the agent SHALL share the height above the key line evenly, the agent taking the odd line (Open decision OD 7, design.md: this text follows its recommendation). A session started elsewhere SHALL have no agent pane, and its code SHALL take the whole height as before.

#### Scenario: 120 by 36

- **WHEN** the window is 120 by 36 and the code and agent of a session started with `a` are shown
- **THEN** the code and the agent are each between 16 and 18 lines high, they differ by at most one line, and the agent is not the shorter

#### Scenario: A session started elsewhere

- **WHEN** the user presses `enter` on a session that the window did not start
- **THEN** its code takes the whole height beside the list and no agent pane is shown

### Requirement: The agent's title names its session

The line above the agent SHALL show the name of its session and that it is the agent, cleaned as the requirement "Text from sessions cannot control the terminal" says, with each `#` shown as written, and shortened at the right with `…` when it does not fit. Until the hub lists the agent's session, it SHALL show the last element of the agent's folder. When the agent has ended, it SHALL say so.

#### Scenario: Title

- **WHEN** the agent of session `review-53` is shown
- **THEN** the line above it shows `review-53` and `agent`

#### Scenario: Ended

- **WHEN** the agent of session `review-53` has ended
- **THEN** the line above it shows `review-53` and `ended`

### Requirement: An agent is the session of its process

The window SHALL know an agent's session as the session of this machine whose `pid` is the agent's process id. An agent started with `a` SHALL appear in the list as soon as the hub lists that session, and SHALL keep belonging to it when the agent gives its process a new session, as Claude Code does on `/clear`. The feed SHALL NOT change for this (ADR 0009).

#### Scenario: A new agent appears

- **WHEN** the user starts an agent with `a` and the hub then lists a session whose `pid` is that agent's process id
- **THEN** the list shows that session, and `enter` on it shows the code and the agent that were started

#### Scenario: /clear

- **WHEN** the agent of session A, process 4101, gets a new session B with `pid` 4101 and the same `cwd`
- **THEN** `enter` on B shows A's agent and code, and no process was started

### Requirement: A started agent keeps a row

While the hub does not list the session of a running agent of the window, also when no daemon runs and before its first listing, the list SHALL show a row for it, grey, after every session, reading `agent open` in place of a status, because aphelion knows only that the process runs (ADR 0008). Its name SHALL be the name its session had, or the last element of its folder. `enter` and `alt-n` SHALL reach it, and the row SHALL go when the agent's pane closes.

#### Scenario: No daemon

- **WHEN** no daemon runs and the user starts an agent with `a` in `/src/app`
- **THEN** the list shows a row `app` reading `agent open`, and `enter` on it shows that agent

### Requirement: Enter shows a session's agent with its code

`enter` on a session with an agent of the window SHALL show its code and its agent below it and move the focus to the code. When the session's Neovim has ended, it SHALL start a new Neovim above the agent.

#### Scenario: Open

- **WHEN** session A has an agent of the window and the user presses `enter` on A
- **THEN** A's code and A's agent are shown, and the code has the focus

### Requirement: Each started agent keeps running out of sight

Each agent of the window SHALL keep running, out of sight together with its session's code, while another session is shown, until it ends or the user quits the window. Showing another session SHALL NOT end, restart or send a key to it. aphelion SHALL NOT type into an agent at any time (ADR 0022).

#### Scenario: Switch and back

- **WHEN** session A's agent waits on a question and the user opens session B and then A again
- **THEN** A's agent shows the same question, its process id did not change, and no key was sent to it

### Requirement: The agents aphelion starts report to the daemon by themselves

Every agent that the window starts SHALL be given aphelion's hooks on its own command line, for Claude Code with `--settings`, so that its questions and permission prompts read `waiting: question` and `waiting: permission` without `aphelion install` (#11). The hooks SHALL be the seven of `docs/daemon.md`, each a `command` hook that runs `aphelion hook claude-code` (daemon requirement "The hook command forwards each hook"; Open decision OD 1, design.md: this text follows its recommendation).

#### Scenario: The seven hooks

- **WHEN** the user starts an agent with `a`
- **THEN** its `--settings` holds `command` hooks for `PreToolUse`, `PermissionRequest`, `PostToolUse` and `PostToolUseFailure` for every tool, `Notification` for `permission_prompt|idle_prompt|agent_needs_input`, `Stop` and `UserPromptSubmit`, and no other hook

#### Scenario: A question without install

- **WHEN** no hook of aphelion's is in any Claude Code settings file, the user starts an agent with `a`, and a stand-in for the agent sends a `PreToolUse` hook for `AskUserQuestion` the way the given settings say
- **THEN** the session reads `waiting: question` in the list

#### Scenario: A permission prompt without install

- **WHEN** a stand-in agent started with `a` sends a `PermissionRequest` hook for `Bash` the way the given settings say
- **THEN** the session reads `waiting: permission` in the list

### Requirement: The user's agent settings stay as they are

aphelion SHALL NOT create, change or delete any file of the agent's settings, of the user's or of a project's, and SHALL NOT turn off or replace any hook of the user's. aphelion's hooks SHALL add to the user's own (ADR 0022).

#### Scenario: The user's settings unchanged

- **WHEN** the user's Claude Code settings hold a hook of their own and the user starts an agent with `a`
- **THEN** every file under the user's Claude Code folder and the project's `.claude` folder is byte for byte as before, and the agent's `--settings` holds only aphelion's hooks

### Requirement: Nothing from outside reaches the agent's command line

The window SHALL start an agent as an argument list with no shell, and its folder SHALL reach tmux only as the requirement "Text from sessions is only text to tmux" says. No session name, folder, id or other text from the hub SHALL be on the agent's command line, which other accounts on the machine can read. The hook command in the agent's settings SHALL be the absolute path of the aphelion binary, quoted so that a shell reads it as one word, followed by aphelion's own words.

#### Scenario: A folder with shell characters

- **WHEN** the selected session's `cwd` is a folder named `a;touch pwned` and the user presses `a`
- **THEN** the agent's working folder is that folder, and no file `pwned` exists

#### Scenario: A binary path with a quote

- **WHEN** the aphelion binary is at `/opt/it's here/aphelion` and a stand-in agent runs the hook command of its settings through `sh -c`
- **THEN** that binary runs with the arguments `hook` and `claude-code`

### Requirement: alt-n goes to the next agent that waits

`alt-n` SHALL work in the list, in Neovim in every mode and in an agent (ADR 0022). It SHALL take the sessions whose status begins with `waiting`, in the list's order, starting after the session whose code is shown, or after the selected session when no code is shown, and wrapping round. For a session with an agent of the window, it SHALL show that session's code and agent and move the focus to the agent. In full screen it SHALL first bring back the whole window.

#### Scenario: Twice

- **WHEN** sessions A and B, both started with `a`, wait in that order in the list, the code of neither is shown, the selected session is above A, the focus is in Neovim in insert mode, and the user presses `alt-n` twice
- **THEN** after the first press A's agent has the focus, and after the second B's agent has the focus

#### Scenario: From an agent

- **WHEN** A's agent has the focus and session B, started with `a`, waits
- **THEN** `alt-n` moves the focus to B's agent

### Requirement: alt-n on a session started elsewhere says where it is answered

When the next waiting session has no agent of the window, `alt-n` SHALL show its code, as `enter` would, and say that the session is answered in its own terminal. When nothing waits, `alt-n` SHALL say so and change nothing else. A message of `alt-n` SHALL stand in place of the key line until the next key, with no time chosen (ADR 0001).

#### Scenario: Started elsewhere

- **WHEN** the only waiting session C was started in another terminal and the user presses `alt-n`
- **THEN** C's code is shown, no agent pane is shown, and the window says that C is answered in its own terminal

#### Scenario: Nobody waits

- **WHEN** no session's status begins with `waiting` and the user presses `alt-n`
- **THEN** the window says that no session waits, and the panes and the focus do not change

### Requirement: ctrl-j and ctrl-k move between the code and the agent

In Neovim's normal mode, `ctrl-j` SHALL move to Neovim's split below, and from the lowest split to the agent when one is shown; `ctrl-k` SHALL move to the split above. aphelion SHALL add these two keys to the Neovims it starts, in normal mode only, after the user's configuration has loaded. In the agent, `ctrl-k` SHALL move to the code, and every other key, `ctrl-j`, `ctrl-h` and `ctrl-l` among them, SHALL go to the agent (Open decision OD 6, design.md: this text follows its recommendation).

#### Scenario: Down and up

- **WHEN** a session's code and agent are shown, Neovim has one window in normal mode, and the user presses `ctrl-j` and then `ctrl-k`
- **THEN** after the first press the agent has the focus, and after the second the code has it

#### Scenario: New line in the agent

- **WHEN** the agent has the focus and the user presses `ctrl-j`
- **THEN** the agent receives `ctrl-j` and the focus stays in the agent

#### Scenario: Insert mode

- **WHEN** Neovim is in insert mode and the user presses `ctrl-j`
- **THEN** the focus stays in Neovim and Neovim handles the key as it would without aphelion

### Requirement: An agent that ended keeps its last screen

When an agent of the window ends, its pane SHALL keep its last screen and its title SHALL say that it ended; the row SHALL show what the hub says, `exited` while the daemon lists it. `a` on that session SHALL start a new agent in the same folder, in the ended agent's place (Open decision OD 8, design.md: this text follows its recommendation).

#### Scenario: Ended and started again

- **WHEN** the agent of session A ends with a last line `bye` and the user then presses `a` on A
- **THEN** before the key the pane showed `bye` and its title said `ended`, and after it a new agent process runs in A's folder in that place

## MODIFIED Requirements

### Requirement: Keys

`j` and the down arrow SHALL select the next session, `k` and the up arrow the previous one, `enter` SHALL open the selected session's code, `a` SHALL start an agent, `ctrl-l` SHALL move to the code, `alt-n` SHALL go to the next agent that waits, `alt-s` SHALL show the list over the whole window and back, `?` SHALL show and hide the key help, and `q` and `ctrl+c` SHALL quit; the requirements below say how. Owner decision, issue #9, 2026-12-25: the list answers to no other key; issue #79 adds `enter`, `ctrl-l` and `alt-s` (ADR 0022), and issue #10 adds `a` (Open decision OD 2, design.md: this text follows its recommendation) and `alt-n` (ADR 0022).

#### Scenario: Other keys do nothing

- **WHEN** the list is open and the user presses `g`, `G` or `/`
- **THEN** the screen does not change

#### Scenario: Leave

- **WHEN** the list is open, the code of no session was opened, no agent was started, and the user presses `q`
- **THEN** the program exits with status 0 and the terminal leaves the alternate screen

#### Scenario: Selection at the end

- **WHEN** the last session is selected and the user presses `j`
- **THEN** the last session stays selected

### Requirement: The key help lists every active key

The key help SHALL list every key the TUI answers to on the screen it was opened from, each with what it does, and no key it does not answer to.

#### Scenario: Help is complete

- **WHEN** the user presses `?` on the session list
- **THEN** the help lists `j`, `k`, the arrows, `enter`, `a`, `ctrl-l`, `alt-n`, `alt-s`, `?`, `q` and `ctrl+c`, and no other key

### Requirement: Without code the list takes the whole window

While no code and no agent is shown, the list's pane SHALL take the whole window above the key line (owner decision, issue #79, 2026-12-25, OD 1 of design.md). When the shown session's Neovim ends while its agent runs, the agent SHALL take the code's place.

#### Scenario: No code open

- **WHEN** the window opens for the first time
- **THEN** the list's pane takes the whole width of the window, from its first line to the line above the key line

#### Scenario: The code ended

- **WHEN** the user ends the Neovim beside the list and the session has no agent of the window
- **THEN** the list's pane takes the whole window again, from its first line to the line above the key line

#### Scenario: The code ended beside an agent

- **WHEN** the user ends the Neovim of a session whose agent of the window runs
- **THEN** the agent takes the whole height beside the list

### Requirement: alt-s is full screen and back

`alt-s` SHALL show the pane with the focus over the whole window, except the key line, and `alt-s` again SHALL bring back the window as it was. It SHALL work in the list, in Neovim in every mode and in an agent (ADR 0022). Moving the focus to another pane SHALL bring back the whole window.

#### Scenario: Full screen and back

- **WHEN** the code has the focus, Neovim is in insert mode and the user presses `alt-s` twice
- **THEN** after the first press the code fills the window above the key line, and after the second the list and the code are side by side as before

#### Scenario: Leaving full screen by moving

- **WHEN** the code fills the window and the user presses `ctrl-h` in Neovim's leftmost split in normal mode
- **THEN** the list and the code are side by side and the list has the focus

#### Scenario: The agent in full screen

- **WHEN** an agent has the focus and the user presses `alt-s`
- **THEN** the agent fills the window above the key line and receives no key

### Requirement: The key line names the keys of the pane with the focus

With the focus in the list, the key line SHALL name `enter`, `a`, `ctrl-l`, `alt-n`, `alt-s`, `?` and `q`. With the focus in the code, it SHALL name `ctrl-h`, `ctrl-j`, `ctrl-k`, `ctrl-l`, `alt-n` and `alt-s`, and say that the `ctrl` keys work in normal mode. With the focus in an agent, it SHALL name `ctrl-k`, `alt-n` and `alt-s`.

#### Scenario: Focus in the list

- **WHEN** the list has the focus
- **THEN** the last line of the window names `enter`, `a`, `ctrl-l`, `alt-n`, `alt-s`, `?` and `q`

#### Scenario: Focus in the code

- **WHEN** the code has the focus
- **THEN** the last line names `ctrl-h`, `ctrl-j`, `ctrl-k`, `ctrl-l`, `alt-n` and `alt-s`, says normal mode, and does not name `enter`

#### Scenario: Focus in an agent

- **WHEN** an agent has the focus
- **THEN** the last line names `ctrl-k`, `alt-n` and `alt-s`, and does not name `ctrl-j` or `enter`

### Requirement: Closing the terminal closes nothing

When the terminal that shows the window closes, the window's tmux server, its Neovims and their unsaved edits, and its agents SHALL keep running, and `aphelion tui` SHALL show that same window again, with the same code and agent on screen (ADR 0022). An agent that waits on a question or a permission SHALL still wait, and the user SHALL be able to answer it after `aphelion tui`. When `aphelion tui` runs while the window is open in another terminal, both terminals SHALL show the same window.

#### Scenario: Back after closing the terminal

- **WHEN** session A's code is open with an unsaved edit, the terminal is closed, and the user runs `aphelion tui` in a new terminal
- **THEN** the window shows A's code with the unsaved edit, and no Neovim was started again

#### Scenario: A waiting agent survives

- **WHEN** a stand-in agent started with `a` shows a question and waits for a line, the terminal is closed, the user runs `aphelion tui` in a new terminal and answers `y` in the agent
- **THEN** the agent's process id did not change, it shows the question before the answer, and it receives `y`

### Requirement: Quitting asks and closes everything

`q` and `ctrl+c` in the list SHALL quit. When no Neovim and no agent of the window runs, they SHALL close the window at once. Otherwise they SHALL first name each file with an unsaved edit together with its session, then each running agent with its session and status, then name the sessions whose code is open, and ask. `y` SHALL then close every Neovim of the window, throwing away its unsaved edits, end every agent of the window by its process, and then close the window; any other key SHALL close the question and keep everything (ADR 0022).

#### Scenario: An unsaved edit

- **WHEN** session A's Neovim has an unsaved edit in `internal/hub/hub.go` and the user presses `q` in the list
- **THEN** the list's pane names A and `hub.go` and asks, and every Neovim keeps running until the user answers

#### Scenario: A running agent

- **WHEN** session A's agent, started with `a`, is `working` and the user presses `q` in the list
- **THEN** the list's pane names A's agent and `working` and asks, and the agent keeps running until the user answers

#### Scenario: An agent that ignores hangup

- **WHEN** a stand-in agent started with `a` ignores SIGHUP and the user presses `q` and then `y`
- **THEN** that agent's process no longer runs

#### Scenario: Keep working

- **WHEN** the question is shown and the user presses `n`
- **THEN** the question closes, and every Neovim, every agent and the unsaved edit are still there

#### Scenario: Nothing open

- **WHEN** the code of no session was opened, no agent was started, and the user presses `q`
- **THEN** the window closes without a question

### Requirement: An editor the user ends leaves its place

When the user ends the Neovim that is on screen, for example with `:q`, its pane SHALL close and the list SHALL take the whole window, unless the session's agent of the window runs, which then takes the code's place. A later `enter` on that session SHALL start a new Neovim for it. A Neovim that ends out of sight SHALL be started again in the same way.

#### Scenario: :q

- **WHEN** session A's code is on screen, A has no agent of the window, and the user runs `:q` in its only window
- **THEN** the list takes the whole window and has the focus, and `enter` on A starts a new Neovim

#### Scenario: :q above an agent

- **WHEN** session A's code and agent are on screen and the user runs `:q` in its only window
- **THEN** the agent takes the whole height beside the list, and `enter` on A starts a new Neovim above it

### Requirement: The TUI writes only its sockets

No TUI code path SHALL write a file other than the socket of the window's tmux server and the sockets of its Neovims, in the folder of the requirement "The sockets are in a folder only the user can read", and none SHALL open a network connection. The TUI's connections SHALL be the hub's socket, the window's tmux server and its Neovims. What Neovim writes itself, such as swap, undo and history files, belongs to the user's Neovim and its configuration, as when the user runs it; what an agent writes belongs to that agent and its settings, as when the user runs it.

#### Scenario: Nothing written

- **WHEN** the TUI runs against a hub, the list changes, the user opens the key help, leaves it and quits without opening any code, with `HOME`, the XDG folders, `TMPDIR` and the working folder each set to an empty folder
- **THEN** those folders hold nothing new except the hub's own socket and the folder that holds it

#### Scenario: Starting an agent writes nothing of aphelion's

- **WHEN** the user starts a stand-in agent that writes nothing, with `HOME`, the XDG folders, `TMPDIR` and the working folder each set to an empty folder
- **THEN** those folders hold nothing new except the hub's own socket, the window's sockets and the folder that holds them
