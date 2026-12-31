# Architecture decision records

This folder records aphelion's architecture decisions, one decision per file, in MADR format (`NNNN-kebab-title.md`). Each record gives the context, the options considered and rejected, the outcome and its reasons, the consequences, how we confirm the decision is followed, and the evidence with the date it was checked. Details that are still undecided are written as "Open decision: ..." rather than chosen.

| No. | Title | Status |
|---|---|---|
| [0001](0001-record-decisions-as-adrs-and-forbid-unexplained-constants.md) | Record decisions as ADRs and forbid unexplained constants | accepted |
| [0002](0002-go-with-charm-v2-single-static-binary.md) | Implementation language Go with Charm v2, single static binary | accepted |
| [0003](0003-license-apache-2-0.md) | License Apache-2.0, copyright held by the product owner | accepted |
| [0004](0004-specs-as-openspec-in-repo-tickets-as-github-issues.md) | Specs live in the repository as OpenSpec markdown; tickets are GitHub Issues | accepted |
| [0005](0005-no-locks-refuse-and-rebase-pre-push-and-overlap-visibility.md) | No file locks or claims; refuse-and-rebase pre-push hook plus overlap visibility | accepted |
| [0006](0006-knowledge-base-property-graph-in-sqlite.md) | Knowledge base is a property graph in SQLite with hybrid retrieval and agent-authored links | accepted |
| [0007](0007-tui-hybrid-workplace-with-tmux.md) | TUI is a hybrid workplace with tmux as a v1 dependency | accepted |
| [0008](0008-session-state-observed-never-inferred.md) | Session state is observed, never inferred | accepted |
| [0009](0009-agent-neutral-hub-api.md) | Hub API is agent-neutral; Claude Code adapter first, opencode second | accepted |
| [0010](0010-agent-loop-and-fresh-review-responder.md) | Agent loop: local worktree pickup, one PR per ticket, fresh review responder on GitHub-hosted runners | accepted |
| [0011](0011-pr-reviewer-bot.md) | PR reviewer bot in its own repository on the Anthropic API | accepted |
| [0012](0012-repository-layout-and-shift-left-checks.md) | Repository layout and shift-left checks | accepted |
| [0013](0013-daemon-package-layout-and-adapter-boundary.md) | Daemon package layout: agent-neutral core, one adapter package per agent | accepted |
| [0014](0014-hook-receiver-runs-inside-the-daemon.md) | The hook receiver runs inside the daemon and keeps a hook log on disk | accepted |
| [0015](0015-ask-a-session-over-a2a.md) | Ask a session over the A2A protocol at the hub (amends 0009) | accepted |
| [0016](0016-reviewer-bot-as-merge-gate.md) | Reviewer bot as the merge gate, and its first-version engine (amends 0010 and 0011) | accepted |
| [0017](0017-local-clients-read-the-hub-over-a-unix-socket.md) | Local clients read the hub over a Unix socket, and every message is the full session list | accepted |
| [0018](0018-hub-keeps-session-state-in-memory.md) | The hub keeps session state in memory; SQLite arrives with the first feature that must keep data | accepted |
| [0019](0019-tui-finds-the-hub-by-watching-its-socket-path.md) | The TUI finds the hub by watching its socket path, not by retrying on a timer | accepted |
| [0020](0020-tui-style-guide.md) | TUI style guide: a list beside its details, four colour roles, and marks that work without colour (colours, marks, lines and the order of the details amended by 0051 and 0053) | accepted |
| [0021](0021-status-facts-carry-their-time-as-a-field.md) | Status facts carry their time as a field, inside aphelion.session.v0 | accepted |
| [0022](0022-edit-code-inside-aphelion-in-neovim.md) | People edit code inside aphelion, in their own Neovim, beside their agents (amends 0007; amended by 0033, 0044, 0058 and 0061) | accepted |
| [0023](0023-the-window-runs-its-own-tmux-server-and-drives-neovim-over-its-socket.md) | The window runs its own tmux server in the hub's folder and drives Neovim over its socket | accepted |
| [0024](0024-the-windows-layout-key-line-focus-and-quitting.md) | The window's layout, key line, focus and quitting (focus and key line amended by 0051, 0053, 0054 and 0058; an agent below the code and several sessions by 0037 and 0061) | accepted |
| [0025](0025-oldest-tmux-and-neovim-come-from-the-features-the-window-uses.md) | The oldest tmux and Neovim that aphelion accepts come from the features the window uses | accepted |
| [0026](0026-hook-log-directory-is-checked-before-use.md) | The hook log directory is checked to be private before the daemon uses it | accepted |
| [0027](0027-hook-listener-checks-the-host-header.md) | The hook listener accepts only requests addressed to its own loopback address | accepted |
| [0028](0028-hub-database-file-access-and-migrations.md) | The hub's database: one private SQLite file, changed by numbered migrations; one that cannot be used turns off only what needs it | accepted |
| [0029](0029-projects-of-one-or-more-repositories.md) | Knowledge belongs to a project of one or more repositories, grouped by one command and known only to the hub (amends 0006) | accepted |
| [0030](0030-knowledge-vocabulary-and-keyword-search-defaults.md) | Knowledge base: a short fixed list of labels beside free #tags, and a word search in steps; search by meaning runs on the user's machine (amends 0006; search by meaning amended by 0055, the default count by 0056) | accepted |
| [0031](0031-hub-asks-github-only-while-a-client-looks.md) | The hub asks GitHub only while a client looks, with a client that can only read | accepted |
| [0032](0032-link-sessions-to-pull-requests-by-head-branch-and-to-issues-by-number-or-keyword.md) | Sessions are linked to pull requests by head branch, and to issues by the branch's number or GitHub's closing keywords | accepted |
| [0033](0033-aphelion-is-general-purpose.md) | aphelion is general purpose; how this project is built is not part of the product (amends 0005, 0007, 0015 and 0022) | accepted |
| [0034](0034-names-in-links-and-closing-notes.md) | Links carry their repository, file paths are tidied and other names kept, and any agent may close a note on the record (amends 0006) | accepted |
| [0035](0035-agents-started-in-the-window-send-hooks-over-a-private-socket.md) | Agents started in the window send their hooks through a command over a private socket, not to the TCP port (amends 0014) | accepted |
| [0036](0036-how-the-window-starts-an-agent-and-knows-it.md) | How the window starts an agent, where, with which flags, and how it knows it afterwards | accepted |
| [0037](0037-the-agents-place-keys-and-end.md) | The agent's place below its code, its keys, alt-n, and how an agent ends (amends the keys of 0022; key lines amended by 0053, 0054 and 0058, `alt-n`, `alt-g` and several sessions by 0061) | accepted |
| [0043](0043-one-keyboard-map-kept-by-a-test-and-shown-on-github-pages.md) | One keyboard map, kept in step with the keys by a test and shown on GitHub Pages | accepted |
| [0044](0044-only-alt-keys-belong-to-aphelion-in-an-agent.md) | In an agent only alt keys belong to aphelion: `alt-w` goes to the list, `alt-g` switches between code and agent (amends 0022; amended by 0058) | accepted |
| [0045](0045-a-replacement-that-starts-later-leaves-the-old-decision-in-force.md) | A replacement that starts later leaves the old decision in force until then, and the answer says so at the top | accepted |
| [0046](0046-agents-get-the-tools-from-the-start-command-or-one-line-of-their-own.md) | Agents get aphelion's tools from the command that starts them, or from one line of their user; aphelion changes no setting unasked | accepted |
| [0047](0047-one-agent-tool-per-hub-call-and-the-rule-for-searching-in-the-server-instructions.md) | One agent tool per hub call, named as in the API; when to search and write is said in the server's instructions | accepted |
| [0048](0048-agent-tool-answers-have-a-measured-size-budget-and-keep-others-text-as-data.md) | Agent tool answers stay under a measured size budget, are cut whole and say so, and keep text written by others as data | accepted |
| [0049](0049-agent-tools-know-their-session-from-the-agent-process-and-show-only-their-project.md) | Agent tools know their session, agent and folder from the agent's process, never from the model, and show only their project's sessions | accepted |
| [0050](0050-quiet-text-is-a-grey-of-the-256-colour-palette.md) | Quiet text is a grey of the 256-colour palette, chosen by the terminal's background and sent as that palette colour (the grey amended by 0051) | accepted |
| [0051](0051-the-window-takes-its-colours-from-moonfly-and-github-light.md) | The window takes its colours from established schemes: Moonfly on dark terminals, GitHub Light on light ones (amends 0020 and 0050) | accepted |
| [0052](0052-the-window-needs-a-nerd-font.md) | The window needs a Nerd Font, as it needs tmux and Neovim (amended by 0061: an icon without its word in a narrow title) | accepted |
| [0053](0053-the-windows-look-surfaces-icons-and-one-meaning-per-colour.md) | The window's look: a surface for each part, an icon beside each state, and one meaning for each colour (amends 0020 and 0024; amended by 0061: an icon without its word in a narrow title) | accepted |
| [0054](0054-the-key-line-names-only-keys-that-do-something-there.md) | The key line keeps one short text for every width, tells keys from words, and names only keys that do something there (amends 0024 and 0037; the one text for every width replaced by 0058) | accepted |
| [0055](0055-no-search-by-meaning-until-measured-again.md) | Search by meaning is not built now: on agents' own searches a small model found nothing more (amends 0006 and 0030) | accepted |
| [0056](0056-a-search-answer-without-a-count-is-filled-up-to-10.md) | A search answer without a count is filled with partial matches up to 10 (amends 0030) | accepted |
| [0057](0057-the-panes-keep-drawing-while-the-window-says-something.md) | The panes keep drawing while the window says something: -C from tmux 3.6 on, and a new Neovim draws the window again once it has drawn its first screen | accepted |
| [0058](0058-the-key-review-one-rule-for-aphelions-keys-and-what-changes.md) | The key review: `alt` with a letter is aphelion's everywhere, every other key belongs to its area; the key help by place, `ctrl-l` gives way in Neovim, `alt-g` keeps the full screen, `]w` and `[w` dropped (amends 0022, 0024, 0037, 0044 and 0054; `ctrl-l` amended by 0061) | accepted |
| [0059](0059-the-windows-tmux-passes-extended-keys-on-to-programs-that-ask.md) | The window's tmux passes extended keys on to the programs that ask for them, so that shift-enter reaches an agent | accepted |
| [0060](0060-the-changes-page-compares-with-origins-default-branch-and-runs-git-with-the-folders-programs-off.md) | The changes page compares with where the branch left origin's default branch, runs git with the folder's programs off, and reaches Neovim as data | accepted |
| [0061](0061-several-sessions-side-by-side-each-with-its-agent-and-alt-z-undoes-alt-n-and-alt-x.md) | Several sessions side by side, each with its agent below its code; alt-x hides, alt-z undoes alt-n and alt-x (amends 0022, 0024, 0037, 0052, 0053, 0054 and 0058) | accepted |

## Process

Every design choice that brings a constant or a non-obvious default into aphelion is, before it is built, either traced to a spec requirement, recorded here as an ADR, or asked of the product owner first; until the owner answers, it is written down as "Open decision" and never presented as design (ADR 0001). In Go, golangci-lint's `mnd` linter enforces "no unexplained constants" by failing on unnamed number literals, and each named constant cites the spec requirement, ADR or open decision it comes from. Every subagent brief forbids unexplained constants and requires the subagent to list the decisions it made in its report. New ADRs are written with status `proposed`; the product owner changes the status to `accepted`, and a decision that changes gets a new ADR that supersedes the old one.

Note: the product is named aphelion; the GitHub organisation is aphelion-labs. These records use those names throughout.
