package tui

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// The Neovims of the window in the tests of the quit question: A holds an
// unsaved edit and answers; B is held in a prompt and does not.
var (
	editorA = window.Editor{Session: window.Session{ID: "code-a", Name: "session-a"}, Pane: "%1", Socket: "/run/nvim-1.sock"}
	editorB = window.Editor{Session: window.Session{ID: "code-b", Name: "session-b"}, Pane: "%2", Socket: "/run/nvim-2.sock"}
)

// asked is the list in a window with A and B open, after q, once A has
// answered.
func asked(t *testing.T) (Model, *fakeWindow) {
	t.Helper()
	f := &fakeWindow{
		width: smallW, code: true, editors: []window.Editor{editorA, editorB},
		unsaved: map[string][]string{editorA.Socket: {"internal/hub/hub.go"}},
	}
	m := press(inWindow(f, smallW, smallH, drawn()...), "q")
	if m.asking == nil {
		t.Fatal("q with Neovims open does not ask")
	}
	t.Cleanup(m.asking.stop)
	return update(m, m.asking.next()), f
}

// q with code open names the sessions whose code is open, each unsaved file
// with its session and each Neovim that has not answered, and asks; n
// closes the question and keeps everything (requirements "Quitting asks and
// closes everything", scenarios "An unsaved edit" and "Keep working", and
// "The quit question waits for no clock", scenario "A Neovim that does not
// answer"; task 5.2).
func TestQuitAsks(t *testing.T) {
	m, f := asked(t)
	screen := plain(m)
	for _, want := range []string{
		labelUnsaved + "\n  internal/hub/hub.go in session-a\n\n" +
			labelNoAnswer + "\n  session-b\n\n" +
			labelOpen + "\n  session-a\n  session-b",
		questionPrompt,
	} {
		if !strings.Contains(stripRight(screen), want) {
			t.Errorf("the question does not show %q:\n%s", want, screen)
		}
	}
	q := m.asking
	kept := press(m, "n")
	if kept.asking != nil || kept.closing || f.closed > 0 || len(f.ends) > 0 {
		t.Errorf("n does not keep everything: asking %v, closing %v, closed %v", kept.asking, kept.closing, f.closed)
	}
	if strings.Contains(plain(kept), questionPrompt) {
		t.Errorf("the question is still shown after n:\n%s", plain(kept))
	}
	if q.ctx.Err() == nil {
		t.Error("n leaves the ask of the Neovim held in a prompt waiting")
	}
	if late := update(kept, answerMsg{q: q, socket: editorB.Socket}); late.asking != nil {
		t.Error("an answer to a closed question opens it again")
	}
}

// ending is the list after y in asked: the question's asks ended, and the
// ends of A and B not yet run; it returns them.
func ending(t *testing.T) (Model, *fakeWindow, []tea.Cmd) {
	t.Helper()
	m, f := asked(t)
	next, cmd := m.Update(keyPress(yes))
	m = next.(Model)
	if !m.closing || cmd == nil {
		t.Fatal("y does not end the Neovims")
	}
	if m.asking.ctx.Err() == nil {
		t.Error("y leaves the ask of the Neovim held in a prompt waiting")
	}
	batch, ok := cmd().(tea.BatchMsg)
	if !ok || len(batch) != len(f.editors) {
		t.Fatalf("y gives %v, want one end for each Neovim", batch)
	}
	return m, f, batch
}

// y ends A, which answered, and B, which did not and so may wait in a prompt,
// each by itself, and quits only once both have ended; the list's pane names
// those not ended yet, and the list then closes the window (requirements
// "Quitting lets each Neovim end by itself", scenario "A Neovim in a prompt
// ends by itself", and "The quit question waits for no clock").
func TestQuitYesEndsEach(t *testing.T) {
	m, f, ends := ending(t)
	if screen := stripRight(plain(m)); !strings.Contains(screen, labelNotEnded+"\n  session-a\n  session-b\n\n"+closingPrompt) ||
		strings.Contains(screen, questionPrompt) {
		t.Errorf("after y, the pane does not name both as not ended yet:\n%s", screen)
	}
	got := []tea.Msg{ends[0](), ends[1]()}
	if want := []endCall{{editorA, false}, {editorB, true}}; !slices.Equal(f.ends, want) {
		t.Errorf("End is called with %v, want %v", f.ends, want)
	}
	next, cmd := m.Update(got[0])
	m = next.(Model)
	if cmd != nil {
		t.Error("the list quits while B has not ended")
	}
	if names, _ := partOf(plain(m), labelNotEnded); !slices.Equal(names, []string{"session-b"}) {
		t.Errorf("once A has ended, the pane names %q as not ended yet, want session-b:\n%s", names, plain(m))
	}
	next, cmd = m.Update(got[1])
	if cmd == nil || !reflect.DeepEqual(cmd(), tea.Quit()) {
		t.Fatal("the list does not quit once both have ended")
	}
	if err := next.(Model).finish(); err != nil || f.closed != 1 {
		t.Errorf("after quitting, Close is called %d times (%v), want once", f.closed, err)
	}
}

// While a Neovim has not ended, y quits at once and the list then closes the
// window, which kills it; any other key changes nothing (requirement
// "Quitting lets each Neovim end by itself", scenario "A Neovim that hangs").
func TestQuitYesWhileEnding(t *testing.T) {
	m, f, _ := ending(t)
	before := plain(m)
	for _, k := range []string{"n", "q", "ctrl+c", "enter", "ctrl+l"} {
		next, cmd := m.Update(keyPress(k))
		if cmd != nil || !next.(Model).closing || plain(next.(Model)) != before {
			t.Errorf("%s while the Neovims end changes something:\n%s", k, plain(next.(Model)))
		}
	}
	if f.focused > 0 || f.closed > 0 {
		t.Errorf("keys while ending focus the code %d times and close %d times", f.focused, f.closed)
	}
	next, cmd := m.Update(keyPress(yes))
	if cmd == nil || !reflect.DeepEqual(cmd(), tea.Quit()) {
		t.Fatal("y while the Neovims end does not quit")
	}
	if err := next.(Model).finish(); err != nil || f.closed != 1 {
		t.Errorf("after quitting, Close is called %d times (%v), want once", f.closed, err)
	}
}

// q quits at once in the window when no Neovim runs (requirement "Quitting
// asks and closes everything", scenario "Nothing open").
func TestQuitNothingOpen(t *testing.T) {
	m := inWindow(&fakeWindow{width: smallW}, smallW, smallH, drawn()...)
	for _, k := range []string{"q", "ctrl+c"} {
		next, cmd := m.Update(keyPress(k))
		if cmd == nil || !reflect.DeepEqual(cmd(), tea.Quit()) || next.(Model).asking != nil {
			t.Errorf("%s with nothing open does not quit at once", k)
		}
	}
}

// Without a list from the hub, the question takes the place of the body.
func TestQuitAsksWithoutList(t *testing.T) {
	f := &fakeWindow{width: smallW, editors: []window.Editor{editorB}}
	m := Model{home: home, clock: clockAt(now), win: f}
	m = press(update(update(m, tea.WindowSizeMsg{Width: smallW, Height: smallH}), stateMsg(noDaemon)), "q")
	t.Cleanup(m.asking.stop)
	if screen := plain(m); !strings.Contains(screen, questionPrompt) || !strings.Contains(screen, "session-b") {
		t.Errorf("the question is not shown without a list:\n%s", screen)
	}
}

// manyAsked is the list in a pane w by h beside code, after q, with twelve
// sessions open: nine hold three unsaved files each, two do not answer and
// one has nothing unsaved. It returns the names that each part of the
// question must give, or count.
func manyAsked(t *testing.T, w, h int) (Model, map[string][]string) {
	t.Helper()
	const open, withFiles, held, files = 12, 9, 2, 3
	f := &fakeWindow{width: smallW, code: true, unsaved: map[string][]string{}}
	want := map[string][]string{}
	for i := range open {
		e := window.Editor{Session: window.Session{ID: fmt.Sprintf("s%02d", i), Name: fmt.Sprintf("s%02d", i)}, Pane: fmt.Sprintf("%%%d", i), Socket: fmt.Sprintf("/run/nvim-%d.sock", i)}
		f.editors = append(f.editors, e)
		want[labelOpen] = append(want[labelOpen], e.Name)
		switch {
		case i < withFiles:
			for n := range files {
				name := fmt.Sprintf("f%d.go", n)
				f.unsaved[e.Socket] = append(f.unsaved[e.Socket], name)
				want[labelUnsaved] = append(want[labelUnsaved], name+" in "+e.Name)
			}
		case i < withFiles+held:
			want[labelNoAnswer] = append(want[labelNoAnswer], e.Name)
		default:
			f.unsaved[e.Socket] = nil
		}
	}
	m := press(inWindow(f, w, h, drawn()...), "q")
	t.Cleanup(m.asking.stop)
	for range open - held {
		m = update(m, m.asking.next())
	}
	return m, want
}

// partOf reads the part label of the quit question on screen: the names it
// gives and how many more it counts.
func partOf(screen, label string) (names []string, more int) {
	lines := strings.Split(stripRight(screen), "\n")
	i := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, label) })
	if i < 0 {
		return nil, 0
	}
	if n, ok := strings.CutPrefix(lines[i], label+": "); ok {
		more, _ = strconv.Atoi(n)
		return nil, more
	}
	for _, l := range lines[i+1:] {
		item, ok := strings.CutPrefix(l, itemIndent)
		if !ok {
			break
		}
		if n, ok := strings.CutPrefix(item, "… and "); ok {
			more, _ = strconv.Atoi(strings.TrimSuffix(n, " more"))
			break
		}
		names = append(names, item)
	}
	return names, more
}

// However small the list's pane is, y quits only where the question names or
// counts every unsaved file, every Neovim that has not answered and every
// open session, the unsaved files first; where it cannot, it does not ask,
// and y keeps everything. In a terminal of 80 by 24, whose list beside code
// is at most 26 by 22, it asks (requirement "The quit question leaves
// nothing out"; issue #79, "names the file").
func TestQuitNamesOrCountsAll(t *testing.T) {
	const w, h80x24, tall = smallW / thirds, 22, 60
	for h := 1; h <= tall; h++ {
		m, want := manyAsked(t, w, h)
		screen := plain(m)
		_, cmd := m.Update(keyPress(yes))
		quits := cmd != nil
		if h >= h80x24 && !quits {
			t.Errorf("%d lines: y does not quit:\n%s", h, screen)
		}
		if !quits {
			continue
		}
		if !strings.Contains(strings.Join(strings.Fields(screen), " "), questionPrompt) {
			t.Errorf("%d lines: y quits, but the question's keys are not shown:\n%s", h, screen)
		}
		for label, all := range want {
			names, more := partOf(screen, label)
			if len(names)+more != len(all) {
				t.Errorf("%d lines: %q names %d and counts %d of %d:\n%s", h, label, len(names), more, len(all), screen)
			}
			if !slices.Equal(names, all[:min(len(names), len(all))]) {
				t.Errorf("%d lines: %q names %q, want the first of %q", h, label, names, all)
			}
		}
		if u, n, o := strings.Index(screen, labelUnsaved), strings.Index(screen, labelNoAnswer), strings.Index(screen, labelOpen); u > n || n > o {
			t.Errorf("%d lines: unsaved at %d, not answered at %d, open at %d, want this order", h, u, n, o)
		}
		if names, more := partOf(screen, labelUnsaved); h >= h80x24 && more > 0 && len(names) == 0 {
			t.Errorf("%d lines: no unsaved file is named:\n%s", h, screen)
		}
	}
}

// A question that fits stays in the place of the details, below the list;
// one that does not takes the list's whole pane.
func TestQuitQuestionPlace(t *testing.T) {
	small, _ := asked(t)
	if screen := plain(small); !strings.Contains(screen, title) || !strings.Contains(screen, "squash-fix") {
		t.Errorf("a short question hides the list:\n%s", screen)
	}
	many, _ := manyAsked(t, smallW/thirds, smallH)
	if screen := plain(many); strings.Contains(screen, title) || !strings.HasPrefix(screen, labelUnsaved) {
		t.Errorf("a long question does not take the whole pane:\n%s", screen)
	}
}

// clocks are the calls that wait a fixed time.
var clocks = map[string][]string{
	"time":    {"Sleep", "After", "AfterFunc", "NewTimer", "Tick", "NewTicker"},
	"context": {"WithTimeout", "WithDeadline", "WithTimeoutCause", "WithDeadlineCause"},
	"tea":     {"Tick", "Every"},
}

// No code of the list or of the window waits a fixed time (requirement "The
// quit question waits for no clock"; task 5.2).
func TestNoClock(t *testing.T) {
	for _, dir := range []string{".", filepath.Join("..", "window")} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range files {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok {
					if pkg, ok := sel.X.(*ast.Ident); ok && slices.Contains(clocks[pkg.Name], sel.Sel.Name) {
						t.Errorf("%s calls %s.%s", name, pkg.Name, sel.Sel.Name)
					}
				}
				return true
			})
		}
	}
}

// stripRight is s without the spaces at the end of each line.
func stripRight(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}
