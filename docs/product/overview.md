# aphelion product overview

This page explains aphelion to someone new to the project. Every statement here comes from an architecture decision record in [docs/decisions/](../decisions/README.md); the ADR numbers in brackets say which one. aphelion is pre-alpha, so this describes what is being built, not what exists; [README.md](../../README.md) says what works today.

## Purpose

aphelion is a general-purpose IDE and collaboration tool for people who work with coding agents. It works in any folder with nothing set up: no tickets, git host, specs or branch names are needed, and a project that has them gets more [0033].

When several people each run several coding agents on one project, nobody sees the whole team. Which session is working on what? Which one is stuck waiting for a human? Which branches are changing the same files? What did another session decide yesterday? Claude Code's own cross-session messaging reaches only your own sessions, and reaches other machines only through Remote Control on the same account [0009]. Its memory stays on one machine [0006]. aphelion fills that gap: a shared workspace where people and agents see the team's state and share what they learn.

## Who it is for

Anyone who runs several coding agents, alone or in a team whose members sit at separate computers, each with their own agent plan. A project can span several repositories [0033], such as a frontend and its backend: you run `aphelion project join <project>` once in each. Until then a repository, or a folder without git, is a project of its own. Only the hub keeps which repositories form a project, never a file in a repository, so a downloaded repository cannot claim to belong to yours [0029]. Later the same team may include other agents such as opencode, or fully autonomous agents with no human in the loop [0009]. aphelion does not decide how a team plans or approves its work [0033].

## What it does

**Shows every session.** One row per agent session, across people and machines, with its status, folder and current activity. In a git repository the row also shows the branch and an overlap count, and the issue it belongs to where one can be found. A detail pane shows the session's full history [0007]. Status is observed, never inferred: working, waiting: question, waiting: permission, idle, idle 60s+ and exited. Each state carries the facts that produced it, so a "waiting: question" can be trusted enough to act on. The 60 seconds belong to Claude Code, which reports an idle prompt after that long [0008]. The overlap count comes from the hub, which lists the files touched by more than one pushed branch [0005].

**Asks a session a question without interrupting it.** From the detail pane you can put a question to another session. The answer comes from a fork of that session, so the session itself keeps working [0007].

**Shares knowledge.** Agents write decisions and notes into a knowledge graph as they work, linked to each other and to the files and anything else they concern, such as a service, a person or an issue. Knowledge belongs to a project, and only that project's repositories share it; a repository that joins a project brings its notes along [0029]. Every entry records who wrote it, from where, and when it held. Nothing is deleted: a newer fact supersedes an older one, any agent may close a note on the record, and contradictions stay visible [0006, 0034]. A file is named by its path in its repository, so agents in two clones or worktrees meet on one thing; any other name is kept as it is [0034].

Labels come from a short fixed list, and aphelion does something with each: a node is a *decision*, a *note* or a *thing*, and a link *replaces*, *contradicts*, is *about*, *depends on* or is *related to*. Anything else is a tag, shown with `#`, that an agent made up [0030]. Search finds a note although the agent does not know how it is worded: each word is looked up whole, by its beginning, with one typing slip, or by its parts, notes with all the words come first, and every answer says how each word was found and what to try next. It works with SQLite alone, with no language model and no network [0030]. Search by meaning is not built: on agents' own searches a small model found nothing more, and it is looked at again when users notice that agents miss notes [0055]. Hooks will bring the relevant entries into a session, for example when an agent opens a file that a past decision covers [0006, 0030].

**Puts issues and pull requests beside the agents.** For a project on GitHub, a read-only panel shows its issues and pull requests next to the sessions working on them. aphelion has no ticket system of its own [0007, 0033].

## How you use it: one window for agents and code

The terminal UI is where you work, not a window you tab to now and then [0007]. The sessions, your code and the agent are side by side, and everything works from the keyboard with vim-style keys that you can change [0022]:

- The board lists agents first, with issues and pull requests alongside where the project has them [0007].
- Code: open a session and its folder opens in your own Neovim, with your own setup. Several sessions can be open side by side, and each keeps its files and unsaved edits while you look at another [0022].
- Agent: the session's agent runs below its code, and you answer it there. One key takes you to the next session that waits for you [0022].
- Launch: you normally start agents from inside aphelion. Sessions you started elsewhere still appear on the board, and you answer them in the terminal they run in [0007, 0022].
- Status line: a segment in every Claude Code session shows the team's state.
- In-session tools: MCP tools let your own agent see the sessions of its project and search and write its knowledge, always for the project of the folder it started in. Agents you start in aphelion have them with nothing set up and use them without a question, unless your own rules say otherwise; an agent started elsewhere gets them with one line [0046, 0047, 0049]. A skill may come later [0046].

The window needs tmux, which arranges it, and Neovim. aphelion runs a tmux server of its own and changes neither your tmux nor your Neovim setup. The daemon and the hub need neither program [0022].

## The parts

- A daemon on each machine observes local agent sessions through one adapter per agent. For Claude Code the adapter reads the session registry, the transcript and aphelion's hooks. It sends events in aphelion's own agent-neutral format, so the hub and the TUI never parse agent internals [0008, 0009]. A daemon is useful on its own machine before any hub exists.
- The hub collects events from every daemon, computes the overlap view and owns the knowledge base, a SQLite database [0005, 0006, 0009]. The same database keeps which repositories form a project [0029].
- The TUI, the MCP tools and the command line are clients of the hub.
- All of it ships as one static Go binary with no runtime to install [0002]. The TUI also uses the tmux and the Neovim on your machine [0022].

## Where it runs

1. Same machine. One developer runs several sessions; the daemon and the hub run side by side.
2. Local network. A team runs one self-hosted hub, and each teammate's daemon connects to it.
3. Different networks. Collaboration across networks is a roadmap item, not a day-one need; the client compared it to Visual Studio Code's remote development. Until it exists, a remote team reaches its self-hosted hub through its own VPN or SSH. Tailscale's free plan is for non-commercial use only, so it is not the default path [0009].

How daemons connect to the hub, and how they authenticate, is still an open decision [0009].

## What it deliberately is not

- Not a terminal multiplexer. aphelion hosts no terminals and manages no panes or scrollback; tmux does that [0007].
- Not an editor of its own. You edit in your own Neovim, and aphelion opens it in the right place [0022].
- Not a ticket system. aphelion can read a project's issues and never writes them [0007, 0033].
- No file locks or claims. aphelion shows which branches touch the same files and leaves the rest to the people and agents working on them [0005].
- No Kafka or other message broker. A broker is an extra service to run for a few messages a minute, against the single-binary goal [0009].
- No language model inside the knowledge base in v1. Agents write the links themselves; extraction is added only if measurement shows it helps [0006].
- Not tied to one agent. Claude Code is supported first and opencode second, through the same agent-neutral events [0009].

## Read next

- [docs/decisions/](../decisions/README.md) for every decision and the alternatives rejected.
- [openspec/README.md](../../openspec/README.md) for how specs and tickets fit together in this project.
- [CLAUDE.md](../../CLAUDE.md) for the rules agents follow in this repository.
