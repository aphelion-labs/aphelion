Issue: #79

# Proposal

## Why

Today `aphelion tui` shows the sessions, and code is edited in another program. On 2026-12-25 the owner decided that people edit code inside aphelion, in their own Neovim, in one window with the list of sessions (ADR 0022). This change is the first step: the list on the left and, beside it, the code of the session you open. The agent's pane comes with #10.

## What Changes

- `aphelion tui` opens one window, arranged by a tmux server of aphelion's own with no prefix key, on a socket in `$XDG_RUNTIME_DIR/aphelion/`. It works inside and outside the user's tmux and never contacts the user's tmux server or reads its configuration (draft ADR 0023).
- `enter` on a session opens its code in the user's own Neovim, with the user's own setup, started in the session's folder. Each opened session keeps its own Neovim, which keeps running while another session is shown, so files, cursor and unsaved edits are still there on return. aphelion adds its keys on Neovim's command line and changes no file of the user's.
- The list stands on the left, as wide as its rows need but at most a third of the window, and the details of the selected session go below the list. With no code open, the list takes the whole window, as today (OD 1).
- `ctrl-h` and `ctrl-l` move between the list and the code, after Neovim's own splits. `alt-s` is full screen and back. One line at the bottom always shows the keys that are special to aphelion where the focus is (draft ADR 0024).
- Closing the terminal closes nothing; `aphelion tui` returns to the same window. `q` in the list says what is open, asks, names every unsaved file, and then closes everything, so nothing of the window is left running.
- Without tmux or Neovim, or with versions older than draft ADR 0025 gives, `aphelion tui` names what to install and does not start. The daemon needs neither.
- A session whose folder is gone, or that runs on another machine, says so and opens nothing.
- Text from sessions reaches tmux only as text: tmux never expands it as a format.
- **BREAKING** for the tui spec: the TUI now writes sockets and starts programs (tmux, Neovim), so the requirement "The TUI writes only to the terminal" is replaced by "The TUI writes only its sockets". `enter` and `ctrl-h`/`ctrl-l` are no longer keys that do nothing.

Five decisions were for the owner, each with options and one recommendation, in design.md "Decisions of the owner": how the list and the code share the width (OD 1), which file opens first (OD 2), the oldest tmux and Neovim (OD 3), a session of another machine (OD 4) and the clipboard (OD 5). The owner answered all five on 2026-12-25: a third of the window at most for the list instead of the recommended half, and the recommendation for the other four. The delta spec follows the answers and cites each.

Later tickets build on this one and are not part of it: the agent pane (#10), what a session changed (#80), several sessions side by side (#81), changing the keys (#82) and jumping to a session started elsewhere (#83). design.md "What later tickets need from this one" says what each needs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui`: the session list becomes the left column of one window with the user's Neovim; new keys, quitting, the tmux server, sockets, and the check for tmux and Neovim.

## Impact

- Code: `internal/tui` (list in its pane, new keys, quit question), a new package for the window's tmux server and the editors, `cmd/aphelion` (`aphelion tui` checks the programs and attaches). The Lua that aphelion passes to Neovim is embedded in the binary.
- Dependencies: tmux and Neovim on the user's machine, for `aphelion tui` only (ADR 0022). No new Go module is planned.
- Tests: an integration suite that runs on a tmux server of its own with a real Neovim and its own `HOME`, skipped with a clear message where tmux or Neovim is missing. CI installs both.
- Docs: `docs/tui.md`, `README.md` (what works today), draft ADRs 0023, 0024 and 0025.
- Daemon, hub and feed: unchanged.
