## ADDED Requirements

### Requirement: One key asks for a folder and starts an agent there

`a` in the list SHALL ask for the folder of a new agent, also when the list is empty or no daemon runs, and `enter` SHALL start the agent there, below a new Neovim in the same folder, and move the focus to the agent (owner decisions, issue #10, 2026-12-26, OD 2 and OD 3). Any folder SHALL do, without git, a branch or a ticket (ADR 0033). Starting for a ticket is left to a later ticket (owner decision, OD 4).

#### Scenario: Start in a session's folder

- **WHEN** session A with `cwd` `/src/app` is selected and the user presses `a` and then `enter`
- **THEN** a new `claude` process runs with `/src/app` as its working folder, in a pane below a new Neovim in `/src/app`, and the focus is in the agent

#### Scenario: Start in another folder

- **WHEN** the user presses `a`, replaces the text with `/src/other`, an existing folder, and presses `enter`
- **THEN** a new `claude` process and a new Neovim run with `/src/other` as their working folder

#### Scenario: A folder without git

- **WHEN** the folder in the question is not in a git repository and the user presses `enter`
- **THEN** the agent starts in that folder, and the window names no missing repository, branch or ticket

### Requirement: The folder question is filled in

The question SHALL be filled in with the selected session's folder, or, when no session is selected, with the one in which `aphelion tui` opened the window (owner decision, issue #10, 2026-12-26, OD 3). For a session of another machine, whose folder is not on this one, it SHALL also hold the window's folder and name that machine. The home folder SHALL read `~`. When the folder holds a character that the list replaces when it draws it, the line SHALL be empty and the question SHALL say why.

#### Scenario: The selected session's folder

- **WHEN** the home folder is `/home/kim`, the selected session's `cwd` is `/home/kim/src/app` and the user presses `a`
- **THEN** the question holds `~/src/app`, and no agent was started

#### Scenario: Empty list

- **WHEN** the user ran `aphelion tui` in `/src/new`, the hub lists no session and the user presses `a`
- **THEN** the question holds `/src/new`

#### Scenario: Another machine

- **WHEN** the window was opened in `/src/new`, the selected session's `machine` is `laptop-b`, this machine is called otherwise, and the user presses `a`
- **THEN** the question holds `/src/new` and names `laptop-b`, also when the session's folder exists here

#### Scenario: A folder that cannot be drawn

- **WHEN** the selected session's `cwd` holds a line break and the user presses `a`
- **THEN** the line is empty, the question says that the session's folder cannot be shown, and `enter` starts nothing

### Requirement: The folder is edited in one line

The question SHALL stand in place of the details, with the rows still on screen, and hold the folder in one line that is never wider than its place; of a longer folder it SHALL show the part around the cursor, with `…` at each end that is cut. Every key that types a character SHALL type it, `q`, `a` and `?` among them. `esc` and, instead of quitting, `ctrl+c` SHALL close the question and start nothing. Moving the focus to another pane SHALL keep the question and its text.

#### Scenario: A long folder

- **WHEN** the list's pane is 40 columns wide, the selected session's folder is 82 characters long and the user presses `a`
- **THEN** the line starts with `…` and shows the end of the folder, and no line is wider than the pane

#### Scenario: Letters are text

- **WHEN** the question is shown and the user types `q`
- **THEN** the line holds a `q` at the cursor, and the window neither closes nor asks to

#### Scenario: Leave

- **WHEN** the question is shown and the user presses `esc` or `ctrl+c`
- **THEN** the details are shown again, the window stays open and no agent was started

#### Scenario: Away and back

- **WHEN** code is beside the list, the user typed `/src/ot` into the question, presses `ctrl-l` and later comes back to the list
- **THEN** the question still holds `/src/ot`

### Requirement: The list goes on behind the folder question

While the question is shown, each list from the hub SHALL be drawn as at any other time, and SHALL change neither the question nor its text, also when the session it was filled in from ends or leaves the list.

#### Scenario: The session leaves

- **WHEN** the question holds session A's folder `/src/app`, the hub sends a list without A, and the user presses `enter`
- **THEN** A's row is gone, and the agent starts in `/src/app`

### Requirement: Pasted text starts nothing

A paste SHALL only add text to the line of the folder question. Control characters, line breaks and tabs among them, and bidirectional formatting characters SHALL be left out of it, so that the line shows what `enter` would use. No agent SHALL start before the user presses `enter`.

#### Scenario: A paste with a line break

- **WHEN** the line is empty and the user pastes `/src/app` with a line break after it
- **THEN** the line holds `/src/app` and no agent was started

#### Scenario: A paste with control characters

- **WHEN** the line is empty and the user pastes `/src/` followed by an escape character, a character that turns the writing direction round, and `app`
- **THEN** the line holds `/src/app`, and the rest of the screen is drawn as before

### Requirement: The folder is taken as written

`enter` SHALL use the line as a path, never as a command: `~` at the start, alone or before a `/`, SHALL be the user's home folder, and every other character, such as `$`, `*`, `;` or a space, SHALL stand for itself. When the line starts with neither `/` nor `~/`, or names something that does not exist, is not a folder or cannot be entered by the user, the question SHALL say so, keep its text and start nothing.

#### Scenario: Home folder

- **WHEN** the home folder is `/home/kim`, the line holds `~/src/app` and the user presses `enter`
- **THEN** the agent's working folder is `/home/kim/src/app`

#### Scenario: Not a command

- **WHEN** the line holds `/src/$(touch pwned);x`, which is the name of a folder, and the user presses `enter`
- **THEN** the agent's working folder is that folder, and no file `pwned` exists

#### Scenario: A relative path

- **WHEN** the line holds `src/app` and the user presses `enter`
- **THEN** the question says that a folder starts with `/` or `~/`, still holds `src/app`, and nothing was started

#### Scenario: No such folder

- **WHEN** the line names something that does not exist, or a file, and the user presses `enter`
- **THEN** the question says so and still holds the text, and no process and no pane was started

#### Scenario: A folder that cannot be entered

- **WHEN** the line names a folder of mode 0000 and the user presses `enter`
- **THEN** the question says that it cannot be entered, and no agent was started in that or any other folder

### Requirement: The adapter says how its agent starts

The agent SHALL be the one of the selected session's adapter, Claude Code for every session today and when no session is selected, and SHALL start as that adapter says (ADR 0009, ADR 0013). It SHALL get no flag other than aphelion's hooks, so the user's own settings decide the rest (owner decision, issue #10, 2026-12-26, OD 5). When its program is not on `PATH`, the folder question SHALL say so, name the program and start nothing.

#### Scenario: Only the hooks

- **WHEN** the user starts an agent
- **THEN** the stand-in for `claude` receives `--settings` with aphelion's hooks as its only flag, and no other argument

#### Scenario: No agent program

- **WHEN** `claude` is not on `PATH` and the user presses `a` and then `enter`
- **THEN** the question says that `claude` was not found, and no process and no pane was started

### Requirement: aphelion starts no agent without a key press

The window SHALL start an agent only when the user presses `enter` in the folder question, which only `a` opens, and one agent for each such `enter`. Opening the window, attaching to it again, the hub's lists, a session that waits or ends, a paste, and an agent that ends SHALL NOT start one.

#### Scenario: Nothing starts by itself

- **WHEN** the window is opened, closed and opened again, the hub sends lists in which sessions start, wait and end, an agent of the window ends, and the user presses no key
- **THEN** the window started no agent process

#### Scenario: a alone starts nothing

- **WHEN** the user presses `a` three times and then `esc`
- **THEN** the window started no agent process

### Requirement: The agent stands below its code

While a session with an agent of the window is shown, its agent SHALL stand below its code, as wide as the code. The code and the agent SHALL share the height above the key line evenly, the agent taking the odd line (owner decision, issue #10, 2026-12-26, OD 7). A session started elsewhere SHALL have no agent pane, and its code SHALL take the whole height as before.

#### Scenario: 120 by 36

- **WHEN** the window is 120 by 36 and the code and agent of a session are shown
- **THEN** the code is 16 lines high and the agent 17, each below its title line

#### Scenario: A session started elsewhere

- **WHEN** the user presses `enter` on a session that the window did not start
- **THEN** its code takes the whole height beside the list and no agent pane is shown

### Requirement: The agent's title names its session

The line above the agent SHALL show the name of its session and that it is the agent, cleaned as the requirement "Text from sessions cannot control the terminal" says, with each `#` shown as written, and shortened at the right with `…` when it does not fit. Until the hub lists the agent's session, it SHALL show the last element of the agent's folder. When the agent has ended, it SHALL say so.

#### Scenario: Title

- **WHEN** the agent of session `review-53` is shown
- **THEN** the line above it shows `review-53` and `agent`

#### Scenario: A command in a folder's name

- **WHEN** an agent was started in a folder named `#(touch pwned)x` and the hub does not list its session yet
- **THEN** the line above it shows `#(touch pwned)x`, and no file `pwned` exists

#### Scenario: Ended

- **WHEN** the agent of session `review-53` has ended
- **THEN** the line above it shows `review-53` and `ended`

### Requirement: An agent is the session of its process

While an agent of the window runs, its session SHALL be the one of this machine that has not ended and whose `pid` is the agent's process id, also after the agent gave its process a new session, as Claude Code does on `/clear`. The code above the agent SHALL belong to the same session, also when the session's `cwd` is written differently from the folder the agent was started in. The feed SHALL NOT change for this (ADR 0009).

#### Scenario: A new agent appears

- **WHEN** the user starts an agent and the hub then lists a session whose `pid` is that agent's process id
- **THEN** the list shows that session in one row, and `enter` on it shows the code and the agent that were started

#### Scenario: /clear

- **WHEN** the agent of session A, process 4101, gets a new session B with `pid` 4101
- **THEN** `enter` on B shows A's agent and code, and no process was started

#### Scenario: A folder through a link

- **WHEN** the user starts an agent in `/src/link`, a symbolic link to `/src/app`, and the hub lists its session with `cwd` `/src/app`
- **THEN** the list has one row for that agent, its session and its code

#### Scenario: The process number is used again

- **WHEN** the agent of the window with process id 4101 has ended, and later a session started in another terminal has `pid` 4101
- **THEN** `enter` on that session shows no agent pane

### Requirement: A started agent keeps a row

While the hub does not list the session of an agent of the window, also when no daemon runs or before its first listing, the list SHALL show one row for the agent and its code, grey, after every session. It SHALL read `agent open` while the agent's process runs and `agent ended` afterwards, because the window knows only that (ADR 0008). Its name SHALL be the one its session had, or the last element of its folder. `enter` SHALL reach it, and it SHALL go when the agent's pane closes.

#### Scenario: No daemon

- **WHEN** no daemon runs and the user starts an agent in `/src/app`
- **THEN** the list shows one row `app` reading `agent open` and none reading `code open`, and `enter` on it shows that agent and its code

#### Scenario: Ended long ago

- **WHEN** the agent of session A has ended and the hub no longer lists A
- **THEN** A's row reads `agent ended`, and `enter` on it shows the agent's last screen

### Requirement: Enter shows a session's agent with its code

`enter` on a session with an agent of the window SHALL show its code and its agent below it and move the focus to the code. When the session's Neovim has ended, it SHALL start a new Neovim above the agent.

#### Scenario: Open

- **WHEN** session A has an agent of the window and the user presses `enter` on A
- **THEN** A's code and A's agent are shown, and the code has the focus

#### Scenario: Its Neovim has ended

- **WHEN** session A's agent of the window runs, A's Neovim has ended and the user presses `enter` on A
- **THEN** a new Neovim is shown above A's agent, whose process id did not change

### Requirement: Each started agent keeps running out of sight

Each agent of the window SHALL keep running, out of sight together with its session's code, while another session is shown, until it ends or the user quits the window. Showing another session SHALL NOT end, restart or send a key to it. aphelion SHALL NOT type into an agent at any time (ADR 0022).

#### Scenario: Switch and back

- **WHEN** session A's agent waits on a question and the user opens session B and then A again
- **THEN** A's agent shows the same question, its process id did not change, and no key was sent to it

### Requirement: The agents aphelion starts report to the daemon by themselves

Every agent that the window starts SHALL be given aphelion's hooks on its own command line, for Claude Code with `--settings`, so that its questions and permission prompts read `waiting: question` and `waiting: permission` without `aphelion install` (#11). The hooks SHALL be the seven of `docs/daemon.md`, each a `command` hook that runs `aphelion hook claude-code` (daemon requirement "The hook command forwards each hook"; owner decision, issue #10, 2026-12-26, OD 1).

#### Scenario: The seven hooks

- **WHEN** the user starts an agent
- **THEN** its `--settings` holds `command` hooks for `PreToolUse`, `PermissionRequest`, `PostToolUse` and `PostToolUseFailure` for every tool, `Notification` for `permission_prompt|idle_prompt|agent_needs_input`, `Stop` and `UserPromptSubmit`, and no other hook

#### Scenario: A question without install

- **WHEN** no hook of aphelion's is in any Claude Code settings file, the user starts an agent, and a stand-in for the agent sends a `PreToolUse` hook for `AskUserQuestion` the way the given settings say
- **THEN** the session reads `waiting: question` in the list

#### Scenario: A permission prompt without install

- **WHEN** a stand-in agent that the user started sends a `PermissionRequest` hook for `Bash` the way the given settings say
- **THEN** the session reads `waiting: permission` in the list

### Requirement: The user's agent settings stay as they are

aphelion SHALL NOT create, change or delete any file of the agent's settings, of the user's or of a project's, and SHALL NOT turn off or replace any hook of the user's. aphelion's hooks SHALL add to the user's own (ADR 0022).

#### Scenario: The user's settings unchanged

- **WHEN** the user's Claude Code settings hold a hook of their own and the user starts an agent
- **THEN** every file under the user's Claude Code folder and the project's `.claude` folder is byte for byte as before, and the agent's `--settings` holds only aphelion's hooks

### Requirement: Nothing from outside reaches the agent's command line

The window SHALL start an agent as an argument list with no shell, and its folder SHALL reach tmux only as the requirement "Text from sessions is only text to tmux" says, also when the user typed it. The agent's command line, which other accounts on the machine can read, SHALL hold no session name, folder or id. The hook command in it SHALL be the absolute path of the aphelion binary, quoted so that a shell reads it as one word, followed by aphelion's own words.

#### Scenario: A folder with shell characters

- **WHEN** the folder question holds a folder named `a;touch pwned` or `#{pane_id}` and the user presses `enter`
- **THEN** the agent's working folder is that folder, its command line does not name it, and no file `pwned` exists

#### Scenario: A binary path with a quote

- **WHEN** the aphelion binary is at `/opt/it's here/aphelion` and a stand-in agent runs the hook command of its settings through `sh -c`
- **THEN** that binary runs with the arguments `hook` and `claude-code`

#### Scenario: The binary was replaced

- **WHEN** the aphelion binary is replaced by a new file at the same path while the window is open, and the user then starts an agent
- **THEN** the hook command in its settings runs the file at that path

### Requirement: alt-n goes to the next agent that waits

`alt-n` SHALL work in the list, in Neovim in every mode and in an agent (ADR 0022). It SHALL take the sessions whose status begins with `waiting`, in the list's order, starting after the selected session and wrapping round, and select the one it goes to. For a session with an agent of the window, it SHALL show that session's code and agent and move the focus to the agent. In full screen it SHALL first bring back the whole window.

#### Scenario: Twice

- **WHEN** sessions A and B, both with an agent of the window, wait in that order in the list, the selected session is above A, the focus is in Neovim in insert mode, and the user presses `alt-n` twice
- **THEN** after the first press A's agent has the focus, and after the second B's agent has the focus

#### Scenario: From an agent

- **WHEN** A is selected and its agent has the focus, and session B, above A in the list and with an agent of the window, waits
- **THEN** `alt-n` moves the focus to B's agent

#### Scenario: From full screen

- **WHEN** the code of session A fills the window, session B, with an agent of the window, waits, and the user presses `alt-n`
- **THEN** the list, B's code and B's agent are on screen, and B's agent has the focus

### Requirement: alt-n on a session started elsewhere says where it is answered

When the next waiting session has no agent of the window, `alt-n` SHALL show its code, as `enter` would, and say that the session is answered in its own terminal, also when its code cannot be opened. When nothing waits, `alt-n` SHALL say so and change nothing else. A message of `alt-n` SHALL stand in place of the key line until the next key, with no time chosen (ADR 0001).

#### Scenario: Started elsewhere

- **WHEN** the only waiting session C was started in another terminal and the user presses `alt-n`
- **THEN** C's code is shown, no agent pane is shown, and the window says that C is answered in its own terminal

#### Scenario: Its code cannot be opened

- **WHEN** session C of the machine `laptop-b` and session B, with an agent of the window, wait in that order below the selected session, and the user presses `alt-n` twice
- **THEN** after the first press the window says that C is answered in its own terminal and no Neovim was started, and after the second B's agent has the focus

#### Scenario: A command in the name

- **WHEN** the only waiting session was started elsewhere, is named `#(touch pwned)%H` and the user presses `alt-n`
- **THEN** the message shows `#(touch pwned)%H`, and no file `pwned` exists

#### Scenario: Nobody waits

- **WHEN** no session's status begins with `waiting` and the user presses `alt-n`
- **THEN** the window says that no session waits, and the panes and the focus do not change
- **AND** the message stays until the next key, after which the last line shows the keys again

### Requirement: alt-g switches between the code and the agent

`alt-g` SHALL move the focus from the code to the agent below it, from the agent to the code above it, and from the list to the agent beside it, in every mode of Neovim and also while Neovim does not answer. When no agent is on screen, or no code is above the agent that has the focus, it SHALL do nothing (owner decision, issue #10, 2026-12-26, OD 6).

#### Scenario: There and back

- **WHEN** a session's code and agent are shown, Neovim is in insert mode and the user presses `alt-g` twice
- **THEN** after the first press the agent has the focus, after the second the code has it, and Neovim is still in insert mode

#### Scenario: From the list

- **WHEN** a session's code and agent are shown, the list has the focus and the user presses `alt-g`
- **THEN** the agent has the focus

#### Scenario: A Neovim that hangs

- **WHEN** a session's code and agent are shown, its Neovim runs a loop that reads no key and has the focus, and the user presses `alt-g`
- **THEN** the agent has the focus

#### Scenario: No agent

- **WHEN** the code of a session started elsewhere has the focus and the user presses `alt-g`
- **THEN** the focus stays in the code

#### Scenario: No code

- **WHEN** the Neovim of a session has ended, its agent has the focus and the user presses `alt-g`
- **THEN** the focus stays in the agent and the agent receives no key

### Requirement: In an agent every other key is the agent's

With the focus in an agent, every key SHALL go to the agent except aphelion's `alt` keys: `alt-g`, `alt-n`, `alt-s` and `alt-w`. In Neovim and in an agent aphelion SHALL NOT take `ctrl-j` or `ctrl-k` (owner decision, issue #10, 2026-12-26, OD 6; ADR 0044, which changes these two keys of ADR 0022).

#### Scenario: The ctrl keys

- **WHEN** the agent has the focus and the user presses `ctrl-h`, `ctrl-j`, `ctrl-k` and `ctrl-l`
- **THEN** the agent receives all four and the focus stays in the agent

#### Scenario: Neovim keeps ctrl-j and ctrl-k

- **WHEN** the user's Neovim configuration maps `ctrl-j` in normal mode and the user presses it with an agent on screen
- **THEN** the user's own mapping runs and the focus stays in the code

### Requirement: An agent that ended keeps its last screen

When an agent of the window ends, its pane SHALL keep its last screen, and its title SHALL say that it ended. The row SHALL show what the hub says, `exited`, while the daemon lists the session, and then what the requirement "A started agent keeps a row" says. The pane SHALL stay until a new agent takes its place, the Neovim above it ends, or the user quits.

#### Scenario: Ended

- **WHEN** the agent of session A prints `bye` as the only line of its screen and ends
- **THEN** its pane still shows `bye`, and its title says `ended`

#### Scenario: Put away

- **WHEN** the agent of session A has ended and the user ends the Neovim above it
- **THEN** the agent's pane is closed and the list takes the whole window

### Requirement: An ended agent is started again in its place

When the agent of the session on which the user pressed `a` has ended and the user keeps the folder of the question, `enter` SHALL start a new agent, not the old conversation, in the ended agent's place and below the same code, which then belongs to the new agent's session (owner decision, issue #10, 2026-12-26, OD 8). In another folder the new agent SHALL get a place and a Neovim of its own, and the ended agent SHALL stay as it is.

#### Scenario: Started again

- **WHEN** session A's agent has ended, A's Neovim has an unsaved edit, and the user presses `a` on A and then `enter`
- **THEN** a new agent process runs in A's folder in the ended agent's place, below the same Neovim with its unsaved edit

#### Scenario: Another folder

- **WHEN** session A's agent has ended, and the user presses `a` on A, types another folder and presses `enter`
- **THEN** the new agent runs below a new Neovim in that folder, and `enter` on A still shows the ended agent's last screen

### Requirement: Quitting lets each agent end by itself

After `y` on the quit question, every agent of the window SHALL be asked at once to end with the signal SIGTERM, together with the first Neovim and without waiting for the others; nothing SHALL be typed into it (ADR 0022). While an agent has not ended, the list SHALL name its session as not ended yet, with the Neovims not ended yet, and with no fixed wait (ADR 0001). `y` SHALL then end by its process each agent not ended yet, and any other key SHALL change nothing.

#### Scenario: An agent that ends

- **WHEN** a stand-in agent writes a file when it receives SIGTERM and then ends, and the user presses `q` and then `y`
- **THEN** the window closes without another key, and that file exists

#### Scenario: An agent that does not end

- **WHEN** session A's stand-in agent ignores SIGTERM and SIGHUP, and the user presses `q` and then `y`
- **THEN** the list names A as not ended yet and the window stays
- **AND** when the user presses `y` again, that agent's process no longer runs and the window is closed

#### Scenario: An agent and a hanging Neovim

- **WHEN** session A's Neovim runs a loop that reads no key, session B's stand-in agent ignores SIGTERM and SIGHUP, and the user presses `q` and then `y`
- **THEN** B's agent got SIGTERM while A's Neovim was being ended, and the list names A and B as not ended yet
- **AND** when the user presses `y` again, neither process runs and the window is closed

## MODIFIED Requirements

### Requirement: Keys

`j` and the down arrow SHALL select the next session, `k` and the up arrow the previous one, `enter` SHALL open the selected session's code, `ctrl-l` SHALL move to the code, `alt-s` SHALL show the list over the whole window and back, `?` SHALL show and hide the key help, and `q` and `ctrl+c` SHALL quit; the requirements below say how, and what `a`, `alt-g` and `alt-n` do. Owner decision, issue #9, 2026-12-25: the list answers to no other key; issue #79 adds `enter`, `ctrl-l` and `alt-s` (ADR 0022), issue #111 `alt-w`, and issue #10 `a`, `alt-g` and `alt-n`.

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

The key help SHALL list every key the TUI answers to on the screen it was opened from, each with what it does, and no key it does not answer to. In the window it SHALL also list `alt-w`, which does nothing in the list but moves to it from the code and from an agent.

#### Scenario: Help is complete

- **WHEN** the user presses `?` on the session list in the window
- **THEN** the help lists `j`, `k`, the arrows, `enter`, `a`, `ctrl-l`, `alt-w`, `alt-g`, `alt-n`, `alt-s`, `?`, `q` and `ctrl+c`, and no other key

#### Scenario: Help with an empty list

- **WHEN** the hub lists no session and the user presses `?`
- **THEN** the help lists `a` and `alt-n`, which says that no session waits

### Requirement: The row of open code makes up no status

The row of open code whose session the hub does not list SHALL read `code open` in place of a status, because the hub says nothing about that session any more (ADR 0008); with an agent of the window below the code, it SHALL read what the requirement "A started agent keeps a row" says. Its details SHALL show the folder and say why there is no status: that the daemon no longer lists the session, or, without a daemon, what the screen without a daemon says.

#### Scenario: No longer listed

- **WHEN** the hub lists other sessions but not session A, whose code is open, and A's row is selected
- **THEN** the row and the details read `code open`, not `exited` or `idle`, and the details show the folder and say that the daemon no longer lists the session

#### Scenario: No daemon

- **WHEN** no daemon runs, session A's code is open and its row is selected
- **THEN** the details say that no daemon runs and show `aphelion daemon`

#### Scenario: Code with an agent

- **WHEN** no daemon runs and the code and the running agent of one session are open
- **THEN** the list has one row for both, which reads `agent open`

### Requirement: Without code the list takes the whole window

While no code and no agent is shown, the list's pane SHALL take the whole window above the key line (owner decision, issue #79, 2026-12-25, OD 1 of design.md). When the shown session's Neovim ends while its agent runs, the agent SHALL take the code's place.

#### Scenario: No code open

- **WHEN** the window opens for the first time
- **THEN** the list's pane takes the whole width of the window, from its first line to the line above the key line

#### Scenario: The code ended

- **WHEN** the user ends the Neovim beside the list and no agent of the window runs below it
- **THEN** the list's pane takes the whole window again, from its first line to the line above the key line

#### Scenario: The code ended above a running agent

- **WHEN** the user ends the Neovim of a session whose agent of the window runs
- **THEN** the agent takes the whole height beside the list

### Requirement: ctrl-l moves from the list to the code

In the list, `ctrl-l` SHALL move the focus to the code when code is beside the list, also with an agent below it, to the agent when only an agent is, and do nothing otherwise; `ctrl-h` SHALL do nothing (ADR 0022). `ctrl-l` SHALL do so on every screen of the list: also while the key help is shown, no daemon runs or the hub lists no session, and from the quit question, which it closes, so that the user can save what the question named.

#### Scenario: From the list to the code

- **WHEN** the code of a session is open, the list has the focus and the user presses `ctrl-l`
- **THEN** the code has the focus

#### Scenario: Code and agent on screen

- **WHEN** a session's code and agent are shown, the agent had the focus before the list, and the user presses `ctrl-l` in the list
- **THEN** the code has the focus

#### Scenario: Only an agent on screen

- **WHEN** the Neovim of the shown session has ended, its agent runs beside the list and the user presses `ctrl-l` in the list
- **THEN** the agent has the focus

#### Scenario: Without a daemon

- **WHEN** code is beside the list, the list has the focus, the daemon has stopped and the user presses `ctrl-l`
- **THEN** the code has the focus

#### Scenario: From the quit question

- **WHEN** the quit question is shown and the user presses `ctrl-l`
- **THEN** the question closes, everything keeps running and the code has the focus

#### Scenario: No code open

- **WHEN** no code and no agent is shown and the user presses `ctrl-l` in the list
- **THEN** the screen does not change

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

The key line SHALL name every key of the pane with the focus in one short text for every width of the terminal, aphelion's `alt` keys together at the end after `alt:`, each as its letter and one word; the key help keeps the full words (owner decision, issue #10, 2026-12-26; ADR 0022, ADR 0044). In the list it SHALL read `enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full`, and in the code and in an agent as the scenarios say.

#### Scenario: Focus in the list

- **WHEN** the list has the focus
- **THEN** the last line of the window reads `enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full`

#### Scenario: Focus in the code

- **WHEN** the code has the focus
- **THEN** the last line reads `ctrl-h ctrl-l splits and list (normal mode) · alt: w list g agent n next s full`

#### Scenario: Focus in an agent

- **WHEN** an agent has the focus
- **THEN** the last line reads `alt: w list g code n next s full`

#### Scenario: 80 columns

- **WHEN** the terminal is 80 columns wide
- **THEN** each of the three lines is shown whole, with tmux's space before it

### Requirement: Closing the terminal closes nothing

When the terminal that shows the window closes, the window's tmux server, its Neovims and their unsaved edits, and its agents SHALL keep running, and `aphelion tui` SHALL show that same window again, with the same code and agent on screen (ADR 0022). An agent that waits on a question or a permission SHALL still wait, and the user SHALL be able to answer it then. When `aphelion tui` runs while the window is open in another terminal, both terminals SHALL show the same window.

#### Scenario: Back after closing the terminal

- **WHEN** session A's code is open with an unsaved edit, the terminal is closed, and the user runs `aphelion tui` in a new terminal
- **THEN** the window shows A's code with the unsaved edit, and no Neovim was started again

#### Scenario: A waiting agent survives

- **WHEN** a stand-in agent that the user started shows a question and waits for a line, the terminal is closed, the user runs `aphelion tui` in a new terminal and answers `y` in the agent
- **THEN** the agent's process id did not change, it shows the question before the answer, and it receives `y`

### Requirement: Quitting asks and closes everything

`q` and `ctrl+c` in the list SHALL quit. When no Neovim and no agent of the window runs, they SHALL close it at once. Otherwise they SHALL first name each file with an unsaved edit and its session, then each running agent with its session and status, then the sessions whose code is open, and ask. `y` SHALL then end every Neovim, with its unsaved edits, and every agent, as the requirements below say, and close the window; any other key SHALL close the question and keep everything (ADR 0022).

#### Scenario: An unsaved edit

- **WHEN** session A's Neovim has an unsaved edit in `internal/hub/hub.go` and the user presses `q` in the list
- **THEN** the list's pane names A and `hub.go` and asks, and every Neovim keeps running until the user answers

#### Scenario: A running agent

- **WHEN** session A's agent of the window is `working` and the user presses `q` in the list
- **THEN** the list's pane names A's agent and `working` and asks, and the agent keeps running until the user answers

#### Scenario: Keep working

- **WHEN** the question is shown and the user presses `n`
- **THEN** the question closes, and every Neovim, every agent and the unsaved edit are still there

#### Scenario: Nothing open

- **WHEN** the code of no session was opened, no agent was started, and the user presses `q`
- **THEN** the window closes without a question

### Requirement: Quitting lets each Neovim end by itself

After `y` on the quit question, each Neovim of the window SHALL be told to end, also one that did not answer the question, and the window SHALL close once every Neovim and every agent has ended, with no fixed wait (ADR 0001, draft ADR 0024). While a Neovim has not ended, the list SHALL name its session as not ended yet; `y` SHALL then end by its process only the Neovim being ended at that moment, and any other key SHALL change nothing.

#### Scenario: A Neovim in a prompt ends by itself

- **WHEN** session A's Neovim has run a command, waits in its hit-enter prompt, and the user presses `q` and then `y`
- **THEN** the window closes without another key, A's Neovim has written that command to its history file, and no swap file of A's Neovim is left

#### Scenario: A Neovim that hangs

- **WHEN** session A's Neovim runs a loop that reads no key, and the user presses `q` and then `y`
- **THEN** the list names A as not ended yet and the window stays
- **AND** when the user presses `y` again, no process of the window runs and none of its sockets is left

#### Scenario: A Neovim that refuses to quit

- **WHEN** session A's Neovim refuses `:qa!`, for example because an autocommand stops it, and the user presses `q` and then `y`
- **THEN** the list names A as not ended yet and the window stays
- **AND** when the user presses `y` again, A's Neovim ends and the window closes

### Requirement: An editor the user ends leaves its place

When the user ends the Neovim that is on screen, for example with `:q`, its pane SHALL close and the list SHALL take the whole window, unless the session's agent of the window still runs, which then takes the code's place. A later `enter` on that session SHALL start a new Neovim for it. A Neovim that ends out of sight SHALL be started again in the same way.

#### Scenario: :q

- **WHEN** session A's code is on screen, A has no agent of the window, and the user runs `:q` in its only window
- **THEN** the list takes the whole window and has the focus, and `enter` on A starts a new Neovim

#### Scenario: :q above an agent

- **WHEN** session A's code and running agent are on screen and the user runs `:q` in its only window
- **THEN** the agent takes the whole height beside the list, and `enter` on A starts a new Neovim above it

### Requirement: The TUI writes only its sockets

No TUI code path SHALL write a file other than the socket of the window's tmux server and the sockets of its Neovims, in the folder of the requirement "The sockets are in a folder only the user can read", and none SHALL open a network connection. The TUI's connections SHALL be the hub's socket, the window's tmux server and its Neovims. What Neovim or an agent writes itself, such as swap, undo and history files, belongs to that program and its configuration, as when the user runs it.

#### Scenario: Nothing written

- **WHEN** the TUI runs against a hub, the list changes, the user opens the key help, leaves it and quits without opening any code, with `HOME`, the XDG folders, `TMPDIR` and the working folder each set to an empty folder
- **THEN** those folders hold nothing new except the hub's own socket and the folder that holds it

#### Scenario: Starting an agent writes nothing of aphelion's

- **WHEN** the user starts a stand-in agent that writes nothing, with `HOME`, the XDG folders, `TMPDIR` and the working folder each set to an empty folder
- **THEN** those folders hold nothing new except the hub's own socket, the window's sockets, the folder that holds them, and what Neovim itself writes
