# Design

## Context

See proposal.md, "Why". Today `internal/tui/style.go` draws grey as `lipgloss.NewStyle().Faint(true)`, and `model.go` asks the terminal only for its background (`tea.RequestBackgroundColor`), which picks the teal. The owner decided on 2026-12-25 (issue #84) that aphelion works out the grey itself from the terminal's own text and background colours, at a contrast of 4.5:1 with the background. This design says how, and leaves one case to the owner.

## Goals / Non-Goals

**Goals:**

- A grey that is never stronger than normal text, on any theme, with no number beyond the owner's 4.5:1.
- A first screen that is drawn at once and is readable when the terminal never answers.

**Non-Goals:**

- Listening for a theme change while the TUI runs. If Bubble Tea delivers a new report, the grey follows it; aphelion adds nothing to ask again.
- Changing teal, amber or red.

## Decisions

### D1. The grey is found by walking from the text colour towards the background

The grey lies on the straight line between the text colour and the background in sRGB, 8 bits per channel. Starting at the text colour, the walk moves one 8-bit step at a time towards the background, where the number of steps is the largest difference between the two colours in any one channel, and stops at the last colour whose WCAG 2 contrast with the background is still at least 4.5:1. When the text colour itself is below 4.5:1, the grey is the text colour, so quiet text is drawn as normal text.

- The step count comes from the two colours, so there is no step size or iteration count to choose (ADR 0001). Each step is checked on the rounded 8-bit colour that is actually drawn.
- Rejected: a binary search. It assumes the contrast falls steadily along the line, which is not true when the two colours differ in hue and their channels move in opposite directions.
- Rejected: mixing in linear RGB or in OKLab. Both meet the acceptance criteria too, but need a colour conversion the contrast formula does not already have. The issue speaks of moving the text colour towards the background, which the sRGB line does.

### D2. Quiet text is normal text until the terminal has answered

At start the TUI asks for both colours (`tea.RequestForegroundColor` beside the existing `tea.RequestBackgroundColor`). Until both answers are in, quiet text is drawn in the normal text colour; when they arrive, the screen redraws with the grey. There is no timer, so there is no timeout to choose, and a terminal that never answers keeps a readable screen (issue #84, acceptance criteria).

### D3. The grey is drawn only where the colour profile can draw it

The TUI uses the colour profile Bubble Tea detects. With true colour it draws the grey of D1. With 16 colours, or with no colour (`NO_COLOR` or a terminal without colour), quiet text is drawn as normal text (issue #84, "Recommended for the spec"): a 16-colour terminal has no colour between its text and its background to pick. With 256 colours, quiet text is drawn as normal text too (owner, OD 1, issue #84, 2026-12-25).

### D4. ADR 0020 records the grey, not a new ADR

Issue #84 asks that ADR 0020 and `docs/tui.md` say how the grey is made and why it is not the faint attribute. ADR 0020 is still `proposed`, so the implementation amends it in this pull request: the "Quiet" row of its colour table, its sentence on faint under "Marks and text", its consequence about terminals that draw faint differently, and its option "Grey: the theme's bright black, or the faint attribute", which gains the computed grey as the owner's choice of 2026-12-25 and keeps faint and bright black as rejected options with the contrasts of issue #84. Rejected: a new ADR that supersedes part of 0020, because the issue names 0020 and 0020 is not yet accepted.

## Risks / Trade-offs

- [On themes whose text is near 4.5:1, such as Solarized Light and Solarized Dark, quiet text looks like normal text (issue #84).] → Accepted by the owner in the acceptance criteria; idle, exited and the labels still carry their meaning in their words.
- [Inside tmux the colours reported are tmux's answer, not necessarily the outer terminal's.] → The issue tried two themes in tmux and the grey was quieter than normal text on both. The owner's session looks at it again before the merge (definition of done).
- [A terminal that claims true colour but cannot draw it gets a wrong grey.] → The same holds for the teal today; no new risk class.
- [Golden files now depend on the reported colours.] → Tests send fixed colour reports, as they already do for the background.

## Migration Plan

None. The change is in how the TUI draws; nothing is stored. Rolling back is reverting the pull request.

## Answered decisions

### OD 1. Quiet text on a terminal with 256 colours

Some terminals, and tmux setups that do not announce true colour, offer 256 colours. Bubble Tea then draws a true-colour value as the nearest of the 256.

| Option | What it does | Cost |
|---|---|---|
| (a) | Quiet text is normal text, as with 16 colours | The quiet look is lost on these terminals; no meaning is lost |
| (b) | Draw the grey of D1 and let the library pick the nearest of the 256 colours | The nearest colour can fall below 4.5:1 or lie outside the line, so the first acceptance criterion would not hold there |
| (c) | Pick among the fixed colours 16 to 255 one that meets 4.5:1 and lies nearest the grey of D1; normal text when none does | A distance measure between colours to choose, and those colours can be redefined by the theme |

Answer: (a), chosen by the owner on 2026-12-25 (issue #84, comment approving #89). Quiet text is drawn as normal text, as with 16 colours.
