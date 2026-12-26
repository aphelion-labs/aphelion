# Tasks

Acceptance criteria (AC) are numbered in the order issue #98 lists them: AC1 only the user's account can read the database file and its folder; AC2 a damaged database, one of a newer version and a failed update each leave the session list running and say what is wrong, and with which file; AC3 two repositories that join one project are one project, and a downloaded repository cannot get into it by anything it contains; AC4 a worktree belongs to the project of its repository; AC5 leaving undoes a wrong join; AC6 it works in a folder without git. "D n" is a section of design.md. A requirement is named in quotes. Every test runs under `go test -race ./...`. Tests use general examples, such as a shop with a frontend and a backend.

## 1. Owner decisions

- [x] 1.1 Record the owner's answers of 2026-12-25 about the database and projects in the spec delta, design.md and draft ADRs 0028 and 0029; verify that no "Open decision" label is left and that `openspec validate 98-hub-a-database-and-projects --strict` passes

## 2. Database (hub spec; D1, D4; draft ADR 0028)

- [x] 2.1 Add `modernc.org/sqlite` at the latest release and the `modernc.org/libc` version it requires, and a `make check` step that fails when go.mod's `modernc.org/libc` differs from that version; verify `make build` passes with `CGO_ENABLED=0`, and that the step fails after the libc version is changed by hand
- [x] 2.2 Add `internal/hubdb`: the place of the file, one connection, foreign keys, WAL and the modes; verify tests for the place with `XDG_DATA_HOME` set, unset and relative, for a missing parent directory, for the modes of the directory, the file and its two side files after a write, and for a directory that existed with mode 0755 (AC1)
- [x] 2.3 Add the migration runner with `PRAGMA user_version` and migration 1 with the table of D4; verify tests from an empty database, from each earlier version (every row kept), and for a migration that fails part way (version unchanged). There is only one migration yet, so the tests bring further ones of their own
- [x] 2.4 Add the "off" state with the message of D1 for each reason: not a database, overwritten pages, newer version, failed migration, a place that cannot be written, and damage that a later call meets; verify a test for each reason that the message names the file, the reason and what to do, that a damaged file is byte for byte unchanged, and that a newer one keeps its version and every row (AC2)
- [x] 2.5 Open the database in `internal/daemon` after the hub's socket is up and close it on exit; verify `cmd/aphelion` tests that a daemon without `XDG_RUNTIME_DIR` creates no database file, that the only files written are those of "Hub keeps its state in memory only", and that a daemon with a damaged database, with a newer one and with a failed migration starts, prints the message on standard error and still answers `GET /sessions` (AC2)

## 3. Projects (hub spec; D2, D3; draft ADR 0029)

- [x] 3.1 Add `internal/project` with the recognition of a folder by D2; verify tests with real git repositories in a temporary directory for a subfolder, a worktree (AC4), a symbolic link, a repository without a remote, two clones, a submodule, a folder without git and one below it (AC6), no git program, and downloaded folders with every trick we know (AC3), such as a `.git` file that points at another repository and a `core.worktree` that names it or a folder above; and a test that compares the answers with git's
- [x] 3.2 Add join and leave with their handlers; verify tests for a new and an existing project (AC3), a name that is taken, `--as` with a new name and with the name of a copy, a value that is no name, such as one with a `/`, leaving (AC5), and that a project is still there after the daemon starts again
- [x] 3.3 Mount the `/projects/` handlers on the hub's socket with their errors; verify tests through a real `internal/hub` on a Unix socket for each call and each status (400, 409, 503 with the message of D1), and that the existing `/sessions` tests still pass
- [x] 3.4 Add `aphelion project join <project> [--as <name>]` and `aphelion project leave` to `cmd/aphelion` with their usage text; verify `cmd/aphelion` tests against a running daemon for the output of D2, for each refusal, for "no daemon is running", for a database that is off, and that no file in the repository changed

## 4. Documentation

- [x] 4.1 Write `docs/projects.md` for users: what a project is, the two commands with an example, `--as` for a second clone and a moved folder, that only the hub knows the grouping, and each call with an example; verify that a test sends each example request and gets the documented answer's shape
- [x] 4.2 Update `docs/daemon.md` (the database, its modes, what to do when it cannot be used), `README.md` (status) and `docs/product/overview.md` (projects as built, with ADR 0029); verify the paths, modes and message match the tests of group 2

## 5. Integration

- [x] 5.1 Run `make check`; verify it passes, and that each named constant points to a requirement or an ADR
- [x] 5.2 Run `go test -race ./...` and look at the coverage report in CI; verify both pass

## Workflow follow-up

- Archive the change in the same pull request (ADR 0004) and verify `openspec validate --strict` passes after the archive.
