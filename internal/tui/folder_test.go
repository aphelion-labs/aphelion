package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// The widths of the folder question's tests: the list's pane of drawing B,
// and one too narrow for the folder of review-53 in it (task 3.2 of change
// 10).
const (
	paneW  = 40
	tightW = 26
)

// agentName is the program the tests' adapter names; standIn puts a
// stand-in for it on PATH.
const agentName = "claude"

// standIn makes PATH a folder of the test's own that holds only a stand-in
// for the agent, which leaves a file ran beside itself if it ever runs, so
// that no test can start a real agent (tasks.md of change 10). It returns
// that folder.
func standIn(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\ntouch \"$(dirname \"$0\")/ran\"\n"
	if err := os.WriteFile(filepath.Join(bin, agentName), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	return bin
}

// noneStarted fails t when cmd would start an agent or the stand-in in bin
// ran.
func noneStarted(t *testing.T, cmd tea.Cmd, bin string) {
	t.Helper()
	if cmd != nil {
		if msg, ok := cmd().(startMsg); ok {
			t.Errorf("an agent starts: %+v", msg)
		}
	}
	if _, err := os.Stat(filepath.Join(bin, "ran")); err == nil {
		t.Error("the stand-in for the agent ran")
	}
}

// folderOf is the list in a window w by h after the hub sent evs, with the
// window opened in here and the stand-in's name as its agent.
func folderOf(w, h int, here string, evs ...feed.Event) (Model, *fakeWindow) {
	f := &fakeWindow{width: w}
	m := inWindow(f, w, h, evs...)
	m.here, m.agent = here, agentName
	return m, f
}

// inFolder is a session with the working folder cwd.
func inFolder(id, cwd string) feed.Event {
	return feed.Event{SessionID: id, Name: "session-" + id, Status: session.StatusWorking, CWD: cwd}
}

// line is the text of the folder question's line; it fails t when no
// question is shown.
func line(t *testing.T, m Model) string {
	t.Helper()
	if m.folder == nil {
		t.Fatalf("no folder question is shown:\n%s", plain(m))
	}
	return m.folder.line.Value()
}

// enter presses enter and returns the list and what it runs.
func enter(m Model) (Model, tea.Cmd) {
	next, cmd := m.Update(keyPress("enter"))
	return next.(Model), cmd
}

// started is the start that cmd asks for; it fails t when cmd starts none.
func started(t *testing.T, cmd tea.Cmd) startMsg {
	t.Helper()
	if cmd == nil {
		t.Fatal("enter starts nothing")
	}
	msg, ok := cmd().(startMsg)
	if !ok {
		t.Fatalf("enter runs %T, want a start", msg)
	}
	return msg
}

// a opens the question filled in with the selected session's folder, with ~
// for the home folder, also of a grey row; with an empty list with the
// window's folder; for a session of another machine with the window's
// folder and a line naming the machine; and empty with a reason for a folder
// that cannot be drawn, where enter starts nothing (requirement "The folder
// question is filled in", each scenario).
func TestFolderFilledIn(t *testing.T) {
	bin := standIn(t)
	exited := inFolder("e", "/src/old")
	exited.Status = session.StatusExited
	elsewhere := inFolder("b", t.TempDir())
	elsewhere.Machine = "laptop-b"
	for _, c := range []struct {
		name, want, says string
		ev               *feed.Event
	}{
		{"the selected session's folder", "~/src/app", "", &feed.Event{SessionID: "a", Status: "working", CWD: home + "/src/app"}},
		{"the home folder", "~", "", &feed.Event{SessionID: "a", Status: "working", CWD: home}},
		{"a grey row", "/src/old", "", &exited},
		{"empty list", "/src/new", "", nil},
		{"another machine", "/src/new", "session-b runs on laptop-b", &elsewhere},
		{"a folder that cannot be drawn", "", "The folder of session-a cannot be shown", &feed.Event{
			SessionID: "a", Name: "session-a", Status: "working", CWD: "/src/a\nb",
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var evs []feed.Event
			if c.ev != nil {
				evs = append(evs, *c.ev)
			}
			// This machine's name is "", as the hub's sessions of drawn().
			m, _ := folderOf(smallW, smallH, "/src/new", evs...)
			next, cmd := m.Update(keyPress("a"))
			m = next.(Model)
			noneStarted(t, cmd, bin)
			if got := line(t, m); got != c.want {
				t.Errorf("the question holds %q, want %q", got, c.want)
			}
			if why := m.folder.why; !strings.Contains(why, c.says) || why != "" && !strings.Contains(plain(m), strings.Fields(why)[0]) {
				t.Errorf("the question says %q, want %q:\n%s", why, c.says, plain(m))
			}
			if c.want == "" {
				_, cmd := enter(m)
				noneStarted(t, cmd, bin)
			}
		})
	}
}

// A folder longer than the pane shows its end after …, and no line is
// wider than the pane; letters, q among them, are text; esc and ctrl+c show
// the details again and start nothing; ctrl-l goes to the code and the
// question keeps its text (requirement "The folder is edited in one line",
// each scenario).
func TestFolderOneLine(t *testing.T) {
	bin := standIn(t)
	long := "/src/" + strings.Repeat("x", 67) + "/end-of-it"
	if len(long) != 82 {
		t.Fatalf("the long folder has %d characters", len(long))
	}
	t.Run("a long folder", func(t *testing.T) {
		m := press(first(folderOf(paneW, smallH, "", inFolder("a", long))), "a")
		field := fieldLine(t, m)
		if !strings.HasPrefix(field, margin+fieldPad+tail) || !strings.HasSuffix(field, "/end-of-it") {
			t.Errorf("the line reads %q, want … and the end of the folder", field)
		}
		widest(t, m, paneW)
	})
	t.Run("letters are text", func(t *testing.T) {
		m := press(first(folderOf(paneW, smallH, "/src")), "a")
		next, cmd := m.Update(keyPress("q"))
		m = next.(Model)
		if got := line(t, m); got != "/srcq" || cmd != nil || m.asking != nil {
			t.Errorf("after q the line holds %q, the list runs %v and asks %v", got, cmd != nil, m.asking != nil)
		}
		for _, k := range []string{"a", "?", "j"} {
			m = press(m, k)
		}
		if got := line(t, m); got != "/srcqa?j" || m.help {
			t.Errorf("the line holds %q and the help is shown %v", got, m.help)
		}
	})
	for _, k := range []string{"esc", "ctrl+c"} {
		t.Run("leave with "+k, func(t *testing.T) {
			m, _ := folderOf(paneW, smallH, "", drawn()...)
			before := plain(m)
			next, cmd := press(m, "a").Update(keyPress(k))
			m = next.(Model)
			if m.folder != nil || plain(m) != before {
				t.Errorf("after %s the screen reads:\n%s\nwant:\n%s", k, plain(m), before)
			}
			noneStarted(t, cmd, bin)
		})
	}
	t.Run("away and back", func(t *testing.T) {
		m, f := folderOf(paneW, smallH, "/src/app", drawn()...)
		f.code = true
		m = typeIn(press(m, "a", "ctrl+u"), "/src/ot")
		m = press(m, "ctrl+l")
		if f.focused != 1 {
			t.Errorf("ctrl-l moved the focus %d times, want once", f.focused)
		}
		if got := line(t, m); got != "/src/ot" {
			t.Errorf("after ctrl-l the question holds %q", got)
		}
	})
}

// first is m without the window it was made in.
func first(m Model, _ *fakeWindow) Model { return m }

// typeIn types text into m, one key for each character.
func typeIn(m Model, text string) Model {
	for _, r := range text {
		m = update(m, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return m
}

// fieldLine is the screen's line with the folder in it, without styles.
func fieldLine(t *testing.T, m Model) string {
	t.Helper()
	cur := m.View().Cursor
	if cur == nil {
		t.Fatalf("the folder question has no cursor:\n%s", plain(m))
	}
	return strings.Split(plain(m), "\n")[cur.Y]
}

// widest fails t when a line of m is wider than w.
func widest(t *testing.T, m Model, w int) {
	t.Helper()
	for _, l := range strings.Split(m.screen(), "\n") {
		if ansi.StringWidth(l) > w {
			t.Errorf("a line is %d cells wide, more than %d: %q", ansi.StringWidth(l), w, ansi.Strip(l))
		}
	}
}

// The cursor stands after the folder's text in drawing B, as the terminal's
// own: the list draws none and starts no timer, and ctrl-v runs no
// clipboard program (design.md of change 10, D9).
func TestFolderCursor(t *testing.T) {
	m, _ := folderOf(paneW, smallH, "", drawn()...)
	next, cmd := press(m, "j").Update(keyPress("a"))
	m = next.(Model)
	if cmd != nil {
		t.Error("a runs something, such as a blinking cursor")
	}
	cur := m.View().Cursor
	// Below the header, the list and the question's heading with an empty
	// line before and after it, after the end of the folder.
	want := tea.Position{X: ansi.StringWidth(fieldLine(t, m)), Y: len(m.header("", "")) + listCount(m) + 3}
	if cur == nil || cur.Position != want || !strings.HasSuffix(fieldLine(t, m), "/53-review") {
		t.Fatalf("the cursor is at %+v, want %+v:\n%s", cur, want, plain(m))
	}
	for _, k := range []string{"left", "x", "ctrl+v"} {
		msg := keyPress(k)
		if k == "left" {
			msg = tea.KeyPressMsg{Code: tea.KeyLeft}
		}
		if _, cmd := m.Update(msg); cmd != nil {
			t.Errorf("%s runs something", k)
		}
	}
	if got := line(t, press(m, "ctrl+v")); got != "~/work/aphelion/.worktrees/53-review" {
		t.Errorf("after ctrl-v the line holds %q", got)
	}
	if press(m, "esc").View().Cursor != nil {
		t.Error("the cursor stays after the question closed")
	}
}

// Double-width characters never make a line wider than the pane, wherever
// the cursor stands, and the cursor stays in the pane (task 3.2).
func TestFolderDoubleWidth(t *testing.T) {
	folder := "/src/" + strings.Repeat("漢字", 30) + "/末"
	for _, w := range []int{paneW, tightW} {
		m := press(first(folderOf(w, smallH, "", inFolder("a", folder))), "a")
		for range len([]rune(folder)) + 1 {
			widest(t, m, w)
			if cur := m.View().Cursor; cur == nil || cur.X >= w {
				t.Fatalf("at %d columns the cursor is at %+v", w, cur)
			}
			m = update(m, tea.KeyPressMsg{Code: tea.KeyLeft})
		}
		if got := fieldLine(t, m); !strings.HasPrefix(got, margin+fieldPad+"/src/") || !strings.HasSuffix(got, tail) {
			t.Errorf("at %d columns, with the cursor at the start, the line reads %q", w, got)
		}
	}
}

// In a pane too small for the question in the place of the details, it
// takes the whole pane, and the line with the folder is the last to give
// way (design.md of change 10, D9).
func TestFolderSmallPane(t *testing.T) {
	for h, want := range map[int][]string{
		1: {margin + fieldPad + "/src/app"},
		2: {margin + fieldPad + "/src/app", margin + iconLoss + iconGap + "There is no such folder."},
		3: {margin + chipPad + folderTitle, margin + fieldPad + "/src/app", margin + iconLoss + iconGap + "There is no such folder."},
	} {
		m := typeIn(press(first(folderOf(paneW, smallH, "", drawn()...)), "a", "ctrl+u"), "/src/app")
		m, _ = enter(update(m, tea.WindowSizeMsg{Width: paneW, Height: h}))
		if got := strings.Split(plain(m), "\n"); !slices.Equal(got, want) {
			t.Errorf("%d lines high, the pane reads %q, want %q", h, got, want)
		}
		if cur := m.View().Cursor; cur == nil || cur.Y != slices.Index(want, margin+fieldPad+"/src/app") {
			t.Errorf("%d lines high, the cursor is at %+v", h, cur)
		}
	}
}

// A list from the hub changes neither the question nor its text, also when
// the session it was filled in from has left, and enter then starts in that
// folder (requirement "The list goes on behind the folder question",
// scenario "The session leaves").
func TestFolderBehindList(t *testing.T) {
	standIn(t)
	app := t.TempDir()
	m, _ := folderOf(smallW, smallH, "", inFolder("a", app), inFolder("b", "/src/b"))
	m = press(m, "a")
	m = update(m, listMsg{Sessions: []feed.Event{inFolder("b", "/src/b")}})
	if strings.Contains(plain(m), "session-a") || line(t, m) != app {
		t.Fatalf("after A left, the screen reads:\n%s", plain(m))
	}
	m, cmd := enter(m)
	if got := started(t, cmd); got.dir != app || got.program != filepath.Join(os.Getenv("PATH"), agentName) {
		t.Errorf("enter starts %+v, want %s in %s", got, agentName, app)
	}
	if m.folder != nil {
		t.Error("the question stays after the start")
	}
}

// A paste adds only its text, without line breaks, escape characters and
// characters that turn the writing direction, so the screen reads as after
// typing it; it starts nothing (requirement "Pasted text starts nothing",
// each scenario).
func TestFolderPaste(t *testing.T) {
	bin := standIn(t)
	m, _ := folderOf(paneW, smallH, "", drawn()...)
	m = press(m, "a", "ctrl+u")
	typed := typeIn(m, "/src/app")
	for _, p := range []string{"/src/app\n", "/src/\x1b\u202eapp", "/src/\tapp\r\n"} {
		next, cmd := m.Update(tea.PasteMsg{Content: p})
		pasted := next.(Model)
		if got := line(t, pasted); got != "/src/app" {
			t.Errorf("after pasting %q the line holds %q", p, got)
		}
		if plain(pasted) != plain(typed) || pasted.screen() != typed.screen() {
			t.Errorf("after pasting %q the screen reads:\n%s", p, plain(pasted))
		}
		noneStarted(t, cmd, bin)
	}
	if got := line(t, update(m, tea.KeyPressMsg{Code: 'x', Text: "\u202ex"})); got != "x" {
		t.Errorf("a typed character that turns the writing direction leaves %q", got)
	}
}

// enter takes the line as a path: ~ at the start is the home folder, and
// every other character stands for itself; a path that does not start with
// / or ~/, does not exist, is a file or cannot be entered, and an agent that
// is not on PATH, are named in the question, the text stays, and nothing
// starts (requirements "The folder is taken as written", each scenario, and
// "The adapter says how its agent starts", scenario "No agent program").
func TestFolderTakenAsWritten(t *testing.T) {
	dir := t.TempDir()
	mkdir := func(name string) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
		return p
	}
	app := mkdir("src/app")
	odd := mkdir("$(touch pwned);x")
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	shut := mkdir("shut")
	if err := os.Chmod(shut, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(shut, 0o700) })
	for _, c := range []struct {
		name, text, dir, says string
		noAgent               bool
	}{
		{name: "home folder", text: "~/src/app", dir: app},
		{name: "home alone", text: "~", dir: dir},
		{name: "not a command", text: odd, dir: odd},
		{name: "a relative path", text: "src/app", says: folderWhole},
		{name: "another user's home", text: "~kim/src", says: folderWhole},
		{name: "no such folder", text: dir + "/nothing", says: folderMissing},
		{name: "a file", text: file, says: folderNotDir},
		{name: "below a file", text: file + "/x", says: folderMissing},
		{name: "a folder that cannot be entered", text: shut, says: folderShut},
		{name: "no agent program", text: app, says: agentName + " was not found", noAgent: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := standIn(t)
			if c.noAgent {
				t.Setenv("PATH", t.TempDir())
			}
			if c.says == folderShut && os.Geteuid() == 0 {
				t.Skip("root may enter every folder")
			}
			m, _ := folderOf(paneW, smallH, "")
			m.home = dir
			m = typeIn(press(m, "a", "ctrl+u"), c.text)
			m, cmd := enter(m)
			if c.says == "" {
				if got := started(t, cmd); got.dir != c.dir {
					t.Errorf("the agent starts in %q, want %q", got.dir, c.dir)
				}
				return
			}
			noneStarted(t, cmd, bin)
			if got := line(t, m); got != c.text {
				t.Errorf("the line holds %q, want %q", got, c.text)
			}
			if !strings.Contains(strings.ReplaceAll(plain(m), "\n", " "), c.says) {
				t.Errorf("the question does not say %q:\n%s", c.says, plain(m))
			}
		})
	}
	for _, where := range []string{dir, "."} {
		if _, err := os.Stat(filepath.Join(where, "pwned")); err == nil {
			t.Errorf("a file pwned exists in %s", where)
		}
	}
}

// The folder question in the list's pane of drawing B, at 40 and at 26
// columns, and after enter with a folder that is too long for the pane and
// does not exist (drawing C), compared with the golden files in testdata
// (task 3.2). Run go test ./internal/tui -update to rewrite them, and
// compare them with the drawings by eye.
func TestFolderScreens(t *testing.T) {
	missing := home + "/src/aphelion/.worktrees/10-tui-start-an-agent-inside-aphelion-and-answer-it-there"
	for _, c := range []struct {
		name  string
		w     int
		typed string
	}{
		{name: "B-40x24", w: paneW},
		{name: "B-26x24", w: tightW},
		{name: "C-40x24", w: paneW, typed: missing},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := press(first(folderOf(c.w, smallH, "", drawn()...)), "j", "a")
			if c.typed != "" {
				m, _ = enter(typeIn(press(m, "ctrl+u"), c.typed))
			}
			widest(t, m, c.w)
			teatest.RequireEqualOutput(t, []byte(plain(m)))
		})
	}
}
