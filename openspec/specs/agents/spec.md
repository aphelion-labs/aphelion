# agents Specification

## Purpose
Starting an agent inside aphelion's window, its place below the code of its session, moving to it, answering it there, and what happens when it ends or the user quits (ADR 0022). How the list, the code and the window around it work is in the capability `tui`.

## Requirements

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

The agent SHALL be the one of the selected session's adapter, Claude Code for every session today and when no session is selected, and SHALL start as that adapter says (ADR 0009, ADR 0013). It SHALL get nothing but aphelion's hooks, aphelion's tools and the rule that lets them run, so the user's own settings decide the rest (owner decisions, issue #10, OD 5, and issue #7, 2026-12-26). When its program is not on `PATH`, the folder question SHALL say so, name the program and start nothing.

#### Scenario: Only the hooks

- **WHEN** the user starts an agent
- **THEN** the stand-in for `claude` receives `--settings` with aphelion's hooks and the rule for aphelion's tools, `--mcp-config` with the server `aphelion`, and no other argument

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

#### Scenario: The terminal changes its size

- **WHEN** the terminal grows line by line from 120 by 36 to 120 by 39
- **THEN** the code and the agent are each 18 lines high

#### Scenario: The terminal changes its size in full screen

- **WHEN** the agent fills the window, the terminal grows line by line from 120 by 39 to 120 by 42, and the user then leaves full screen
- **THEN** the code is 19 lines high and the agent 20

#### Scenario: A session started elsewhere

- **WHEN** the user presses `enter` on a session that the window did not start
- **THEN** its code takes the whole height beside the list and no agent pane is shown

### Requirement: The agent's title names its session

The agent's title bar SHALL show the agent's icon, `Agent` and the name of its session (window-look requirement "Each area has a title bar"), cleaned as the requirement "Text from sessions cannot control the terminal" says, with each `#` shown as written, and shortened at the right with `…` when it does not fit. Until the hub lists the agent's session, it SHALL show the last element of the agent's folder. When the agent has ended, it SHALL say so.

#### Scenario: Title

- **WHEN** the agent of session `review-53` is shown
- **THEN** its title bar shows `Agent` and `review-53`

#### Scenario: A command in a folder's name

- **WHEN** an agent was started in a folder named `#(touch pwned)x` and the hub does not list its session yet
- **THEN** its title bar shows `#(touch pwned)x`, and no file `pwned` exists

#### Scenario: Ended

- **WHEN** the agent of session `review-53` has ended
- **THEN** its title bar shows `review-53` and `ended`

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

### Requirement: A session that another process runs is not the agent's

While the hub lists no session with the `pid` of a running agent, the agent SHALL keep the session it had. When the hub lists that one with another process, for example because the user resumed it in another terminal, it SHALL count as started elsewhere for `alt-n`, and the running agent and its code SHALL have a row of their own. An agent that has ended, and its code, SHALL stay with their session.

#### Scenario: Ended here and resumed elsewhere

- **WHEN** session A's agent has ended, the hub lists A as waiting with another `pid`, and the user presses `alt-n`
- **THEN** A's code is shown and has the focus, with the ended agent's last screen below it, and the window says that A is answered in its own terminal

#### Scenario: Running here and elsewhere

- **WHEN** session A's agent of the window runs and the hub lists A with another `pid`
- **THEN** A's row shows what the hub says, a second row with A's name reads `agent open`, and `enter` on that one shows the agent and its code, with no process started

### Requirement: The code of a session that an agent takes over keeps a row

When an agent of the window takes over a session for which the window has other code or another agent, for example because the user resumes a conversation in it, the session's row SHALL show that agent with the code above it. The other code and agent SHALL keep running, and SHALL have a row of their own, which reads `code open`, `agent open` or `agent ended`.

#### Scenario: A conversation resumed in a new agent

- **WHEN** session A was started elsewhere and has ended, its code is open with an unsaved edit, the user starts an agent, and the hub then lists A with that agent's process id
- **THEN** `enter` on A shows that agent with the code above it, and `enter` on a second row with A's name, which reads `code open`, shows the Neovim with the unsaved edit

### Requirement: A started agent keeps a row

While the hub does not list the session of an agent of the window, also when no daemon runs or before its first listing, the list SHALL show one row for the agent and its code, grey, after every session. It SHALL read `agent open` while the agent's process runs, and `agent ended` from its end on, with no key press (ADR 0008). Its name SHALL be the one its session had, or the last element of its folder. `enter` SHALL reach it, and it SHALL go when the agent's pane closes.

#### Scenario: No daemon

- **WHEN** no daemon runs and the user starts an agent in `/src/app`
- **THEN** the list shows one row `app` reading `agent open` and none reading `code open`, and `enter` on it shows that agent and its code

#### Scenario: It ends without a daemon

- **WHEN** no daemon runs, the row of an agent reads `agent open`, the agent's process ends, and the user presses no key
- **THEN** the row reads `agent ended`, also when the agent is out of sight

#### Scenario: Ended long ago

- **WHEN** the agent of session A has ended and the hub no longer lists A
- **THEN** A's row reads `agent ended`, and `enter` on it shows the agent's last screen

### Requirement: Enter shows a session's agent with its code

`enter` on a session with an agent of the window, running or ended, SHALL show its code and its agent below it and move the focus to the code. When the session's Neovim has ended, it SHALL start a new Neovim above the agent. When none can start (tui requirement "A session that cannot be opened says why"), it SHALL say why, show the agent alone and move the focus to it.

#### Scenario: Open

- **WHEN** session A has an agent of the window and the user presses `enter` on A
- **THEN** A's code and A's agent are shown, and the code has the focus

#### Scenario: Its Neovim has ended

- **WHEN** session A's agent of the window runs, A's Neovim has ended and the user presses `enter` on A
- **THEN** a new Neovim is shown above A's agent, whose process id did not change

#### Scenario: Its folder is gone

- **WHEN** session A's agent of the window is out of sight, A's Neovim has ended, A's folder no longer exists and the user presses `enter` on A
- **THEN** A's agent is shown alone and has the focus, the list's pane says that the folder is gone and names it, and no Neovim was started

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

aphelion SHALL NOT create, change or delete any file of the agent's settings, of the user's or of a project's, and SHALL NOT turn off or replace any hook or permission rule of the user's. aphelion's hooks, and the rule that lets its own tools run, SHALL add to the user's own (ADR 0022; owner decision, issue #7, 2026-12-26).

#### Scenario: The user's settings unchanged

- **WHEN** the user's Claude Code settings hold a hook of their own and the user starts an agent
- **THEN** every file under the user's Claude Code folder and the project's `.claude` folder is byte for byte as before, and the agent's `--settings` holds only aphelion's hooks and the rule for aphelion's tools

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

`alt-n` SHALL work in the list, in Neovim in every mode and in an agent (ADR 0022). It SHALL take the sessions whose status begins with `waiting`, in the list's order, starting after the selected session and wrapping round, and select and show the one it goes to (side-by-side requirement "alt-n replaces the session used last"): for a session with an agent of the window, its code and agent, with the focus in the agent. In full screen it SHALL first bring back the whole window.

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

`alt-g` SHALL move the focus from the code to the agent below it, from the agent to the code above it, and from the list to the agent of the session used last (requirement "alt-g stays in its column"), in every mode of Neovim and also while Neovim does not answer. When no agent is on screen, or no code is above the agent that has the focus, it SHALL do nothing (owner decision, issue #10, 2026-12-26, OD 6; from the list: owner decision, issue #81, 2026-12-28, OD 7).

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

With the focus in an agent, every key SHALL go to the agent except aphelion's `alt` keys: `alt-g`, `alt-n`, `alt-s`, `alt-w`, `alt-x` and `alt-z`. In Neovim and in an agent aphelion SHALL NOT take `ctrl-j` or `ctrl-k` (owner decision, issue #10, 2026-12-26, OD 6; ADR 0044, which changes these two keys of ADR 0022; `alt-x` and `alt-z`: ADR 0022, issue #81).

#### Scenario: The ctrl keys

- **WHEN** the agent has the focus and the user presses `ctrl-h`, `ctrl-j`, `ctrl-k` and `ctrl-l`
- **THEN** the agent receives all four and the focus stays in the agent

#### Scenario: Neovim keeps ctrl-j and ctrl-k

- **WHEN** the user's Neovim configuration maps `ctrl-j` in normal mode and the user presses it with an agent on screen
- **THEN** the user's own mapping runs and the focus stays in the code

#### Scenario: ctrl-v reaches the agent

- **WHEN** the agent has the focus and the user presses `ctrl-v`
- **THEN** the agent receives it, and what is on screen does not change

### Requirement: An agent that ended keeps its last screen

When an agent of the window ends, its pane SHALL keep its last screen, and its title SHALL say that it ended. The row SHALL show what the hub says, such as `exited`, while the daemon lists the session, and then what the requirement "A started agent keeps a row" says. The pane SHALL stay until a new agent takes its place, a Neovim above it ends after the agent did, or the user quits; with any doubt about which of the two ended first, it SHALL stay.

#### Scenario: Ended

- **WHEN** the agent of session A prints `bye` as the only line of its screen and ends
- **THEN** its pane still shows `bye`, and its title says `ended`

#### Scenario: Put away

- **WHEN** the agent of session A has ended and the user ends the Neovim above it
- **THEN** the agent's pane is closed and the list takes the whole window

#### Scenario: Its Neovim ended first

- **WHEN** the user ends the Neovim above session A's running agent, and the agent then prints an error and ends
- **THEN** the agent's pane keeps the whole height and still shows the error, its title says `ended`, and a list from the hub or a new size of the terminal changes nothing about it

### Requirement: An ended agent is started again in its place

When the agent of the session on which the user pressed `a` has ended and the user keeps the folder of the question, `enter` SHALL start a new agent, not the old conversation, in the ended agent's place, below the same code or, when its Neovim has ended, a new one; the code then belongs to the new agent's session (owner decision, issue #10, 2026-12-26, OD 8). In another folder the new agent SHALL get a place and a Neovim of its own, and the ended agent SHALL stay as it is.

#### Scenario: Started again

- **WHEN** session A's agent has ended, A's Neovim has an unsaved edit, and the user presses `a` on A and then `enter`
- **THEN** a new agent process runs in A's folder in the ended agent's place, below the same Neovim with its unsaved edit

#### Scenario: Started again without its Neovim

- **WHEN** the user ended the Neovim of session A, A's agent has ended since, and the user presses `a` on A and then `enter`
- **THEN** a new agent process runs in A's folder in the ended agent's place, below a new Neovim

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

### Requirement: The folder question is asked as a sentence

The folder question SHALL stand on the question's surface under the sentence `Start an agent in which folder?`, with the folder's line on a surface of its own (issue #125; window-look requirement "Questions stand on a surface of their own"). What enter found wrong, such as a folder that does not exist, SHALL stand below the line in red after the icon of trouble.

#### Scenario: Asked as a sentence

- **WHEN** the user presses `a`
- **THEN** the question reads `Start an agent in which folder?` above the line with the folder, and the key line names `enter` and `esc` and no other key

#### Scenario: A folder that is not there

- **WHEN** the line names a folder that does not exist and the user presses `enter`
- **THEN** the icon of trouble and `There is no such folder.` stand below the line, and no agent starts

### Requirement: The agent's title says what its session does

After the name, the agent's title bar SHALL show the icon and word of its session's status, as a yellow badge while the session waits and in quiet text otherwise, nothing until the hub lists the session, and that the agent has ended once it has (issue #125). Where the bar has room after them, it SHALL show the icon of the folder and the agent's folder in cyan, which SHALL be left out before the name is cut.

#### Scenario: Working

- **WHEN** the agent of session `review-53` is shown and its status is `working`
- **THEN** its title bar shows `Agent`, `review-53` and `working`

#### Scenario: Waiting

- **WHEN** the agent of session `review-53` is shown and its status is `waiting: question`
- **THEN** its title bar shows `question` after the icon of `waiting: question`, as a yellow badge

### Requirement: alt-g between the code and the agent keeps the full screen

When the code or the agent fills the window, `alt-g` between them SHALL keep the full screen: the pane it moves to SHALL fill the window instead. From the list it SHALL bring back the whole window, as `alt-w`, `alt-n` and `ctrl-h` to the list do (owner decision on #112, 2026-12-28; draft ADR 0058). When the full screen ends, the list, the code and the agent SHALL have the sizes they would have had without it.

#### Scenario: Full screen there and back

- **WHEN** a session's code and agent are shown, the code fills the window after `alt-s`, and the user presses `alt-g` twice
- **THEN** after the first press the agent fills the window above the key line and has the focus, and after the second the code fills it and has the focus

#### Scenario: The sizes after full screen

- **WHEN** the terminal is 80 by 24, a session's code and agent are shown, the user presses `alt-s` in the code, then `alt-g`, then `alt-s`
- **THEN** the list, the code and the agent are side by side, the list as wide as before `alt-s`, the code 10 lines high and the agent 11 (draft ADR 0037), and the agent has the focus

#### Scenario: From the list in full screen

- **WHEN** a session's code and agent are shown, the list fills the window after `alt-s`, and the user presses `alt-g`
- **THEN** the list, the code and the agent are side by side and the agent has the focus

### Requirement: Each session on screen keeps its agent below its code

Every session on screen that has an agent of the window SHALL show that agent below its own code, in its own column and as wide as its code, also while other sessions are on screen; no agent pane SHALL be shared between sessions or follow the focus (owner decision, issue #81, 2026-12-28, which amends ADR 0022; draft ADR 0061). Each column SHALL share its height between its code and its agent as the requirement "The agent stands below its code" says.

#### Scenario: Two sessions with agents

- **WHEN** the window is 160 by 40 and sessions A and B, each with an agent of the window, are on screen
- **THEN** A's agent stands below A's code and B's agent below B's code, each column's code 18 lines high and its agent 19, each below its title line

#### Scenario: The focus moves

- **WHEN** sessions A and B, each with an agent of the window, are on screen, A's agent has the focus, and the user moves the focus to B's code
- **THEN** A's agent still stands below A's code and shows A's agent, and B's agent stands below B's code

### Requirement: Each agent's title names its own session

With several sessions on screen, each agent's title bar SHALL name its own session and say what its session does, as the requirements "The agent's title names its session" and "The agent's title says what its session does" say, whichever area has the focus, after `enter`, `ctrl-v`, `alt-n`, `alt-x` or `alt-z` changed what is on screen, and after its process got a new session (owner decision, issue #81, 2026-12-28, which replaces the issue's criterion of one agent pane that follows the focus).

#### Scenario: Two titles

- **WHEN** sessions `review-53`, `working`, and `9-tui-list`, `waiting: question`, each with an agent of the window, are on screen and the list has the focus
- **THEN** the agent below `review-53`'s code names `review-53` and `working`, and the agent below `9-tui-list`'s code names `9-tui-list` and shows `question` as a yellow badge

#### Scenario: After alt-n and alt-z

- **WHEN** sessions A and B, each with an agent of the window, are on screen, B was used last, session C with an agent of the window waits, and the user presses `alt-n` and then `alt-z`
- **THEN** after `alt-n` the agent in B's former column names C, and after `alt-z` it names B again, while A's agent names A throughout

#### Scenario: After /clear

- **WHEN** sessions A and B, each with an agent of the window, are on screen and A's agent gets the new session D with the same process
- **THEN** the agent below A's former code names D, and B's agent still names B

### Requirement: alt-g stays in its column

With several sessions on screen, `alt-g` SHALL move the focus only between the code and the agent of the session whose column has the focus, and do nothing in a column without an agent. From the list it SHALL go to the agent of the session used last (side-by-side requirement "The session used last"), or, when it shows none, of the one used before it that shows one, so that `alt-w` and then `alt-g` lead back (owner decision, issue #81, 2026-12-28; draft ADR 0061, OD 7).

#### Scenario: In the right column

- **WHEN** sessions A and B, each with an agent of the window, are on screen in that order, B's code has the focus and the user presses `alt-g`
- **THEN** B's agent has the focus

#### Scenario: From the list

- **WHEN** sessions A and B, each with an agent of the window, are on screen in that order, B was used last, the list has the focus and the user presses `alt-g`
- **THEN** B's agent has the focus

#### Scenario: Back with alt-w and alt-g

- **WHEN** sessions A, B and C, each with an agent of the window, are on screen in that order, B's agent has the focus, and the user presses `alt-w` and then `alt-g`
- **THEN** after `alt-w` the list has the focus, and after `alt-g` B's agent has it again

#### Scenario: The session used last shows no agent

- **WHEN** sessions A and B are on screen in that order, A with an agent of the window and B started elsewhere, the focus was in A's agent and then in B's code, and the user presses `alt-w` and then `alt-g`
- **THEN** A's agent has the focus

#### Scenario: A column without an agent

- **WHEN** sessions A and B are on screen, B was started elsewhere, B's code has the focus and the user presses `alt-g`
- **THEN** the focus stays in B's code

### Requirement: In a narrow title the state keeps its icon

Where the agent's title bar has no room for everything, whole items SHALL leave it, one after the other: the folder; the word `Agent`; the state's word, whose icon SHALL stay on the ground it had, yellow while the session waits. Then the name SHALL be shortened at the right with `…`, and leave where not one character of it fits. The agent's icon and the state's SHALL never leave, and nothing SHALL be cut inside the state (owner, issue #81, 2026-12-29; draft ADR 0061).

#### Scenario: The word Agent leaves first

- **WHEN** an agent's title has room for its icon, the session's name and the state with its word, but not for `Agent` too
- **THEN** it shows the agent's icon without `Agent`, the whole name, and the state's icon and word

#### Scenario: Two agents side by side

- **WHEN** the agents of sessions A and B are on screen side by side, A waits on a question and B on a permission, and each title has room for the two icons and the session's name, but not for the state's word
- **THEN** each title shows the agent's icon, the whole name and the icon of its state on a yellow badge, and no part of a word that left

#### Scenario: Narrower still

- **WHEN** the window is then made so narrow that a title has no room for the whole name between the two icons
- **THEN** the title shows the start of the name with `…` and the state's icon after it, and once the window is wide again `Agent`, the whole name and the state's word

#### Scenario: Not one character of the name

- **WHEN** an agent's title has less room than the two icons, one character of the name and `…` need
- **THEN** it shows the agent's icon and the state's, and no name

#### Scenario: A name with tmux's signs

- **WHEN** the agent of a session named `a#b,c}d#{x}#[fg=red]` is shown in a title too narrow for the name
- **THEN** the title shows the start of exactly that text with `…`, and no colour changes with it
