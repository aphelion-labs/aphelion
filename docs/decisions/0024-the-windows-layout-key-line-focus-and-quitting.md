---
title: "The window's layout, key line, focus and quitting"
status: accepted
date: 2026-12-25
deciders: product owner
consulted: Claude, propose run for issue #79, 2026-12-25
---

# 0024 The window's layout, key line, focus and quitting

> Amended by ADR 0037 (issue #10), ADRs 0051, 0053 and 0054 (issue #125), ADR 0058 (issue #112) and ADR 0061 (issue #81). What is marked "replaced" below is no longer a rule. The focus is no longer a teal line: the area with the focus has its title bar on the focus surface with its kind in blue, and its edge on the same surface, except for code above an agent; without colour its kind is bold (0053). The key line is no longer grey: it draws keys bold in blue and words soft on the bar surface (0053), and names only the keys that do something there (0054), as many as fit (0058). The grey lines between the panes are not drawn while a scheme is drawn, and the rows `code open` are in the scheme's quiet text, not grey (0051, 0053). An agent can stand below the code (0037), the key help fills the window (0058), and several sessions share the place of the code (0061). The list's width, open code, quitting and the rest stay.

## Context and problem statement

Issue #79 builds the first step of ADR 0022's window: the list of sessions on the left and the code of the opened session beside it. ADR 0022 leaves to the specs how the panes share the width, and asks that the keys special to aphelion are always on screen and that quitting never throws unsaved edits away without asking. ADR 0020 says how lists look, leaves how the focus between panes is shown to a later ticket, and asks for an ADR for every new use of a colour. This record decides those points for #79.

## Decision drivers

- ADR 0022: one window, keys always visible, no unsaved edit lost without asking.
- ADR 0020: four colour roles (replaced by ADR 0053), every colour on top of a mark or word, `NO_COLOR` works.
- No number that someone picks (ADR 0001); a number the owner chooses is the owner's decision.
- The least that does #79, in a shape #10, #81 and #82 can extend.

## Considered options

Width of the list beside the code (OD 1 of the change's design.md):

1. As wide as its rows need, at most half the window; the whole window while no code is open.
2. As 1, at most a third, as in the prototype.
3. A fixed width.
4. The width the user's Neovim asks for goes to the code, the rest to the list.

Where the keys are shown:

1. tmux's status line at the bottom of the window, by the kind of pane with the focus.
2. The list's header, as in #72.
3. A line inside each pane.

How the focus is shown:

1. The line around the pane with the focus in teal; the key line shows it without colour.
2. tmux's default, a green line.
3. No mark.

When quitting asks:

1. Whenever a Neovim runs; the question names what is open and every unsaved file.
2. Only when an edit is unsaved.
3. Never: refuse while an edit is unsaved, and a second key throws edits away, as the prototype's `ZQ`.

What the list shows of open code whose session the hub no longer lists:

1. A row for as long as its Neovim runs, which reads `code open`.
2. As 1, but the row reads `exited`, as in the prototype.
3. Nothing: the row goes with the session.

What happens to open code when its process gets a new session, as on `/clear` in Claude Code:

1. The code goes to the new session of the same process and folder, unless there is any doubt.
2. The code keeps a row of its own, and `enter` on the new session starts another Neovim.

## Decision outcome

Chosen: for the width, option 2, the owner's answer of 2026-12-25 on issue #79, which the proposal had not recommended; option 1 in each other group.

- **Width.** The list's pane is as wide as its rows on screen need, their marks, the longest name, the widest status and one space, but at most a third of the window, rounded down as #72 rounds half down. The third is the owner's choice. Past a third, names give way, each only in its own row. The code takes the rest, with its agent below it (ADR 0037); several sessions share it evenly (ADR 0061). At 120 columns the list gets at most 40, so the longest name of the change's drawings, `Nightly dependency audit`, is cut there; at 200 a third is 66 and the 42 columns the rows need fit. While no code and no agent is shown the list takes the whole window, since an empty pane beside it would show nothing. Beside code, the details are always below the list, whatever its width (ADR 0020 has them beside it from 80 columns on).
- **Keys.** tmux's status line, the window's last line, names the keys aphelion claims in the pane with the focus. (Which ones, and the grey, replaced by ADRs 0053, 0054 and 0058:) In the list `enter`, `ctrl-l`, `alt-s`, `?` and `q`; in the code `ctrl-h` and `ctrl-l`, which Neovim maps in normal mode only, and `alt-w` and `alt-s`, which tmux binds in every pane; all in grey. The line stays in full screen, and changes with the focus without the list being told. `alt-w` goes to the list from any pane, whatever its program does, because tmux takes it before the pane, and from full screen brings back the whole window; in the list it does nothing (owner decision, issue #111, 2026-12-26: a Neovim that hangs does not read `ctrl-h`). Every key is defined once, and the tmux bindings, Neovim's mappings, the key help and the key line are made from that one table, which #82 later lets the user change.
- **Focus.** (Replaced by the title bars of ADR 0053.) The line around the pane with the focus is teal, one more use of teal's role "aphelion itself" in ADR 0020; the other lines are grey. Without colour the key line, which differs between the list and the code, shows where the focus is.
- **Open code.** Code that is open can always be reached, whatever happens to its session (review of the pull request, 2026-12-26; the prototype's `setSessions` keeps such a row "so unsaved work can still be reached"). While the hub does not list the session of a running Neovim, also without a daemon, the list keeps a row for it, last and in quiet text, with the name the session had. It reads `code open`, or with an agent what ADR 0037 says, and not `exited`, because the hub says nothing about that session any more and aphelion makes up no status (ADR 0008). What the row needs is stored with the Neovim's pane in tmux, so it outlives the list. `ctrl-l` goes to the code, with several sessions that of the one beside the list (ADR 0061), from every screen of the list, also from the quit question.
- **A new session of the same process.** On `/clear` Claude Code gives its running process a new session id. The code then goes to the listed session of this machine with the same `pid` and folder, with the selection and the title, so that `enter` shows the open files. With any doubt the code keeps a row of its own, because two sessions must not share a Neovim: when the process is not known or had ended with its session, when several sessions match, when the new session has code, or when other code had the same process and folder.
- **Quitting.** `q` (but in the key help, which it closes, ADR 0058) and `ctrl+c` in the list ask whenever a Neovim or an agent (ADR 0037) runs, name each unsaved file with its session, then each Neovim that did not answer, the running agents and the sessions whose code is open, and quit on `y`; any other key keeps everything. A question that does not fit below the list takes the list's whole pane, and names that do not fit even there are counted, so that `y` never throws away what the question neither named nor counted. With nothing open they quit at once. Quitting ends every Neovim, with `silent! qa!` over its socket and, for one that does not end, by its process id, and then aphelion's tmux session, so the server ends too and nothing of the window runs afterwards (ADR 0023). Closing the terminal is how to leave the window running.
- **Which Neovim does not end.** The person decides, not a clock (issue #105). After `y` each Neovim is told to end, one that did not answer the question with the keys that leave a prompt, and the window closes once each has ended. aphelion cannot tell a Neovim that will still end, such as one busy for a moment, from one that hangs, without a fixed wait, which would be a number nobody can justify (ADR 0001). So while one has not ended, the list names its session as not ended yet, and a second `y` ends it by its process id. A Neovim that reads the keys ends before that line is seen, and so keeps its history and marks and leaves no swap file.
- **One after another, really ended** (issue #111). The Neovims end one after another, so that no two write the ShaDa file at once, which lost history and left temporary files: those that answered the question first, then those that did not, so that one that hangs holds up only others that did not answer. A Neovim has ended only when its process has, which aphelion learns when Neovim closes a connection to its socket, also when an autocommand made it refuse `:qa!`. It quits with `silent! qa!`, so an error while it writes ShaDa cannot leave it at "Press ENTER". The second `y` ends only the Neovim being ended, which the list names; the rest still end by themselves.
- **`:q`.** When the user ends the Neovim on screen, its pane closes. Its agent takes its place (ADR 0037), or else its column closes (ADR 0061), and with nothing left beside it the list takes the whole window again.

### Consequences

- Good, because the code keeps at least two thirds of the window whatever the names, and gets every column the list does not need.
- Good, because the keys are visible in every pane, also in full screen, without a line taken from the list or from Neovim.
- Good, because one question covers "says what is still open" and "asks if an edit is unsaved" from the issue, and covers running agents too (ADR 0037).
- Bad, because names that would fit in half the window are cut sooner; the selected session's name stays whole in the details below the list.
- Good, because `/clear`, a daemon restart or a session that ended never cut the user off from open files.
- Bad, because code of sessions that are long gone keeps its row until the user ends its Neovim.
- Bad, because the third is a number of its own, kept only by the owner's decision.
- Bad, because quitting with code open always costs one more key.
- Bad, because a Neovim that hangs costs a second `y`; good, because no Neovim that could end is killed.
- Good, because every Neovim that ends keeps its history, and one that hangs costs the others nothing; bad, because quitting takes as long as the Neovims together take to end.
- Bad, because no program in the window gets `alt-w`, such as zsh's and Emacs's copy, or Claude Code's key for the word `ultracode`. The owner accepts that (ADR 0044; design.md of change 111, D2).
- (Replaced by ADR 0053.) Bad, because teal now has one use outside the list, which ADR 0020 must be read together with.

### Confirmation

- Tests of the tui requirements "The list stands beside the code", "Without code the list takes the whole window", "One line shows aphelion's keys", "The key line names the keys of the pane with the focus", "Open code keeps a row", "The row of open code makes up no status", "Open code follows its process to a new session", "Two sessions never share a Neovim", "Quitting asks and closes everything", "Quitting lets each Neovim end by itself", "Neovims end one after another", "alt-w goes to the list from anywhere", "The quit question leaves nothing out" and "An editor the user ends leaves its place", and of the window-look requirement "The area with the focus is marked".
- The owner looks at the window in real terminals before the pull request of #79 is merged.

## Pros and cons of the options

### Width: rows, at most half

- Good, because no new number, and it is the rule the list already follows for its own two sides.
- Bad, because half is generous to a long name.

### Width: rows, at most a third (chosen by the owner, 2026-12-25)

- Good, because the code keeps two thirds whatever the names.
- Bad, because a third is a new number, and it cuts names that fit at a half.

### Width: fixed

- Bad, because it is a new number and ignores the rows.

### Width: what Neovim asks for

- Good, because the user's setup decides.
- Bad, because most configurations do not set `textwidth`, so it often asks for nothing.

### Keys: tmux's status line

- Good, because tmux keeps it in every pane and in full screen.
- Bad, because it takes one row of the window.

### Keys: the list's header

- Bad, because it is cut in the narrow column and hidden in full screen of the code.

### Keys: a line in each pane

- Bad, because it takes a row from each pane, and Neovim's pane would need aphelion to draw inside it.

### Focus: teal line

- Good, because it follows ADR 0020's roles and works without colour through the key line.
- Bad, because it is a new use of a colour.

### Focus: tmux's green

- Bad, because green is not one of ADR 0020's roles.

### Focus: no mark

- Bad, because with two panes the user cannot see where the keys go.

### Quitting: ask whenever a Neovim runs

- Good, because the user always sees what closes.
- Bad, because it costs one key even with nothing unsaved.

### Quitting: ask only when unsaved

- Good, because it is one key fewer.
- Bad, because the list of what is open is seen only when something is unsaved.

### Quitting: refuse, and a second key throws away

- Good, because it is the prototype's behaviour.
- Bad, because the issue asks that quitting asks, and a second key is one more to learn.

### Open code without its session: a row `code open`

- Good, because the files stay one `enter` away, and the row claims nothing about the session.
- Bad, because it is a word in the place of a status that is not a status.

### Open code without its session: a row `exited`

- Good, because it is what the prototype did.
- Bad, because the hub did not say so (ADR 0008): after a daemon stopped, the session may well run.

### Open code without its session: no row

- Bad, because no key reaches the Neovim any more, and quitting throws its unsaved edits away.

### A new session of the same process: the code goes with it

- Good, because people use `/clear` often and go on with the same files.
- Bad, because it rests on the `pid` and the folder, which can agree by chance; every doubt therefore keeps two rows.

### A new session of the same process: a Neovim of its own

- Good, because no rule can be wrong.
- Bad, because after each `/clear` the open files are in another row than the session, and a second Neovim opens the same folder.

## More information

- Issue #79, description and the owner's comments of 2026-12-25, including the answer to OD 1: a third.
- Change folder `openspec/changes/archive/2026-12-26-79-tui-one-window-with-the-sessions-and-your-code-in-neovim/design.md`, drawings A and B, D5 and OD 1.
- ADRs 0020, 0022, 0023, 0037, 0044, 0053, 0054, 0058 and 0061.
- Prototype: `~/DEV/aphelion-poc/07-one-window/README.md`, "Keys" and "Placeholder numbers" (2026-12-25), and `setSessions` in its `list.go` for the rows of open code (2026-12-26).
- That `/clear` gives a running process a new session id, and that Claude Code rewrites the registry entry in place: `internal/adapter/claudecode`, `readRegistry` and `TestSnapshotEntryNamesAnotherSession`.
