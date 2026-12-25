# Tasks

Acceptance criteria (AC) are numbered in the order issue #72 lists them: AC1 the list follows the chosen draft at 80x24 and 120x36, with golden-file tests; AC2 readable on dark and light terminals and with `NO_COLOR`; AC3 a long session name does not shorten the other rows; AC4 facts read as plain sentences with local times, and none is cut without a sign; AC5 the style guide is an ADR. "OD n" is decision n in design.md, "Answered decisions". A drawing letter refers to design.md, "The screen".

## 1. Owner decisions

- [x] 1.1 Record the owner's answers to OD 1, OD 2 and OD 3 (2026-12-25) in the tui delta spec, design.md and draft ADR 0020, removing each "Open decision" label that is answered and redrawing the drawings; verify that no answered decision is still labelled open and that `openspec validate 72-tui-colours-layout-and-a-style-guide --strict` passes
- [x] 1.2 Record the owner's answers on the status in words, the fact wording, the order of the details, grey, amber on light backgrounds and hidden sessions (2026-12-25) in both delta specs, design.md and draft ADRs 0020 and 0021; verify that the table in design.md "Status and facts" has the source of every fact in brackets at its end

## 2. Facts with a time (daemon, draft ADR 0021)

- [ ] 2.1 Change the fact type in `internal/session` and `internal/feed` from a string to an object with `text` and an optional UTC `at`, and compare facts by both fields for the requirement "Events only on meaningful change"; verify `internal/feed` tests that a fact whose `at` changes produces an `updated` event, and that `at` is written in UTC when the local zone is not UTC (AC4)
- [ ] 2.2 Rewrite the facts of `internal/adapter/claudecode/status.go` and `internal/feed/differ.go` to the texts and times of design.md "Status and facts", dropping the `unknown time` stand-in; verify a test case for each row of the table, including `Asked to use Bash (hook)` and `Busy (registry)` with their `at`, and `No status (registry)` with none (AC4)
- [ ] 2.3 Regenerate the golden feed fixtures in `testdata/feed/claude-code/` with the adapter's own golden test update path; verify the golden test passes and `git diff` shows only the fact shape and wording change
- [ ] 2.4 Update the facts in `cmd/aphelion` tests and the `status_facts` row in `docs/daemon.md`; verify `make test` passes and the doc shows the object shape with one example

## 3. Layout C (TUI)

- [ ] 3.1 Draw the header line and the line under it on every screen, in the form of design.md "The header and the screens without a list"; verify the golden files of the screens without a list show the new header and their bodies unchanged
- [ ] 3.2 Draw the list, one line per session with its marks, name and status, a waiting status without its `waiting: ` prefix, names giving way first; side by side it is as wide as its rows on screen need, at most half the screen (AC1, AC3); verify a test at 80x24 with one long name and five short ones in which the list side is 40 columns wide, only the long name ends in `…` and every other row shows its name and status whole, and a test that `waiting: input needed` reads `input needed` after `!` in the list
- [ ] 3.3 Draw the details in the order name, status, latest action, facts under `Why`, folder shortened from the left, branch cut at the right; the latest action and the facts wrap and carry their local time as `15:04` today and `2 Jan 15:04` otherwise (AC4); verify tests run with a fixed time zone and a fixed date for a fact today, a fact on another day, a fact without `at`, a latest action with `running` true (label `Latest action, no result yet`) and with `running` false (label `Latest action`), one longer than the details are wide, and a session without activity, and that the TUI code never reads inside a fact's text
- [ ] 3.4 Write the status in the details as design.md "The status in words" says; verify tests that `waiting: permission` reads `Waiting for your permission`, `waiting: question` reads `Waiting for your answer`, and that `waiting: input needed`, `waiting` and `working` are shown as served and `compacting` as `? compacting`
- [ ] 3.5 When the details are taller than the room for them, end them with a line `…` instead of cutting them at `view.go:115`; verify a test, side by side and stacked, at a height where they do not fit, that their last line is `…` and that the folder and the branch are the first to go (AC4)
- [ ] 3.6 Put the details below the list on a terminal narrower than 80 columns, with the list at most half of the rows below the header; verify tests that 80 columns gives two sides and 79 columns gives the details below, that six sessions at 43x36 take six rows, that twelve sessions at 43x20 take nine, and that no line is wider than the terminal
- [ ] 3.7 Show `…` on the first or last row of the list where sessions are hidden, and keep the selected session visible, as design.md "Rules the drawings follow" says; verify tests, side by side and stacked, with the first, a middle and the last session selected in a list longer than its room, and with room for one row (AC4)
- [ ] 3.8 Add golden files without colour for drawing A at 80x24, drawing B at 120x36, drawing C at 43x36 and drawing D at 43x20, replacing the two-line goldens of #9 (AC1); verify `go test ./internal/tui/...` compares them and fails when the layout changes

## 4. Colours (draft ADR 0020)

- [ ] 4.1 Add the colour roles of design.md "Colours": teal `#26CEB4` on dark and `#167969` on light, the terminal's yellow and red, grey as the faint attribute without a colour, and nothing else, with the background taken from `tea.BackgroundColorMsg` and dark until it arrives; drop the reverse video of the selected row and the faint custom status; verify tests that on a dark background the waiting `!`, count and statuses are amber and nothing else is, that on a light background only `!` and the count are amber and the waiting status is bold in the normal text colour, that idle and exited rows are faint with no colour, and that only a trouble state in the header is red (AC2)
- [ ] 4.2 Draw no colour for every non-empty value of `NO_COLOR`; the colour profile does this only for `1` and other true values (design.md "Context"); verify a test with `NO_COLOR=1` and one with `NO_COLOR=yes` (AC2)
- [ ] 4.3 Add golden files with colour for drawing A on a dark background and on a light background, and one with `NO_COLOR` set (AC2); verify that the light golden differs from the dark one only in the teal and in the statuses of waiting sessions, and that the `NO_COLOR` golden holds no colour escape sequence and the same characters as the layout golden of task 3.8

## 5. Style guide and docs

- [ ] 5.1 Keep draft ADRs 0020 and 0021 in `docs/decisions/` with their rows in `docs/decisions/README.md` and in line with what was built (AC5); verify the ADR files and the README rows exist, and that the build run changed no status, because only the owner sets `accepted`
- [ ] 5.2 Update `docs/tui.md` for the layout, wide and narrow, the colours, the status in words, local times and the sign where something is hidden, and point it to ADR 0020; verify the doc no longer says that fact times are UTC, that facts sit below the list at every width or that the selected row is in reverse video
- [ ] 5.3 Run `make check`; verify it passes, including the `mnd` linter on the new layout code, where every named constant cites ADR 0020, an owner decision of issue #72 or a spec requirement

## Workflow follow-up

- Archive the change with `openspec archive 72-tui-colours-layout-and-a-style-guide` in the same PR (ADR 0004), through `/aphelion-sdlc:issue-finish`.

## Before the merge

This is for the owner's session, not for the build run, so it has no box to tick: `/aphelion-sdlc:issue-finish` stops at an unticked task.

- Look at the list in real terminals before the pull request is merged: that grey, drawn faint, can be read and told apart from normal text on a dark and on a light theme, that a waiting session stands out on both, and that `#167969` is used on the light one.
