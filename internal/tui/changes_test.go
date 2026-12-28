package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/aphelion-labs/aphelion/internal/changes"
	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// stepCmd hands m msg and returns the new model and the messages of the
// commands it returned that belong to d, run one after the other.
func stepCmd(m Model, msg tea.Msg) (Model, []tea.Msg) {
	next, cmd := m.Update(msg)
	return next.(Model), dMsgs(cmd)
}

// dMsgs runs cmd and returns its messages of d: a read, a shown and a closed
// page; other commands, which may wait on the hub, do not run.
func dMsgs(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	var out []tea.Msg
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			out = append(out, dMsgs(c)...)
		}
	case readMsg, pageMsg, closedMsg:
		out = append(out, msg)
	}
	return out
}

// settle hands m each of msgs and then the messages of d that follow, until
// none follows.
func settle(m Model, msgs []tea.Msg) Model {
	for len(msgs) > 0 {
		var more []tea.Msg
		m, more = stepCmd(m, msgs[0])
		msgs = append(msgs[1:], more...)
	}
	return m
}

// reader reads every folder as page, or with no as the reason there is
// none, and notes each folder it read.
type reader struct {
	page *changes.Page
	no   *changes.NoPage
	read []string
}

func (r *reader) Read(_ context.Context, folder string) (*changes.Page, error) {
	r.read = append(r.read, folder)
	if r.no != nil {
		return nil, r.no
	}
	return r.page, nil
}

// pageOf is a page of the working tree top with a change of a.go: one
// header, one unchanged line and a run of a removed and an added line.
func pageOf(top string) *changes.Page {
	a := filepath.Join(top, "a.go")
	return &changes.Page{First: "What is not pushed to origin/main yet, committed or not: the changes since 1a2b3c4", Top: top, Lines: []changes.Line{
		{Text: "diff --git a/a.go b/a.go", File: a, Line: 2, Kind: changes.Heading},
		{Text: "@@ -1,2 +1,2 @@", File: a, Line: 2, Kind: changes.Place},
		{Text: " one", File: a, Line: 1},
		{Text: "-two", File: a, Line: 2, Kind: changes.Removed, Change: true},
		{Text: "+zwei", File: a, Line: 2, Kind: changes.Added, Change: true},
	}}
}

// withReader is the list in a window with eds open after the hub sent evs,
// reading changes with r.
func withReader(r *reader, eds []window.Editor, evs ...feed.Event) (Model, *fakeWindow) {
	m, f := withCode(eds, evs...)
	m.readChanges = r.Read
	return m, f
}

// d on a session reads its folder and shows the page in its Neovim, which
// starts as enter starts it: the page's first line, the line that names the
// session, git's lines with their files and lines, and where each change
// starts (changes requirement "d shows what changed in a session's folder",
// scenario "First d"; design.md of change 80, D 4).
func TestDShowsThePage(t *testing.T) {
	dir := t.TempDir()
	r := &reader{page: pageOf(dir)}
	ev := hubLists("a", session.StatusWorking, codePID)
	ev.CWD = dir
	m, f := withReader(r, nil, ev)
	m, msgs := stepCmd(m, keyPress("d"))
	if !strings.Contains(plain(m), "Reading the changes of name-a…") {
		t.Errorf("the list does not say that it reads:\n%s", plain(m))
	}
	m = settle(m, msgs)
	if !slices.Equal(r.read, []string{dir}) {
		t.Errorf("read %q, want %q", r.read, dir)
	}
	if len(f.shown) != 1 || f.shown[0].ID != "a" || f.nvims != 1 {
		t.Fatalf("ShowCode: %+v, %d Neovims started", f.shown, f.nvims)
	}
	if len(f.pages) != 1 || f.pages[0].ID != "a" {
		t.Fatalf("pages sent: %+v", f.pages)
	}
	p := f.pages[0].Page
	want := window.Page{
		Head:   []string{r.page.First, "The changes in " + m.shortFolder(dir) + ", where name-a works"},
		Lines:  []string{"diff --git a/a.go b/a.go", "@@ -1,2 +1,2 @@", " one", "-two", "+zwei"},
		Files:  slices.Repeat([]string{filepath.Join(dir, "a.go")}, 5),
		Rows:   []int{2, 2, 1, 2, 2},
		Kinds:  []string{"file", "place", "", "removed", "added"},
		Starts: []int{4},
	}
	if !slicesEqual(p, want) {
		t.Errorf("the page is %+v, want %+v", p, want)
	}
	if strings.Contains(plain(m), "Reading the changes") || m.note != "" {
		t.Errorf("after the page the list says:\n%s", plain(m))
	}
}

// slicesEqual says whether two pages hold the same values.
func slicesEqual(a, b window.Page) bool {
	return slices.Equal(a.Head, b.Head) && slices.Equal(a.Lines, b.Lines) && slices.Equal(a.Files, b.Files) &&
		slices.Equal(a.Rows, b.Rows) && slices.Equal(a.Kinds, b.Kinds) && slices.Equal(a.Starts, b.Starts)
}

// d on a row of open code that the hub no longer lists reads the folder of
// its Neovim and sends the page there (changes requirement "d works on every
// row with a folder").
func TestDOnOpenCode(t *testing.T) {
	r := &reader{page: pageOf(codeDir)}
	m, f := withReader(r, []window.Editor{codeOf("%1", "a", 0)})
	settle(stepCmd(m, keyPress("d")))
	if !slices.Equal(r.read, []string{codeDir}) || len(f.pages) != 1 || f.pages[0].Pane != "%1" || f.nvims != 0 {
		t.Errorf("read %q, pages %+v, %d Neovims started", r.read, f.pages, f.nvims)
	}
}

// Every listed session of this machine that works in the working tree, in a
// subfolder too, is named on the page, and none of another machine or one
// that has ended (changes requirement "The page of several sessions' folder
// says so"; OD 11).
func TestPageNamesTheSessionsOfItsFolder(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	at := func(id, cwd string) feed.Event {
		ev := hubLists(id, session.StatusWorking, 0)
		ev.CWD = cwd
		return ev
	}
	elsewhere, ended := at("e", dir), at("x", dir)
	elsewhere.Machine = "laptop-b"
	ended.Status = session.StatusExited
	r := &reader{page: pageOf(dir)}
	m, f := withReader(r, nil, at("a", dir), at("c", sub), at("b", dir), elsewhere, ended, at("o", t.TempDir()))
	m.sel = slices.IndexFunc(m.rows, func(r row) bool { return r.id == "a" })
	m = settle(stepCmd(m, keyPress("d")))
	if len(f.pages) != 1 {
		t.Fatalf("pages: %+v", f.pages)
	}
	if got, want := f.pages[0].Head[1], "The changes in "+m.shortFolder(dir)+", where name-a, name-b and name-c work"; got != want {
		t.Errorf("the page says %q, want %q", got, want)
	}
}

// Without a page d says why in the list's pane, as the reason's text with
// each control character cleaned, starts no Neovim and closes the page that
// the session's Neovim shows (changes requirements "d says why it shows no
// page" and "No page shows changes that are gone"; OD 7).
func TestDSaysWhyThereIsNoPage(t *testing.T) {
	for _, c := range []struct {
		name string
		no   changes.NoPage
		want string
	}{
		{"not git", changes.NoPage{Reason: changes.NotGit, Text: "the folder /w/one has no git, and d needs it"}, "name-a: the folder /w/one has no git, and d needs it"},
		{"nothing changed", changes.NoPage{Reason: changes.NoChanges, Text: "Nothing changed since origin/main at 1a2b3c4"}, "name-a: Nothing changed since origin/main at 1a2b3c4"},
		{"no git", changes.NoPage{Reason: changes.NoGit, Text: "d needs git, which is not on PATH"}, "name-a: d needs git, which is not on PATH"},
		{"git fails", changes.NoPage{Reason: changes.GitFailed, Text: "fatal: \x1b[31mno"}, "name-a: fatal: \ufffd[31mno"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := &reader{no: &c.no}
			for _, eds := range [][]window.Editor{nil, {codeOf("%1", "a", codePID)}} {
				m, f := withReader(r, eds, hubLists("a", session.StatusWorking, codePID))
				m = settle(stepCmd(m, keyPress("d")))
				if !strings.Contains(plain(m), c.want) || m.note != c.want {
					t.Errorf("the list says %q:\n%s", m.note, plain(m))
				}
				if len(f.shown) != 0 || f.nvims != 0 || len(f.pages) != 0 {
					t.Errorf("with no page: ShowCode %+v, %d Neovims, pages %+v", f.shown, f.nvims, f.pages)
				}
				if len(eds) != len(f.pageCloses) {
					t.Errorf("with %d Neovims %d pages were closed", len(eds), len(f.pageCloses))
				}
			}
		})
	}
}

// d on a session of another machine says where it runs and reads nothing
// (changes requirement "d says why it shows no page", scenario "Another
// machine").
func TestDOnAnotherMachine(t *testing.T) {
	r := &reader{page: pageOf(codeDir)}
	ev := hubLists("a", session.StatusWorking, codePID)
	ev.Machine = "laptop-b"
	m, f := withReader(r, nil, ev)
	m = settle(stepCmd(m, keyPress("d")))
	if want := "name-a runs on laptop-b, so its folder is not on this machine."; m.note != want {
		t.Errorf("the list says %q, want %q", m.note, want)
	}
	if r.read != nil || len(f.shown) != 0 {
		t.Errorf("read %q, ShowCode %+v", r.read, f.shown)
	}
}

// blocker is a reading that ends only when its context ends, as a git that
// never ends, and says on started that it runs.
type blocker struct{ started chan string }

func (b blocker) Read(ctx context.Context, folder string) (*changes.Page, error) {
	b.started <- folder
	<-ctx.Done()
	return nil, ctx.Err()
}

// While a reading has not come back, the list keeps answering keys and says
// that it reads; d again on the same session ends it and starts another, and
// quitting ends every reading and waits for it (changes requirement "A slow
// git leaves the window usable"; OD 6).
func TestSlowReading(t *testing.T) {
	b := blocker{started: make(chan string, 1)}
	m, _ := withCode(nil, hubLists("a", session.StatusWorking, codePID), hubLists("b", session.StatusWorking, codePID))
	m.readChanges = b.Read
	type result struct{ msgs []tea.Msg }
	pressD := func(m Model) (Model, chan result) {
		next, cmd := m.Update(keyPress("d"))
		done := make(chan result, 1)
		go func() { done <- result{dMsgs(cmd)} }()
		<-b.started
		return next.(Model), done
	}
	m, first := pressD(m)
	m = press(m, "j")
	if m.selID != "b" || !strings.Contains(plain(m), "Reading the changes of name-a…") {
		t.Errorf("after j: selected %q:\n%s", m.selID, plain(m))
	}
	m = press(m, "k")
	m, second := pressD(m)
	old := <-first // d again ended the first
	if len(old.msgs) != 1 {
		t.Fatalf("the first reading returned %v", old.msgs)
	}
	m = update(m, old.msgs[0]) // and what it returns changes nothing
	if !strings.Contains(plain(m), "Reading the changes of name-a…") || m.note != "" {
		t.Errorf("the first reading's end changed the list:\n%s", plain(m))
	}
	m.reads.end(true)
	if r := <-second; len(r.msgs) != 1 {
		t.Errorf("the second reading returned %v", r.msgs)
	}
}

// A reading that comes back while a question or the key help is shown, or
// while the focus is not in the list, changes nothing in the window; the
// list then says that it is there, and d shows it without reading again,
// also why there is no page (changes requirement "The page never takes the
// focus from where the user is"; review of #141).
func TestAReadingWaitsWhileTheUserIsElsewhere(t *testing.T) {
	for _, c := range []struct {
		name       string
		away, back func(Model, *fakeWindow) Model
	}{
		{
			"the folder question",
			func(m Model, _ *fakeWindow) Model { return press(m, "a") },
			func(m Model, _ *fakeWindow) Model { return press(m, "esc") },
		},
		{
			"the quit question",
			func(m Model, _ *fakeWindow) Model { return press(m, "q") },
			func(m Model, _ *fakeWindow) Model { return press(m, "n") },
		},
		{
			"the key help",
			func(m Model, _ *fakeWindow) Model { return press(m, "?") },
			func(m Model, _ *fakeWindow) Model { return press(m, "?") },
		},
		{
			"another area",
			func(m Model, f *fakeWindow) Model { f.elsewhere = true; return update(m, tea.BlurMsg{}) },
			func(m Model, f *fakeWindow) Model { f.elsewhere = false; return update(m, tea.FocusMsg{}) },
		},
	} {
		for _, no := range []*changes.NoPage{nil, {Reason: changes.NoChanges, Text: "Nothing changed"}} {
			t.Run(fmt.Sprintf("%s, page %v", c.name, no == nil), func(t *testing.T) {
				dir := t.TempDir()
				ev := hubLists("a", session.StatusWorking, codePID)
				ev.CWD = dir
				r := &reader{page: pageOf(dir), no: no}
				m, f := withReader(r, []window.Editor{codeOf("%1", "a", codePID)}, ev)
				m, msgs := stepCmd(m, keyPress("d"))
				m = c.away(m, f)
				before := plain(m)
				m = settle(m, msgs)
				if len(f.shown) != 0 || len(f.pages) != 0 || len(f.pageCloses) != 0 {
					t.Fatalf("while the user was elsewhere: ShowCode %+v, pages %+v, closed %+v", f.shown, f.pages, f.pageCloses)
				}
				if c.name != "another area" && plain(m) != before {
					t.Errorf("the reading changed the screen from\n%s\nto\n%s", before, plain(m))
				}
				m = c.back(m, f)
				if want := "The changes of name-a are read: d shows them."; !strings.Contains(strings.Join(strings.Fields(plain(m)), " "), want) {
					t.Errorf("the list does not say %q:\n%s", want, plain(m))
				}
				m = settle(stepCmd(m, keyPress("d")))
				if len(r.read) != 1 {
					t.Errorf("read %d times, want once", len(r.read))
				}
				if no == nil && (len(f.shown) != 1 || len(f.pages) != 1) {
					t.Errorf("after d: ShowCode %+v, pages %+v", f.shown, f.pages)
				}
				if no != nil && (m.note != "name-a: Nothing changed" || len(f.pageCloses) != 1) {
					t.Errorf("after d the list says %q and closed %+v", m.note, f.pageCloses)
				}
				if strings.Contains(plain(m), "are read") {
					t.Errorf("after d the list still says so:\n%s", plain(m))
				}
				settle(stepCmd(m, keyPress("d")))
				if len(r.read) != 2 {
					t.Errorf("d again read %d times in all, want twice", len(r.read))
				}
			})
		}
	}
}

// Outside the window d does nothing (tui requirement "Keys").
func TestDOutsideTheWindow(t *testing.T) {
	m := listed(smallW, smallH, drawn()...)
	m.readChanges = (&reader{page: pageOf(codeDir)}).Read
	if m, msgs := stepCmd(m, keyPress("d")); msgs != nil || m.reads != nil {
		t.Errorf("outside the window d started %v", msgs)
	}
}
