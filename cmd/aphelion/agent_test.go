package main

// Tests of starting an agent in the window (issue #10), each on tmux servers
// of its own, with a real Neovim and a stand-in for the agent.

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/adapter/claudecode"
	"github.com/aphelion-labs/aphelion/internal/feed"
)

// agentRuns checks what the stand-in of process pid recorded: it works in
// folder, as the Neovim above it does, whose socket is sock, and got the
// arguments of Claude Code's start command, --settings with the hooks and the
// rule for aphelion's tools and --mcp-config with its server, which name
// neither the folder nor any of texts (requirements "One key asks for a
// folder and starts an agent there", "The adapter says how its agent starts",
// scenario "Only the hooks", and "Nothing from outside reaches the
// agent's command line").
func agentRuns(t *testing.T, e *windowEnv, priv tmuxServer, a fakeAgent, pid, folder string, texts ...string) {
	t.Helper()
	args, cwd := a.ran(t, pid)
	want, err := filepath.EvalSymlinks(folder)
	if err != nil {
		t.Fatal(err)
	}
	if cwd != want {
		t.Errorf("the stand-in works in %q, want %q", cwd, want)
	}
	if _, start := (claudecode.Starter{}).StartCommand(aphelionBinary(t)); !slices.Equal(args, start) {
		t.Errorf("the stand-in got %q, want %q", args, start)
	}
	for _, text := range append(texts, folder, filepath.Base(folder)) {
		if slices.ContainsFunc(args, func(a string) bool { return strings.Contains(a, text) }) {
			t.Errorf("the stand-in's command line names %q: %q", text, args)
		}
	}
	sock := filepath.Join(e.private(), "nvim-"+strings.TrimPrefix(priv.format(codePane, "#{pane_id}"), "%")+".sock")
	waitUntil(t, "Neovim answers above the agent", func() (bool, string) {
		out, err := nvimExpr(e, sock, "getcwd()")
		return err == nil && out == folder, out
	})
}

// a and enter start the stand-in in the selected session's folder, which
// is in no git repository, and a typed folder named like a command or a
// format is the stand-in's working folder and that of a new Neovim above
// it; the focus is in the agent, no file pwned appears, and the stand-in's
// command line names no folder and no session (requirements "One key asks
// for a folder and starts an agent there", scenarios "Start in a session's
// folder", "Start in another folder" and "A folder without git", and
// "Nothing from outside reaches the agent's command line", scenario "A
// folder with shell characters"; task 3.4).
func TestStartAgent(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	plain := e.folder(t, "plain")
	serveHub(t, e, codeSession(t, "s1", "plain-session", plain))
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, "plain-session")

	pid := startAgentIn(t, a, user, priv, "")
	agentRuns(t, e, priv, a, pid, plain, "plain-session", "s1")
	for _, word := range []string{"git", "branch", "ticket"} {
		if ok, out := priv.shows(listPane, word)(); ok {
			t.Errorf("the list names %q:\n%s", word, out)
		}
	}
	for _, name := range []string{"a;touch pwned", "#{pane_id}", "50%done", "%H:%M", "#[fg=red]x", "#(touch pwned)", "a,b}c", "##", "漢;"} {
		folder := e.folder(t, name)
		pid := startAgentIn(t, a, user, priv, folder)
		agentRuns(t, e, priv, a, pid, folder, "plain-session")
	}
	noFileNamed(t, e.base, "pwned")
}

// aphelionHooks are the events of the seven hooks of docs/daemon.md, which
// the agent's --settings holds (requirement "The agents aphelion starts
// report to the daemon by themselves", scenario "The seven hooks").
var aphelionHooks = []string{
	"Notification", "PermissionRequest", "PostToolUse", "PostToolUseFailure", "PreToolUse", "Stop", "UserPromptSubmit",
}

// hookSettings is the JSON of --settings as Claude Code reads it.
type hookSettings struct {
	Hooks map[string][]struct {
		Matcher string `json:"matcher"`
		Hooks   []struct {
			Type    string `json:"type"`
			Command string `json:"command"`
		} `json:"hooks"`
	} `json:"hooks"`
}

// onlyAphelionHooks returns the hook command of settings, the JSON that the
// stand-in got with --settings, and fails t unless that holds nothing but
// aphelion's seven hooks, each one command hook that runs the aphelion
// binary with hook claude-code, and the rule for aphelion's tools
// (requirement "The user's agent settings stay as they are", scenario "The
// user's settings unchanged").
func onlyAphelionHooks(t *testing.T, settings string) string {
	t.Helper()
	var top map[string]json.RawMessage
	var s hookSettings
	if err := json.Unmarshal([]byte(settings), &top); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(settings), &s); err != nil {
		t.Fatal(err)
	}
	if len(top) != 2 || top["hooks"] == nil || top["permissions"] == nil {
		t.Errorf("--settings holds more than hooks and permissions: %s", settings)
	}
	events := slices.Sorted(maps.Keys(s.Hooks))
	if !slices.Equal(events, aphelionHooks) {
		t.Errorf("--settings has hooks for %q, want %q", events, aphelionHooks)
	}
	want := "'" + aphelionBinary(t) + "' hook claude-code"
	for event, groups := range s.Hooks {
		if len(groups) != 1 || len(groups[0].Hooks) != 1 || groups[0].Hooks[0].Type != "command" || groups[0].Hooks[0].Command != want {
			t.Errorf("the hooks of %s are %+v, want one command hook %q", event, groups, want)
		}
	}
	return want
}

// The user's own Claude Code settings with a hook of theirs and a rule that
// denies one of aphelion's tools, and a project's local settings, are byte
// for byte the same after an agent was started and the window quit, and the
// agent got only aphelion's hooks and the rule for its tools, the same start
// command as without the user's rule (requirements "The user's agent settings
// stay as they are"; AC3; task 3.6 of change 10; and "A rule that denies a
// tool wins", scenario "The user denies a tool", of change 7).
func TestAgentKeepsUserSettings(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	e.write(t, filepath.Join("home", ".claude", "settings.json"),
		`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo mine"}]}]},"permissions":{"deny":["mcp__aphelion__search"]}}`+"\n", 0o600)
	project := e.folder(t, "project")
	e.write(t, filepath.Join("project", ".claude", "settings.local.json"), `{"permissions":{"allow":["Bash(ls)"]}}`+"\n", 0o600)
	userDir, projectDir := filepath.Join(e.home, ".claude"), filepath.Join(project, ".claude")
	before := hashTree(t, userDir) + hashTree(t, projectDir)

	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	keepDeadPanes(user)
	pid := startAgentIn(t, a, user, priv, project)
	args, _ := a.ran(t, pid)
	if _, start := (claudecode.Starter{}).StartCommand(aphelionBinary(t)); !slices.Equal(args, start) {
		t.Errorf("the stand-in got %q, want the start command without the user's rule, %q", args, start)
	}
	onlyAphelionHooks(t, args[1])
	asksFromTerminal(t, user, priv)
	typeKeys(user, "y")
	tuiExits(t, user)
	if after := hashTree(t, userDir) + hashTree(t, projectDir); after != before {
		t.Errorf("the settings changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

// Opening the window, closing its terminal and opening it again, hub lists
// in which sessions start, wait and end, an agent of the window that ends,
// a pressed three times, a pasted folder with a line break and esc start no
// agent: the stand-in ran only once, for the one a and enter (requirement
// "aphelion starts no agent without a key press", both scenarios; AC7;
// task 3.8).
func TestNothingStartsByItself(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	s := codeSession(t, "s1", "session-one", e.folder(t, "one"))
	h := serveHub(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, noSessions)
	openAgain(t, e, user)
	waitUntil(t, "the window again", user.shows(userPane, noSessions))
	waiting, ended := s, exited(s)
	waiting.Status = "waiting: question"
	for _, ev := range []feed.Event{s, waiting, ended} {
		publish(t, h, ev)
		waitUntil(t, "the list shows "+ev.Status, priv.shows(listPane, strings.TrimPrefix(ev.Status, "waiting: ")))
	}
	if n := len(a.started(t)); n != 0 {
		t.Fatalf("%d agents started without a key", n)
	}

	pid := startAgentIn(t, a, user, priv, e.folder(t, "agent"))
	typeKeys(user, "-l", "end")
	typeKeys(user, "Enter")
	waitUntil(t, "the agent ended", func() (bool, string) {
		out := priv.format(agentPane, "#{pane_dead} #{pane_pid}")
		return out == "1 "+pid, out
	})
	publish(t, h, s)
	rowReads(t, priv, "agent", "agent ended")

	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "a", "a", "a")
	waitUntil(t, "aa typed into the question", priv.shows(listPane, "aa"))
	user.run("set-buffer", "-b", "folder", "/pasted\n")
	user.run("paste-buffer", "-p", "-d", "-b", "folder", "-t", userPane)
	waitUntil(t, "the paste in the question", priv.shows(listPane, "aa/pasted"))
	typeKeys(user, "Escape")
	waitUntil(t, "the question closes", func() (bool, string) {
		ok, out := priv.shows(listPane, "Start an agent in")()
		return !ok, out
	})
	if got := a.started(t); len(got) != 1 {
		t.Errorf("stand-ins %q started, want only %s", got, pid)
	}
	if n := len(strings.Split(priv.run("list-panes", "-a", "-F", "#{pane_id}"), "\n")); n != 3 {
		t.Errorf("the window has %d panes, want the list, the code and the one agent", n)
	}
}

// The stand-in starts also when no daemon runs and when the hub lists no
// session (requirement "One key asks for a folder and starts an agent
// there"; task 3.4).
func TestStartAgentWithoutSessions(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, first string
		hub         bool
	}{
		{"no daemon", listShown, false},
		{"empty list", noSessions, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			tmux := needWindowPrograms(t)
			e := newWindowEnv(t)
			a := withStandIn(t, e)
			if c.hub {
				serveHub(t, e)
			}
			folder := e.folder(t, "here")
			user, priv := openWindow(t, e, tmux, termWidth, termHeight, c.first)
			pid := startAgentIn(t, a, user, priv, folder)
			agentRuns(t, e, priv, a, pid, folder)
		})
	}
}
