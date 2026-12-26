# Tasks

Acceptance criteria (AC) are numbered in the order issue #7 lists them: AC1 the knowledge tools take the folder from the session, never from the agent, and a test lets an agent try; AC2 the descriptions name the fixed labels and the `#` rule; AC3 each tool has a schema test and a golden answer; AC4 tool output carries only agent-neutral fields; AC5 every answer stays within the size budget and marks a cut; AC6 with the hub unreachable each tool says what to do next; AC7 a write records the calling session's provenance; AC8 the ask tool reaches the hub through A2A, moved to #5 with the owner's notes of 2026-12-26 and not built here; AC9 an integration test lists and calls every tool over stdio with the go-sdk client. "D n" is a section of design.md; a requirement is named in quotes. Every test runs under `go test -race ./...`, with a hub in a temporary folder and never a real agent.

## 1. Owner decisions

- [ ] 1.1 Record the owner's answers to D1 to D7 and the go-sdk version (D9) in the spec deltas, design.md and draft ADRs 0046 to 0049, and change the tasks below where an answer differs from the recommendation; verify that `openspec validate 7-mcp-mcp-server-exposing-sessions-ask-and-knowledge-tools-to-agents --strict` passes and that no "Open decision" is left that a later task uses
- [ ] 1.2 If the owner chooses D4 option b: count the tokens of the answers of experiment 2 (made-up notes only) and of a body of the hardest text to count with Anthropic's token-counting endpoint, derive the number of characters that stays under Claude Code's 10,000-token warning, and record the measurement, the text used and the date in draft ADR 0048; verify the owner accepts the number before task 5.5 uses it

## 2. Hub (hub delta)

- [ ] 2.1 Let `GET /sessions` take an optional `folder` and answer only the sessions whose `cwd` is in that folder's project, with 400 for a folder that cannot be used; verify a test for each scenario of "Clients can fetch the sessions of one project", and that the existing tests of "Clients can fetch every session" pass unchanged

## 3. Server and its errors (D1, D8, D9)

- [ ] 3.1 Add go-sdk at the version of task 1.1 and `aphelion mcp`, which serves the nine tools over stdio with the server name `aphelion` and finds the socket as `callHub` does; verify a test that lists the tools through in-memory transports ("aphelion serves the agent tools over stdio", scenario "Listing the tools")
- [ ] 3.2 Answer every call from the hub anew and map an unreachable hub to the errors of D8 (AC6); verify tests with no socket, a stale socket and no `XDG_RUNTIME_DIR` for every tool, and the scenario "Daemon starts later"
- [ ] 3.3 Pass on the hub's refusals as in "A tool passes on why the hub refused"; verify tests with a database that cannot be used and with a folder that is not valid UTF-8
- [ ] 3.4 Keep `internal/mcp` free of adapter packages and of agent files (ADR 0013); verify an import-boundary test like the hub's and the scenario "No agent files"

## 4. The calling session (D6, D7; draft ADR 0049)

- [ ] 4.1 Give the adapter a way to match a calling process to a session, and for Claude Code use the parent's `pid`, then `CLAUDE_CODE_SESSION_ID`; verify tests for the three scenarios of "The calling session is found from the agent's process", with a fake hub list
- [ ] 4.2 Without a session, make reads for the server's working folder and refuse writes before the hub; verify the two scenarios of "Without a known session reads use the server's folder and writes are refused"
- [ ] 4.3 Leave folder, session, agent and source out of every input schema and refuse unknown properties (AC1); verify a test in which an agent in a downloaded folder sends `folder` naming a repository of `shop`, and gets a file `../shop-api/src/main.ts`, and reads nothing of `shop` ("No tool takes a folder, a session or an agent")

## 5. Tools (D2 to D5; draft ADRs 0047 and 0048)

- [ ] 5.1 `sessions`: the project's sessions from `GET /sessions?folder=`, without `raw` (AC4); verify the three scenarios of "The sessions tool lists the sessions of the caller's project", and a test that no field name in any golden answer names an agent product
- [ ] 5.2 `search`, `get` and `neighbors`: the hub's answers, with the hub's defaults, `notice` first and `readOnlyHint` (AC4); verify "Knowledge answers are the hub's answers", "The statement about a coming replacement stays at the top" and "Read tools are marked as reading only"
- [ ] 5.3 `write`, `link`, `tag`, `supersede` and `retract`, each sending the calling session's agent, session, source and folder (AC7); verify "A write records the calling session" by getting the written note from the hub, and the scenario "Closing a note"
- [ ] 5.4 Descriptions that start with their group's words and name the fixed labels and the `#` rule, and the server's instructions of D3 (AC2); verify "The knowledge tools describe labels and tags" and "The server's instructions say when to search and when to write", including the 4,096-character test
- [ ] 5.5 The size budget of D4 with `cut`, and bodies in parts with `body_cut` and `body_start` (AC5); verify "Answers stay within the size budget" and "A long body comes in parts", and a test that every golden answer and every answer of a search for 50 results in a project of 200 notes is valid JSON within the budget
- [ ] 5.6 Escape every character that a reader cannot see, as the hub's `notice` does (D5); verify the three scenarios of "Text written by others cannot hide or leave its field"
- [ ] 5.7 A schema test and a golden answer under `testdata/mcp/` for each of the nine tools (AC3); verify that the tests fail when a schema or an answer changes and pass with `-update`

## 6. How agents get the tools (D1; draft ADR 0046)

- [ ] 6.1 After #10 is merged, add `--mcp-config` with the server `aphelion` to the Claude Code start command, beside the hooks; whichever of #10 and this change merges second does it; verify the scenarios of "Sessions that aphelion starts get the tools"
- [ ] 6.2 Write `docs/agent-tools.md`: what each tool does, the one line that registers the server for Claude Code and for opencode, that the tools prompt for permission, and what the errors mean; point to it from `docs/knowledge.md`; update `docs/product/overview.md` and `README.md` for what works; verify every command in it runs as written against a hub in a temporary folder
- [ ] 6.3 File the plugin with the companion skill in aphelion-skills (D1 option 2); verify the issue there links to this change

## 7. Integration

- [ ] 7.1 Build the binary in a test, start it with the go-sdk `CommandTransport`, list all nine tools and call each one against a hub in a temporary folder (AC9); verify the test passes under `go test -race ./...` and is reported in CI's coverage
- [ ] 7.2 Run `make check`; verify it passes, including golangci-lint's `mnd` with every named constant citing a requirement, an ADR or an open decision

## Workflow follow-up

- The owner checks the tools with a real agent before the merge: that Claude Code starts the server as a direct child (D6), that agents search and write as D3 intends, and the size of the tools in `/context`.
- Archive the change in the same pull request (ADR 0004).
