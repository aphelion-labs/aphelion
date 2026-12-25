# Tasks

Acceptance criteria (AC) are numbered in the order issue #72 lists them: AC1 the list follows the chosen draft at 80x24 and 120x36, with golden-file tests; AC2 readable on dark and light terminals and with `NO_COLOR`; AC3 a long session name does not shorten the other rows; AC4 facts read as plain sentences with local times, and none is cut without a sign; AC5 the style guide is an ADR. "OD n" is Open decision n in design.md. A drawing letter refers to design.md, "The screen".

## 1. Owner decisions

- [ ] 1.1 Record the owner's answers to OD 1, OD 2 and OD 3 in the tui delta spec, design.md and draft ADR 0020, removing each "Open decision" label that is answered and redrawing drawings A to D if an answer differs from the recommendation; verify that no answered decision is still labelled open and that `openspec validate 72-tui-colours-layout-and-a-style-guide --strict` passes
- [ ] 1.2 Confirm with the owner, in the PR review, the fact wording of design.md "Facts" and the choice of draft ADR 0021; verify the review thread records the answer and the table in design.md matches it

## 2. Facts with a time (daemon, draft ADR 0021)

- [ ] 2.1 Change the fact type in `internal/session` and `internal/feed` from a string to an object with `text` and an optional UTC `at`, and compare facts by both fields for the requirement "Events only on meaningful change"; verify `internal/feed` tests that a fact whose `at` changes produces an `updated` event, and that `at` is written in UTC when the local zone is not UTC (AC4)
- [ ] 2.2 Rewrite the facts of `internal/adapter/claudecode/status.go` and `internal/feed/differ.go` to the texts and times of design.md "Facts", dropping the `unknown time` stand-in; verify `status_test.go` cases for each row of the table, including `Registry says busy` with its `at` and `Registry has no status` with none (AC4)
- [ ] 2.3 Regenerate the golden feed fixtures in `testdata/feed/claude-code/` with the adapter's own golden test update path; verify the golden test passes and `git diff` shows only the fact shape and wording change
- [ ] 2.4 Update the facts in `cmd/aphelion` tests and the `status_facts` row in `docs/daemon.md`; verify `make test` passes and the doc shows the object shape with one example

## 3. Layout C (TUI)

- [ ] 3.1 Draw the header line and the line under it on every screen, in the form of design.md "The header and the screens without a list"; verify the golden files of the screens without a list show the new header and their bodies unchanged
- [ ] 3.2 Draw the list side, one line per session with its marks, name and status, a waiting status without its `waiting: ` prefix, and the width of OD 1's answer, names giving way first (AC1, AC3); verify a test with one long name and five short ones in which only the long name ends in `…` and every other row shows its name and status whole, and a test that `waiting: input needed` reads `input needed` after `!` in the list
- [ ] 3.3 Draw the details side: the name, the status verbatim, the facts under `Why` with their local times as `15:04` today and `2 Jan 15:04` otherwise, the latest activity with its time, the folder shortened from the left and the branch cut at the right (AC4); verify tests run with a fixed time zone and a fixed date for a fact today, a fact on another day, a fact without `at` and a session without activity, and that the TUI code never reads inside a fact's text
- [ ] 3.4 When the details are taller than the room, end them with a line `…` instead of cutting them at `view.go:115`; verify a test at a height where the facts do not fit that the last line of the details side is `…` (AC4)
- [ ] 3.5 Apply OD 2's answer when the terminal is too narrow for both sides; verify a test at the narrow size of drawing C or D that no line is wider than the terminal and every session's marks are shown
- [ ] 3.6 Add golden files without colour for drawing A at 80x24, drawing B at 120x36 and the narrow drawing of OD 2's answer, replacing the two-line goldens of #9 (AC1); verify `go test ./internal/tui/...` compares them and fails when the layout changes

## 4. Colours (draft ADR 0020)

- [ ] 4.1 Add the colour roles of design.md "Colours": teal `#26CEB4` on dark and OD 3's teal on light, the terminal's yellow, bright black and red, and nothing else, with teal chosen from `tea.BackgroundColorMsg` and dark until it arrives; drop the reverse video of the selected row and the faint custom status; verify tests that the waiting `!` and status are amber and nothing else is, that idle and exited rows are grey, and that only a trouble state in the header is red (AC2)
- [ ] 4.2 Add golden files with colour for drawing A on a dark background and on a light background, and one with `NO_COLOR` set (AC2); verify that the light golden differs from the dark one only in the teal, and that the `NO_COLOR` golden holds no colour escape sequence and the same characters as the layout golden of task 3.6

## 5. Style guide and docs

- [ ] 5.1 Keep draft ADRs 0020 and 0021 in `docs/decisions/` with status `proposed` and their rows in `docs/decisions/README.md`, updated with the owner's answers (AC5); verify the ADR files and the README rows exist and no status says `accepted`
- [ ] 5.2 Update `docs/tui.md` for the layout, the colours, local times and the sign when the details are cut, and point it to ADR 0020; verify the doc no longer says that fact times are UTC or that facts sit below the list
- [ ] 5.3 Run `make check`; verify it passes, including the `mnd` linter on the new layout code, where every named constant cites ADR 0020, an owner decision of issue #72 or a spec requirement

## Workflow follow-up

- Archive the change with `openspec archive 72-tui-colours-layout-and-a-style-guide` in the same PR (ADR 0004), through `/aphelion-sdlc:issue-finish`.
