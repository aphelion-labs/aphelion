package tui

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"regexp"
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
		unsavedLabel + "\n  " + unsavedItem("internal/hub/hub.go", "session-a") + "\n\n" +
			labelNoAnswer + "\n  session-b\n\n" +
			labelOpen + "\n  session-a\n  session-b\n\n" +
			yes + spaces(len(otherKey)-len(yes)) + keyGap + quitLoseOne + "\n" + asksKeys,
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
	if strings.Contains(plain(kept), asksKeys) {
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
// end of A, the first Neovim to end, not yet run; it returns it.
func ending(t *testing.T) (Model, *fakeWindow, tea.Cmd) {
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
	return m, f, cmd
}

// endsNext runs end, the end of one Neovim, gives the list what it returns,
// and returns the list and the end of the next Neovim, or nil.
func endsNext(t *testing.T, m Model, end tea.Cmd) (Model, tea.Cmd) {
	t.Helper()
	msg := end()
	if _, ok := msg.(endedMsg); !ok {
		t.Fatalf("an end returns %v, want an endedMsg", msg)
	}
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

// notEnded reads the part "Not ended yet" and the last line of the list's
// pane.
func notEnded(m Model) (names []string, last string) {
	names, _ = partOf(plain(m), labelNotEnded)
	lines := strings.Split(strings.TrimRight(stripRight(plain(m)), "\n"), "\n")
	return names, strings.TrimSpace(lines[len(lines)-1])
}

// y ends A, which answered, and then B, which did not and so may wait in a
// prompt, each by itself and each only once the one before has ended, and
// quits once both have ended; the list's pane names those not ended yet in
// that order and the session of the one y would end, and the list then
// closes the window (requirements "Quitting lets each Neovim end by
// itself", scenario "A Neovim in a prompt ends by itself", "Neovims end one
// after another" and "The quit question waits for no clock").
func TestQuitYesEndsEach(t *testing.T) {
	m, f, end := ending(t)
	if names, last := notEnded(m); !slices.Equal(names, []string{"session-a", "session-b"}) || last != "y ends session-a now" {
		t.Errorf("after y, the pane names %q as not ended yet and ends with %q:\n%s", names, last, plain(m))
	}
	if strings.Contains(plain(m), asksKeys) {
		t.Errorf("after y, the question's keys are still shown:\n%s", plain(m))
	}
	if len(f.ends) > 0 {
		t.Errorf("End is called before the list ran its first end: %v", f.ends)
	}
	m, end = endsNext(t, m, end)
	if want := []endCall{{editorA, false}}; !slices.Equal(f.ends, want) {
		t.Errorf("End is called with %v, want %v", f.ends, want)
	}
	if end == nil {
		t.Fatal("once A has ended, the list does not end B")
	}
	if names, last := notEnded(m); !slices.Equal(names, []string{"session-b"}) || last != "y ends session-b now" {
		t.Errorf("once A has ended, the pane names %q and ends with %q:\n%s", names, last, plain(m))
	}
	m, end = endsNext(t, m, end)
	if want := []endCall{{editorA, false}, {editorB, true}}; !slices.Equal(f.ends, want) {
		t.Errorf("End is called with %v, want %v", f.ends, want)
	}
	if end == nil || !reflect.DeepEqual(end(), tea.Quit()) {
		t.Fatal("the list does not quit once both have ended")
	}
	// The list draws itself once more as it quits, and a y may still come.
	if screen := plain(m); strings.Contains(screen, labelNotEnded) {
		t.Errorf("once both have ended, the pane names some as not ended yet:\n%s", screen)
	}
	if _, cmd := m.Update(keyPress(yes)); cmd != nil || len(f.kills) > 0 {
		t.Errorf("y once both have ended kills %v", f.kills)
	}
	if err := m.finish(); err != nil || f.closed != 1 || len(f.kills) > 0 {
		t.Errorf("after quitting, Close is called %d times (%v) and Kill %v, want Close once", f.closed, err, f.kills)
	}
}

// Those that answered end first, then those that did not, each in the order
// of the question: here A, which answered, before B, which the question
// names first (requirement "Neovims end one after another").
func TestQuitAnsweredEndFirst(t *testing.T) {
	f := &fakeWindow{
		width: smallW, code: true, editors: []window.Editor{editorB, editorA},
		unsaved: map[string][]string{editorA.Socket: nil},
	}
	m := press(inWindow(f, smallW, smallH, drawn()...), "q")
	t.Cleanup(m.asking.stop)
	m = update(m, m.asking.next())
	next, end := m.Update(keyPress(yes))
	m = next.(Model)
	if names, last := notEnded(m); !slices.Equal(names, []string{"session-a", "session-b"}) || last != "y ends session-a now" {
		t.Errorf("after y, the pane names %q and ends with %q, want A first:\n%s", names, last, plain(m))
	}
	m, end = endsNext(t, m, end)
	endsNext(t, m, end)
	if want := []endCall{{editorA, false}, {editorB, true}}; !slices.Equal(f.ends, want) {
		t.Errorf("End is called with %v, want %v", f.ends, want)
	}
}

// While a Neovim has not ended, y kills only that one, by its process; its
// end then returns, the next ends by itself, and y kills only that one in
// turn; any other key changes nothing (requirements "Quitting lets each
// Neovim end by itself", scenario "A Neovim that hangs", and "Neovims end
// one after another").
func TestQuitYesWhileEnding(t *testing.T) {
	m, f, end := ending(t)
	before := plain(m)
	for _, k := range []string{"n", "q", "ctrl+c", "enter", "ctrl+l"} {
		next, cmd := m.Update(keyPress(k))
		if cmd != nil || !next.(Model).closing || plain(next.(Model)) != before {
			t.Errorf("%s while the Neovims end changes something:\n%s", k, plain(next.(Model)))
		}
	}
	if f.focused > 0 || f.closed > 0 || len(f.kills) > 0 {
		t.Errorf("keys while ending focus the code %d times, close %d times and kill %v", f.focused, f.closed, f.kills)
	}
	next, cmd := m.Update(keyPress(yes))
	m = next.(Model)
	if cmd != nil || !slices.Equal(f.kills, []window.Editor{editorA}) {
		t.Fatalf("y while A ends kills %v and gives %v, want A killed and nothing more", f.kills, cmd)
	}
	m, end = endsNext(t, m, end) // A's end returns once it is killed
	if end == nil {
		t.Fatal("once A is killed, B does not end")
	}
	next, cmd = m.Update(keyPress(yes))
	m = next.(Model)
	if cmd != nil || !slices.Equal(f.kills, []window.Editor{editorA, editorB}) {
		t.Errorf("y while B ends kills %v, want A and then B", f.kills)
	}
	if m, end = endsNext(t, m, end); end == nil || !reflect.DeepEqual(end(), tea.Quit()) {
		t.Fatal("the list does not quit once both have ended")
	}
	if want := []endCall{{editorA, false}, {editorB, true}}; !slices.Equal(f.ends, want) {
		t.Errorf("End is called with %v, want %v", f.ends, want)
	}
	if err := m.finish(); err != nil || f.closed != 1 {
		t.Errorf("after quitting, Close is called %d times (%v), want once", f.closed, err)
	}
}

// When y cannot kill the Neovim being ended, the list quits and then closes
// the window, which kills each Neovim still there (requirement "Nothing of
// the window runs after quitting").
func TestQuitKillFails(t *testing.T) {
	m, f, _ := ending(t)
	f.killErr = errors.New("tmux failed")
	next, cmd := m.Update(keyPress(yes))
	if cmd == nil || !reflect.DeepEqual(cmd(), tea.Quit()) {
		t.Fatal("y does not quit when the kill fails")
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
	if screen := plain(m); !strings.Contains(screen, asksKeys) || !strings.Contains(screen, "session-b") {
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
				want[labelUnsaved] = append(want[labelUnsaved], unsavedItem(name, e.Name))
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
	lines := labelsJoined(strings.Split(stripRight(screen), "\n"))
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

// counted ends a label that counts a part's items.
var counted = regexp.MustCompile(`: [0-9]+$`)

// labelsJoined is lines with each label of the quit question on one line,
// where a narrow pane wraps it, and without the badge's padding and icon.
func labelsJoined(lines []string) []string {
	var out []string
	open := false // the last line is a label that goes on
	for _, l := range lines {
		label := l != "" && !strings.HasPrefix(l, itemIndent)
		l = strings.TrimSpace(strings.TrimPrefix(l, chipPad+iconLoss+iconGap))
		switch {
		case label && open:
			out[len(out)-1] += " " + l
		case label:
			out = append(out, l)
		default:
			out = append(out, l)
			if l != "" {
				out[len(out)-1] = itemIndent + l
			}
		}
		open = label && !counted.MatchString(out[len(out)-1]) && !slices.Contains(
			[]string{labelUnsaved, labelNoAnswer, labelAgents, labelOpen, labelNotEnded}, out[len(out)-1])
	}
	return out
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
		if !strings.Contains(strings.Join(strings.Fields(screen), " "), asksKeys) {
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
	small = update(small, tea.WindowSizeMsg{Width: smallW, Height: largeH})
	if screen := plain(small); !strings.Contains(screen, "review-53") || !strings.Contains(screen, "squash-fix") {
		t.Errorf("a short question hides the list:\n%s", screen)
	}
	many, _ := manyAsked(t, smallW/thirds, smallH)
	if screen := stripRight(plain(many)); !strings.HasPrefix(screen, chipPad+iconLoss+iconGap) {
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

// asksKeys is the line of the question's other key, while it asks, and
// unsavedLabel the label of the unsaved files, as drawn without styles.
const (
	asksKeys     = otherKey + keyGap + stay
	unsavedLabel = chipPad + iconLoss + iconGap + labelUnsaved
)

// unsavedItem is the item of the unsaved file f of the session name, after
// itemIndent.
func unsavedItem(f, name string) string {
	return iconUnsaved + iconGap + f + colGap + fmt.Sprintf(unsavedIn, name)
}

// stripRight is s without the margin at the start of each line, where a
// question has it, and the spaces at its end.
func stripRight(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(strings.TrimPrefix(l, margin), " ")
	}
	return strings.Join(lines, "\n")
}

// While a question is shown, the key line names its keys and no others, in
// one word each: y and any other key for the quit question, y alone while
// the Neovims end, and enter and esc for the folder question; once it
// closes, the list's own keys again (requirement "One line shows aphelion's
// keys", scenario "A question"; window-look requirement "The key line tells
// keys and words apart", scenarios "The quit question" and "The folder
// question"; task 6.1 of change 125).
func TestQuestionKeys(t *testing.T) {
	m, f := asked(t)
	if want := []window.Item{{Keys: "y", Does: "quit"}, {Keys: "any other key", Does: "stay"}}; !slices.Equal(f.asked, want) {
		t.Errorf("the quit question's key line names %q, want %q", f.asked, want)
	}
	m = press(m, "n")
	if f.asked != nil {
		t.Errorf("after the quit question the key line names %q, want the list's keys", f.asked)
	}
	m = press(m, "a")
	if want := []window.Item{{Keys: "enter", Does: "start"}, {Keys: "esc", Does: "cancel"}}; !slices.Equal(f.asked, want) {
		t.Errorf("the folder question's key line names %q, want %q", f.asked, want)
	}
	press(m, "esc")
	if f.asked != nil {
		t.Errorf("after the folder question the key line names %q, want the list's keys", f.asked)
	}

	_, f, _ = ending(t)
	if want := []window.Item{{Keys: "y", Does: "end now"}}; !slices.Equal(f.asked, want) {
		t.Errorf("while the Neovims end the key line names %q, want %q", f.asked, want)
	}
}
