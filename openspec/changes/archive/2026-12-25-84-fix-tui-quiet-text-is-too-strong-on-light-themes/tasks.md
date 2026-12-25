# Tasks

## 1. Open decision

- [x] 1.1 The owner answers OD 1 (256 colours); record the answer in design.md under "Answered decisions" and in the requirement "Quiet text falls back to the normal text colour" with a scenario for it, before any code changes. Verify: `openspec validate 84-fix-tui-quiet-text-is-too-strong-on-light-themes --strict` passes and no "Open decision" is left in the change folder.

## 2. Grey from the terminal's own colours

- [x] 2.1 Ask the terminal for its text colour beside its background at start, and keep both answers in the model (design D2). Verify: a model test that `Init` asks for both, and that a foreground and a background message are both kept.
- [x] 2.2 Work out the grey as in design D1, with the 4.5:1 constant citing issue #84 and WCAG 2 level AA. Verify: unit tests that for Catppuccin Latte (`#4C4F69` on `#EFF1F5`) and Nord (`#D8DEE9` on `#2E3440`) the grey lies between the two colours, has at least 4.5:1 with the background, less than the text colour's own, and that one more step towards the background falls below 4.5:1; and that for Solarized Light (`#657B83` on `#FDF6E3`) it is the text colour (acceptance criteria 1 and 2).
- [x] 2.3 Draw quiet text in that grey with true colour, and in the normal text colour without both answers, with only the background answered, with `NO_COLOR`, with 16 colours and with 256 colours as OD 1 says (design D3). Verify: one test per scenario of "Grey is for what is quiet" and "Quiet text falls back to the normal text colour", including that the screen is drawn before any answer and redraws with the grey when the answer arrives with no key pressed (acceptance criterion 4).
- [x] 2.4 Remove every use of the faint attribute from the TUI. Verify: a test that no screen, with or without colour, before or after the colour answers, holds the SGR 2 sequence; and `grep -rn Faint internal/tui` finds nothing (acceptance criterion 3).
- [x] 2.5 Update the golden files with colour on a dark and on a light background so they are drawn after fixed colour reports, and the `NO_COLOR` golden file. Verify: `make test` passes and the light golden file shows the grey of 2.2, not a faint sequence.
- [x] 2.6 Update the test of "Teal follows the terminal's background", scenario "Light background", so it excludes the grey from the colours that stay the same. Verify: `make test` passes.

## 3. Documentation

- [x] 3.1 Amend ADR 0020 as design D4 says, keeping its status `proposed`. Verify: the ADR says how the grey is made and why it is not the faint attribute, faint appears only as a rejected option, and its row in `docs/decisions/README.md` is unchanged (acceptance criterion 5).
- [x] 3.2 Update `docs/tui.md`: the grey row of the colour table, the start-up sentence on what the screen asks the terminal, and the `NO_COLOR` sentence, which keeps only bold. Verify: `grep -n faint docs/tui.md` finds only the sentence that says why the grey is not faint (acceptance criterion 5).

## 4. Integration

- [x] 4.1 Run `make check`. Verify: it exits 0.
- [x] 4.2 The owner's session looks at the list in a real terminal, on a light and on a dark theme, before the merge (definition of done). Verify: the owner's comment on the pull request.

## Workflow follow-up

- Archive the change with `openspec archive` inside this pull request (ADR 0004), after the owner approves the proposal and the implementation is done.
