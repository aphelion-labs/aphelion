Issue: #84

# Proposal

## Why

The TUI draws quiet text with the faint attribute (requirement "Grey is for what is quiet", #72). Several terminals, among them VTE, which the GNOME terminals use, dim a colour by darkening it. On a dark background that makes text quieter; on a light one it makes it stronger. Issue #84 measured it: on Catppuccin Latte normal text has a contrast of 7.1:1 and faint text 10.8:1, so idle sessions, labels, folders, branches, lines and the key hint stand out more than the text that matters. The living spec requires the faint attribute, so the spec itself is wrong and this is a fix with a change folder (ADR 0004).

## What Changes

- Grey is no longer the faint attribute. Owner decision, issue #84, 2026-12-25: aphelion asks the terminal for its text colour and its background colour, and draws quiet text in a colour between the two, moved from the text colour towards the background as far as a contrast of 4.5:1 with the background allows. 4.5:1 is the WCAG 2 level AA value for normal text, which draft ADR 0020 already uses for the teal.
- A theme whose text colour has less than 4.5:1 against its background gets quiet text in the normal text colour.
- Quiet text is drawn in the normal text colour while the terminal has not reported both colours, with `NO_COLOR`, and on a terminal with 16 colours (issue #84, "Recommended for the spec"). The screen never waits for the answer; it redraws with the grey when the answer arrives.
- On a terminal with 256 colours quiet text is drawn in the normal text colour too (owner, OD 1 in design.md, issue #84, 2026-12-25).
- No faint attribute is left in the TUI. Without colour, the screen uses bold only.
- ADR 0020, still proposed, and `docs/tui.md` say how the grey is made and why it is not the faint attribute (issue #84, acceptance criteria).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui`: the requirement "Grey is for what is quiet" says how the grey is made instead of requiring the faint attribute; "The screen works without colour" drops faint from what stays without colour; "Teal follows the terminal's background" no longer claims that the grey is the same on light and dark backgrounds.

## Impact

- Code: `internal/tui` (the styles in `style.go`, the start-up requests and message handling in `model.go`) and its golden files and tests.
- Docs: `docs/decisions/0020-tui-style-guide.md` (still proposed) and `docs/tui.md`.
- Dependencies: none new. Bubble Tea v2, already used, asks the terminal for both colours (`RequestForegroundColor`, `RequestBackgroundColor`).
- No other capability changes; the hub and the daemon are untouched.
