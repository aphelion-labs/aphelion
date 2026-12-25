# Design

## Context

See proposal.md for why. The list of #9 lives in `internal/tui/view.go`: two lines per session, the name and status columns as wide as the longest on screen, and the facts of the selected session in a block at the bottom. It draws bold, faint and reverse video, and no colour. `screen()` cuts the lines at the terminal's height (`view.go:115`), which is how the end of the facts disappears without a sign.

The facts come from `internal/adapter/claudecode/status.go` (`statusOf`, `exitedStatus`, `registryFact`) and from `internal/feed/differ.go` (`factNotListed`). Each is a string that names its source and ends in a UTC time written by `factTime`, or `unknown time`. The feed type is `[]string` in `internal/session` and `internal/feed`. The hub stores and sends feed events unchanged (ADR 0017), and the TUI is the only program that reads `status_facts` today.

lipgloss v2 (pinned at v2.1.1) already does the two things the colours need. Bubble Tea sends `tea.BackgroundColorMsg` with `IsDark()` when the terminal reports its background, and `lipgloss.HasDarkBackground` returns dark when the terminal does not answer (`query.go`). The colour profile writes no colour when `NO_COLOR` is `1` or another true value, and keeps bold and faint, which are not colours. It reads `NO_COLOR` as a boolean (`colorprofile` v0.4.3, `env.go`), so for a value such as `yes`, which https://no-color.org also counts as set, the TUI must turn the colour off itself.

## Goals / Non-Goals

**Goals:**

- The owner's layout C and colour rules, readable on dark and light terminals and with `NO_COLOR`.
- Facts the user can read, with local times, without the TUI parsing a string.
- Nothing cut without a sign.
- No number that someone had to pick. Where the layout needs a width or a height, it comes from the content, from an acceptance criterion of #72 or from the even split the owner chose (OD 1 and OD 2).
- One style guide, draft ADR 0020, that #60, #61 and #62 can follow.

**Non-Goals:**

- Custom themes, animations and decorative borders (issue #72).
- Changing the screens without a list (no daemon, daemon stopped, hub off, no sessions, key help) beyond the header and its colours.
- A heading such as "It wants to run" built from the tool name (see "Status and facts", below).
- Anything about tmux, panes or Neovim. ADR 0022 puts this list beside the user's code; this change only makes the list work in such a narrow column.
- Focus between panes (#60) and text input (#62). Those tickets decide them.
- New keys. The keys of #9 stay as they are.

## The screen

The sessions are made up and shaped like the golden fixtures. The local date is 2026-12-25. Colour cannot be drawn here; the table after the drawings says what is coloured. "The header" is two rows: the line with ` aphelion` and the horizontal line under it. The sizes of drawings C and D are examples; no code holds them.

### A. 80x24, the first session selected

80 columns is the narrowest terminal with two sides (OD 2). The list side is as wide as its rows on screen need, but no wider than half the screen (OD 1), so the longest name is cut in its own row. The details side takes the rest.

```
 aphelion  6 sessions · 2 waiting                                ? keys · q quit
────────────────────────────────────────┬───────────────────────────────────────
▸! 9-tui-list              permission   │ 9-tui-list
 ! review-53               question     │ Waiting for your permission
   hub-docs                working      │
   squash-fix              ? compacting │ Latest action, no result yet
   Nightly dependency au…  idle 60s+    │   14:02  Bash go test
   old-port-test           exited       │          ./internal/tui/... -run
                                        │          TestScreens -count=1
                                        │
                                        │ Why
                                        │   14:02  Asked to use Bash (hook)
                                        │   14:02  Waiting for permission prompt
                                        │          (registry)
                                        │
                                        │ Folder
                                        │   …work/aphelion/.worktrees/9-tui-list
                                        │
                                        │ Branch
                                        │   9-tui-live-list-of-the-sessions-on-…
                                        │
                                        │
                                        │
                                        │
```

### B. 120x36, an idle session from yesterday selected

At 120 columns the list side needs less than half, so no name is cut. Times from another day carry the date. The `…` at the end of the latest action is the daemon's own: it caps `activity.target` at 60 runes (daemon requirement "Activity reports the latest action").

```
 aphelion  6 sessions · 2 waiting                                                                        ? keys · q quit
──────────────────────────────────────────┬─────────────────────────────────────────────────────────────────────────────
 ! 9-tui-list                permission   │ Nightly dependency audit
 ! review-53                 question     │ idle 60s+
   hub-docs                  working      │
   squash-fix                ? compacting │ Latest action
▸  Nightly dependency audit  idle 60s+    │   24 Dec 09:11  Bash go list -m -u -json all | jq -r 'select(.Update !=
   old-port-test             exited       │                 null) | …
                                          │
                                          │ Why
                                          │   24 Dec 09:12  Idle (registry)
                                          │   24 Dec 09:13  Reported idle (hook)
                                          │
                                          │ Folder
                                          │   ~/work/aphelion
                                          │
                                          │ Branch
                                          │   main
```

The other rows, down to row 36, hold only the vertical line.

### C. 43x36, the details below the list

Below 80 columns the details go below the list (OD 2). 43 by 36 is about the column beside the user's code in the prototype of ADR 0022, where the list is as wide as its rows need. The list takes the six rows it needs, and the details take the rest.

```
 aphelion  6 sessions · 2 waiting ? keys ·…
───────────────────────────────────────────
▸! 9-tui-list                permission
 ! review-53                 question
   hub-docs                  working
   squash-fix                ? compacting
   Nightly dependency audit  idle 60s+
   old-port-test             exited
───────────────────────────────────────────
9-tui-list
Waiting for your permission

Latest action, no result yet
  14:02  Bash go test ./internal/tui/...
         -run TestScreens -count=1

Why
  14:02  Asked to use Bash (hook)
  14:02  Waiting for permission prompt
         (registry)

Folder
  ~/work/aphelion/.worktrees/9-tui-list

Branch
  9-tui-live-list-of-the-sessions-on-this-…
```

The other rows, down to row 36, are empty. The header follows the rule for every line that does not fit, cut at the right, so the key hint loses its end here.

### D. 43x20, twelve sessions, the ninth selected

18 rows are left below the header. The list may take half of them, nine, and the line and the details take the other nine. Sessions are hidden above and below, and so is the end of the details, and each of the three places shows `…`.

```
 aphelion  12 sessions · 2 waiting ? keys …
───────────────────────────────────────────
   …
   hub-docs                  working
   feed-schema               working
   overlap-view              working
   squash-fix                ? compacting
   Nightly dependency audit  idle 60s+
   mcp-tools                 idle
▸  hook-port                 idle
   …
───────────────────────────────────────────
hook-port
idle

Latest action
  13:40  Edit docs/daemon.md

Why
…
```

### Rules the drawings follow

- **Which sessions are shown.** The list scrolls no further than it must to show the selected session, as in #9. A list with room for `n` rows and more sessions than that starts at the first session and ends in `…`, until the selection reaches the row of that `…`; from then on the first row is `…` too. When the rows reach the last session, the last row shows it instead of `…`.
- **The selected session comes before a sign.** It is always visible, so in a list with one row that row is the selected session. With two rows there is place for one sign, and either end may show it when both have hidden sessions.
- **Half is rounded down**, because the list takes at most half. The selected session's row stays even where half is less than one row.
- **Column widths** in the list are those of the longest name and status on screen, as in #9. When they do not fit, the names give way first.
- **A time** stands two columns in, before its text; the wrapped lines start under the text. A fact without a time starts where the times start.
- **A group with nothing to show**, such as a session without a branch, is left out together with its label.

### Colours

| What | Colour | Without colour, it is still shown by |
|---|---|---|
| `aphelion` in the header | teal | its place |
| the selected session's `▸` and name; the name at the top of the details | teal | `▸` |
| `!` and the waiting count | amber | `!`, and the word `waiting` in the count |
| the status of a waiting session, in the list and in the details | bold, and on dark backgrounds also amber | `!` in the list, the words of the status in the details, and bold on both sides |
| idle, `idle 60s+` and exited rows | grey | their status word |
| folder and branch, the labels `Latest action`, `Latest action, no result yet`, `Why`, `Folder` and `Branch`, the lines, the key hint | grey | their place and labels |
| `no daemon`, `daemon stopped`, `hub off` in the header | red | the words |
| everything else, including a custom status such as `? compacting` and the sign `…` | the terminal's normal colour | the `? ` mark |

A selected row keeps the look of its status, so amber still means waiting when the row is selected; its name is teal and never grey. The whole row of a waiting session is bold, as in #9.

- **Teal** is `#26CEB4` on a dark background and `#167969` on a light one (OD 3).
- **Grey** is the terminal's faint attribute on its normal text colour, not its bright black (owner, 2026-12-25). In the original Solarized Dark theme bright black is the background colour, so grey text would disappear; on Nord it has a contrast of 1.69:1 and on Catppuccin Mocha 2.46:1. A terminal that ignores faint shows normal text, which is fine.
- **Amber** and **red** are the terminal's own yellow and red, so they follow the user's theme. On a light background only `!` and the waiting count are amber, because yellow is hard to read there: 1.8 to 2.5:1 on most light themes (owner, 2026-12-25), for example 2.31:1 on Catppuccin Latte and 2.19:1 on Gruvbox Light. The status is what the user must read, so there it is bold in the normal text colour.

The contrasts are computed with the WCAG formula from the themes' published colours (2026-12-25). Reverse video on the selected row and faint on custom statuses, both from #9, go: teal and `▸` mark the selection, and the owner's rules give a custom status the normal colour.

### The header and the screens without a list

The header follows the owner's drawing: ` aphelion  6 sessions · 2 waiting` instead of #9's `aphelion · 6 sessions · 2 waiting`, and the same form on every screen, for example ` aphelion  no daemon`. A horizontal line follows it on every screen. The bodies of drawings D to H of #9 stay as they are.

## Status and facts

### The status in words

The details side writes out the two waiting statuses that aphelion itself defines (owner, 2026-12-25):

| `status` from the hub | List | Details |
|---|---|---|
| `waiting: permission` | `!` and `permission` | `Waiting for your permission` |
| `waiting: question` | `!` and `question` | `Waiting for your answer` |
| `waiting: <value>`, for example `waiting: input needed` | `!` and `<value>` | `waiting: <value>`, as served |
| any other | the word as served | the word as served |

A status that aphelion does not know keeps its `? ` mark in both places (requirement "Statuses aphelion does not know are marked as custom"). This does not break ADR 0008: the status is neither changed nor inferred. Each phrase stands for exactly one known word, and the feed and the hub still carry the word. A value that comes from the registry gets no phrase, because aphelion does not know what it means.

### What the daemon sends

Each entry of `status_facts` becomes `{"text": "...", "at": "..."}` (draft ADR 0021). `text` has the useful words first and the source in brackets at the end, and holds no time (owner, 2026-12-25). `at` is the time the source recorded, in UTC, and is left out when there is none, instead of today's `unknown time`. The TUI writes `at` in local time before the text and never reads the text.

| Today | `text` | `at` |
|---|---|---|
| `transcript: AskUserQuestion at T has no tool_result` | `Asked a question, no answer yet (transcript)` | T |
| `hook: PreToolUse for AskUserQuestion at T` (or `PermissionRequest`) | `Asked a question (hook)` | T |
| `hook: PermissionRequest for Bash at T` | `Asked to use Bash (hook)` | T |
| `hook: PermissionRequest at T`, no tool recorded | `Asked for permission (hook)` | T |
| `hook: Notification permission_prompt at T` | `Asked for permission (hook)` | T |
| `registry: status "busy" since T` | `Busy (registry)` | T |
| `registry: status "S" since T`, any other S | S with a capital first letter, for example `Idle (registry)` | T |
| `registry: status "waiting", waitingFor "permission prompt" since T` | `Waiting for permission prompt (registry)` | T |
| `registry: status "S", waitingFor "W" since T`, S not `waiting` | S with a capital first letter, then W: `S, waiting for W (registry)` | T |
| `hook: Notification idle_prompt at T` | `Reported idle (hook)` | T |
| `registry: no status field` | `No status (registry)` | none |
| `registry: entry for pid N has no live process` | `Process N is not live (registry)` | none |
| `registry: entry for pid N removed` | `Entry for process N was removed (registry)` | none |
| `registry: no entry names this session` | `No entry for this session (registry)` | none |
| `transcript: last written T` | `Last written (transcript)` | T |
| `transcript: none found` | `None found (transcript)` | none |
| `source: no longer listed` (`internal/feed`) | `No longer listed (source)` | none |

In the last row the source is the adapter itself, which `internal/feed` knows only as a source (ADR 0013). When a `permission_prompt` notification follows a `PermissionRequest` hook, the hook's tool is kept, so the text still names it, as today.

### "Since 14:02" and "It wants to run"

The owner asked which change to the feed or its facts these need.

- **Since.** Each fact's `at` is the time it was observed, and the registry's fact is the time its status last changed, so `14:02  Waiting for permission prompt (registry)` is "since 14:02". This needs the change above and no other field. A separate "since" field would make the daemon choose which fact the status started with, which the facts already show.
- **It wants to run.** The details side shows the session's latest action from `activity`, with no daemon change. It comes right after the status, because the user decides on a command (owner, 2026-12-25). While `activity.running` is true its label is `Latest action, no result yet`: that is observed (daemon requirement "Activity reports the latest action"). The screen does not say that this is the command the permission is for. The daemon cannot know it: the hook log stores no tool input (daemon requirement "Hook log stores no tool input and no prompt text"), so a link between the two would be inferred (ADR 0008). A heading such as "It wants to run" would also have to turn a Claude Code tool name such as `Bash` into a verb, which an agent-neutral client must not do (ADR 0009).

## Decisions

### D1. Layout C, from the owner

The owner chose layout C on 2026-12-25 and drew it in the issue. It replaces decisions 3 and 7 of #9 where they differ: one line per session, the details on the right. The order of the sessions stays by need, waiting first. Recorded in the tui delta: requirements "The list and the selected session sit side by side", "On a narrow terminal the details go below the list" and "Each session takes one line", and the REMOVED "Each session takes two lines".

### D2. The style guide is draft ADR 0020

The owner asked for the style guide as one ADR. It holds the layout, the colour roles, the marks, the text rules (cut with `…`, prose wraps, a sign where content is hidden, local times) and what later screens follow. The colour rules are the owner's, including the answers of 2026-12-25 on grey, amber and the teal for light backgrounds; the choices this proposal adds are these, each with the options in the ADR:

- Until the terminal reports its background, it counts as dark, which is lipgloss's own default.
- Times read `15:04` today and `2 Jan 15:04` on another day. Sessions can stay idle for days, and a bare `09:12` from yesterday would read as today. The day is read when the screen is drawn; there is still no timer (#9, "No timers").

### D3. Facts become objects with a time (draft ADR 0021)

The TUI must show local times and must not parse the facts. The options, with their pros and cons, are in ADR 0021. In short: (a) objects `{text, at}` in `aphelion.session.v0` (recommended); (b) the daemon writes local times into the strings; (c) a new top-level field `status_since`; (d) the same as (a) under a new schema name `aphelion.session.v1`. (b) is the smallest change but puts one machine's time zone into a feed that the hub will one day carry between machines (#55), and it drops the date. (c) needs a field outside ADR 0009's list and still leaves the times in the strings. (d) is the clean way for a published feed, but the daemon, the hub and the TUI ship in one binary (ADR 0002) and nothing else reads the feed yet, and the owner deferred versioning after `v0` (issue #1).

### D4. The details, from the owner

The owner's answers of 2026-12-25:

- The order is name, status, `Latest action`, `Why`, `Folder`, `Branch`. The user decides on the command, so it comes first, and in a short window the folder and the branch are lost first.
- The latest action wraps like a fact and is not cut to one line.
- The status and the facts read as in "Status and facts", above.
- A list that is taller than its room shows `…` where sessions are hidden, and the selected session always stays visible.

## Answered decisions

The owner answered these on 2026-12-25 (ADR 0001). The options stay here so the reasons can be read later.

### OD 1. How the width is shared between the two sides

| Option | What it does | A number to choose |
|---|---|---|
| (a) | The list side is as wide as its rows need (marks, the longest name, the widest status), but at most half the screen; past half, names give way. The details side takes the rest | half |
| (b) | Always half and half | half |
| (c) | The list side as wide as its rows need, with no limit | none |
| (d) | A fixed width or another fraction for the list side | the width or fraction |

**Owner's answer, 2026-12-25: (a).** On wide terminals the details get all the room the list does not need (drawing B), and a long name can never take more than half the screen (drawing A). Half is the even split, so it favours neither side. (c) lets one long name squeeze the details of every session, which is the fault #72 reports for the activity. (b) wastes room on wide screens.

### OD 2. What the screen does when it is too narrow for two sides

| Option | What it does | A number to choose |
|---|---|---|
| (a) | Keep the two sides at every width and shorten as needed; the marks and statuses stay whole longest | none |
| (b) | Put the details below the list when half the width cannot show every row's marks and whole status | none, but a rule that depends on the statuses on screen |
| (c) | Show only the list, with no details, under the same rule as (b) | none, as (b) |
| (d) | Put the details below the list below a fixed width | the width |

**Owner's answer, 2026-12-25: (d), below 80 columns.** 80 is the width of the acceptance criterion of #72 (80x24), so nobody picked it. Stacked, the list takes the rows it needs, at most half of the rows below the header, which is the same even split as OD 1, and the details take the rest (drawings C and D).

The reason is ADR 0022, which was accepted after this proposal was first written. It puts the list in a narrow column beside the user's code. There the space under the list is empty, and the details fit in it (drawing C). This also answers ADR 0022's open point "Where the details of a session go". (a) would squeeze both sides into half of that column, (b) would make the layout jump when a status gets longer, and (c) hides the facts. There is still no smallest size (owner decision 4, issue #9).

### OD 3. The darker teal for light backgrounds

The issue says "a darker teal on light ones" without a value.

| Option | Value | Where it comes from |
|---|---|---|
| (a) | `#198574` | The logo's hue and saturation (HSL) with the lightness lowered to the first step that reaches a contrast of 4.5:1 on white, the WCAG 2 AA level for normal text |
| (b) | The terminal's own cyan on light backgrounds | the user's theme; it may not be teal |
| (c) | Another value from the owner, for example from the brand files | the owner |

**Owner's answer, 2026-12-25: (c), `#167969`**, the logo's hue with a lightness of 28%. Light terminals are often not white, and (a) falls below 4.5:1 on three common light themes:

| Contrast (WCAG formula, computed 2026-12-25) | White | Solarized Light | Catppuccin Latte | Gruvbox Light |
|---|---|---|---|---|
| `#167969` | 5.29 | 4.90 | 4.67 | 4.66 |
| `#198574` | 4.52 | 4.19 | 3.99 | 3.98 |
| `#26CEB4` | 1.99 | 1.84 | 1.76 | 1.75 |

`#26CEB4` has 10.57:1 on black.

## Risks / Trade-offs

- [The fact shape changes inside `aphelion.session.v0`] → the daemon, the hub and the TUI ship together (ADR 0002), the golden feed fixtures are regenerated in this PR, and `docs/daemon.md` says it. Anyone who scripted against the pre-alpha feed must read `text` instead of the string.
- [Fact wording is English prose that tests compare] → the spec pins only the texts in its scenarios; `status_test.go` and the golden fixtures pin the rest and change only on purpose (daemon requirement "Golden feed fixtures for the Claude Code adapter").
- [A screen left open over midnight shows yesterday's times without a date until the next redraw] → accepted; any change in the hub's list, any key and any resize redraws it. A timer for this would bring back the number #9 designed away.
- [A light terminal that does not report its background is drawn as dark] → accepted. Its teal is then `#26CEB4`, with 1.99:1 on white, and `▸` is drawn in the same weak teal, so what is left of the selection is the shape of the mark. Waiting statuses are amber there; `!` and bold still mark them.
- [The terminal's theme may make yellow hard to read on a light background] → only `!` and the waiting count are amber there. The row is bold and its status keeps the normal text colour, so the words stay readable.
- [Faint looks different in every terminal, and some ignore it] → a terminal that ignores it shows normal text, which is fine (owner, 2026-12-25). The owner's session looks at the screen in real terminals before the pull request is merged (tasks.md, "Before the merge").
- [In a column as narrow as drawing C the key hint in the header is cut] → it follows the rule for every line that does not fit; `?` still opens the key help. Which keys the window of ADR 0022 shows, and where, is for that window's ticket.
- [Golden files with colour hold escape sequences that are hard to read in review] → the layout goldens are drawn without colour, and separate goldens per colour case (dark, light, `NO_COLOR`) cover the colours.

## Migration Plan

One PR. The daemon's facts and the TUI change together, because the TUI decodes the new fact objects. Nothing on disk changes: the hook log keeps its format, and the hub holds state only in memory (ADR 0018). Rollback is a revert of the PR.
