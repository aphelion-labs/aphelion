# Tasks: a colourful look that separates the parts of the window (#125)

Acceptance criteria (AC) in the order issue #125 lists them: AC1 the drafts' situations, made from the finished program with the same kit, look like the chosen pictures and the owner has seen them; AC2 text has at least 4.5:1 with its background on dark and light themes, measured in tests for a set of common themes; AC3 it works at 180, 100 and 80 columns, with `NO_COLOR`, with 256 colours and on tmux 3.2a (the criterion "without a Nerd Font" was dropped by the owner on 2026-12-26); AC4 the inside of Neovim and of the agent is not changed; AC5 the style guide and the living specs say what is now true, and the keyboard map's drawn window is not contradicted. "D n" and "OD n" are in design.md. The build starts after #124 and #121 are merged (owner, 2026-12-26).

## 1. Before the build

- [ ] 1.1 Record the owner's answers to OD 1 to OD 8 in design.md, and change the delta specs and draft ADRs 0051, 0053 and 0054 where an answer differs from the recommendation; verify with `openspec validate 125-tui-a-colourful-look-that-separates-the-parts-of-the-window --strict` (AC5)
- [ ] 1.2 Rebase on main after #124 and #121 and read their changes to `internal/tui` and `internal/window`; verify `make check` passes on the rebased branch before any change of this ticket

## 2. The schemes as data (D 1)

- [ ] 2.1 Add the Moonfly and GitHub Light tables of draft ADR 0051 (surfaces, kinds of text, six meanings, project, version, licence, copyright, each colour's name), and keep both MIT notices beside them; verify with a test that each table has every field and that each notice file holds its project's copyright line (window-look "A scheme is a table with its source and licence")
- [ ] 2.2 Compute the replacements of D 5 from the tables (a kind of text or a meaning's word that falls short goes to the next louder kind; an icon keeps its colour only at 3:1), exactly and after tmux's rounding by `colour_find_rgb`; verify with a test that every pair of text and surface the window can draw has at least 4.5:1 and every icon 3:1 in both schemes, exactly and rounded, and that no scheme colour is changed (AC2; window-look "Text and icons can be read on their surface", "With 256 colours the scheme keeps its contrast")
- [ ] 2.3 Port tmux's `colour_find_rgb` for the test and check it against tmux 3.2a and 3.6 on the scheme's colours; verify with a test that runs tmux with 256 colours and compares the palette colour tmux sends for each scheme colour (D 6)

## 3. Choosing the scheme and the colour depth (D 6, OD 2, OD 3)

- [ ] 3.1 Choose Moonfly or GitHub Light by the reported background, ask again on attach, detach and tmux's report as today, and draw Moonfly with the agent's pane on the terminal's background while the background is not known; verify with the real-tmux tests of draft ADR 0050 changed to check the scheme, with tmux 3.2a and 3.6, dark and light stand-in terminals, the user's own tmux moving, and the answer held back (AC3; window-look "The terminal's background chooses the scheme", "Until the background is known the window is drawn in Moonfly")
- [ ] 3.2 Write 24-bit colour from the list in the window whatever profile its environment suggests, and give tmux its styles as `#RRGGBB`; verify with a test on a stand-in terminal with 256 colours that the bytes the terminal receives are the palette colours of task 2.3 (AC3; D 6)
- [ ] 3.3 Draw no colour and no background with fewer than 256 colours and with `NO_COLOR`, with tmux's lines between the areas and the focused area's kind bold; verify with tests that the window then holds no colour escape sequence, the same characters as with a scheme, a line between list and code, and that a terminal with 256 colours afterwards gets the scheme back (AC3; window-look "With fewer than 256 colours the window draws no colour", "Without colour the icons and words carry everything")
- [ ] 3.4 Remove the grey of the 256-colour palette where the scheme replaces it, and the code only it used; verify `TestGreyOf` and the tests of quiet text are replaced by those of 2.2 and 3.1, and `make lint` reports nothing unused

## 4. The list (D 3, D 4, D 5, D 7, D 8)

- [ ] 4.1 Draw the list, the details and the questions on their surfaces with no lines between them, and give the list's pane its surface as `window-style`; verify with golden files of the list at 180x48, 100x30 and 80x24 in both schemes and without colour (AC3; window-look "Each part of the window has a surface of its own")
- [ ] 4.2 Add the icons of draft ADR 0053 in one table, each followed by a space, replacing `!`, `? ` and `▸`; verify with a test that each icon is in a "Mono" and a normal variant of a Nerd Font with an advance of one cell (OD 7), read with a font library in the test only, and with golden files that no row shows `!`, `? ` or `▸` (window-look "Each state has an icon beside its word", "Places and areas have icons", "The window needs a Nerd Font"; tui "Sessions waiting for the user stand out without colour", "Statuses aphelion does not know are marked as custom")
- [ ] 4.3 Draw the selection with `▌` and the selection surface, quieter without the focus; verify with tests of a selected waiting and a selected working row with the focus in the list and in the agent, in both schemes (window-look "The selected row has a background and a mark")
- [ ] 4.4 Leave one empty row between the groups only where every session and every empty row fit; verify with tests of the two scenarios of window-look "Groups of the list are set apart" and of tui "Hidden sessions leave a sign" unchanged
- [ ] 4.5 Order the details as D 7 and OD 4 say, with the latest action on its own surface while the session waits, the answer line with its key, the facts soft with their times quiet (OD 5) and no labels; verify with tests of the scenarios of tui "Each row shows the session as the hub serves it", "The latest action says when it has no result", "Details cut by the height end with a sign" and window-look "Labels, times and sources step back"
- [ ] 4.6 Ask the folder question and the quit question on the question surface with their sentences, the folder on the pane surface, a question's error in red, and the quit question's parts as D 8 says; verify with tests of tui "Quitting asks and closes everything", agents "The folder is edited in one line" and window-look "Questions stand on a surface of their own", and that tui "The quit question leaves nothing out" still passes
- [ ] 4.7 Apply the margin of OD 8 to the details; verify with golden files at 80x24 and 43x36 that no text of the details touches the edge of its surface

## 5. tmux's parts (D 3)

- [ ] 5.1 Give the list, the code and the agent title bars on the bar surface with their icon, kind and content, the list's dropping whole items with the waiting count last, the code's and the agent's leaving the folder out before the name is cut; verify with tests with a real tmux of window-look "Each area has a title bar", "The list's title bar counts the sessions", tui "The code's title names its session" and agents "The agent's title names its session", including the scenarios with `#(…)` and `#[…]` in names (tui "Text from sessions is only text to tmux")
- [ ] 5.2 Mark the area with the focus by its title bar on the focus surface, its blue chip and its edge over its whole height; verify with a real-tmux test for focus in the list, the code and the agent, with list, code and agent shown, that exactly one title bar carries the focus surface and the edge is in the focus colour from top to the key line (window-look "The area with the focus is marked over its whole length")
- [ ] 5.3 Give the agent's pane the scheme's pane surface and normal text as `window-style` while the background is known, and nothing otherwise; verify with a real-tmux test that a stand-in agent's cells without a background of their own have the scheme's pane colour, that its own red and its own background reach the terminal unchanged, and that with tmux 3.3a the pane has no style (AC4; window-look "The agent's pane takes the scheme's background")
- [ ] 5.4 Set no style, option or highlight on a Neovim pane; verify with a real-tmux test that a Neovim with a colour scheme of the user's configuration draws the same cells with and without this change's styles (AC4; window-look "The insides of Neovim and the agent stay as they are")

## 6. The key line (D 9, OD 1)

- [ ] 6.1 Teach the key table in `internal/window/keys.go` where each key does something, make the lines of draft ADR 0054 from it, draw keys bold in blue and words soft with ` · ` in quiet text, and name only a question's keys while it is shown; verify with tests of every scenario of tui "The key line names the keys of the pane with the focus" and "One line shows aphelion's keys" and of window-look "The key line tells keys and words apart", at 80 columns too
- [ ] 6.2 Run `make keymap` and read again the words of the map about each changed line; verify the keyboard map's test passes and the map's drawn window shows the new key lines (AC5)

## 7. Docs and decisions

- [ ] 7.1 Name the Nerd Font in `README.md` and `docs/tui.md` where they name tmux and Neovim, say that boxes stand in place of icons without it while the words stay, and link to the fonts; verify by review against window-look "The docs name the Nerd Font"
- [ ] 7.2 Describe the look in `docs/tui.md`: the schemes and how one is chosen, the projects and licences of both, what happens with an unknown background, 256 colours, fewer, `NO_COLOR` and two terminals, and the East Asian width risk of design.md; verify by review against window-look and draft ADR 0051
- [ ] 7.3 Put a note at the top of draft ADRs 0020, 0024, 0037 and 0050 naming what 0051, 0053 and 0054 amend, and mark them in `docs/decisions/README.md`; verify by review that no draft ADR still states teal, amber or the palette grey as current without that note (AC5)
- [ ] 7.4 Change the keyboard map's drawn window (`docs/keyboard-map/index.html`) to the title bars, surfaces and icons, so that it does not contradict the window; verify by opening the page and comparing it with the pictures of task 8.1 (AC5)

## 8. Verification

- [ ] 8.1 Take the drafts' situations from the finished program with the drafts' kit (`~/DEV/aphelion-poc/15-colour-schemes/kit/shoot.py`) in Moonfly and GitHub Light, at 180, 100 and 80 columns, with 256 colours and with `NO_COLOR`, on tmux 3.2a and 3.6, and link them in the pull request with, for each of the critique's eight problems, where it is solved (design.md, "The critique, point by point"); verify the owner has seen them before the merge (AC1, AC3; window-look "The look is checked in pictures")
- [ ] 8.2 Run the contrast test of task 2.2 for each of the 16 themes of draft ADR 0050's `TestGreyOf` as the terminal's background and text, dark and light; verify each chooses the expected scheme and every pair passes (AC2)
- [ ] 8.3 Run `make check`; verify it passes, with no file over 1,500 lines (ADR 0012), `openspec/specs/tui/spec.md` among them after the archive, and no unnamed number literal (ADR 0001)

## Workflow follow-up

- Archive the change in the same pull request (`openspec archive`, ADR 0004); the new capability `window-look` then needs its Purpose, which the owner decides how to write (design.md, D 10).
