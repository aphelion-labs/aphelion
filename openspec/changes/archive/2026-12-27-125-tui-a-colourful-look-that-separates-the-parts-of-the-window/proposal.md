Issue: #125

## Why

After using the window, the owner found it text heavy: everything is white text on a black background, and there is no clean separation that tells which text belongs to which part (issue #125). A critique by somebody who knew nothing of the program, made from pictures alone, ranks eight problems. The worst are that the list, the details, the agent and the bottom line are one black sheet, that everything is equally loud, and that the focus is weak (`~/DEV/aphelion-poc/13-window-drafts/critique/critique.md`, copied into design.md). On 2026-12-26 the owner chose the draft "Colourful" from three, then chose the colour schemes Moonfly for dark terminals and GitHub Light for light ones, and made a Nerd Font a requirement of the window (owner's comments on #125).

## What Changes

- The window takes its colours from one of two established colour schemes that aphelion brings along: Moonfly on a dark terminal, GitHub Light on a light one. Neither the terminal's palette nor colours of aphelion's own are used any more. This replaces the four colour roles of draft ADR 0020, the teal from the logo, and the grey of the 256-colour palette of draft ADR 0050 wherever aphelion paints its own background.
- Each part has a background of its own: the list, the details, the title bars of the list, the code and the agent, the bottom line, and the questions. No two neighbours share one, so most lines go.
- Every colour has one meaning: yellow waits for you, green works, magenta is busy with something else, blue is where your keys go and the keys themselves, cyan is where the work is, red goes wrong or gets lost, and grey rests. Labels and times are quiet; a fact, its source with it, is soft.
- An icon stands before each session's state, and before the folder, the branch, the latest action and each area. Each state is still an icon and a word, never a colour alone. The marks `!`, `▸` and `? ` give way to icons.
- **BREAKING (requirement of the window):** a Nerd Font is required, like tmux and Neovim. There is no version with plain characters and no setting for it (owner, 2026-12-26). `README.md` and `docs/tui.md` say so and what the window looks like without one.
- The agent's pane gets the scheme's background, so that the whole window matches; the agent's own colours and the inside of Neovim are not changed.
- What an agent asks for comes first in the details, with the key that answers it.
- The folder question and the quit question stand on a surface of their own and ask in a sentence. The quit question first shows what would be lost. While a question is shown, the key line names only its keys.
- The key line tells keys and words apart. It keeps #10's short text and drops only keys that do nothing in that place (owner, OD 1 in design.md).
- With 256 colours, each colour of the scheme is sent as a colour of the 256-colour palette. With 16 colours the window has no colour, as with `NO_COLOR` (OD 3). While the terminal's background is unknown, the whole window is Moonfly, the agent's pane too (OD 2).
- The arrangement, the order of the list and the keys stay as they are.

## Capabilities

### New Capabilities

- `window-look`: how aphelion's window looks: the colour schemes and how one is chosen, the surfaces and title bars of the parts, the focus, the meaning of each colour, the icons, quiet text, contrast, and what happens with 256 colours, 16 colours and `NO_COLOR`. It takes over the requirements about colour from `tui`, whose spec would otherwise pass 1,500 lines (ADR 0012). The owner asked for that split if `tui` grows too long (comment on #125, 2026-12-26). A new capability needs the owner's approval (`openspec/config.yaml`); the owner approved it on 2026-12-26.

### Modified Capabilities

- `tui`: the session list's marks become icons; the details put the request of a waiting session first; the header and the lines become title bars and surfaces; the code's title, the key line and the quit question change their look. The requirements about colour move to `window-look`.
- `agents`: the agent's title bar, and the folder question on a surface of its own, asked in a sentence.

## Impact

- Code: `internal/tui` (the list's drawing, styles, the quit and folder questions), `internal/window` (tmux's styles for the title bars, the borders, the bottom line and the agent's pane, and the key line from `keys.go`), `cmd/aphelion` (the colour tests with a real tmux). New: the two schemes as data, with their sources and licences.
- Specs: `tui` loses about ten requirements to `window-look`; `agents` changes two.
- Decisions: draft ADRs 0051 (colour schemes), 0052 (a Nerd Font is required), 0053 (the window's look) and 0054 (the key line). They amend draft ADRs 0020, 0024, 0037 and 0050. ADR 0052 changes what aphelion needs; the owner approved it on 2026-12-26, and it stays `proposed` until the owner accepts the drafts. Accepted ADR 0022 is not changed (OD 1).
- Docs: `README.md`, `docs/tui.md` (Nerd Font, colours, licences of the schemes), the keyboard map's drawn window (`docs/keyboard-map/index.html`) and its key lines through `make keymap`.
- Dependencies: no new Go module. The user needs a Nerd Font.
- Builds after #124 (grey) and #121 (tools for agents), and not at the same time as other changes of the window, such as #7 (issue #125, "Dependencies").
