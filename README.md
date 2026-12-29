<p align="center">
<img src="aphelion-wordmark.svg" alt="aphelion" width="420">
</p>

aphelion is a general-purpose IDE and collaboration tool for people who work with coding agents, alone or in a team. It works in any folder with nothing set up. It shows what every agent session on a project is doing, across people and machines, and lets you ask a session a question without interrupting it. Agents share a knowledge graph of decisions and facts that they read and write as they work. It all lives in one terminal window that shows your agents, your code in your own Neovim, and, for projects on GitHub, a read-only view of their issues and pull requests. aphelion is agent-neutral: Claude Code is supported first and opencode next.

**Status: pre-alpha.** `aphelion daemon` writes the state of this machine's Claude Code sessions to stdout as NDJSON, and its hub serves that state to local programs over a private Unix socket ([docs/daemon.md](docs/daemon.md)). For sessions in a repository on GitHub, the hub also serves its open issues and pull requests, their check runs and the session that works each one, read from GitHub only while a client asks. aphelion never writes to GitHub, and works without git, GitHub or a `gh` login. `aphelion tui` opens one window with a live list of this machine's sessions, with why each has its status, and beside it the code of the session you open, in your own Neovim ([docs/tui.md](docs/tui.md)). Each session you open keeps its Neovim, with its unsaved edits, until you quit. `ctrl-v` opens another session beside it, each with its agent below its code, as many as their Neovims have room for; `alt-x` hides the code or the agent you are in, still running, and `alt-z` brings back what `alt-x` hid or `alt-n` replaced. `d` shows what a session changed in its folder, committed or not, since its branch left `origin`'s default branch, on a page in its Neovim, where `enter` opens a file at the changed line; it runs git with the folder's own programs switched off, and only `d` needs git, 2.26.0 or newer. In the window, `a` starts a Claude Code agent in any folder you choose, below that folder's code, where you answer it; its questions and permission prompts show as waiting with no hooks to paste and no settings file changed, `alt-n` goes to the next agent that waits, and agents keep running when the terminal closes. `aphelion tui` needs tmux 3.2a or newer, Neovim 0.7.0 or newer and a [Nerd Font](https://www.nerdfonts.com/) in the terminal; without the font, boxes stand in place of the window's icons, and the words stay. `aphelion daemon` needs none of them. `aphelion project join` puts repositories that belong together, such as a frontend and its backend, into one project, which the hub keeps in its database ([docs/projects.md](docs/projects.md)). The hub also keeps each project's knowledge base: agents write decisions and notes, link them to each other and to files, close what no longer holds without deleting it, and search them by their words with typos and partial names, through the hub's calls ([docs/knowledge.md](docs/knowledge.md)). `aphelion mcp` gives agents tools for these calls and for the sessions of their project: agents started in the window have them and use them without a question unless your own rules say otherwise, Claude Code started elsewhere gets them with one line, and opencode with one line too, where so far only the tools that read work ([docs/agent-tools.md](docs/agent-tools.md)).

## How the project is run

- Specs: `openspec/`, one living spec per capability, changed only through change folders ([openspec/README.md](openspec/README.md)).
- Tickets: GitHub issues on this repository.
- Decisions: architecture decision records in [docs/decisions/](docs/decisions/README.md).
- Product overview: [docs/product/overview.md](docs/product/overview.md).
- Pull request reviews: the reviewer bot in [aphelion-pr-bot](https://github.com/aphelion-labs/aphelion-pr-bot).
- Skills for agents: the [aphelion-skills](https://github.com/aphelion-labs/aphelion-skills) plugin marketplace.

## Developer setup

You need Go 1.27 (go.mod pins toolchain go1.27.2), make, git, Node 20.19 or later for OpenSpec, and jq for the Claude Code hooks. The tests of the window need tmux 3.2a or later and Neovim 0.7.0 or later, and skip without them. The test of the window's icons reads the "Mono" and the normal variant of an installed Nerd Font, and skips without one. shellcheck is optional locally.

```sh
git clone https://github.com/aphelion-labs/aphelion.git
cd aphelion
scripts/setup-hooks.sh   # use the git hooks in .githooks/
make                     # builds bin/aphelion
make check               # everything CI runs; run it before pushing
```

Claude Code users also install the project plugin once: `claude plugin install aphelion-sdlc@aphelion-skills --scope project`.

## License

Apache-2.0, see [LICENSE](LICENSE).
