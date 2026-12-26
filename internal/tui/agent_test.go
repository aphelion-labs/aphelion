package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// withAgent is the list in a window that runs one agent, started in folder
// with process fakeAgentPid, with its code above it, after the hub sent no
// list yet.
func withAgent(t *testing.T, folder string) (Model, *fakeWindow) {
	t.Helper()
	f := &fakeWindow{width: largeW}
	m := answered(Model{home: home, clock: clockAt(now), win: f, host: thisHost})
	m = update(m, tea.WindowSizeMsg{Width: largeW, Height: largeH})
	m.here, m.agent, m.agentArgs = "/", agentName, []string{"--settings", "{}"}
	bin := standIn(t)
	if err := f.StartAgent(window.Session{Name: "app", Folder: folder}, []string{bin + "/" + agentName, "x"}, 0); err != nil {
		t.Fatal(err)
	}
	return m, f
}

// agentOf is a session of this machine of process pid, in folder cwd.
func agentOf(id, name string, pid int, cwd string) feed.Event {
	return feed.Event{SessionID: id, Name: name, Status: session.StatusWorking, PID: pid, CWD: cwd, Machine: thisHost}
}

// rowsNamed are the rows named name, each as its name and status.
func rowsNamed(m Model, name string) []string {
	var found []string
	for _, r := range m.rows {
		if r.name == name {
			found = append(found, r.name+" "+r.status)
		}
	}
	return found
}

// enterOn selects the row named name, presses enter, and returns the
// session whose code the window was asked to show last.
func enterOn(t *testing.T, m Model, f *fakeWindow, name string) window.Session {
	t.Helper()
	i := slices.IndexFunc(m.rows, func(r row) bool { return r.name == name })
	if i < 0 {
		t.Fatalf("no row %s:\n%s", name, plain(m))
	}
	m.sel, m.selID = i, m.rows[i].id
	shown := len(f.shown)
	press(m, "enter")
	if len(f.shown) != shown+1 {
		t.Fatalf("enter on %s shows no code", name)
	}
	return f.shown[len(f.shown)-1].Session
}

// Once the hub lists the session of the agent's process, it has one row,
// and enter shows the agent and code that were started; before, and without
// a daemon, one grey row reads "agent open" and none "code open"
// (requirements "An agent is the session of its process", scenario "A new
// agent appears", and "A started agent keeps a row", scenario "No daemon";
// task 3.5).
func TestAgentIsSessionOfItsProcess(t *testing.T) {
	m, f := withAgent(t, "/src/app")
	m = update(m, stateMsg(noDaemon))
	if got := rowsNamed(m, "app"); !slices.Equal(got, []string{"app " + statusAgentOpen}) {
		t.Errorf("without a daemon the rows of app are %q, want one that reads %s", got, statusAgentOpen)
	}
	if strings.Contains(plain(m), statusCode) {
		t.Errorf("a row reads %s:\n%s", statusCode, plain(m))
	}
	if m := update(m, listMsg(hub.List{})); !strings.Contains(plain(m), noSession) {
		t.Errorf("the details do not say that the daemon lists no session for a new agent:\n%s", plain(m))
	}
	place := f.agents[0].ID
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{agentOf("s-a", "review", fakeAgentPid, "/src/app")}}))
	if got := rowsNamed(m, "review"); !slices.Equal(got, []string{"review working"}) || len(m.rows) != 1 {
		t.Errorf("rows %q, want one, review working:\n%s", got, plain(m))
	}
	if f.agents[0].ID != "s-a" || f.editors[0].ID != "s-a" || f.agents[0].Name != "review" {
		t.Errorf("the agent is %+v and its code %+v, want both of session s-a", f.agents[0].Session, f.editors[0].Session)
	}
	if ses := enterOn(t, m, f, "review"); ses.ID != "s-a" || ses.ID == place {
		t.Errorf("enter shows session %q, want s-a", ses.ID)
	}
	if len(f.starts) != 1 {
		t.Errorf("%d agents were started, want the one", len(f.starts))
	}
}

// After /clear the agent's process runs a new session, which takes the
// agent and its code; enter on it shows them and starts nothing
// (requirement "An agent is the session of its process", scenario "/clear";
// task 3.5).
func TestAgentFollowsClear(t *testing.T) {
	m, f := withAgent(t, "/src/app")
	a := agentOf("s-a", "first", fakeAgentPid, "/src/app")
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{a}}))
	ended := a
	ended.Status = session.StatusExited
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{ended, agentOf("s-b", "second", fakeAgentPid, "/src/app")}}))
	if f.agents[0].ID != "s-b" || f.editors[0].ID != "s-b" {
		t.Errorf("the agent is of %q and its code of %q, want both of s-b", f.agents[0].ID, f.editors[0].ID)
	}
	if got := rowsNamed(m, "first"); !slices.Equal(got, []string{"first exited"}) {
		t.Errorf("the rows of the first session are %q, want it exited", got)
	}
	if ses := enterOn(t, m, f, "second"); ses.ID != "s-b" {
		t.Errorf("enter on the new session shows %q", ses.ID)
	}
	if len(f.starts) != 1 {
		t.Errorf("%d agents were started, want the one", len(f.starts))
	}
}

// An agent started through a symbolic link, whose session reports the
// folder the link points to, has one row (requirement "An agent is the
// session of its process", scenario "A folder through a link"; task 3.5).
func TestAgentThroughLink(t *testing.T) {
	m, _ := withAgent(t, "/src/link")
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{agentOf("s-a", "linked", fakeAgentPid, "/src/app")}}))
	if len(m.rows) != 1 || m.rows[0].name != "linked" {
		t.Errorf("rows:\n%s\nwant one, linked", plain(m))
	}
}

// An agent that ended keeps its row after its session left the hub, with
// the session's name, reading "agent ended", and enter shows it; a session
// of another terminal that later has its process number shows no agent
// (requirements "A started agent keeps a row", scenario "Ended long ago",
// and "An agent is the session of its process", scenario "The process
// number is used again"; task 3.5).
func TestEndedAgentKeepsRow(t *testing.T) {
	m, f := withAgent(t, "/src/app")
	a := agentOf("s-a", "review", fakeAgentPid, "/src/app")
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{a}}))
	f.agents[0].Dead = true
	a.Status = session.StatusExited
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{a}}))
	if got := rowsNamed(m, "review"); !slices.Equal(got, []string{"review exited"}) {
		t.Errorf("while the hub lists it, the rows of review are %q, want what the hub says", got)
	}
	other := agentOf("s-c", "elsewhere", fakeAgentPid, t.TempDir()) // a folder that is there, so that enter opens it
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{other}}))
	if got := rowsNamed(m, "review"); !slices.Equal(got, []string{"review " + statusAgentEnded}) {
		t.Errorf("rows of review %q, want one that reads %s:\n%s", got, statusAgentEnded, plain(m))
	}
	if f.agents[0].ID != "s-a" {
		t.Errorf("the ended agent went to session %q", f.agents[0].ID)
	}
	if ses := enterOn(t, m, f, "review"); ses.ID != "s-a" {
		t.Errorf("enter on the ended agent shows %q, want s-a", ses.ID)
	}
	if ses := enterOn(t, m, f, "elsewhere"); ses.ID != "s-c" || ses.ID == f.agents[0].ID {
		t.Errorf("enter on the other session shows %q", ses.ID)
	}
}

// altN is alt-n as tmux hands it to the list.
var altN = tea.KeyPressMsg{Code: 'n', Mod: tea.ModAlt}

// alt-n goes through the waiting sessions after the selected one and wraps
// round: to the agent of the window, which it shows after full screen
// ends, to a session of another machine, which it says is answered in its
// own terminal, and back; with nobody waiting it says so and shows nothing;
// the folder question waits behind it (requirements "alt-n goes to the next
// agent that waits" and "alt-n on a session started elsewhere says where it
// is answered"; task 4.4).
func TestAltNOrder(t *testing.T) {
	m, f := withAgent(t, "/src/app")
	a := agentOf("s-a", "review", fakeAgentPid, "/src/app")
	a.Status, a.StartedAt = session.StatusWaitingPrefix+"question", at("2026-12-26T09:00:00Z")
	c := agentOf("s-c", "far", 0, "/src/far")
	c.Status, c.StartedAt, c.Machine = statusWaiting, at("2026-12-26T09:01:00Z"), "laptop-b"
	w := agentOf("s-w", "busy", 0, "/src/busy")
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{w, c, a}}))
	m.sel, m.selID = len(m.rows)-1, "s-w"
	f.zoomed = true

	m = update(m, altN)
	if m.selID != "s-a" || !slices.Equal(f.agentAt, []string{"s-a"}) || f.wholes != 1 || f.said != nil {
		t.Fatalf("after alt-n: selected %q, agents shown %q, %d ends of full screen, said %q", m.selID, f.agentAt, f.wholes, f.said)
	}
	m = update(m, altN)
	if want := []string{"far is answered in its own terminal."}; m.selID != "s-c" || !slices.Equal(f.said, want) || len(f.shown) != 0 {
		t.Fatalf("after alt-n: selected %q, said %q, code shown %v; want s-c, %q, none", m.selID, f.said, f.shown, want)
	}
	m = update(m, altN)
	if m.selID != "s-a" || len(f.agentAt) != 2 {
		t.Fatalf("after alt-n: selected %q, agents shown %q, want s-a again", m.selID, f.agentAt)
	}

	a.Status, c.Status = session.StatusWorking, session.StatusWorking
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{w, c, a}}))
	m = press(m, "a")
	m = update(m, altN)
	if want := noneWaits; len(f.said) != 2 || f.said[1] != want || len(f.agentAt) != 2 || f.wholes != 3 || m.selID != "s-a" {
		t.Errorf("with nobody waiting: said %q, agents shown %q, %d ends of full screen, selected %q", f.said, f.agentAt, f.wholes, m.selID)
	}
	if m.folder == nil {
		t.Error("alt-n closed the folder question")
	}
}

// enter in the folder question starts the adapter's program with its
// arguments, in the folder, below new code, and the list then has the
// agent's row (requirement "One key asks for a folder and starts an agent
// there"; task 3.4).
func TestEnterStartsAgent(t *testing.T) {
	bin := standIn(t)
	dir := t.TempDir()
	m, f := folderOf(paneW, largeH, dir)
	m.host, m.agentArgs = thisHost, []string{"--settings", "{}"}
	m = press(m, "a")
	m, cmd := enter(m)
	m = update(m, started(t, cmd))
	if len(f.starts) != 1 {
		t.Fatalf("%d agents started, want one", len(f.starts))
	}
	s := f.starts[0]
	if want := []string{bin + "/" + agentName, "--settings", "{}"}; !slices.Equal(s.argv, want) || s.Folder != dir {
		t.Errorf("started %q in %q, want %q in %q", s.argv, s.Folder, want, dir)
	}
	if got := rowsNamed(m, Clean(f.agents[0].Name)); len(got) != 1 || !strings.HasSuffix(got[0], statusAgentOpen) {
		t.Errorf("the agent's rows are %q:\n%s", got, plain(m))
	}
}

// selectRow selects the row named name.
func selectRow(t *testing.T, m Model, name string) Model {
	t.Helper()
	i := slices.IndexFunc(m.rows, func(r row) bool { return r.name == name })
	if i < 0 {
		t.Fatalf("no row %s:\n%s", name, plain(m))
	}
	m.sel, m.selID = i, m.rows[i].id
	return m
}

// startOn presses a on the row named name, replaces the folder with folder
// unless it is "", presses enter, and runs the start.
func startOn(t *testing.T, m Model, name, folder string) Model {
	t.Helper()
	m = press(selectRow(t, m, name), "a")
	if folder != "" {
		m = typeIn(press(m, "ctrl+u"), folder)
	}
	m, cmd := enter(m)
	return update(m, started(t, cmd))
}

// a on the session of an ended agent with another folder starts a new
// agent in a place of its own and leaves the ended one as it is; with the
// folder kept, also through a symbolic link, the new agent takes the ended
// one's place, with its arguments in that folder; a on the session of a
// running agent starts in a place of its own (requirement "An ended agent
// is started again in its place", scenarios "Started again" and "Another
// folder"; task 5.3).
func TestEndedAgentStartedAgain(t *testing.T) {
	dir, other := t.TempDir(), t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	m, f := withAgent(t, dir)
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{agentOf("s-a", "review", fakeAgentPid, dir)}}))
	f.agents[0].Dead = true
	m = update(m, listMsg(hub.List{}))
	ended := f.agents[0]

	m = startOn(t, m, "review", other)
	if len(f.starts) != 2 || len(f.restarts) != 0 || f.starts[1].Folder != other || f.agents[0] != ended {
		t.Fatalf("a in another folder: starts %v, restarts %v, the ended agent %+v", f.starts, f.restarts, f.agents[0])
	}
	m = startOn(t, m, "review", link)
	if len(f.starts) != 2 || len(f.restarts) != 1 {
		t.Fatalf("a with the folder kept: %d starts and %d restarts, want the ended agent started again", len(f.starts), len(f.restarts))
	}
	r := f.restarts[0]
	if want := []string{f.starts[0].argv[0], "--settings", "{}"}; r.Folder != link || !slices.Equal(r.argv, want) || f.agents[0].Pane != ended.Pane || f.agents[0].Dead {
		t.Errorf("started %q in %q, the agent now %+v; want %q in %q in pane %s", r.argv, r.Folder, f.agents[0], want, link, ended.Pane)
	}
	if got := rowsNamed(m, "link"); len(got) != 1 || !strings.HasSuffix(got[0], statusAgentOpen) {
		t.Errorf("the new agent's rows are %q:\n%s", got, plain(m))
	}
	startOn(t, m, "link", "")
	if len(f.starts) != 3 || len(f.restarts) != 1 {
		t.Errorf("a on a running agent: %d starts and %d restarts, want a place of its own", len(f.starts), len(f.restarts))
	}
}

// An agent, started or started again, starts beside a list as wide as the
// list then is, with the agent's own row, also when that is the longest or
// was: no width follows that would change the agent's size as it starts
// (requirement "The agent stands below its code"; design.md of change 10,
// D2).
func TestAgentStartsBesideItsRow(t *testing.T) {
	long, short := filepath.Join(t.TempDir(), "folder-with-a-name"), filepath.Join(t.TempDir(), "app")
	for _, d := range []string{long, short} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(t.TempDir(), "l")
	if err := os.Symlink(long, link); err != nil {
		t.Fatal(err)
	}
	m, f := withAgent(t, short)
	m = update(m, listMsg(hub.List{}))
	before := m.listWidth()

	m = startOn(t, m, "app", long)
	if got, want := f.starts[1].listW, m.listWidth(); got != want || got <= before {
		t.Errorf("the agent starts beside a list of %d columns, want %d, wider than %d", got, want, before)
	}
	f.agents[1].Dead = true
	m = update(m, listMsg(hub.List{}))
	wide := m.listWidth()
	m = startOn(t, m, "folder-with-a-name", link)
	if len(f.restarts) != 1 {
		t.Fatalf("%d agents started again, want one", len(f.restarts))
	}
	if got, want := f.restarts[0].listW, m.listWidth(); got != want || got >= wide {
		t.Errorf("the agent starts again beside a list of %d columns, want %d, narrower than %d", got, want, wide)
	}
}

// The pane of an ended agent goes once the window says that the Neovim above
// it has ended, and its row with it; while that Neovim runs, it stays
// (requirement "An agent that ended keeps its last screen", scenario "Put
// away"; task 5.3).
func TestEndedAgentPutAway(t *testing.T) {
	m, f := withAgent(t, "/src/app")
	f.agents[0].Dead = true
	m = update(m, tea.WindowSizeMsg{Width: largeW, Height: largeH})
	if len(f.putAway) != 0 || !slices.Equal(rowsNamed(m, "app"), []string{"app " + statusAgentEnded}) {
		t.Fatalf("with its Neovim running, the ended agent is put away %v and its rows are %q", f.putAway, rowsNamed(m, "app"))
	}
	pane := f.agents[0].Pane
	f.editors = nil
	m = update(m, paneExitMsg{})
	if !slices.Equal(f.putAway, []string{pane}) || rowsNamed(m, "app") != nil {
		t.Errorf("once its Neovim ended, put away %v and rows %q, want %s and none", f.putAway, rowsNamed(m, "app"), pane)
	}
}
