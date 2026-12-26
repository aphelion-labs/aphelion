---
title: "In an agent only alt keys belong to aphelion: alt-w goes to the list, alt-g switches between code and agent"
status: accepted
date: 2026-12-26
deciders: product owner
consulted: Claude, session of 2026-12-26
---

# 0044 In an agent only alt keys belong to aphelion: alt-w goes to the list, alt-g switches between code and agent

## Context and problem statement

ADR 0022 chose `ctrl-h/j/k/l` to move between panes and left two things open. Building the window (#79) and planning the agent's pane (#10) showed what they cost:

- `ctrl-h` leaves Neovim only when Neovim handles it. While Neovim hangs, waits in a prompt or is in insert mode, the key does not go back to the list. From a real hang nothing led back to the list, so the user could not even quit (#111, tried on 2026-12-26).
- Claude Code uses `ctrl-j` for a new line and `ctrl-k` to delete to the end of the line. ADR 0022 listed this as an open decision.

On 2026-12-26 the owner said that taking one of two keys and leaving the other gets messy, and that aphelion should "not hijack or take away functionality from the user outside of aphelion".

How does one always get back to the list, and how does one move between the code and the agent below it?

## Decision drivers

- What an agent or Neovim does with a key is not taken away without the owner's agreement.
- The way back to the list works whatever the pane in front does.
- One rule that can be said in a sentence.
- Keys within reach of the left hand, as for ADR 0022.

## Considered options

Back to the list, from anywhere:

1. `alt-w`. Claude Code uses it to dismiss or restore the word `ultracode` in a prompt.
2. `alt-r`. No default in Claude Code and opencode; bash undoes the edits of a line with it.
3. `alt-q`. No default in Claude Code and opencode; a common Neovim plugin, Telescope, uses it, and it reads like quitting.
4. `alt-a`. opencode uses it to go to the start of a line.
5. A click with the mouse.
6. No key: closing the terminal and opening it again shows the list.

Between the code and the agent:

1. `alt-g`, the same key from either side and in every mode.
2. `ctrl-j` and `ctrl-k` both move, as in ADR 0022.
3. Only `ctrl-k` moves, up from the agent.
4. `alt-h/j/k/l` move everywhere.
5. No new key: `alt-w` to the list and `ctrl-l` from there.

## Decision outcome

Chosen: `alt-w` and `alt-g`, because the owner decided it.

- **In an agent every key but aphelion's `alt` keys is the agent's.**
- `alt-w` goes to the list from anywhere, also when the pane in front hangs. aphelion's tmux server handles it before the pane does. The owner accepts what it takes from Claude Code, because Backspace right after the word dismisses it too.
- `alt-g` switches between the code and the agent. No default was found in the documentation of Claude Code and opencode.
- `ctrl-j` and `ctrl-k` are not used at all, neither in an agent nor in Neovim nor in the list.
- `ctrl-h` and `ctrl-l` stay as they are, in Neovim's normal mode and in the list.

### What this changes in ADR 0022

- "`ctrl-h/j/k/l` between panes" becomes `ctrl-h` and `ctrl-l`.
- `alt-w` is no longer in the list of keys that are not used.
- The open decision about `ctrl-j` and `ctrl-k` is answered.
- Everything else about keys stays, also that users can change every key.

### Consequences

- Good, because Claude Code keeps every key it has except `alt-w`.
- Good, because the list and the quit question can be reached from a Neovim that hangs.
- Bad, because `alt-w` and `alt-g` do nothing for other programs in the window either. In a shell inside Neovim's terminal, zsh's `copy-region-as-kill` and `get-line` and bash's `glob-complete-word` are lost.
- Bad, because moving up and down no longer follows vim's `j` and `k`.

### Confirmation

- A test presses `alt-w` in a real terminal while Neovim hangs (#111).
- The spec of the agent's pane says that every key except aphelion's `alt` keys reaches the agent, with a scenario for `ctrl-j` and `ctrl-k` (#10).
- All keys are reviewed together, with what each takes away, once the window is built (#112).

## Pros and cons of the options

### Back to the list

- `alt-w`: good, because it is close to vim's `ctrl-w`; bad, because Claude Code uses it, though for one word only.
- `alt-r`: good, because agents leave it free; bad, because it is harder to remember and a shell uses it.
- `alt-q`: good, because agents leave it free; bad, because it suggests quitting.
- `alt-a`: good, because Claude Code leaves it free; bad, because opencode uses it for editing.
- The mouse: good, because it takes no key; bad, because aphelion is meant to be used with the keyboard.
- No key: good, because it takes nothing; bad, because it takes the user out of the window.

### Between the code and the agent

- `alt-g`: good, because it is one key both ways, in every mode; bad, because it is one more key to learn.
- `ctrl-j` and `ctrl-k`: good, because they follow vim; bad, because Claude Code loses both.
- Only `ctrl-k`: good, because Claude Code keeps the new line; bad, because one key of a pair is taken and the other is not.
- `alt-h/j/k/l`: good, because all directions work alike; bad, because people bind these in their own tmux, which then takes them first when aphelion runs inside it.
- No new key: good, because it takes nothing; bad, because every switch needs two presses.

## More information

- Owner's answers of 2026-12-26, also noted on #10 and #111.
- Claude Code: code.claude.com/docs/en/keybindings, /workflows and /interactive-mode; opencode: opencode.ai/docs/keybinds. Read on 2026-12-26.
- bash 5.3: the output of `bind -p`. zsh: its manual, chapter "Zsh Line Editor", read and not tried.
- ADR 0001, 0022.
