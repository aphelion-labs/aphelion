package tui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// The Neovims of the window in the tests of the quit question: A holds an
// unsaved edit and answers; B is held in a prompt and does not.
var (
	editorA = window.Editor{Name: "session-a", Socket: "/run/nvim-1.sock"}
	editorB = window.Editor{Name: "session-b", Socket: "/run/nvim-2.sock"}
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
		labelOpen + "\n  session-a\n  session-b",
		labelUnsaved + "\n  internal/hub/hub.go in session-a",
		labelNoAnswer + "\n  session-b",
		questionPrompt,
	} {
		if !strings.Contains(stripRight(screen), want) {
			t.Errorf("the question does not show %q:\n%s", want, screen)
		}
	}
	q := m.asking
	kept := press(m, "n")
	if kept.asking != nil || kept.closing || len(f.closed) > 0 {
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

// y quits even though B has not answered; the list then closes A, which
// answered, and B, which did not (requirement "The quit question waits for
// no clock"; task 5.2).
func TestQuitYes(t *testing.T) {
	m, _ := asked(t)
	next, cmd := m.Update(keyPress(yes))
	m = next.(Model)
	if cmd == nil || !reflect.DeepEqual(cmd(), tea.Quit()) || !m.closing {
		t.Fatal("y does not quit")
	}
	m.asking.stop()
	answered, others := m.asking.split()
	if !slices.Equal(answered, []window.Editor{editorA}) || !slices.Equal(others, []window.Editor{editorB}) {
		t.Errorf("answered %v and others %v, want A and B", answered, others)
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

// The quit question has the room it is given, and its keys stay.
func TestQuitQuestionCut(t *testing.T) {
	m, _ := asked(t)
	for room := 1; room < len(m.questionLines(smallW, smallH)); room++ {
		got := m.questionLines(smallW, room)
		if len(got) != room || got[len(got)-1] != questionPrompt {
			t.Errorf("room %d: %q", room, got)
		}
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
