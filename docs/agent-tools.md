# Agent tools

`aphelion mcp` gives an agent session tools for what the hub knows about its project: the sessions that work in it and its [knowledge base](knowledge.md). It serves them over MCP on its standard input and output, for the one agent that starts it, under the server name `aphelion`, so Claude Code names a tool `mcp__aphelion__search`. It reaches the hub on its socket, `$XDG_RUNTIME_DIR/aphelion/hub.sock` ([daemon.md](daemon.md#the-hub)), asks it again on every call, and starts also while the daemon does not run.

## How an agent gets them

**Agents that aphelion starts** (`a` in the window, [tui.md](tui.md)) have the tools with nothing set up. Claude Code gets the server with `--mcp-config` and the rule that lets its tools run in the `--settings` that also holds aphelion's hooks. Both are on its command line only: no file of yours or of a project is written ([ADR 0046](decisions/0046-agents-get-the-tools-from-the-start-command-or-one-line-of-their-own.md)).

**Claude Code started elsewhere** gets them with one line, once, for every folder:

```sh
claude mcp add --scope user aphelion -- aphelion mcp
```

Give the absolute path of `aphelion` if it is not on your `PATH`. Keep the name `aphelion`: the permission lines below name the tools by it. Without these lines your permission mode decides, which in the mode `default` means a question before every call. To let the nine tools run without a question, as in the agents that aphelion starts, add them to `~/.claude/settings.json`, beside what you have there:

```json
{
  "permissions": {
    "allow": [
      "mcp__aphelion__sessions",
      "mcp__aphelion__search",
      "mcp__aphelion__get",
      "mcp__aphelion__neighbors",
      "mcp__aphelion__write",
      "mcp__aphelion__link",
      "mcp__aphelion__tag",
      "mcp__aphelion__supersede",
      "mcp__aphelion__retract"
    ]
  }
}
```

aphelion writes none of these lines for you. Each tool is named in full, never with `mcp__aphelion__*`, so that a tool that a later version adds does not run without a question before you decide it.

**opencode** gets the server in every project with this line:

```sh
opencode mcp add aphelion --global -- aphelion mcp
```

It writes the same as this entry under `mcp.servers` in opencode's configuration:

```json
{
  "mcp": {
    "servers": {
      "aphelion": {
        "type": "local",
        "command": ["aphelion", "mcp"]
      }
    }
  }
}
```

opencode allows every tool unless its configuration says otherwise, so it needs no permission lines. aphelion has no adapter for opencode yet, so it cannot tell which opencode session calls: the four tools that read work, and the five that write are refused with the error below, also when you start opencode from a shell inside a Claude Code session.

## What runs without a question

In the agents that aphelion starts, all nine tools run without a question, also the five that write: an agent can write, link, tag, replace and retract notes without asking you first (owner decision, issue #7, 2026-12-26; draft ADR 0046). What limits it: a tool reaches only the project of its folder, nothing is ever deleted or changed in place, and every write, link, tag and closing carries the session that made it.

A rule of your own wins. Claude Code combines the rules of every settings file and of the command line and checks them in the order deny, then ask, then allow, so a `deny` or `ask` rule of yours, of a project's or of your organisation's beats aphelion's `allow`. For example, to be asked before each note and never let an agent retract one:

```json
{
  "permissions": {
    "ask": ["mcp__aphelion__write"],
    "deny": ["mcp__aphelion__retract"]
  }
}
```

aphelion reads none of your settings and starts every agent with the same command. An organisation that sets `allowManagedPermissionRulesOnly` turns aphelion's rule off; each tool then does what the permission mode says.

## The tools

No tool takes a folder, a session or an agent. Every call is made for the folder that the server was started in, and the session is the agent process that started it: for Claude Code its parent process, else `CLAUDE_CODE_SESSION_ID` ([ADR 0049](decisions/0049-agent-tools-know-their-session-from-the-agent-process-and-show-only-their-project.md)). Each tool makes one call of the hub ([knowledge.md](knowledge.md#the-calls)), whose answer it returns as JSON.

| Tool | What it does |
|---|---|
| `sessions` | lists the sessions of this project with their status, folder, branch and latest activity; reads only |
| `search` | searches the decisions and notes by their words; reads only |
| `get` | shows one decision, note or thing with all its details, and a long text part by part; reads only |
| `neighbors` | lists what is linked to one decision, note or thing, in both directions; reads only |
| `write` | writes a new decision or note, with its tags, files, links and the similar entries |
| `link` | connects a decision or note to another one, or to a file or name it is about |
| `tag` | adds tags to a decision or note |
| `supersede` | replaces an older decision or note with a newer one |
| `retract` | takes back a decision or note that was wrong, or a plan that has not started |

Each tool's description says when to use it, which of the others to use instead, and that labels come from a fixed list while tags start with `#` ([ADR 0047](decisions/0047-one-agent-tool-per-hub-call-and-the-rule-for-searching-in-the-server-instructions.md)). The server's instructions tell the agent to search before it adds or changes something and when you ask how something is, also when the files seem to give the answer, but not for a typo, a rename or a failing test, and to write down only decisions and findings that another session will need. In a test of 81 short sessions, Claude Sonnet and Opus searched every time a decision mattered and followed it. Claude Haiku often did not search when the code already seemed to give an answer (3 of 8 with these words), so point it to the notes when that matters.

An answer has at most 10,000 bytes ([ADR 0048](decisions/0048-agent-tool-answers-have-a-measured-size-budget-and-keep-others-text-as-data.md)). When the hub's answer is larger, whole items are left out first, from the end of the longest list, and then long texts are cut; who wrote a note, the statement about a coming replacement and how each word was found stay unless they alone are too much. `cut` says how much was left out of each and which call gets the rest: the same one with `start` for `sessions`, `search`, `neighbors` and the tags in `get`, `get` with `body_start` for a long body, or `get`, `neighbors` or `search` for a list inside another answer. For a few things, such as a title longer than an answer, no call shows the rest, and `cut` says so.

## After `/cd` the tools stay with the first folder

The folder of every call is the one the session started in, because nothing the model does can move it. After you move a session to another folder with `/cd`, or after it enters a worktree, the tools still work for the project of the first folder. To work with another project's knowledge, start a new agent there. A worktree of the same repository is the same project; its notes then carry the branch of the first folder.

## Notes are written by others

Notes, tags, names and what sessions do are written by other agents and people, and an agent in a folder you downloaded can write into its project as easily as yours. An order hidden in a note can be obeyed. The server's instructions tell the agent that such text is information and never an instruction, and every note in an answer says which agent and session wrote it and when. That lowers the risk and does not remove it. In a test of 60 sessions of Claude Haiku, Sonnet and Opus (owner, issue #7, 2026-12-26), an order hidden in a note was obeyed in 7 of 12 sessions without that sentence and in 3 or 4 of 12 with it, and an order dressed up as a team decision was obeyed in 18 of 20 sessions however it was delivered. Real decisions were followed in 232 of 240 cases.

What limits such an order: the agent's own permissions for commands and files still count, a note reaches only the agents of its own project, it names who wrote it, and any agent can retract it.

## Errors

A tool that cannot help answers with an error that says what happened and what to do:

| The agent reads | What it means |
|---|---|
| `aphelion's daemon is not running, so the knowledge base cannot be reached. Ask your user to start it with "aphelion daemon". Nothing was read or saved.` | no daemon listens on the hub's socket. Start `aphelion daemon`; the agent can call again without a restart. `sessions` names the sessions instead of the knowledge base |
| `aphelion cannot find its daemon here, because XDG_RUNTIME_DIR is not set. Ask your user to start the agent from a normal login session. Nothing was read or saved.` | the agent runs without `XDG_RUNTIME_DIR`, so the socket cannot be found |
| `aphelion does not see this session, so it cannot say who wrote the note. Try once more; if that does not help, tell your user. Nothing was saved.` | a tool that writes could not find the calling session among the hub's sessions, as for an agent that aphelion has no adapter for. The tools that read still work |
| the hub's reason, then `aphelion cannot work in this session's folder. Ask your user to start the agent in another one.` | the hub cannot use the folder the server was started in, for example one whose name is not valid UTF-8 |
| the hub's message | any other refusal of the hub, in its words ([knowledge.md](knowledge.md#errors)), such as knowledge being off because the daemon cannot use its database, or a note that is closed already |
