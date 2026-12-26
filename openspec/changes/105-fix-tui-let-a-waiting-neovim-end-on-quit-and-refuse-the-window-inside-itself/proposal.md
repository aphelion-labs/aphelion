Issue: #105

# Proposal

## Why

Two gaps in the window, which the reviewer of #88 found by reading the code at 0d4675c.

1. `y` on the quit question kills, by its process id, every Neovim that did not answer the question, at once after those that answered have ended. A Neovim held in a prompt gets no chance to act on the keys that end it, so it loses its history and marks and leaves swap files. ADR 0024 means to kill only a Neovim that does not end by itself.
2. aphelion removes `TMUX` from its environment (`internal/notmux`), and with it tmux's guard against nesting. `aphelion tui` run inside the window, for example from a terminal in its Neovim, attaches the window to itself.

The living spec says neither when a Neovim counts as not ending nor what `aphelion tui` does inside the window, so this fix comes with a change folder (ADR 0004).

## What Changes

- After `y`, every Neovim is told to end and the window closes once each has ended. aphelion cannot tell a Neovim that will still end from one that hangs without a clock, and a fixed wait is a number nobody can justify (ADR 0001). So the person decides: while a Neovim has not ended, the list names its session as not ended yet, and `y` ends it by its process id and closes the window. A Neovim that reads the keys, such as one in a prompt, ends before anyone sees that line.
- `aphelion tui` inside the window says that this terminal is already in aphelion's window, exits with a status other than 0 and leaves the window as it is. It knows by the value `TMUX` had before aphelion removed it: the window's own socket.
- Draft ADR 0024, "Quitting", says who decides that a Neovim does not end.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui`: "Quitting asks and closes everything" points to the new requirement "Quitting lets each Neovim end by itself"; the new requirement "The window does not open inside itself".

## Impact

- Code: `internal/window` (`quit.go`, the check for the window's own socket), `internal/tui` (the quit question after `y`), `internal/notmux`, `cmd/aphelion`.
- Docs: draft ADR 0024.
- Dependencies: none.
