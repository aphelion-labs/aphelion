Issue: #123

# Proposal

## Why

In aphelion's window the grey for quiet text never appears, not even in a terminal with 24-bit colour, so everything is the normal text colour. The list draws the grey only when it finds 24-bit colour, and in the window it runs in aphelion's own tmux, where it always finds 256 colours.

The first way tried in pull request #124 was to ask tmux whether the terminal has 24-bit colour. The review found that it cannot be right inside the user's own tmux: that tmux says "24-bit colour" whatever its terminal is, and rounds the grey to one of 256 colours where the terminal has no more, possibly below the contrast of 4.5:1.

## What Changes

- The grey is one of the 24 greys of the 256-colour palette, 232 to 255, and is sent as that palette colour. A terminal with 24-bit colour and one with 256 colours show the same grey, and a tmux between has nothing to round, so nobody has to know which of the two the terminal is. As before it is the quietest grey with at least 4.5:1 with the terminal's background, and never louder than the text. It is no longer tinted by the theme.
- On a terminal with 256 colours quiet text is therefore grey, where it was the normal text colour (owner, OD 1, issue #84, 2026-12-25). The owner confirmed this change on issue #123 on 2026-12-26. With 16 colours and with `NO_COLOR` it stays the normal text colour. In the window, tmux says which terminals have 256 colours.
- When a terminal shows the window or leaves it, the list asks for the terminal's colours again, so the grey and the teal are right after the window was closed and opened elsewhere. Over a slow connection it asks once more when tmux knows the answer.
- Draft ADR 0050 records this, draft ADR 0020 and draft ADR 0025 follow it, and so does `docs/tui.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui`: "Grey is for what is quiet" and "Quiet text falls back to the normal text colour" change; the new requirement "The colours follow the terminal that shows the window".

## Impact

- Code: `internal/tui` (`style.go`: which grey; `window.go` and `model.go`: when the list asks), `internal/window` (`window.go`: two hooks, `Palette`, `AwaitClients`, `-2`), and tests in both and in `cmd/aphelion`.
- Docs: draft ADRs 0020, 0025 and 0050, `docs/tui.md`.
- Dependencies: `github.com/charmbracelet/ultraviolet`, which Bubble Tea already brings, is now used directly for one message type.
- Not part of this: a new, colourful look (#125).
