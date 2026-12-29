Issue: #81

## Why

The window shows one session at a time: `enter` on another session puts the one on screen out of sight. ADR 0022 promised that several sessions can be shown side by side, and that the user can hide what is on screen and bring it back (`alt-x`, `alt-z`). Someone who watches two agents work, or compares two worktrees, has to switch back and forth today. The owner's decisions of 2026-12-28 on the issue settle how this works, and change one part of ADR 0022: each session keeps its own agent below its code.

## What Changes

- **Columns.** Every session on screen gets a column of its own to the right of the list, its code above its agent, as one session is shown today. The columns share the width the list leaves (OD 3).
- **`ctrl-v` in the list** opens the selected session beside the session used last (OD 4, OD 5). `enter` still replaces the session used last. A session that is already on screen gets the focus, and nothing is opened twice.
- **Whether one more fits is the user's Neovim's to say**, from its `winwidth` and the columns of its numbers and signs, never from a number of aphelion's (owner, 2026-12-28; OD 1, OD 2). Without room the window says so and nothing on screen changes. An agent's needs are unknown to Neovim; what a narrow agent looks like was tried and read, and gives no number either (design.md, "What was tried and what was read").
- **`alt-x`** hides the area with the focus, code or agent. It keeps running out of sight; the quit question still names its unsaved files.
- **`alt-z`** undoes the latest step of two kinds, a jump with `alt-n` and an area hidden with `alt-x`, the latest first, and again for the one before. It brings back exactly what was there, in its old place, and the focus the user had. Steps whose session, code or agent has ended since are skipped. `enter` and `ctrl-v` are no steps (owner, 2026-12-28).
- **`alt-n` replaces the session used last** and no longer always the one on screen; a waiting session that is on screen already only gets the focus (owner, 2026-12-28).
- **Moving between the columns:** `ctrl-h` and `ctrl-l` in Neovim's normal mode go through Neovim's splits first and then to the column beside (OD 6); `alt-g` stays in its column, and from the list goes to the agent of the session used last, so that `alt-w` and then `alt-g` lead back (owner, 2026-12-28; OD 7); `ctrl-l` from the list goes to the column right beside it; `alt-w` goes to the list from any column.
- **The list marks the sessions on screen** with an icon, so that it is seen without colour (ADR 0053; OD 13).
- **The key line** names `ctrl-v beside`, `x hide` and `z back` where they do something, and shows as many keys as fit, the most important first, as the owner decided on 2026-12-28 for whichever of #80 and #81 is built first.
- What happens when the window gets narrower, in full screen, with `alt-g`, `:q`, an agent that ends, `/clear`, a list that is started again, and on quitting with unsaved edits in hidden code is in design.md, D 6.
- `docs/tui.md` names the terminals that paste on `ctrl-v` and never pass it on, and what the user sees then (OD 14).
- Draft ADR 0061 records the columns, `alt-x`, `alt-z`, the new `alt-n` and the owner's answers to the plan's open decisions (2026-12-28). It amends ADR 0022 ("There is one agent pane") and draft ADR 0037 (`alt-n`, `alt-g` from the list), and narrows draft ADR 0058 (`ctrl-l` in Neovim's rightmost split).

## Capabilities

### New Capabilities

- `side-by-side`: the columns, `ctrl-v`, room for one more, the session used last, `alt-n` in its place, `alt-x`, `alt-z` and its steps, what is hidden, the mark of the sessions on screen, a narrower window, the columns after the list or the terminal restarts, `ctrl-v`, `x hide` and `z back` in the key line, the docs on `ctrl-v` (twenty-four requirements). It is a capability of its own, as `agents` is (#110), because in `tui` they would take the spec over 1,500 lines (ADR 0012; owner, 2026-12-28).

### Modified Capabilities

- `tui`: the list's keys and key help, `enter`, the list beside several sessions, `ctrl-h` and `ctrl-l` in Neovim and in its rightmost split, the key line, an editor the user ends, the key help's heights with three more keys, the code's title in a narrow column, how the details say a waiting session is answered.
- `agents`: `alt-n`, the keys aphelion takes in an agent, `alt-g` from the list; new: each session on screen keeps its agent below its code, each agent's title names its own session, `alt-g` stays in its column, a narrow title keeps the state's icon.
- `window-look`: an icon may stand without its word in a title bar without room for it.

## Impact

- Code: `internal/window` (the layout of several columns in `code.go` and `agent.go`, the keys `ctrl-v`, `alt-x` and `alt-z` in `keys.go`, the undo steps and the session used last kept in tmux, the question to each Neovim about its width in `editor.lua`), `internal/tui` (the mark of the sessions on screen, the list's width with it, `ctrl-v`, the messages), and the window's real-tmux tests in `cmd/aphelion`.
- Order: #137, #138 and #80 change the same files and requirements and are built first (owner, 2026-12-28). Before this change is built, its MODIFIED blocks are copied again from the living spec as those changes left it (tasks.md, 1.1).
- Decisions: draft ADR 0061. `docs/tmux-and-neovim.md` gets a row for each tmux or Neovim feature newly used (ADR 0025); Neovim's `getwininfo()` field `textoff` and tmux's layouts of several columns are expected to need rows, and to raise no oldest version, which the rows check.
- Docs: the keyboard map, `docs/keyboard-map/index.html`, through `make keymap` and in its hand-written rows of `ctrl-v`, `alt-x` and `alt-z` (CLAUDE.md, rule 13); `docs/tui.md`.
- Dependencies: none.
