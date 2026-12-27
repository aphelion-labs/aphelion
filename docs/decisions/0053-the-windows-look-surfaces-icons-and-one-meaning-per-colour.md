---
title: "The window's look: a surface for each part, an icon beside each state, and one meaning for each colour"
status: proposed
date: 2026-12-26
deciders: product owner
consulted: Claude, propose run for issue #125, 2026-12-26
---

# 0053 The window's look: a surface for each part, an icon beside each state, and one meaning for each colour

## Context and problem statement

After using the window, the owner found it text heavy, with no clean separation between its parts (issue #125). A critique by somebody who knew nothing of the program ranked eight problems from pictures alone; the worst were one black sheet for all parts, everything equally loud, and a weak focus (change 125's `critique.md`). On 2026-12-26 the owner chose the draft "Colourful" from three (`~/DEV/aphelion-poc/13-window-drafts/`). Its colours come from draft ADR 0051, its icons need the Nerd Font of draft ADR 0052. This record is the style guide for what the window draws from now on; it changes the parts of draft ADR 0020 and draft ADR 0024 that it names.

## Decision drivers

- The owner's choice of the draft "Colourful" and the issue's user-visible behaviour (issue #125).
- Each state is still an icon and a word, never a colour alone (issue #125; draft ADR 0020).
- The arrangement, the order of the list and the keys stay as they are (issue #125).
- The eight problems of the critique are the test of the result (owner, 2026-12-26).
- Text keeps 4.5:1 with its surface (issue #125, acceptance criteria).
- No number someone has to pick (ADR 0001).

## Considered options

1. "Colourful": every part a surface, title bars with the kind of each area, an icon and a colour per kind of thing, a bar with blocks at the bottom.
2. "Calm": every part a surface, no frames, two colours only, one for the focus and one for waiting.
3. "Blocks": a session is a block with a coloured tile; what needs the user is large, what rests is one line.
4. "Frames": a rounded frame around each area, the focused one coloured. Not built: two cells per area go to lines, and lines were the complaint.

## Decision outcome

Chosen option: 1, because the owner chose it on 2026-12-26.

### Surfaces and title bars

- The list, the details, the title bars, the bottom line and a question each lie on a surface of their own (draft ADR 0051, "The schemes"); no two neighbours share one. aphelion draws no line between parts while a scheme is drawn; the edge that marks the focus is a surface too.
- The list, the code and the agent each have a title bar of one line: the area's icon and kind (`Sessions`, `Code`, `Agent`) as a chip with a slanted end, then what the area shows, one space after the slant and two between its items. The slant is U+E0BC, the upper left triangle of the Nerd Fonts' Powerline Extra set, one cell wide like the icons, in the chip's colour on the bar. The list's bar replaces the header line and the line under it of draft ADR 0020. It holds the number of sessions and the number waiting as a yellow badge, or the trouble as a red badge (red text on Moonfly's bar has only 4.43:1 after rounding); when it is narrow, the number goes first, then `Sessions`, the waiting count last, and nothing is cut inside an item (critique problem 7). The code's and the agent's bars name the session and, where room is left, the folder; the agent's also shows the session's state, waiting as a yellow badge.
- The details have a margin at their left and their right as wide as the list's own margin, the column at the start of each list row that holds the selection mark `▌`, at every width, so that the details and the list line up. It has no number and no threshold of its own (owner, OD 8 of change 125's design.md, 2026-12-26). This replaces the draft's two cells, one below 40 columns.
- Between the groups of the list (waiting; working and busy; resting) stands an empty row when every session and every empty row of the list fit; otherwise none.
- An empty row stands under the list's title bar, after its last session, at the top of the details and at the end of a question, so that each surface reads as an area of its own.
- Where the height is short, the rows between the groups and the one under the title bar go first, together, then the facts of the details, then the empty row at the details' top (owner, comment on #125, 2026-12-27). The row after the last session goes only where it would hide a session. No empty row ever hides a session, a line of the details above the facts, a line of a question or the list behind one. No number is needed.

### Focus and selection

- The area with the focus has its title bar on the focus surface, its chip in blue, and its edge facing another area on the focus surface too, so that the edge melts into the title bar. Exactly one area is marked; the list too, by its title bar (critique problem 3). This replaces the teal line of draft ADR 0024.
- Code above an agent is marked by its title bar alone, because tmux counts the line of the agent's title bar as the code's edge, and the edge would run past the code (change 125's design.md, D 3, with the options that were rejected; #125, 2026-12-27).
- The selected row has `▌` at its start and the selection surface across the list, while the keys go to the list; while another area has the focus or a question is shown, it has the quieter surface and `▌` in quiet text. It keeps its state's colour as far as the rule under "Loudness" allows. `▸` goes.

### One meaning for each colour

| Colour | Meaning | Used for |
|---|---|---|
| Yellow | waits for you | the icon and word of a waiting state, the phrase in the details, the waiting count, the agent's state badge when it waits |
| Green | works | the icon and word of `working` |
| Magenta | busy with something else | the icon and word of every status aphelion does not know, such as `compacting` |
| Blue | where your keys go, and the keys | the chip of the area with the focus, the selection mark with the focus, key names in the key line, the key help, the details and the questions, a question's heading |
| Cyan | where the work is | folders and branches, and their icons |
| Red | goes wrong or gets lost | no daemon, a daemon that stopped, the hub being off, a question's error, unsaved files in the quit question |
| Quiet | rests | `idle`, `idle 60s+`, `exited`, `code open`, `agent open`, an ended agent |

This replaces the colour roles of draft ADR 0020. Yellow keeps one look in both schemes (critique problem 8).

### Loudness

- Four kinds of text: strong (the name and phrase of a waiting session, the title of the details), normal (names, values), soft (names of resting sessions, the words of the key line, the whole text of a fact, its source in brackets with it), quiet (labels, times, states of resting sessions). A fact's source is not split off its text, because the list does not parse a fact (owner, OD 5 of change 125's design.md, 2026-12-26). Bold is the only attribute besides colour; faint and reverse video are not used.
- Text keeps 4.5:1 with its surface and an icon 3:1 (WCAG 2.1, 1.4.11, for graphical objects), exactly and after tmux's rounding to 256 colours. Where a kind of text falls short on a surface, the next louder kind of the same scheme is drawn there instead (quiet, soft, normal, strong). Where a meaning's colour falls short for a word, the word is strong and its icon keeps the colour only where it has 3:1, as the draft does; on Moonfly's focus surface, bay, this makes a selected row's name and state strong. No colour of a scheme is changed. The 3:1 is WCAG's own number for what is not text; the meaning of an icon is also in its word.

### Icons

Nerd Font icons of the Material Design set (draft ADR 0052). Each has an advance of one cell in a Nerd Font's "Mono" and normal variant and is followed by a space, so that an icon the normal variant draws wider overlaps only its own space (owner, OD 7 of change 125's design.md, 2026-12-26).

| Icon | Code point |
|---|---|
| waiting: permission | U+F033E |
| waiting: question; the questions' chip | U+F0186 |
| any other waiting status | U+F009A |
| working | U+F0493 |
| a status aphelion does not know | U+F051F |
| idle 60s+ | U+F0904 |
| idle | U+F03E4 |
| exited, an ended agent | U+F0156 |
| open code without its session; the code's chip | U+F0174 |
| an agent of the window without its session; the agent's chip | U+F06A9 |
| folder | U+F024B |
| branch | U+F062C |
| a fact | U+F02FD |
| the latest action | U+F08EA |
| the list's chip | U+F0572 |
| the key help's chip | U+F030C |
| what goes wrong or gets lost | U+F0026 |
| an unsaved file | U+F0F43 |

The draft gave the latest action one icon for each of Claude Code's tools. Here it has one icon, because the list does not read an agent's tool names (ADR 0009).

### The details and the questions

- The details show the state's icon and the name, the status (written out for `waiting: permission` and `waiting: question`), the latest action with its time and `latest action` or `no result yet` in quiet text, for a waiting session how to answer it with the key, then folder and branch, then the facts, each fact whole in soft text and its time quiet (issue #125: what an agent asks for comes first). Labels go; icons say what a line is. The owner chose folder and branch before the facts, and the whole fact soft (OD 4 and OD 5 of change 125's design.md, 2026-12-26).
- The folder question and the quit question lie on the question surface under a heading in blue that asks a sentence: `Start an agent in which folder?`, `Quit aphelion?`. The folder's line lies on the pane surface, so it looks like a field. The quit question names first what would be lost, in red. While a question is shown, the key line names only its keys (critique problem 4).

### The key line

Keys bold in blue, words soft, ` · ` between items in quiet text, on the bar surface. Which keys it offers at which width is draft ADR 0054.

### Without colour

With `NO_COLOR` and with fewer than 256 colours: no colour and no background, the same characters but for the slanted ends of the chips, in whose place a space stands because no chip is to be seen, bold stays, tmux's lines stand between the areas, and the kind of the area with the focus is bold.

### Consequences

- Good, because the parts are told apart at a glance, and the critique's eight problems each have an answer (change 125's design.md, "The critique, point by point").
- Good, because every state has a shape, so working, idle and exited no longer need to be read word by word.
- Good, because quiet text makes room for what matters: a waiting session's request is the loudest thing in the details.
- Good, because the list's title bar takes one row where the header and its line took two.
- Bad, because the margin of the details costs room that names and facts had, and so does the empty row at their top.
- Bad, because on a short screen the groups of the list stand together, and the facts are hidden before the list and the details lose the rows between them.
- Bad, because icons must be learnt; the words stay beside them.
- Bad, because the window looks right only with a Nerd Font (draft ADR 0052).

### Confirmation

- Tests of the window-look requirements, and of the changed tui and agents requirements, of change 125.
- A test reads every icon of the table and the slant of the chips from a "Mono" and a normal variant of a Nerd Font (draft ADR 0052).
- The kit of the drafts takes the drafts' situations from the finished program in both schemes, at 180, 100 and 80 columns, with 256 colours and `NO_COLOR`, on tmux 3.2a and 3.6, and the owner sees them (done on 2026-12-27) before the pull request is merged.

## Pros and cons of the options

### Colourful (chosen)

- Good, because it separates the parts most clearly, and its icons say the state before the word is read.
- Bad, because it uses most colours of the three, and needs a Nerd Font.

### Calm

- Good, because it is quiet and needs only two colours.
- Bad, because working, idle and exited still look alike.

### Blocks

- Good, because what needs the user is large.
- Bad, because a session changes size when its state changes, so rows jump.

### Frames

- Bad, because frames cost two cells per area and were the complaint.

## More information

- Issue #125 and the owner's comments of 2026-12-26, among them the answers to OD 4, OD 5, OD 7 and OD 8.
- Drafts: `~/DEV/aphelion-poc/13-window-drafts/` (README, `drafts.html`, `pictures/2/`, `src/internal/tui/look.go`, `layout.go`, `dress.go`) and `~/DEV/aphelion-poc/15-colour-schemes/`, read 2026-12-26.
- The critique: `openspec/changes/archive/2026-12-27-125-tui-a-colourful-look-that-separates-the-parts-of-the-window/critique.md`.
- Draft ADRs 0020, 0024, 0051, 0052 and 0054; ADR 0009.
- WCAG 2.2, success criteria 1.4.3 and 1.4.11.
