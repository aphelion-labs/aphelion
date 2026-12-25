Issue: #72

# Proposal

## Why

The session list of #9 works, but it has no colour, and real use showed three faults: one long session name takes the room from the activity in every row, the facts are too technical (`registry: status "busy" since 2026-12-25T15:17:40Z`), and on a short terminal the end of the facts is cut off without a sign (`internal/tui/view.go:115`). The later screens (#60, #61, #62) need one look to follow. On 2026-12-25 the owner chose layout C (split) and the colour rules in the issue.

## What Changes

- The list becomes layout C: one line per session on the left (marks, name, status), and the details of the selected session on the right (name, status, facts, latest activity, folder, branch). This replaces the two lines per session and the facts at the bottom of #9 (owner, issue #72, 2026-12-25).
- In the list a waiting status drops its `waiting: ` prefix, because the `!` mark already says it, as the owner's drawing shows. The details side shows the status word verbatim.
- Colours: teal for aphelion itself, amber only for waiting, grey for idle, exited, folders, branches, labels and lines, red only for trouble. Amber, grey and red come from the terminal's theme. The screen stays readable with `NO_COLOR` and on light terminals.
- A long name is cut in its own row and shortens no other row.
- **BREAKING** (feed shape): each entry of `status_facts` becomes an object with a plain-sentence `text` and the time `at` the fact was observed, in UTC. The TUI shows `at` in local time and never parses `text` (draft ADR 0021). The feed's only reader today is the TUI in the same binary.
- When the details do not fit the height, their last line is `…`, so nothing is cut without a sign.
- The style guide is draft ADR 0020, for #60, #61 and #62 to follow.

Three values stay open for the owner, each with options and a recommendation in design.md: how the width is shared between the two sides (OD 1), what the screen does when it is too narrow for two sides (OD 2), and the darker teal for light backgrounds (OD 3).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui`: the layout, the colours, how a waiting status reads in the list, how facts and their times are shown, and the sign when the details are cut.
- `daemon`: the shape and wording of `status_facts`, so the TUI can show local times without parsing.

## Impact

- Code: `internal/tui` (view, model for the terminal background, tests and golden files); `internal/session` and `internal/feed` (the fact type); `internal/adapter/claudecode` (fact texts and times); `cmd/aphelion` tests that read facts.
- Fixtures: the golden feed in `testdata/feed/claude-code/` is regenerated (daemon requirement "Golden feed fixtures for the Claude Code adapter").
- Feed: `status_facts` changes shape inside `aphelion.session.v0` (draft ADR 0021). The hub passes events through unchanged and needs no code change.
- Docs: `docs/tui.md`, `docs/daemon.md`, and two draft ADRs, 0020 and 0021.
- Dependencies: none new. lipgloss v2 already detects the terminal's background and honours `NO_COLOR`.
- Out of scope: custom themes, animations and decorative borders (issue #72); the screens of #60, #61 and #62, which follow ADR 0020 when they are built.
