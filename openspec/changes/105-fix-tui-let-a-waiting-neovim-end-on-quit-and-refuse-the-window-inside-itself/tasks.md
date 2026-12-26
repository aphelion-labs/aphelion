# Tasks

## 1. A waiting Neovim ends by itself

- [ ] 1.1 After `y`, tell each Neovim to end: `:qa!` as an expression to one that answered; the quit keys and then `:qa!` as an expression to one that did not. Close the window once each has ended, with no fixed wait. Verify: the e2e scenario "A Neovim in a prompt ends by itself": the history file holds the command and no swap file is left.
- [ ] 1.2 While a Neovim has not ended, the list names its session as not ended yet; `y` ends it by its process and closes the window, and any other key changes nothing. Verify: the e2e scenario "A Neovim that hangs", and model tests for `y` and another key while closing.

## 2. The window does not open inside itself

- [ ] 2.1 Keep the value `TMUX` had before `internal/notmux` removes it, and refuse `aphelion tui` with a message when it names the window's own socket, before anything starts. Verify: an e2e test that runs `aphelion tui` with `TMUX` naming the window's socket, sees the message and a status other than 0, and finds the same panes and clients; a unit test of the socket comparison; and `TestTUIInsideUsersTmux` still passes.

## 3. Documentation

- [ ] 3.1 Amend draft ADR 0024, "Quitting", to say that the person decides when a Neovim does not end, keeping its status `proposed`. Verify: the ADR names the not-ended line and the second `y`.

## 4. Integration

- [ ] 4.1 Run `make check`. Verify: it exits 0.

## Workflow follow-up

- Archive the change with `openspec archive` inside this pull request (ADR 0004).
