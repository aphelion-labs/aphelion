Issue: #137

# Proposal

## Why

In Claude Code and opencode, `shift-enter` and `ctrl-enter` make a new line, in terminals that send them. In an agent inside aphelion's window they arrive as a plain `enter`, so a half-written message is sent. aphelion's own tmux causes this: it neither asks the terminal for these keys nor passes them on. The owner decided on 2026-12-28, in the key review (#112), that aphelion's tmux passes them on.

## What Changes

- aphelion's tmux server asks the terminal for keys in their long form ("extended keys") and passes them on to the program in a pane that asked for them, so an agent tells `shift-enter` and `ctrl-enter` apart from `enter`.
- A program that did not ask, such as the list, gets these keys as before. `esc`, `enter`, `ctrl-j`, `alt-enter`, every key of aphelion and the keys of Neovim arrive as before with the oldest and the newest tmux that aphelion accepts.
- aphelion's tmux does not ask terminals for keys in the kitty protocol: tmux 3.6 then no longer understands `esc` (owner, issue #137).
- `docs/tui.md` says which terminals send these keys without a setting, which ones need a setting and what it is, where the key cannot work (GNOME Terminal, Ptyxis), and what the user's own tmux needs when aphelion runs inside it.
- Draft ADR 0059 records the decision and its two open decisions: which terminals aphelion's tmux takes to have extended keys, and what happens with a tmux that drops these keys for a program that did not ask (tmux 3.2a does, tried 2026-12-28).
- Neither the oldest tmux nor the oldest Neovim changes: `extended-keys` and `terminal-features` came with tmux 3.2 (`CHANGES` "FROM 3.1c TO 3.2"), unless the owner chooses to raise the minimum under the second open decision.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui`: two new requirements. One says that the window passes `shift-enter` and `ctrl-enter` on to a program that asked for extended keys. The other says that every other key, and these two for a program that did not ask, arrive as before.

## Impact

- Code: the tmux settings of the window in `internal/window/window.go` (`settings`), and the window's tests in `internal/window` and `cmd/aphelion`, which need a stand-in terminal that sends keys in their long form.
- `internal/window/keys.go` does not change: no key of aphelion's is added, changed or dropped.
- Documentation: `docs/tui.md`. The keyboard map gets a hand-written row for Claude Code's `shift-enter`, and its note on terminals (rule 13 of `CLAUDE.md`).
- Decisions: draft ADR 0059, and two rows in the table of tmux features in `docs/tmux-and-neovim.md` (ADR 0025) (`extended-keys`, `terminal-features`).
- The agents spec's requirement "In an agent every other key is the agent's" is unchanged; it already says these keys are the agent's.
