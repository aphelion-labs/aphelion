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

const (
	thisHost = "megatron"
	codeDir  = "/w/one"
	codePID  = 4101
)

// codeOf is an open Neovim in pane with the code of session id.
func codeOf(pane, id string, pid int) window.Editor {
	return window.Editor{
		Session: window.Session{ID: id, Name: "name-" + id, Folder: codeDir, AgentPID: pid},
		Pane:    pane, Socket: "/run/nvim-" + pane + ".sock",
	}
}

// hubLists is a session of this machine as the hub lists it.
func hubLists(id, status string, pid int) feed.Event {
	return feed.Event{SessionID: id, Name: "name-" + id, Status: status, CWD: codeDir, PID: pid, Machine: thisHost}
}

// withCode is the list on thisHost in a window with eds open, after the hub
// sent evs.
func withCode(eds []window.Editor, evs ...feed.Event) (Model, *fakeWindow) {
	f := &fakeWindow{width: largeW, code: true, editors: eds}
	m := answered(Model{home: home, clock: clockAt(now), win: f, host: thisHost})
	m = update(m, tea.WindowSizeMsg{Width: largeW, Height: largeH})
	return update(m, listMsg(hub.List{Sessions: evs})), f
}

// rowTexts are the rows as "id status", in their order.
func rowTexts(m Model) []string {
	var out []string
	for _, r := range m.rows {
		out = append(out, r.id+" "+r.status)
	}
	return out
}

// Open code goes to a new session only when that session is without doubt
// the one its process now runs; in every other case both keep a row
// (requirements "Open code follows its process to a new session" and "Two
// sessions never share a Neovim").
func TestCodeFollowsProcess(t *testing.T) {
	const live, ended = session.StatusWorking, session.StatusExited
	elsewhere := hubLists("b", live, codePID)
	elsewhere.Machine = "laptop-b"
	otherFolder := hubLists("b", live, codePID)
	otherFolder.CWD = codeDir + "/sub"
	for _, c := range []struct {
		name string
		eds  []window.Editor
		evs  []feed.Event
		want []string // the rows
		has  []string // the sessions of the Neovims afterwards
	}{
		{"old session gone", []window.Editor{codeOf("%1", "a", codePID)}, []feed.Event{hubLists("b", live, codePID)}, []string{"b working"}, []string{"b"}},
		{
			"old session still listed as exited",
			[]window.Editor{codeOf("%1", "a", codePID)},
			[]feed.Event{hubLists("a", ended, codePID), hubLists("b", live, codePID)},
			[]string{"b working", "a exited"},
			[]string{"b"},
		},
		{
			"two processes in one folder",
			[]window.Editor{codeOf("%1", "a", codePID), codeOf("%2", "c", codePID+1)},
			[]feed.Event{hubLists("d", live, codePID+1), hubLists("b", live, codePID)},
			[]string{"d working", "b working"},
			[]string{"b", "d"},
		},
		{"another process", []window.Editor{codeOf("%1", "a", codePID)}, []feed.Event{hubLists("b", live, codePID+1)}, []string{"b working", "a code open"}, []string{"a"}},
		{"process unknown", []window.Editor{codeOf("%1", "a", 0)}, []feed.Event{hubLists("b", live, 0)}, []string{"b working", "a code open"}, []string{"a"}},
		{"another folder", []window.Editor{codeOf("%1", "a", codePID)}, []feed.Event{otherFolder}, []string{"b working", "a code open"}, []string{"a"}},
		{"another machine", []window.Editor{codeOf("%1", "a", codePID)}, []feed.Event{elsewhere}, []string{"b working", "a code open"}, []string{"a"}},
		{"new session has ended too", []window.Editor{codeOf("%1", "a", codePID)}, []feed.Event{hubLists("b", ended, codePID)}, []string{"b exited", "a code open"}, []string{"a"}},
		{"old session still runs", []window.Editor{codeOf("%1", "a", codePID)}, []feed.Event{hubLists("a", live, codePID), hubLists("b", live, codePID)}, []string{"a working", "b working"}, []string{"a"}},
		{
			"new session has code of its own",
			[]window.Editor{codeOf("%1", "a", codePID), codeOf("%2", "b", codePID)},
			[]feed.Event{hubLists("b", live, codePID)},
			[]string{"b working", "a code open"},
			[]string{"a", "b"},
		},
		{
			"code of two old sessions",
			[]window.Editor{codeOf("%1", "a", codePID), codeOf("%2", "c", codePID)},
			[]feed.Event{hubLists("b", live, codePID)},
			[]string{"b working", "a code open", "c code open"},
			[]string{"a", "c"},
		},
		{
			"two new sessions",
			[]window.Editor{codeOf("%1", "a", codePID)},
			[]feed.Event{hubLists("b", live, codePID), hubLists("c", live, codePID)},
			[]string{"b working", "c working", "a code open"},
			[]string{"a"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, f := withCode(c.eds, c.evs...)
			if got := rowTexts(m); !slices.Equal(got, c.want) {
				t.Errorf("rows %q, want %q", got, c.want)
			}
			var has []string
			for _, e := range f.editors {
				has = append(has, e.ID)
			}
			if !slices.Equal(has, c.has) {
				t.Errorf("the Neovims belong to %q, want %q", has, c.has)
			}
		})
	}
}

// The selection goes with the code to the new session, so that enter right
// after /clear shows the open files and not a second Neovim (requirement
// "The selection stays on its session").
func TestSelectionFollowsCode(t *testing.T) {
	m, _ := withCode([]window.Editor{codeOf("%1", "a", codePID)}, hubLists("0", session.StatusWorking, 1), hubLists("a", session.StatusWorking, codePID))
	m = press(m, "j")
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{
		hubLists("0", session.StatusWorking, 1), hubLists("a", session.StatusExited, codePID), hubLists("b", session.StatusWorking, codePID),
	}}))
	if m.selID != "b" {
		t.Errorf("after /clear %q is selected, want b", m.selID)
	}
}

// The process of a session that has ended is not taken as that of its code:
// another session may get the same number later.
func TestEndedSessionGivesNoProcess(t *testing.T) {
	dir := t.TempDir()
	ev := hubLists("a", session.StatusExited, codePID)
	ev.CWD = dir
	m, f := withCode(nil, ev)
	press(m, "enter")
	if len(f.shown) != 1 || f.shown[0].AgentPID != 0 {
		t.Errorf("ShowCode called %v, want once, without a process", f.shown)
	}
}

// Code of a session that ended with its process keeps its row when another
// process gets the same number later, in the same folder. After /clear the
// old and the new session come in one list, because Claude Code rewrites
// the entry of the process in place.
func TestProcessNumberUsedAgain(t *testing.T) {
	m, _ := withCode([]window.Editor{codeOf("%1", "a", codePID)}, hubLists("a", session.StatusWorking, codePID))
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{hubLists("a", session.StatusExited, codePID)}}))
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{hubLists("b", session.StatusWorking, codePID)}}))
	if got, want := rowTexts(m), []string{"b working", "a code open"}; !slices.Equal(got, want) {
		t.Errorf("rows %q, want %q", got, want)
	}
}

// Without a daemon, with a daemon that stopped and with one that lists
// nothing, the rows of open code stay, below the header that says so, and
// enter shows the code, also when its folder is gone (requirement "Open code
// keeps a row").
func TestCodeWithoutHub(t *testing.T) {
	eds := []window.Editor{codeOf("%1", "a", codePID), codeOf("%2", "b", 0)}
	eds[0].Folder = filepath.Join(t.TempDir(), "gone")
	for _, c := range []struct {
		name string
		msg  tea.Msg
		want []string
	}{
		{"no daemon", stateMsg(noDaemon), []string{"no daemon", "No aphelion daemon is running", "aphelion daemon >/dev/null"}},
		{"daemon stopped", stateMsg(stopped), []string{"daemon stopped", "The aphelion daemon stopped", "aphelion daemon >/dev/null"}},
		{"nothing listed", listMsg(hub.List{}), []string{"0 sessions", noLongerListed}},
		{"no answer yet", tea.WindowSizeMsg{Width: largeW, Height: largeH}, []string{notAnswered}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeWindow{width: largeW, code: true, editors: slices.Clone(eds)}
			m := Model{home: home, clock: clockAt(now), win: f, host: thisHost}
			m = update(update(m, tea.WindowSizeMsg{Width: largeW, Height: largeH}), c.msg)
			if got, want := rowTexts(m), []string{"a code open", "b code open"}; !slices.Equal(got, want) {
				t.Fatalf("rows %q, want %q", got, want)
			}
			screen := plain(m)
			for _, w := range append(c.want, "name-a", "gone") {
				if !strings.Contains(screen, w) {
					t.Errorf("the screen does not show %q:\n%s", w, screen)
				}
			}
			press(m, "enter")
			if len(f.shown) != 1 || f.shown[0].ID != "a" {
				t.Errorf("enter shows %v, want the code of a", f.shown)
			}
			if press(m, "ctrl+l"); f.focused != 1 {
				t.Error("ctrl-l does not go to the code")
			}
		})
	}
}

// The row of code whose Neovim ended out of sight goes with enter, which
// starts no new Neovim for a session that no one lists.
func TestEndedCodeRowGoes(t *testing.T) {
	m, f := withCode([]window.Editor{codeOf("%1", "a", 0)})
	f.editors = nil
	m = press(m, "enter")
	if f.shown != nil || len(m.rows) != 0 {
		t.Errorf("enter shows %v and leaves rows %q, want neither", f.shown, rowTexts(m))
	}
}

// Open code can be shown when its session runs, but its folder is gone.
func TestOpenCodeOfGoneFolder(t *testing.T) {
	dir := t.TempDir()
	ev := hubLists("a", session.StatusWorking, codePID)
	ev.CWD = dir
	e := codeOf("%1", "a", codePID)
	e.Folder = dir
	m, f := withCode([]window.Editor{e}, ev)
	if err := os.Remove(dir); err != nil {
		t.Fatal(err)
	}
	if press(m, "enter"); len(f.shown) != 1 {
		t.Errorf("enter shows %v, want the open code", f.shown)
	}
}

// Rows of open code are grey, as what is quiet, and hold a session that is
// listed again in its place (requirement "Grey is for what is quiet").
func TestCodeRowIsQuiet(t *testing.T) {
	m, _ := withCode([]window.Editor{codeOf("%1", "a", codePID)}, hubLists("b", session.StatusWorking, 1))
	if r := m.rows[1]; !quiet(r) || r.id != "a" {
		t.Errorf("row %q %q is not quiet or not the last", r.id, r.status)
	}
	m = update(m, listMsg(hub.List{Sessions: []feed.Event{hubLists("a", session.StatusWorking, codePID), hubLists("b", session.StatusWorking, 1)}}))
	if got, want := rowTexts(m), []string{"a working", "b working"}; !slices.Equal(got, want) {
		t.Errorf("rows %q, want %q", got, want)
	}
}

// ctrl-l goes to the code from the quit question and the key help, and
// closes the question (requirement "ctrl-l moves from the list to the
// code").
func TestCtrlLFromQuestionAndHelp(t *testing.T) {
	m, f := withCode([]window.Editor{codeOf("%1", "a", codePID)}, hubLists("a", session.StatusWorking, codePID))
	asking := press(m, "q")
	if asking.asking == nil {
		t.Fatal("q does not ask")
	}
	t.Cleanup(asking.asking.stop)
	if after := press(asking, "ctrl+l"); after.asking != nil || after.closing || f.focused != 1 {
		t.Errorf("ctrl-l in the question: asking %v, closing %v, focused %d times", after.asking != nil, after.closing, f.focused)
	}
	if press(press(m, "?"), "ctrl+l"); f.focused != 2 {
		t.Errorf("ctrl-l in the key help: focused %d times in all, want 2", f.focused)
	}
}

// The line above the panes goes once, when the code closes.
func TestTitleHiddenWithoutCode(t *testing.T) {
	m, f := withCode([]window.Editor{codeOf("%1", "a", codePID)}, hubLists("a", session.StatusWorking, codePID))
	f.code, f.editors = false, nil
	m = update(m, tea.WindowSizeMsg{Width: largeW, Height: largeH - 1})
	update(m, tea.WindowSizeMsg{Width: largeW, Height: largeH})
	if f.hidden != 1 {
		t.Errorf("HideTitle called %d times, want once", f.hidden)
	}
}
