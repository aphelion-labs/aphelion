## MODIFIED Requirements

### Requirement: Keys

`j` and the down arrow SHALL select the next session, `k` and the up arrow the previous one, `enter` SHALL open the selected session's code, `ctrl-l` SHALL move to the code, `alt-s` SHALL show the list over the whole window and back, `?` SHALL show and hide the key help, and `q` and `ctrl+c` SHALL quit; the requirements below say how. Owner decision, issue #9, 2026-12-25: the list answers to no other key; issue #79 adds `enter`, `ctrl-l` and `alt-s` (ADR 0022), and issue #111 `alt-w`.

#### Scenario: Other keys do nothing

- **WHEN** the list is open and the user presses `g`, `G` or `/`
- **THEN** the screen does not change

#### Scenario: Leave

- **WHEN** the list is open, the code of no session was opened, and the user presses `q`
- **THEN** the program exits with status 0 and the terminal leaves the alternate screen

#### Scenario: Selection at the end

- **WHEN** the last session is selected and the user presses `j`
- **THEN** the last session stays selected

### Requirement: The key help lists every active key

The key help SHALL list every key the TUI answers to on the screen it was opened from, each with what it does, and no key it does not answer to. In the window it SHALL also list `alt-w`, which does nothing in the list but moves to it from the code.

#### Scenario: Help is complete

- **WHEN** the user presses `?` on the session list in the window
- **THEN** the help lists `j`, `k`, the arrows, `enter`, `ctrl-l`, `alt-w`, `alt-s`, `?`, `q` and `ctrl+c`, and no other key

### Requirement: The key line names the keys of the pane with the focus

With the focus in the list, the key line SHALL name `enter`, `ctrl-l`, `alt-s`, `?` and `q`. With the focus in the code, it SHALL name `ctrl-h`, `ctrl-l`, `alt-w` and `alt-s`, and say that `ctrl-h` and `ctrl-l` work in normal mode.

#### Scenario: Focus in the list

- **WHEN** the list has the focus
- **THEN** the last line of the window names `enter`, `ctrl-l`, `alt-s`, `?` and `q`, and not `alt-w`

#### Scenario: Focus in the code

- **WHEN** the code has the focus
- **THEN** the last line names `ctrl-h`, `ctrl-l`, `alt-w` and `alt-s`, says normal mode, and does not name `enter`

### Requirement: Quitting lets each Neovim end by itself

After `y` on the quit question, each Neovim of the window SHALL be told to end, also one that did not answer the question, and the window SHALL close once every Neovim has ended, with no fixed wait (ADR 0001, draft ADR 0024). While a Neovim has not ended, the list SHALL name its session as not ended yet; `y` SHALL then end by its process only the Neovim being ended at that moment, and any other key SHALL change nothing.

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

## ADDED Requirements

### Requirement: alt-w goes to the list from anywhere

`alt-w` SHALL move the focus to the list from any pane of the window, whatever its program does, also when it hangs, waits in a prompt or is in insert mode, because aphelion's tmux server takes the key before the pane (owner decision, issue #111, 2026-12-26). From full screen it SHALL bring back the whole window. In the list it SHALL do nothing, also in full screen. No program in the window SHALL receive `alt-w`.

#### Scenario: A hanging Neovim in front

- **WHEN** the code has the focus, its Neovim runs a loop that reads no key, and the user presses `alt-w`
- **THEN** the list has the focus
- **AND** when the user then presses `q`, the list asks the quit question

#### Scenario: From full screen

- **WHEN** the code fills the window and the user presses `alt-w`
- **THEN** the list and the code are side by side and the list has the focus

#### Scenario: In the list

- **WHEN** the list has the focus, beside the code or over the whole window, and the user presses `alt-w`
- **THEN** nothing changes

### Requirement: Neovims end one after another

After `y`, the window's Neovims SHALL end one after another, each only once the one before has ended, so that no two write their history file at once. A Neovim SHALL count as ended only once its process has ended. Those that answered the quit question SHALL end first, then those that did not, each in the order of the question. No error while a Neovim ends SHALL keep it waiting for a key.

#### Scenario: History of every Neovim kept

- **WHEN** four sessions' Neovims each have commands of their own in their history and the user presses `q` and then `y`
- **THEN** the history file holds every one of those commands, and no temporary file `*.tmp.*` is left beside it

#### Scenario: A hanging Neovim costs the others nothing

- **WHEN** session A's Neovim runs a loop that reads no key, session B's Neovim has a command in its history, and the user presses `q` and then `y`
- **THEN** B's Neovim ends by itself and has written that command to its history file, and the list names only A as not ended yet, with `y ends A now` as its last line

#### Scenario: The second y ends only one

- **WHEN** session A's Neovim refuses `:qa!`, session B's Neovim has a command in its history, the question names A first, and the user presses `q` and then `y`
- **THEN** the list names A and then B as not ended yet, and B's Neovim still runs
- **AND** when the user presses `y` again, B's Neovim ends by itself and has written that command to its history file, and the window closes
