Issue: #80

## Why

Most of the code is written by agents, so reviewing what they changed is what people do most (issue #80). Today the window shows a session's code in its Neovim, but not what the session changed: the user has to leave aphelion and ask git. The owner decided on 2026-12-28 how the changes are found and shown (comment on #80), and that the key line now shows as many keys as fit, which is built with the first key added to the list, `d` (comment on #80 and #138, key review #112).

## What Changes

- `d` on a session in the list reads what changed in its folder and shows it on one page, in a Neovim tab of its own in that session's Neovim: committed, not committed and new files. Open files, splits and unsaved edits stay as they are. Unsaved edits are not on the page, and the page says so.
- The page is called `aphelion://changes` and draws added lines, removed lines, the places in a file and the files' headings apart, in the colours of the user's own colour scheme (owner, 2026-12-28).
- The page's first line says what it compares with: on a branch, the last commit shared with the default branch of `origin`; on the default branch itself, everything that is not pushed yet; without a remote `origin`, everything that is not committed.
- On the page `]c` and `[c` go to the next and previous change, as in Neovim's diff mode, `enter` opens the file at that line, ready to edit, and `q` closes the page. `d` again reads the changes again; no clock does.
- A folder without git, a machine without git, a session that changed nothing, a folder that is gone and a session of another machine each get a short message in the list, and no page.
- When several sessions work in one folder, the page shows the folder's changes and says so, rather than calling them the session's.
- git is needed only for `d` (ADR 0033): the window starts and works without it.
- A downloaded folder is not trusted (ADR 0029), so `d` starts no program but git. Each git setting that can start one (`core.fsmonitor`, an external diff, text conversion, filters, hooks, a transport for a missing object, a pager), the folder's or the user's, is switched off for `d`, each in its own way, and tested. Files that Git LFS or git-crypt converts show as they are on the disk. File names and contents reach Neovim as text, never as a command.
- git may be slow or never end in a large folder: the list and Neovim stay usable, `d` again or quitting ends it, and no time limit is made up (ADR 0001). A page that comes back when the user has gone on takes no focus and no key: the list says that it is there, and `d` shows it.
- The key line shows as many keys as fit, in one fixed order. When the window is too narrow, whole items leave, the least important first, and no word is cut; the `alt` keys that do something there and `?` always stay (owner, 2026-12-28; draft ADR 0058 of #138). This replaces "one short text for every width" (draft ADR 0054). The code's line gets its shorter words, `ctrl-h ctrl-l splits, list`. Without a session in the list the line leaves out `enter` and `d`.
- With `d` in it the key help is one row too long for 80x24 with all its empty rows. Short of rows it now gives them up one by one, the one at the top first, so its groups stay apart (owner, 2026-12-28).

## Capabilities

### New Capabilities

- `changes`: `d` and the page of changes: what it compares with, its look, its keys, its messages, how git is kept from starting programs, and how text reaches Neovim (twenty-three requirements). It is a capability of its own, as `agents` is (#110), because in `tui` they would take the spec over 1,500 lines (ADR 0012; owner, 2026-12-28).

### Modified Capabilities

- `tui`: "Keys" and "The key help lists every active key" gain `d`; "One line shows aphelion's keys" and "The key line names the keys of the pane with the focus" show as many keys as fit; "The key help leaves out empty rows first, then the states, then the rule" says which empty row goes first.

## Impact

- Code: `internal/tui` (the key `d`, reading the changes without blocking the list, the messages), `internal/window` (`keys.go`: `d` and the order in which items leave the key line; the key line by width; the Lua given to Neovim: the page's tab, its keys and `enter`), a new package that runs git for `d` with its settings overridden, and `cmd/aphelion` (the tests with real tmux, Neovim and git).
- Specs: a new capability `changes` with twenty-three requirements, and five changed requirements in `tui`. Each spec stays under 1,500 lines (ADR 0012).
- Decisions: draft ADR 0060 records what `d` compares with, how git runs in a folder that is not trusted, how the page reaches Neovim, and that nothing waits on a clock. The key line follows the owner's decision of 2026-12-28, which draft ADR 0058 (#138) records; it amends draft ADR 0054. Accepted ADR 0022 says "The keys that are special to aphelion are always visible on screen"; the owner's decision keeps the `alt` keys and `?` always, and lets the list's own keys leave in a narrow window. ADR 0022 is read as meaning the `alt` keys plus `?`, and is not amended (design.md, OD 1; draft ADR 0060).
- Docs: `docs/tui.md` (the page, what it compares with, that `d` needs git), `README.md` (what works), and the keyboard map (`docs/keyboard-map/index.html`): `make keymap` for `d` and the key lines, and its hand-written rows of `]c`, `[c`, `enter` and the new `q` of the page (CLAUDE.md, rule 13).
- Dependencies: no new Go module. `d` uses the `git` on `PATH`; its oldest version comes from the features it uses, and with an older git only `d` is unavailable (OD 9).
- Builds after #137 (draft ADR 0059) and #138 (draft ADR 0058), which change the same files (owner, 2026-12-28). Both are merged; the changed requirements here are #138's versions with this change's additions.
