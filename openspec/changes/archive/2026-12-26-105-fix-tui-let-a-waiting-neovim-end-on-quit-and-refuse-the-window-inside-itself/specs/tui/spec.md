## MODIFIED Requirements

### Requirement: Quitting asks and closes everything

`q` and `ctrl+c` in the list SHALL quit. When no Neovim of the window runs, they SHALL close the window at once. Otherwise they SHALL first name each file with an unsaved edit together with its session, then name the sessions whose code is open, and ask. `y` SHALL then end every Neovim of the window, throwing away its unsaved edits, as the requirement "Quitting lets each Neovim end by itself" says, and then close the window; any other key SHALL close the question and keep everything (ADR 0022).

#### Scenario: An unsaved edit

- **WHEN** session A's Neovim has an unsaved edit in `internal/hub/hub.go` and the user presses `q` in the list
- **THEN** the list's pane names A and `hub.go` and asks, and every Neovim keeps running until the user answers

#### Scenario: Keep working

- **WHEN** the question is shown and the user presses `n`
- **THEN** the question closes, and every Neovim and the unsaved edit are still there

#### Scenario: Nothing open

- **WHEN** the code of no session was opened and the user presses `q`
- **THEN** the window closes without a question

## ADDED Requirements

### Requirement: Quitting lets each Neovim end by itself

After `y` on the quit question, each Neovim of the window SHALL be told to end, also one that did not answer the question, and the window SHALL close once every Neovim has ended, with no fixed wait (ADR 0001, draft ADR 0024). While a Neovim has not ended, the list SHALL name its session as not ended yet; `y` SHALL then end each such Neovim by its process and close the window, and any other key SHALL change nothing.

#### Scenario: A Neovim in a prompt ends by itself

- **WHEN** session A's Neovim has run a command, waits in its hit-enter prompt, and the user presses `q` and then `y`
- **THEN** the window closes without another key, A's Neovim has written that command to its history file, and no swap file of A's Neovim is left

#### Scenario: A Neovim that hangs

- **WHEN** session A's Neovim runs a loop that reads no key, and the user presses `q` and then `y`
- **THEN** the list names A as not ended yet and the window stays
- **AND** when the user presses `y` again, no process of the window runs and none of its sockets is left

### Requirement: The window does not open inside itself

When `aphelion tui` runs in a pane of the window, for example in a terminal inside its Neovim, it SHALL say that this terminal is already in aphelion's window, exit with a status other than 0, and leave the window as it is. It SHALL tell so by the value `TMUX` had when it started, which names the window's own tmux socket.

#### Scenario: aphelion tui inside the window

- **WHEN** the window is open and the user runs `aphelion tui` in one of its panes
- **THEN** it says that this terminal is already in aphelion's window and exits with a status other than 0, and the window has the same panes and clients as before

#### Scenario: Inside the user's tmux

- **WHEN** `TMUX` names the user's own tmux server and the user runs `aphelion tui`
- **THEN** the window opens as the requirement "The window runs on a tmux server of aphelion's own" says
