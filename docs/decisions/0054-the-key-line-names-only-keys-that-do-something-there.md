---
title: "The key line keeps one short text for every width, tells keys from words, and names only keys that do something there"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #125, 2026-12-26
---

# 0054 The key line keeps one short text for every width, tells keys from words, and names only keys that do something there

> Amended by ADR 0058 (2026-12-28, issue #112). What is marked "replaced" below is no longer a rule. The line no longer has one text for every width: it names as many keys as fit, whole items leave a narrow line, and the code's words are shorter. While the key help is shown, it names only the help's keys. That keys and words are told apart, that a key that does nothing there is left out, and that a question's keys stand alone stay. The lines of today are in the tui requirement "The key line names the keys of the pane with the focus" and in `docs/tui.md`, "Keys".

## Context and problem statement

The window's last line names aphelion's keys in the pane with the focus (ADR 0022: "The keys that are special to aphelion are always visible on screen"). On 2026-12-26 the owner chose one short text for every width, with every key named and the `alt` keys together after `alt:`, 80 columns each (issue #10, OD 9; draft ADR 0037). The critique found the line cannot be parsed: keys and words look the same and read as a sentence, and while a question is shown the line offers keys that the question does not take (critique problems 4 and 7). Issue #125 asks that the key line tell keys and words apart and offer only keys that do something there. The draft "Colourful" shows longer words, a chip with the area's kind, and leaves out what does not fit. The owner asked that this not be decided silently, but with options and pictures at 180, 100 and 80 columns (comment on #125, 2026-12-26).

This was OD 1 of change 125's design.md. The owner chose option B on 2026-12-26; ADR 0022 stays as it is.

## Decision drivers

- ADR 0022 (accepted): aphelion's keys are always visible.
- The owner's choice of 2026-12-26 on #10: one short text for every width (replaced by ADR 0058), no second line, no cut line (ADR 0037).
- Issue #125: keys and words told apart; only keys that do something there.
- Critique problems 4 and 7.
- The smallest supported width stays 80 columns (draft ADR 0037).

## Considered options

1. **A, today's text, styled.** #10's text for every width, every key always named, keys bold in blue and words soft.
2. **B, today's words, only keys that do something there.** As A, but a key that does nothing in that place is left out, such as `ctrl-l` and `alt-g` in the list while no code and no agent is shown. While a question is shown, only its keys.
3. **C, the draft.** A chip with the area's kind, long words (`a new agent`, `alt-n next waiting`, `alt-s full screen`) where they fit, short words where they do not, and items dropped whole by rank when even those do not fit: at 80 and 100 columns in the list `alt-s` and `ctrl-l` are dropped.

Option D, a long text where it fits and a short one below, the owner already turned down on #10 (OD 9).

## Decision outcome

Chosen option: B, because the owner chose it (comment on #125, 2026-12-26). It is what issue #125 asks for, with the words the owner chose on #10. (Replaced by ADR 0058:) It keeps every key that works visible at every width down to 80 columns.

- The line draws each key's name bold in blue and its words soft, with ` · ` between items in quiet text, on the bar surface (ADR 0053).
- It names the keys that do something in the pane with the focus, in #10's short words and order, `alt` keys after `alt:`. A key that does nothing there is left out. (The words of the code's line replaced by ADR 0058, and also:) Every other key stays at every width.
- While a question is shown, it names only the question's keys: `y quit · any other key stay`, `enter start · esc cancel`.
- No chip and no word `aphelion`: the focus is shown by the title bars (ADR 0053), and a chip would not fit in 80 columns beside the list's longest line.

(Replaced by ADR 0058 and by the keys added since:) The lines of 2026-12-26.

| Where | Line |
|---|---|
| list, with code and agent | `enter open · a new · ctrl-l code · ? keys · q quit · alt: g agent n next s full` |
| list, with code | `enter open · a new · ctrl-l code · ? keys · q quit · alt: n next s full` |
| list alone | `enter open · a new · ? keys · q quit · alt: n next` |
| code, with agent | `ctrl-h ctrl-l splits and list (normal mode) · alt: w list g agent n next s full` |
| code, without agent | `ctrl-h ctrl-l splits and list (normal mode) · alt: w list n next s full` |
| agent, with code | `alt: w list g code n next s full` |
| agent, alone | `alt: w list n next s full` |
| quit question | `y quit · any other key stay` |
| folder question | `enter start · esc cancel` |

This amends ADR 0037 (OD 9: "every key named") and ADR 0024 ("Keys": grey). Option C would have left keys that work off the line at 80 and 100 columns, which ADR 0022 was then read to forbid. ADR 0058 has since let the list's own keys leave a narrow line; ADR 0060 says how ADR 0022 is read now: the `alt` keys and `?` always stay.

### Consequences

- Good, because keys and words can be told apart, and the line no longer offers a key that does nothing there or that a question does not take.
- (Replaced by ADR 0058.) Good, because every key that works stays visible at every width.
- Bad, because the words stay terse; the key help keeps the full words.
- Bad, because the line changes when code or an agent comes or goes, not only with the focus.

### Confirmation

- Tests of the tui requirements "One line shows aphelion's keys" and "The key line names the keys of the pane with the focus" and of the window-look requirement "The key line tells keys and words apart".
- `make keymap` writes the lines into the keyboard map, and its test fails until it has.

## Pros and cons of the options

### A, today's text, styled

- Good, because it changes nothing but the look, and every key is always named.
- Bad, because the list offers `ctrl-l code` and `alt: g agent` when there is no code and no agent, which the issue asks to stop.

### B, only keys that do something there (chosen)

- Good, because it is what the issue asks, within ADR 0022 and #10's words.
- Bad, because the line's content depends on what is shown.

### C, the draft

- Good, because the words are longer and clearer where there is room, and the chip names the area.
- Bad, because at 100 and 80 columns keys that work are not shown, against ADR 0022 as it was then read, and the words change with the width, which the owner turned down on #10.

## More information

- Issue #125, the owner's comment of 2026-12-26 ("The key line"); issue #10, OD 9.
- Pictures of A, B and C at 180, 100 and 80 columns: change 125's design.md, OD 1.
- The draft: `~/DEV/aphelion-poc/15-colour-schemes/src/internal/tui/dress.go` (key line), pictures `moonfly/02` and `moonfly/11`.
- ADRs 0022, 0024, 0037, 0044, 0053, 0058 and 0060.
