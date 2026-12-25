# Tasks

Every item of issue #45 is fixed with a regression test, or kept with its limit documented after the owner accepts it (acceptance criterion 1). Tasks 4.x and 5.x follow the recommendations of OD 1 and OD 2 in design.md; if the owner picks another option, they change before implementation.

## 1. Hook log directory is private (item 1, D1, draft ADR 0026)

- [ ] 1.1 Check each folder from `aphelion` or `aphelion-<uid>` down to the hook log directory at start: create a missing one with mode 0700; refuse a link, another owner, or any group or other permission bit, with an error that names the folder. Verify with tests for the four scenarios of "Hook log directory is private to the user", including item 1's repro: a 0777 folder holding a link named after a session id, whose target stays unchanged.
- [ ] 1.2 Make `aphelion daemon` exit with that error before it serves anything. Verify with a `cmd/aphelion` test that the daemon exits non-zero and names the folder.
- [ ] 1.3 Document the check, and what to do when it refuses, in `docs/daemon.md`. Verify by review.

## 2. Hook receiver checks (item 3, D2, D6, draft ADR 0027, owner decision of 2026-12-24)

- [ ] 2.1 Refuse a request whose `Host` is not the listener's address, at the daemon's hook listener. Verify with tests for the three scenarios of "Hooks are accepted only at the receiver's own address", including item 3's repro: a foreign `Host` with a matching `Origin`.
- [ ] 2.2 Limit the hook body to 10 MB, read as decided in OD 3, with one named constant that cites the owner's comment, and answer 413 above it. Verify with tests for both scenarios of "Hook bodies are limited in size".
- [ ] 2.3 Test the 500 answer when the hook log cannot be written, and that the next hook is answered (acceptance criterion 2). Verify with the scenario "Hook log cannot be written".
- [ ] 2.4 Document the accepted hook URL `http://127.0.0.1:18787/hooks/claude-code` and the body limit in `docs/daemon.md`. Verify by review.

## 3. Read errors stay local (item 2, D3)

- [ ] 3.1 Keep the last liveness of an entry whose `/proc/<pid>/stat` cannot be read, log the error, and go on with the other sessions. Verify with tests for the scenarios "Unreadable process", "Unreadable process does not stop the feed" and "Unreadable process never seen live".
- [ ] 3.2 Skip a project folder that fails for any reason, logging the error. Verify with a test for "Project folder with a lasting read error", and that "Project folder of another user" and "Unreadable registry" still pass.

## 4. Status rules (items 4, 6 and 7; D4, D5, OD 1)

- [ ] 4.1 Make `clearedAt` keep the last non-waiting registry status seen. Verify with a test for the scenario "Clock stepped back", and that the other scenarios of "Waiting facts are cleared by later observations" still pass.
- [ ] 4.2 Treat a process in state `Z` or `X` as not live. Verify with a `/proc` fixture test for the scenario "Unreaped process", including the `ended` event.
- [ ] 4.3 Give an old session whose process's entry now names another session the fact `Entry for process <pid> now names another session (registry)`. Verify with a test for the scenario "Entry now names another session"; regenerate the golden fixtures only if one changes.
- [ ] 4.4 Document in `docs/daemon.md` what still happens when the clock steps back during a running turn. Verify by review.

## 5. Stopping (item 5, OD 2; acceptance criterion 2)

- [ ] 5.1 Test that SIGTERM stops the daemon like an interrupt. Verify with a `cmd/aphelion` test for the scenario "SIGTERM".
- [ ] 5.2 Test both scenarios of "A stalled reader does not hold the daemon at exit": with a line up to `PIPE_BUF` the reader gets only whole lines, and with a longer one the daemon still exits and every earlier line is whole.
- [ ] 5.3 Document in `docs/daemon.md` that a reader must skip a last line without a newline. Verify by review.

## 6. Exited sessions end once (acceptance criterion 2)

- [ ] 6.1 Test that a session that exits produces exactly one `ended` event across the snapshots until its retention window passes. Verify with a feed test for the scenario "Process exits" of "Exited sessions stay listed for a retention window".

## 7. Checks

- [ ] 7.1 Run `make check` and verify it passes: build, tests with coverage reported, lint (including `mnd`), file length and the specs gate.

## Workflow follow-up

- The owner answers OD 1, OD 2 and OD 3 and accepts or changes draft ADRs 0026 and 0027 before implementation.
- Archive the change in the same pull request with `openspec archive` (ADR 0004), through issue-finish.
