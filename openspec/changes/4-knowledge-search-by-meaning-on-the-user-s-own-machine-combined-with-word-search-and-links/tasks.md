# Tasks

The issue's acceptance criteria are named AC1 to AC7 in their order. AC1 and AC2 hold on main already; AC3 to AC7 belong to search by meaning, which this change does not build (design.md, D1; draft ADR 0055). Groups 2 and 3 are the owner's choice in design.md, D2, and are dropped if the owner keeps main's cut.

## 1. What holds already, and what is not built

- [ ] 1.1 AC1, search with no model still returns word results and links: the hub test of requirement "Search needs no language model and no network" (`internal/hub/kb_test.go`) and the test of requirement "A result shows what contradicts it" pass unchanged; verified by `go test -race ./internal/hub/ ./internal/kb/`.
- [ ] 1.2 AC2, a search that hits a replaced decision leads to its replacement: PoC 03 scene 1 in `internal/kb/demo_test.go` passes unchanged, with the hidden decision and the decision that replaced it; verified by `go test -race -run TestDemo ./internal/kb/`.
- [ ] 1.3 AC3 to AC7 (two vector indexes, models kept apart, network embedders, backfill, retrieval modes): recorded as not built, with the measurement and the open decision of when to measure again, in draft ADR 0055; verified by reading the ADR and its row in `docs/decisions/README.md`.
- [ ] 1.4 `docs/product/overview.md` no longer says that search by meaning comes next, and points to draft ADR 0055; verified by reading it.

## 2. The answer without a count is filled up to 10

- [ ] 2.1 Without a count, an answer and its list of hidden nodes hold the full matches first and then partial matches up to 10, with `next_start` after them (requirement "The caller decides how many results it gets, and partial matches fill the default", draft ADR 0056), and the comments and tests that name the removed requirement "The caller decides how many results it gets" name the new one; verified by tests of the scenarios "Partial matches fill up", "Fewer matches than the default", "Partial match of another phrasing" and "More partial matches", which fail on main.
- [ ] 2.2 The other scenarios of the added and the modified requirement, and of "Hidden nodes are listed with the reason" and the agent tool's default count (mcp spec), pass unchanged; verified by `go test -race ./...`.
- [ ] 2.3 The 43 questions of the search experiment in `internal/kb/demo_test.go` stay at 38 or more with a right note among the first 3 (draft ADR 0030, Confirmation); verified by the same test.

## 3. Docs

- [ ] 3.1 `docs/knowledge.md` says that an answer without a count holds up to 10, full matches first and then partial matches, and that `with_all_words` says how many hold all the words; verified by reading it.

## 4. Checks

- [ ] 4.1 `make check` passes, including golangci-lint with `mnd`; no new constant.

## Workflow follow-up

- Archive this change in the same pull request (ADR 0004), after the owner approves the proposal.
