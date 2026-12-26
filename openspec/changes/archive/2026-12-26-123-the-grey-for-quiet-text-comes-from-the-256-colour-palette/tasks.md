# Tasks

## 1. The grey

- [x] 1.1 `greyOf` picks the quietest of the palette's greys 232 to 255 with at least 4.5:1 with the background and less than the text; `grey` draws it from 256 colours on. Verify: `TestGreyOf` on 16 themes, whose greys another program worked out, with the contrast measured; `TestGrey`, `TestGreyFallsBack` and the golden files of `TestColourScreens`.
- [x] 1.2 tmux gets the grey for its own lines as `colourn`, not as `#rrggbb`. Verify: `TestStyle`, `TestWindowColours` and the key line in `TestGreyFollowsTerminal`.
- [x] 1.3 The way through 24-bit colour goes: `-T RGB`, the question for `RGB` and the colour profile handed to Bubble Tea. Verify: `git diff origin/main` holds none of them.

## 2. Fewer than 256 colours

- [x] 2.1 `aphelion tui` gives tmux `-2` where its environment says 256 colours or more, and the list draws no grey unless every terminal that shows the window has them. Verify: `TestPaletteOfEachTerminal`, `TestWindowSixteenColours`, and the terminal with 16 colours in `TestGreyFollowsTerminal`.
- [x] 2.2 `NO_COLOR` holds although the terminal reports its colours. Verify: `TestNoColour`.

## 3. The terminal that shows the window

- [x] 3.1 When a terminal comes or leaves, the list forgets the colours and asks again. Verify: `TestWindowOtherTerminal`, `TestGreyFollowsTerminal`.
- [x] 3.2 When tmux learns the colours only later, the list asks again on tmux's report and on a key press, without a waiting time. Verify: `TestColoursAskedAgain`, `TestGreyOverSlowConnection`.
- [x] 3.3 Inside a tmux that stands for the user's own, the terminal behind it receives the grey as the palette's colour, also after that tmux moved to another terminal. Verify: `TestGreyInsideUsersTmux`.
- [x] 3.4 Run the tests of `internal/window` and `cmd/aphelion` with tmux 3.2a, 3.4 and 3.6. Verify: they pass with each.

## 4. Documentation

- [x] 4.1 Rewrite draft ADR 0050, correct draft ADRs 0020 and 0025, and `docs/tui.md`. Verify: by reading; no file but ADR 0050 speaks of finding out 24-bit colour.

## 5. Integration

- [x] 5.1 Take the pictures of `aphelion-poc/12-window-look` with the finished binary. Verify: in pictures 1, 3 and 8 what is quiet is grey.
- [x] 5.2 Run `make check` and `openspec validate --all --strict`. Verify: both exit 0.

## Workflow follow-up

- Archive the change with `openspec archive` inside this pull request (ADR 0004), then run `openspec validate --all --strict`.
