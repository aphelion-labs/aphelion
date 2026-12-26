Issue: #111

# Proposal

## Why

Three gaps in the window, found in a real terminal while testing #109 and in the review of #109.

1. When the Neovim in front hangs or waits in a prompt, `ctrl-h` goes to Neovim, which does not read it. From a real hang (`:lua while true do end`) no key reaches the list, the other sessions or the quit question. The tests did not see it because they sent keys straight to the list's pane.
2. After `y`, every Neovim gets `:qa!` at once, and all of them write the same ShaDa file. The losers of that race lose their history, leave `main.shada.tmp.*` files in the user's Neovim folder, and sometimes wait at "Press ENTER" after `E137` or `E138`, which keeps the window open under "Not ended yet" although nothing hangs (owner's measurement on issue #111: 4 Neovims at once kept 32 of 40 entries, one after another 32 of 32).
3. A Neovim that refuses `:qa!`, for example because an autocommand stops it, counts as ended, because `:qa!` returned, and is then killed without being named. `docs/tui.md`, "Quitting", does not mention "Not ended yet" and the second `y`.

## What Changes

- `alt-w` goes to the list from anywhere, as a key of aphelion's own tmux server like `alt-s`, so the pane in front does not need to read it. From full screen it brings back the whole window; in the list it does nothing (owner decision, issue #111, 2026-12-26). It is in the key table, the `?` help and the key line of the code. `ctrl-h` stays as it is.
- After `y` the Neovims end one after another: those that answered the question first, then those that did not, each once the one before has ended. A Neovim has ended only when its process has, which aphelion learns from its socket without a clock.
- Neovims quit with `silent! qa!`, so an error while writing ShaDa cannot leave one waiting at "Press ENTER".
- While the Neovims end, the list names them in the order they end, and `y ends <session> now` names the one a second `y` ends. That `y` kills only that one; the rest still end by themselves.
- Draft ADR 0024, "Keys" and "Quitting", and `docs/tui.md` say so.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui`: "Keys", "The key help lists every active key", "The key line names the keys of the pane with the focus" and "Quitting lets each Neovim end by itself" change; the new requirements "alt-w goes to the list from anywhere" and "Neovims end one after another".

## Impact

- Code: `internal/window` (`keys.go`, `quit.go`: `End` waits for the process, the new `Kill`), `internal/tui` (`quit.go`: one after another, the second `y`; `model.go`, `window.go`), and the tests in `cmd/aphelion`.
- Docs: draft ADR 0024, `docs/tui.md`.
- Dependencies: none.
