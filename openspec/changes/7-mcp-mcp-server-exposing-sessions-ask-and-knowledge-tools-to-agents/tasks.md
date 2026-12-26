# Tasks

Acceptance criteria (AC) are numbered in the order issue #7 lists them: AC1 the knowledge tools take the folder from the session, never from the agent, and a test lets an agent try; AC2 the descriptions name the fixed labels and the `#` rule; AC3 each tool has a schema test and a golden answer; AC4 tool output carries only agent-neutral fields; AC5 every answer stays within the size budget and marks a cut; AC6 with the hub unreachable each tool says what to do next; AC7 a write records the calling session's provenance; AC8 the ask tool reaches the hub through A2A, moved to #5 with the owner's notes of 2026-12-26 and not built here; AC9 an integration test lists and calls every tool over stdio with the go-sdk client. "D n" and "P" are sections of design.md; a requirement is named in quotes. Every test runs under `go test -race ./...`, with a hub in a temporary folder and never a real agent.

## 1. Owner decisions

- [x] 1.1 Record the owner's answers of 2026-12-26 to D1 to D4, D6, D7, the permissions (P) and the go-sdk version (D9) in the spec deltas, design.md and draft ADRs 0046 to 0049; verify that `openspec validate 7-mcp-mcp-server-exposing-sessions-ask-and-knowledge-tools-to-agents --strict` passes
- [ ] 1.2 Record the owner's answers to D5 (text written by others) and D10 (an organisation that forbids `--mcp-config`) in the same places, and their word on the folder of a call (D6: the server's own, not the session's `cwd`), and change tasks 4.2, 5.6 and 6.1 where an answer differs from the recommendation; verify that no "Open decision" is left in the change folder and draft ADRs 0046 to 0049 before those tasks start

## 2. Hub (hub delta)

- [ ] 2.1 Let `GET /sessions` take an optional `folder` and answer only the sessions whose `cwd` is in that folder's project, with 400 for a folder that cannot be used and without a session whose own folder cannot be used; verify a test for each scenario of "Clients can fetch the sessions of one project", and that the existing tests of "Clients can fetch every session" pass unchanged

## 3. Server and its errors (D1, D8, D9)

- [ ] 3.1 Add go-sdk v1.9.1 and `aphelion mcp`, which serves the nine tools over stdio with the server name `aphelion` and finds the socket as `callHub` does; verify a test that lists the tools through in-memory transports ("aphelion serves the agent tools over stdio", scenario "Listing the tools")
- [ ] 3.2 Answer every call from the hub anew and map an unreachable hub to the errors of D8 (AC6); verify tests with no socket, a stale socket and no `XDG_RUNTIME_DIR` for every tool, and the scenario "Daemon starts later"
- [ ] 3.3 Pass on the hub's refusals; verify the three scenarios of "A tool passes on why the hub refused"
- [ ] 3.4 Keep `internal/mcp` free of adapter packages and of agent files (ADR 0013); verify an import-boundary test like the hub's and the scenarios of "The tools reach the hub only"

## 4. The calling session (D6, D7; draft ADR 0049)

- [ ] 4.1 Give the adapter a way to match a calling process to a session, and for Claude Code use the parent's `pid` among the sessions of this machine that have not ended, then `CLAUDE_CODE_SESSION_ID`; verify tests for the three scenarios of "The calling session is found from the agent's process", with a fake hub list
- [ ] 4.2 Make every call for the folder that the server was started in, read once at its start; verify the scenarios of "Every call is made for the folder the server was started in", with a hub that lists the session with another `cwd`
- [ ] 4.3 Without a session, answer reads and refuse writes without sending them to the hub; verify the two scenarios of "Without a known session writes are refused"
- [ ] 4.4 Leave folder, session, agent and source out of every input schema and refuse unknown properties (AC1); verify a test in which an agent in a downloaded folder sends `folder` naming a repository of `shop`, and gets a file `../shop-api/src/main.ts`, and reads nothing of `shop` ("No tool takes a folder, a session or an agent")

## 5. Tools (D2 to D5; draft ADRs 0047 and 0048)

- [ ] 5.1 `sessions`: the project's sessions from `GET /sessions?folder=`, without `raw`, with `start` (AC4); verify the three scenarios of "The sessions tool lists the sessions of the caller's project"
- [ ] 5.2 `search`, `get` and `neighbors`: the hub's answers, with the hub's defaults, `notice` first and `readOnlyHint` (AC4); verify "Knowledge answers are the hub's answers", "The statement about a coming replacement stays at the top" and "Read tools are marked as reading only"
- [ ] 5.3 `write`, `link`, `tag`, `supersede` and `retract`, each sending the calling session's agent and session, `source` `agent` and the server's folder (AC7), `link` without the label `replaces`; verify "A write records the calling session" by getting the written note from the hub, "Replacing is said with one tool" and the scenario "Closing a note"
- [ ] 5.4 The descriptions, the fields and the server's instructions, word for word as in D3 (AC2); verify "Each description stands alone", "The knowledge tools describe labels and tags" and "The server's instructions say when to search and when to write", including the 4,096-character tests
- [ ] 5.5 The 10,000 bytes of D4, as a named constant that cites draft ADR 0048, with `cut`, `start` and a long text in parts through `body_start` (AC5); verify every scenario of "Answers stay within 10,000 bytes", "An answer that was cut says how to get the rest" and "A long text comes in parts", and a test that every golden answer, every answer of a search for 50 results in a project of 200 notes, and an answer with a title of 20,000 bytes is valid JSON within the limit
- [ ] 5.6 Escape the characters that a reader cannot see, as D5 is decided; verify the three scenarios of "Text written by others cannot hide or leave its field"
- [ ] 5.7 A schema test and a golden answer under `testdata/mcp/` for each of the nine tools (AC3); verify that the tests fail when a schema, a description or an answer changes and pass with `-update`

## 6. How agents get the tools (D1, P, D10; draft ADR 0046)

- [ ] 6.1 In the Claude Code start command of #10, add `--mcp-config` with the server `aphelion`, and `permissions` with the four allowed and the five asking tools to the JSON of `--settings`; verify the scenarios of "Sessions that aphelion starts get the tools", "Reading runs without asking and writing asks the user" and "A rule that denies a tool wins". Whichever of #10 and this change merges second does it, and changes the words of #10 that allow nothing but the hooks: if #10 is merged first, with a `tui` delta here that modifies "The adapter says how its agent starts" and "The user's agent settings stay as they are", and with the constant's comment in `internal/adapter/claudecode/start.go`
- [ ] 6.2 Write `docs/agent-tools.md`: what each tool does; the one line that registers the server for Claude Code and for opencode; the permission lines of P for both, which the user adds and aphelion never writes; that in an agent aphelion started, the writing tools ask even after "don't ask again"; that after `/cd` the tools stay with the first folder; what Claude Code says when an organisation forbids `--mcp-config` (D10); and what the errors mean. Point to it from `docs/knowledge.md`; update `docs/product/overview.md` and `README.md` for what works; verify the scenario "The documented lines", and that `aphelion mcp` runs as written against a hub in a temporary folder
- [ ] 6.3 File the plugin with the companion skill in aphelion-skills as a later step (D1 option 2), with the note that its tools have longer names and need permission lines of their own; verify the issue there links to this change

## 7. Integration

- [ ] 7.1 Build the binary in a test, start it with the go-sdk `CommandTransport`, list all nine tools and call each one against a hub in a temporary folder (AC9); verify the test passes under `go test -race ./...` and is reported in CI's coverage
- [ ] 7.2 Run `make check`; verify it passes, including golangci-lint's `mnd` with every named constant citing a requirement, an ADR or an open decision

## Workflow follow-up

- The owner checks with a real agent before the merge, in a throwaway folder:
  - the reading tools run without a question and `write` asks, in `auto` and in `default`, and a `deny` rule of their own for `mcp__aphelion__search` removes the tool;
  - after `/clear`, a note carries the new session's id;
  - a `.mcp.json` in the folder that names another server `aphelion` does not replace aphelion's;
  - the agent searches and writes as D3 intends, and the size of the tools in `/context`.
- Archive the change in the same pull request (ADR 0004).
