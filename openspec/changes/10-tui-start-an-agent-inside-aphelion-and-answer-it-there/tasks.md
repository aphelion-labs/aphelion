# Tasks

Acceptance criteria (AC) are numbered in the order issue #10 lists them: AC1 an agent started here appears in the list and can be answered in its pane; AC2 a question and a permission prompt of such an agent read as waiting without `aphelion install`; AC3 the user's Claude Code settings and hooks are unchanged and still run; AC4 `alt-n` works from the list, from Neovim in every mode and from an agent, and says so when nobody waits; AC5 an agent survives closing the window, and quitting on purpose asks first; AC6 an agent that ended is shown as ended and can be started again; AC7 aphelion starts no agent without a key press. "OD n" and "D n" are in design.md.

Every test uses a stand-in program for the agent, a script named `claude` first on `PATH` that records its arguments and working folder and acts as the test says, and never a real agent (issue #10, definition of done). Every test of the window runs on a tmux server of its own, with its own `HOME` and `XDG_RUNTIME_DIR`, as #79's tests do.

One check can only be done by a person with a real agent, so it is not a task here: the owner starts Claude Code with `a` in a folder whose user settings hold a hook of the owner's, answers a question and a permission prompt in the agent's pane, and confirms that both read as waiting in the list, that the owner's own hook still ran (AC2, AC3), and that the layout looks right in a real terminal. The pull request names it.

## 1. Before building

- [ ] 1.1 Record the owner's answers to OD 1 to OD 8 in the delta specs, design.md and draft ADRs 0035 to 0037, and remove each "Open decision" label that is answered; verify that `openspec validate 10-tui-start-an-agent-inside-aphelion-and-answer-it-there --strict` passes and no answered decision is still marked open
- [ ] 1.2 Confirm that #94 and #105 are merged, and rebase onto `origin/main`; verify with `gh issue view 94 --json state` and `gh issue view 105 --json state` reading `CLOSED`, and `make check` passing after the rebase

## 2. Hooks over a private socket (daemon)

- [ ] 2.1 Serve the hook handler also on `$XDG_RUNTIME_DIR/aphelion/hooks.sock`, mode 0600, only while the hub is on; skip the `Host` check there and keep it on the TCP listener (AC2; draft ADR 0035); verify tests for a `PermissionRequest` hook over the socket (recorded), the socket's and folder's modes, no socket without `XDG_RUNTIME_DIR`, and the existing `Host` tests on TCP plus `Host` `localhost` accepted on the socket
- [ ] 2.2 Add `aphelion hook <agent>`: read standard input up to the hook body limit, send it to the socket, write nothing to standard output and exit 0 in every case (AC2); verify tests for a forwarded `PreToolUse` hook for `AskUserQuestion`, no daemon (exit 0, no output, no TCP connection: run it in a network namespace without loopback or check with a listener on 18787 that sees nothing), a body over the limit, and a refused body
- [ ] 2.3 Update `docs/daemon.md`: the hook socket, `aphelion hook`, and that agents started in the window need no pasted hooks; verify by review against the daemon delta spec

## 3. Starting an agent

- [ ] 3.1 Add the agent-neutral start interface to `internal/session` and implement it in `internal/adapter/claudecode`: the program `claude` and the arguments `--settings <json>`, the JSON holding the seven `command` hooks of `docs/daemon.md`, each running the absolute path of the aphelion binary, quoted for a shell, then `hook claude-code` (D1, D7, OD 1, OD 5); verify unit tests of the JSON against the seven hooks, a binary path with a space and a `'` that `sh -c` runs as one word, and the import test of ADR 0013 still passing
- [ ] 3.2 Bind `a` in the list: start the adapter's program in the selected session's folder, or in the window's start folder when the list is empty, as an argument list through `respawn-pane` with the folder in a pane option, below a new Neovim in the same folder, and move the focus to the agent; say so and start nothing for another machine, a missing folder or a missing program (AC1, OD 2, OD 3, D1, D7); verify tests that the stand-in's recorded working folder and arguments match, a folder without git, an empty list, a folder named `a;touch pwned` (no file appears), `claude` missing from `PATH`, and that the stand-in's arguments hold no session text
- [ ] 3.3 Store the agent's process id and folder in pane options and match the agent to the session of this machine with that `pid`; keep a grey row `agent open` while the hub does not list it, named after its folder (AC1, D1, D3); verify tests where the hub lists the session after the start, where no daemon runs, and where the agent gets a new session with the same `pid`
- [ ] 3.4 Prove that the user's settings stay as they were (AC3); verify a test with a `HOME` holding `.claude/settings.json` with a hook of its own and a project `.claude/settings.local.json`, that both are byte for byte the same after starting an agent and quitting, and that the stand-in's `--settings` holds only aphelion's hooks
- [ ] 3.5 Prove that a question and a permission prompt read as waiting without install (AC2); verify an end-to-end test with a daemon on a test `HOME` and a fake Claude Code registry entry for the stand-in's process, in which the stand-in runs the hook command from its `--settings` with recorded `PreToolUse` `AskUserQuestion` and `PermissionRequest` `Bash` bodies, and the list reads `waiting: question` and then `waiting: permission`
- [ ] 3.6 Prove that nothing starts by itself (AC7); verify a test that opens the window, closes the terminal, attaches again, feeds hub lists in which sessions start, wait and end, ends an agent, and finds that the stand-in never ran without `a`

## 4. The agent's place and its keys

- [ ] 4.1 Put the agent below its code, sharing the height evenly with the odd line to the agent, in the hidden window of its session's Neovim, and move code and agent together; give the agent's pane its title (D2, OD 7); verify tests at 120x36 for the heights, that showing session B and then A keeps A's agent process and screen and sends it no key, the title with a name holding `#[fg=red]`, and that a session started elsewhere shows no agent pane
- [ ] 4.2 Let `enter` show the agent with its code, and after `:q` let the agent take the code's place and `enter` start a new Neovim above it (D2); verify tests for both
- [ ] 4.3 Add `ctrl-j` and `ctrl-k` to the key table, to the Neovim Lua in normal mode only, and a tmux binding that moves from the agent up on `ctrl-k` and passes every other key (OD 6); verify tests that `ctrl-j` in normal mode reaches the agent, `ctrl-k` comes back, `ctrl-j` in the agent reaches the stand-in (it records the byte), `ctrl-h` in the agent reaches the stand-in, and insert mode keeps `ctrl-j` in Neovim
- [ ] 4.4 Bind `alt-n` in aphelion's tmux server: the next session whose status begins with `waiting`, in the list's order after the shown or selected one, wrapping; the agent gets the focus; full screen ends first; a session started elsewhere shows its code and the message; nobody waiting shows the message; messages with `display-message -d 0` in place of the key line (AC4, D4); check `-d` against draft ADR 0025's table and add a row if 3.2 lacks it; verify tests from the list, from Neovim in normal, insert, visual and command-line mode, from an agent, twice in a row, in full screen, for a session started elsewhere, and with nobody waiting
- [ ] 4.5 Extend the key line and the key help with `a`, `alt-n`, `ctrl-j`, `ctrl-k` and the agent's keys, all from the one key table; verify the golden tests of the key line for the list, the code and the agent, and of the key help
- [ ] 4.6 Make `alt-s` work in the agent; verify a test that the agent fills the window and receives no `alt-s`

## 5. Closing, quitting and ending

- [ ] 5.1 Prove that an agent survives the terminal closing, with a waiting question answerable (AC5); verify a test in which the stand-in prints a question and reads a line, the tmux client is killed, `aphelion tui` attaches again, `y` is sent to the agent's pane, and the stand-in records `y` with an unchanged process id
- [ ] 5.2 Name running agents with their session and status in the quit question, end each by its process id on `y` after the Neovims and before the tmux session, and close at once only when no Neovim and no agent runs (AC5, D6, built on #105); verify tests for the question's text with an agent `working`, `n` keeping it, `y` ending a stand-in that ignores SIGHUP, no process of the window afterwards, and the quit question's counting when agents do not fit
- [ ] 5.3 Keep an ended agent's pane with its last screen and an `ended` title, and let `a` on its session start a new agent in that place (AC6, D5, OD 8); verify a test in which the stand-in prints `bye` and exits, the pane shows `bye` and the title `ended`, the row reads what the hub says, and `a` starts a new stand-in in the same folder and place
- [ ] 5.4 Prove that the TUI writes nothing new when starting an agent; verify the extended "Nothing written" test with a stand-in that writes nothing

## 6. Documentation

- [ ] 6.1 Update `docs/tui.md`: starting an agent, `a`, `alt-n`, `ctrl-j`/`ctrl-k` and what Claude Code loses in the agent, the hooks aphelion gives its agents and that `disableAllHooks` turns them off too; update README.md's "what works today"; verify by review against the tui delta spec

## 7. Checks across the change

- [ ] 7.1 Run `make check`; verify it passes, with no file over 1,500 lines and no unnamed number literal
