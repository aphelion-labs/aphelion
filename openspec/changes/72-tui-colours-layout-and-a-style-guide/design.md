# Design

## Context

See proposal.md for why. The list of #9 lives in `internal/tui/view.go`: two lines per session, the name and status columns as wide as the longest on screen, and the facts of the selected session in a block at the bottom. It draws bold, faint and reverse video, and no colour. `screen()` cuts the lines at the terminal's height (`view.go:115`), which is how the end of the facts disappears without a sign.

The facts come from `internal/adapter/claudecode/status.go` (`statusOf`, `exitedStatus`, `registryFact`) and from `internal/feed/differ.go` (`factNotListed`). Each is a string that names its source and ends in a UTC time written by `factTime`, or `unknown time`. The feed type is `[]string` in `internal/session` and `internal/feed`. The hub stores and sends feed events unchanged (ADR 0017), and the TUI is the only program that reads `status_facts` today.

lipgloss v2 (pinned at v2.1.1) already does the two things the colours need. Bubble Tea sends `tea.BackgroundColorMsg` with `IsDark()` when the terminal reports its background, and `lipgloss.HasDarkBackground` returns dark when the terminal does not answer (`query.go`). The colour profile honours `NO_COLOR` and then writes no colour.

## Goals / Non-Goals

**Goals:**

- The owner's layout C and colour rules, readable on dark and light terminals and with `NO_COLOR`.
- Facts the user can read, with local times, without the TUI parsing a string.
- Nothing cut without a sign.
- No number that someone had to choose. Where the layout needs a width, it comes from the content or from the owner (Open decisions 1 and 2).
- One style guide, draft ADR 0020, that #60, #61 and #62 can follow.

**Non-Goals:**

- Custom themes, animations and decorative borders (issue #72).
- Changing the screens without a list (no daemon, daemon stopped, hub off, no sessions, key help) beyond the header and its colours.
- A heading such as "It wants to run" built from the tool name (see "Facts", below).
- New keys. The keys of #9 stay as they are.

## The screen

The sessions are made up and shaped like the golden fixtures. The local date is 2026-12-25. Colour cannot be drawn here; the table after the drawings says what is coloured. Every drawing uses the recommended answer to Open decisions 1 and 2, except drawing D, which shows the other answer to Open decision 2.

### A. 80x24, the first session selected

The list side is as wide as its rows need, but no wider than half the screen (OD 1, recommended), so the longest name is cut in its own row. The details side takes the rest. Labels are grey.

```
 aphelion  6 sessions · 2 waiting                                ? keys · q quit
────────────────────────────────────────┬───────────────────────────────────────
▸! 9-tui-list              permission   │ 9-tui-list
 ! review-53               question     │ waiting: permission
   hub-docs                working      │
   squash-fix              ? compacting │ Why
   Nightly dependency au…  idle 60s+    │   14:02  A PermissionRequest hook
   old-port-test           exited       │          asked to use Bash
                                        │   14:02  Registry says waiting for
                                        │          permission prompt
                                        │
                                        │ Latest action
                                        │   14:02  Bash go test ./internal/tui/…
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
                                        │
```

### B. 120x36, an idle session from yesterday selected

At 120 columns the list side needs less than half, so no name is cut. Times from another day carry the date.

```
 aphelion  6 sessions · 2 waiting                                                                        ? keys · q quit
──────────────────────────────────────────┬─────────────────────────────────────────────────────────────────────────────
 ! 9-tui-list                permission   │ Nightly dependency audit
 ! review-53                 question     │ idle 60s+
   hub-docs                  working      │
   squash-fix                ? compacting │ Why
▸  Nightly dependency audit  idle 60s+    │   24 Dec 09:12  Registry says idle
   old-port-test             exited       │   24 Dec 09:13  A Notification hook reported idle_prompt
                                          │
                                          │ Latest action
                                          │   24 Dec 09:11  Bash go list -m -u -json all | jq -r 'select(.Update != nul…
                                          │
                                          │ Folder
                                          │   ~/work/aphelion
                                          │
                                          │ Branch
                                          │   main
```

Rows 17 to 36 hold only the vertical line.

### C. A narrow window, 50x16, two sides kept (OD 2, recommended)

Both sides keep half of the width. Names give way first, the statuses stay whole, and a fact wraps inside its side, splitting a word only when the word is wider than the side. The details are taller than the 14 rows below the header, so their last line is `…`.

```
 aphelion  6 sessions · 2 waiting  ? keys · q quit
─────────────────────────┬────────────────────────
▸! 9-tui-…  permission   │ 9-tui-list
 ! review…  question     │ waiting: permission
   hub-do…  working      │
   squash…  ? compacting │ Why
   Nightl…  idle 60s+    │   14:02  A
   old-po…  exited       │          PermissionRequ
                         │          est hook asked
                         │          to use Bash
                         │   14:02  Registry says
                         │          waiting for
                         │          permission
                         │          prompt
                         │
                         │ …
```

### D. The same window, details below the list (OD 2, option b)

```
 aphelion  6 sessions · 2 waiting  ? keys · q quit
──────────────────────────────────────────────────
▸! 9-tui-list                permission
 ! review-53                 question
   hub-docs                  working
   squash-fix                ? compacting
   Nightly dependency audit  idle 60s+
   old-port-test             exited
──────────────────────────────────────────────────
9-tui-list
waiting: permission

Why
  14:02  A PermissionRequest hook asked to use
         Bash
…
```

### Colours

| What | Colour | Without colour, it is still shown by |
|---|---|---|
| `aphelion` in the header | teal | its place |
| the selected session's `▸` and name; the name at the top of the details | teal | `▸` |
| `!`, the waiting count, the status of a waiting session | amber | `!`, the word `waiting` in the count, and bold (requirement "Sessions waiting for the user stand out without colour") |
| idle, `idle 60s+` and exited rows | grey | their status word |
| folder and branch, the labels `Why`, `Latest action`, `Folder` and `Branch`, the lines, the key hint | grey | their place and labels |
| `no daemon`, `daemon stopped`, `hub off` in the header | red | the words |
| everything else, including a custom status such as `? compacting` | the terminal's normal colour | the `? ` mark |

A selected row keeps its status colour, so amber still means waiting when the row is selected. Teal is `#26CEB4` on a dark background and the darker teal of OD 3 on a light one. Amber, grey and red are the terminal's own yellow, bright black and red, so they follow the user's theme. Reverse video on the selected row and faint on custom statuses, both from #9, go: teal and `▸` mark the selection, and the owner's rules give a custom status the normal colour.

### The header and the screens without a list

The header follows the owner's drawing: ` aphelion  6 sessions · 2 waiting` instead of #9's `aphelion · 6 sessions · 2 waiting`, and the same form on every screen, for example ` aphelion  no daemon`. A horizontal line follows it on every screen. The bodies of drawings D to H of #9 stay as they are.

## Facts

### What the daemon sends

Each entry of `status_facts` becomes `{"text": "...", "at": "..."}` (draft ADR 0021). `text` is a plain sentence that names its source and holds no time. `at` is the time the source recorded, in UTC, and is left out when there is none, instead of today's `unknown time`. The TUI writes `at` in local time before the text and never reads the text.

| Today | `text` | `at` |
|---|---|---|
| `transcript: AskUserQuestion at T has no tool_result` | `The transcript has a question with no answer yet` | T |
| `hook: PreToolUse for AskUserQuestion at T` (or `PermissionRequest`) | `A PreToolUse hook reported a question` (or `PermissionRequest`) | T |
| `hook: PermissionRequest for Bash at T` | `A PermissionRequest hook asked to use Bash` | T |
| `hook: Notification permission_prompt at T` | `A Notification hook reported permission_prompt` | T |
| `registry: status "busy" since T` | `Registry says busy` | T |
| `registry: status "waiting", waitingFor "permission prompt" since T` | `Registry says waiting for permission prompt` | T |
| `registry: status "S", waitingFor "W" since T`, S not `waiting` | `Registry says S, waiting for W` | T |
| `hook: Notification idle_prompt at T` | `A Notification hook reported idle_prompt` | T |
| `registry: no status field` | `Registry has no status` | none |
| `registry: entry for pid N has no live process` | `Registry entry for process N has no live process` | none |
| `registry: entry for pid N removed` | `Registry entry for process N was removed` | none |
| `registry: no entry names this session` | `No registry entry names this session` | none |
| `transcript: last written T` | `The transcript was last written` | T |
| `transcript: none found` | `No transcript was found` | none |
| `source: no longer listed` (`internal/feed`) | `Its source no longer lists it` | none |

The owner's example, "Busy since 15:17", reads `15:17  Registry says busy` on screen: the time comes first so every fact lines up, and the source stays named, as the daemon requirement "Every status carries its facts" asks. Exact wording is for the owner to change in review; the spec pins only `Registry says busy` and `Registry has no status`.

### "Since 14:02" and "It wants to run"

The owner asked which change to the feed or its facts these need.

- **Since.** Each fact's `at` is the time it was observed, and the registry's fact is the time its status last changed, so `14:02  Registry says waiting for permission prompt` is "since 14:02". This needs the change above and no other field. A separate "since" field would make the daemon choose which fact the status started with, which the facts already show.
- **It wants to run.** The command waiting for permission is already in the feed as `activity.target`, with the tool in `activity.action` (daemon requirement "Activity reports the latest action"), so the details side shows it under `Latest action`, with no daemon change. A heading such as "It wants to run" is not added. The TUI would have to turn a Claude Code tool name such as `Bash` into a verb, which an agent-neutral client must not do (ADR 0009); and the daemon cannot say that the latest action is the one the permission is for, because the hook log stores no tool input (daemon requirement "Hook log stores no tool input and no prompt text") and a link between the two would be inferred (ADR 0008).

## Decisions

### D1. Layout C, from the owner

The owner chose layout C on 2026-12-25 and drew it in the issue. It replaces decisions 3 and 7 of #9 where they differ: one line per session, the details on the right. The order of the sessions stays by need, waiting first. Recorded in the tui delta: requirements "The list and the selected session sit side by side" and "Each session takes one line", and the REMOVED "Each session takes two lines".

### D2. The style guide is draft ADR 0020

The owner asked for the style guide as one ADR. It holds the layout, the colour roles, the marks, the text rules (cut with `…`, facts wrap, the sign when the details are cut, local times) and what later screens follow. The colour rules are the owner's; the choices this proposal adds are these, each with the options in the ADR:

- Amber, grey and red are the terminal's 16-colour yellow, bright black and red. These are the only theme colours with those names; bright black is the grey of the 16-colour palette.
- Until the terminal reports its background, it counts as dark, which is lipgloss's own default.
- Times read `15:04` today and `2 Jan 15:04` on another day. Sessions can stay idle for days, and a bare `09:12` from yesterday would read as today. The day is read when the screen is drawn; there is still no timer (#9, "No timers").

### D3. Facts become objects with a time (draft ADR 0021)

The TUI must show local times and must not parse the facts. The options, with their pros and cons, are in ADR 0021. In short: (a) objects `{text, at}` in `aphelion.session.v0` (recommended); (b) the daemon writes local times into the strings; (c) a new top-level field `status_since`; (d) the same as (a) under a new schema name `aphelion.session.v1`. (b) is the smallest change but puts one machine's time zone into a feed that the hub will one day carry between machines (#55), and it drops the date. (c) needs a field outside ADR 0009's list and still leaves the times in the strings. (d) is the clean way for a published feed, but the daemon, the hub and the TUI ship in one binary (ADR 0002) and nothing else reads the feed yet, and the owner deferred versioning after `v0` (issue #1).

## Open decisions

These are for the owner (ADR 0001). Each spec scenario above holds for every option, so the spec only gains the chosen value, not new behaviour, once they are answered.

### OD 1. How the width is shared between the two sides

| Option | What it does | A number to choose |
|---|---|---|
| (a) | The list side is as wide as its rows need (marks, the longest name, the widest status), but at most half the screen; past half, names give way. The details side takes the rest | half |
| (b) | Always half and half | half |
| (c) | The list side as wide as its rows need, with no limit | none |
| (d) | A fixed width or another fraction for the list side | the width or fraction |

Recommendation: (a). On wide terminals the details get all the room the list does not need (drawing B), and a long name can never take more than half the screen (drawing A). Half is the even split, so it favours neither side. (c) lets one long name squeeze the details of every session, which is the fault #72 reports for the activity. (b) wastes room on wide screens.

### OD 2. What the screen does when it is too narrow for two sides

| Option | What it does | A number to choose |
|---|---|---|
| (a) | Keep the two sides at every width and shorten as needed; the marks and statuses stay whole longest (drawing C) | none |
| (b) | Put the details below the list when half the width cannot show every row's marks and whole status (drawing D) | none, but a rule that depends on the statuses on screen |
| (c) | Show only the list, with no details, under the same rule as (b) | none, as (b) |
| (d) | Put the details below the list below a fixed width | the width |

Recommendation: (a). It is the least: one layout to draw and test, no switch point, and it matches #9's owner decision 4 (no smallest size, everything shortened). The marks and statuses, which the screen is for, stay whole longest. (b) reads better in a very narrow window, but the layout would jump when a session's status gets longer, for example on `waiting: input needed`. (c) hides the facts. (d) needs a width nobody has given.

### OD 3. The darker teal for light backgrounds

The issue says "a darker teal on light ones" without a value.

| Option | Value | Where it comes from |
|---|---|---|
| (a) | `#198574` | The logo's hue and saturation (HSL) with the lightness lowered to the first step that reaches a contrast of 4.5:1 on white, the WCAG 2 AA level for normal text. Computed on 2026-12-25: 4.52:1 on white |
| (b) | The terminal's own cyan on light backgrounds | the user's theme; it may not be teal |
| (c) | Another value from the owner, for example from the brand files | the owner |

Recommendation: (a), unless the brand has a dark teal already (c). (a) is derived rather than picked, and WCAG gives the threshold. For comparison, `#26CEB4` has 1.99:1 on white and 10.57:1 on black.

## Risks / Trade-offs

- [The fact shape changes inside `aphelion.session.v0`] → the daemon, the hub and the TUI ship together (ADR 0002), the golden feed fixtures are regenerated in this PR, and `docs/daemon.md` says it. Anyone who scripted against the pre-alpha feed must read `text` instead of the string.
- [Fact wording is English prose that tests compare] → only two texts are pinned in the spec; the golden fixtures pin the rest and change only on purpose (daemon requirement "Golden feed fixtures for the Claude Code adapter").
- [A screen left open over midnight shows yesterday's times without a date until the next redraw] → accepted; any change in the hub's list, any key and any resize redraws it. A timer for this would bring back the number #9 designed away.
- [A terminal that does not report its background gets the dark teal on a light background] → the selection keeps its `▸` mark, so colour is never the only signal; the fault is lower contrast, not lost meaning.
- [The terminal's theme may make yellow hard to read on a light background] → accepted, since the owner chose the theme colours so they follow the user's theme; `!` and bold carry the meaning without colour.
- [Golden files with colour hold escape sequences that are hard to read in review] → the layout goldens are drawn without colour, and separate goldens per colour case (dark, light, `NO_COLOR`) cover the colours.

## Migration Plan

One PR. The daemon's facts and the TUI change together, because the TUI decodes the new fact objects. Nothing on disk changes: the hook log keeps its format, and the hub holds state only in memory (ADR 0018). Rollback is a revert of the PR.
