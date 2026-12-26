## MODIFIED Requirements

### Requirement: Keys

`j` and the down arrow SHALL select the next session, `k` and the up arrow the previous one, `enter` SHALL open the selected session's code, `ctrl-l` SHALL move to the code, `alt-s` SHALL show the list full screen and back, `?` SHALL show and hide the key help, and `q` and `ctrl+c` SHALL quit; the requirements below say how. Owner decision, #9, 2026-12-25: the list answers to no other key; #79 adds `enter`, `ctrl-l` and `alt-s` (ADR 0022), #111 `alt-w`, and #10 `a`, `alt-g` and `alt-n`.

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

The row of open code whose session the hub does not list SHALL read `code open` in place of a status, because the hub says nothing about that session any more (ADR 0008); with an agent of the window below the code, it SHALL read what the requirement "A started agent keeps a row" says. Its details SHALL show the folder and say why there is no status: that the daemon no longer lists the session or lists none for this code or agent, or, without a daemon, what the screen without a daemon says.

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
