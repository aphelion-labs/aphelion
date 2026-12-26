---
title: "Agents started in the window send their hooks through a command over a private socket, not to the TCP port"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #10, 2026-12-26
---

# 0035 Agents started in the window send their hooks through a command over a private socket, not to the TCP port

## Context and problem statement

Issue #10 starts agents inside aphelion's window and gives them hooks, so that their questions and permission prompts are seen without `aphelion install`. The daemon receives Claude Code `http` hooks on `127.0.0.1:18787` with no authentication (ADR 0014). A hook body carries the prompt (`UserPromptSubmit`) and the tool input (`PreToolUse`). If another program holds that port, for example one of another account that bound it while the daemon was down, Claude Code sends it all of that. The issue asks that aphelion checks that the listener is its own daemon before an agent gets hooks that send to its address, and what happens when it is not (open decision of #10 and of the owner's comment on #11). How do the agents aphelion starts reach the daemon so that no other program can receive their hooks?

## Decision drivers

- No prompt or tool input of the user's ever reaches a program of another account.
- No number that someone picks (ADR 0001), and no check whose answer can go stale.
- A hook never makes a decision for the agent (ADR 0014).
- Works on Linux and macOS with one rule.

## Considered options

1. Ask the hub over its private socket whether the daemon holds the hook address, then start with `http` hooks; without that, start without hooks and say so.
2. Read who listens on the port (`/proc/net/tcp` on Linux, `lsof` on macOS), then start with `http` hooks.
3. `command` hooks that run `aphelion hook <agent>`, which sends each hook to the daemon over a Unix socket in the hub's folder.
4. As 1 or 2, with a secret token in a header of each hook.

## Decision outcome

Chosen: option 3, the owner's answer of 2026-12-26 on issue #10 (OD 1 of change `10-tui-start-an-agent-inside-aphelion-and-answer-it-there`), because it is the only one that closes the gap rather than narrowing it.

- The daemon also serves `POST /hooks/<agent>` on `$XDG_RUNTIME_DIR/aphelion/hooks.sock`, mode 0600, in the hub's folder of mode 0700 (hub requirement "Only the user's own account can reach the hub"), with the same handler, limit and hook log. The `Host` check of draft ADR 0027 stays on the TCP listener; no web page can reach a Unix socket.
- `aphelion hook <agent>` reads one hook body from standard input, sends it there, writes nothing to standard output and exits 0 in every case, so Claude Code reads no decision (ADR 0014). Without a daemon the hook goes nowhere, as a refused `http` hook does today.
- The command sends only when `$XDG_RUNTIME_DIR/aphelion/` is the user's own folder with mode 0700. When it is not, or the variable is missing from the agent's environment, it sends nothing and tries no temporary folder and no TCP port. So the promise that no other account receives a hook does not depend on who set the variable. The agents of the window have it, because the window's tmux server does (tried with a stand-in, 2026-12-26).
- The agents the window starts get these hooks with `--settings`, so no file of the user's changes. The hooks are the seven of `docs/daemon.md`.
- The TCP listener and pasted `http` hooks stay for sessions started elsewhere. Whether `aphelion install` (#11) uses the command too is #11's to decide.
- This amends ADR 0014's "Command hooks" option for these agents: its reasons against them were that issue #1 named `http` hooks, and a process per tool call. Tried on megatron on 2026-12-26: a static Go program that connects to such a socket and sends a JSON body takes about 1.6 ms, and `aphelion --version` about 2.3 ms (20 runs each).

### Consequences

- Good, because no program of another account can receive a hook of these agents, whether or not the daemon runs: only the user's account can create a socket in that folder, and the command checks the folder each time.
- Good, because nothing is checked before starting, so nothing can change after the check.
- Good, because `allowedHttpHookUrls` in the user's or a managed setting does not apply to `command` hooks.
- Bad, because each hook starts a process, a few milliseconds per tool call.
- Bad, because the daemon has a second way in to keep working, and the hook command is one more subcommand.
- Bad, because hooks sent while no daemon runs are lost, as with `http` hooks.
- Bad, because an agent whose settings remove `XDG_RUNTIME_DIR` loses its hooks without a word; its questions then show as they do without hooks.

### Confirmation

- Tests of the daemon requirements "Hooks also arrive over a private socket", "Without XDG_RUNTIME_DIR there is no hook socket", "The hook command forwards each hook", "The hook command sends only into the user's own folder" and "The hook command never decides", and of the tui requirement "The agents aphelion starts report to the daemon by themselves".
- Review: the hook command opens no TCP connection.

## Pros and cons of the options

### Ask the hub

- Good, because the hub's socket is already private and trusted.
- Bad, because the answer holds only at that moment: a daemon that stops leaves the port to anyone for the rest of the agent's life.

### Read who listens

- Good, because it sees the listener's account directly; tried on Linux, the `uid` of another account's listener is visible.
- Bad, because it has the same gap as asking the hub, and Linux and macOS need separate code.

### Command hook over a private socket

- Good, because it closes the gap rather than narrowing it.
- Bad, because of a process per hook.

### A token in a header

- Good, because forged hooks no longer reach the daemon.
- Bad, because it does not protect the user: a stranger on the port receives the token with the prompt, and the agent's own tools can read it from its environment.

## More information

- Issue #10 and the owner's comments of 2026-12-26; the owner's comment on #11 about checking the listener.
- Change `10-tui-start-an-agent-inside-aphelion-and-answer-it-there`, design.md, "What was tried and what was read" items 1, 3 and 4, D8, and OD 1. Item 1: hooks given with `--settings` ran beside those of the project's settings with Claude Code 2.1.358 (2026-12-26).
- Claude Code hooks reference, "Hook types", "Hook locations" and "Timeouts": https://code.claude.com/docs/en/hooks; settings, `allowedHttpHookUrls`: https://code.claude.com/docs/en/settings (checked 2026-12-26).
- ADR 0014 (amended by this record for agents the window starts), draft ADR 0026, draft ADR 0027.
