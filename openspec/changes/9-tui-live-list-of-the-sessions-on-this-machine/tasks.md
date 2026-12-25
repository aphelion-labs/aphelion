# Tasks

Acceptance criteria (AC) are numbered in the order issue #9 lists them: AC1 teatest golden files for the list, the key help and the screen without a daemon; AC2 the hub's status on each row and the selected session's facts; AC3 a change appears without a key press, against a real hub on a socket; AC4 an unknown status is marked without colour; AC5 a waiting session is recognisable without colour; AC6 the screens without a daemon and after it stops, and reconnecting; AC7 control and wide characters in session text; AC8 `?` lists every active key; AC9 nothing written except to the terminal. "OD n" is decision n in design.md, "Owner decisions". A drawing letter refers to design.md, "The screen".

## 1. Owner decisions

- [x] 1.1 Record the owner's answer to each of OD 1 to 8 in the spec delta and design.md, adding the scenarios design.md names for each answer; verify that no "Open decision" label is left on an answered one, that `openspec validate --strict` passes, and change the tasks below first if an answer differs from the recommendation

## 2. Dependencies and command

- [ ] 2.1 Add `charm.land/bubbletea/v2`, `charm.land/bubbles/v2` and `charm.land/lipgloss/v2` at exact versions, and `github.com/charmbracelet/x/exp/teatest/v2` at an exact pseudo-version for tests (ADR 0002); verify go.mod pins all four and `make build` passes with `CGO_ENABLED=0`
- [ ] 2.2 Add the command of OD 1 to `cmd/aphelion` and its usage text; verify `cmd/aphelion` tests for the usage text and that `aphelion` alone still prints the usage

## 3. Hub connection (draft ADR 0019)

- [ ] 3.1 Add `internal/tui` with the connection state (hub off, no daemon, connected, stopped) and the socket-path watch of design D1, including the single connect attempt after each watch is added (AC6); verify tests for an unset `XDG_RUNTIME_DIR`, a leftover socket file that refuses, a socket created before the watch on `aphelion/` was added, and a hub that stops, each on a socket in a short temporary path
- [ ] 3.2 Read `GET /sessions/watch` and let each line replace the whole list (AC3); verify tests against a real `internal/hub` on a Unix socket in which a status change and a session that leaves appear with no key pressed
- [ ] 3.3 Verify in `cmd/aphelion` that the list shows the sessions of `aphelion daemon` with recorded inputs when the daemon starts after the list, and that the screen first says no daemon runs (AC6, requirement "The TUI connects by itself when a daemon starts")

## 4. List

- [ ] 4.1 Add the one function every hub string passes through: control characters (Cc) and bidirectional formatting characters become U+FFFD, and widths are counted in terminal cells (AC7); verify table tests for an escape sequence, a C1 control, a newline, a tab, a right-to-left override and double-width text
- [ ] 4.2 Draw each session's name, status word verbatim, activity, folder and branch in the layout of OD 3, with widths taken from the content and the terminal and fields given way in OD 3's order, with no minimum size unless OD 4 sets one (AC2, AC7); verify tests that `waiting: input needed` is shown unchanged, that a session without activity shows none, that no line is wider than the terminal at 80x24 with long and double-width fields, and that a newline in `activity.target` does not add a line
- [ ] 4.3 Order the rows as OD 2 says, and keep the selection on its `session_id` across lists; verify tests for reordered rows, a selected session that leaves, and the last session leaving while selected
- [ ] 4.4 Add the waiting and custom marks of OD 7 and the exited look of OD 6, deciding waiting and custom from the constants in `internal/session` (AC4, AC5); verify tests drawn without colour for `waiting: permission`, `waiting: input needed`, bare `waiting`, `compacting`, `unknown`, and no custom mark on `working`, `idle`, `idle 60s+`, `exited` and `waiting: question`
- [ ] 4.5 Show every `status_facts` entry of the selected session, wrapped and never cut, and scroll the list so the selected session stays in view (AC2); verify tests that `j` shows the next session's facts and not the previous one's, and that an 85-column fact at 80x24 is shown whole

## 5. Screens, keys and docs

- [ ] 5.1 Add the key map with `j`, `k`, the arrows, `?`, `q`, `ctrl+c` and any key OD 8 adds, and draw the help from the same key map (AC8); verify a test that every binding in the key map appears in the help of the list and of the screens without a list, and that the help lists nothing else
- [ ] 5.2 Add the screens without a list: no daemon, daemon stopped, hub off and no sessions, worded as drawings D, E, F and H (AC6); verify the golden files of 5.3
- [ ] 5.3 Add teatest golden files with no colour for drawings A, B, D, E, F, G and H, at 80x24 and A also at 120x36 (AC1, ADR 0007 confirmation); verify the tests pass and each golden file matches its drawing in design.md, apart from what the owner's answers changed
- [ ] 5.4 Write `docs/tui.md` (the command, what each row shows, the marks, the keys, the screens without a daemon and how to start one) and update the status in `README.md`; verify each command in the doc by running it

## 6. Writes and boundaries

- [ ] 6.1 Verify a test that runs the TUI against a hub, changes the list, opens the help and quits, with `HOME`, the XDG folders, `TMPDIR` and the working folder each set to an empty folder, and finds nothing new in them apart from the hub's socket (AC9)
- [ ] 6.2 Verify that the import-boundary test in `internal/adapter` reads the files of `internal/tui` and fails if one imports an adapter package (requirement "The TUI reads only the hub")

## 7. Integration checks

- [ ] 7.1 Verify `make check` passes: `go test -race ./...`, golangci-lint with `mnd` (each named constant cites a spec requirement, an ADR or an owner answer), the file-length check and `openspec validate --strict`; and verify CI reports coverage for `internal/tui`
- [ ] 7.2 Run the list by hand at 80x24 against a real daemon with live sessions, then stop and start the daemon; verify the screen matches drawings A, E and A again, and note the result in the pull request

## Workflow follow-up

- The owner answers the eight open decisions on issue #9 and moves draft ADR 0019 to `accepted` or asks for changes.
- `openspec archive 9-tui-live-list-of-the-sessions-on-this-machine --yes` runs inside this pull request after every task is ticked (ADR 0004).
