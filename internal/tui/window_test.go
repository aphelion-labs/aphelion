package tui

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// shownCode is one call of ShowCode.
type shownCode struct {
	window.Session
	listW int
}

// fakeWindow stands for the window's tmux side: it reports a window width
// wide with or without code, and records what the list asks of it.
type fakeWindow struct {
	width   int
	code    bool
	zoomed  bool
	fits    []int
	shown   []shownCode
	focused int             // calls of FocusCode
	toAgent int             // calls of FocusAgent
	hides   int             // calls of Hide
	jumps   []window.Screen // the screen before each call of RecordJump
	// steps: the steps for alt-z, the latest last (NextStep); undone: each
	// call of Undo.
	steps, undone []window.Undone
	colours       []window.Colours // the styles of each call of Colours
	asked         []window.Item    // the question's keys of the last call of AskKeys
	editors       []window.Editor
	// unsaved is each Neovim's answer by socket; one without an answer is
	// held in a prompt and answers only when the question closes.
	unsaved map[string][]string
	ends    []endCall       // each call of End
	kills   []window.Editor // each call of Kill
	killErr error           // what Kill and KillAgent return
	closed  int             // calls of Close
	// bars: the title bar each pane has, the list's under listBarKey, and
	// barCalls the calls of SetBar and SetListBar.
	bars     map[string]window.Bar
	barCalls int
	grounds  map[string]window.Style // the style of each agent's pane (SetGround)
	agents   []window.Agent
	starts   []startCall // each call of StartAgent
	evened   int         // calls of EvenAgent
	agentAt  []string    // the session of each call of ShowAgent
	wholes   int         // calls of Whole
	zooms    int         // calls of ZoomList
	said     []string    // each text of Say
	// agentEnds and agentKills: each call of EndAgent and of KillAgent.
	agentEnds, agentKills []window.Agent
	// restarts: each call of RestartAgent; putAway: the pane of each call
	// of PutAway.
	restarts []startCall
	putAway  []string
	// front: what stands beside the list; nvims: how many Neovims ShowCode
	// and RestartAgent started; exits: how many ends of a pane AwaitPaneExit
	// has still to tell of.
	front beside
	nvims int
	exits int
	// palette: what Palette says.
	palette bool
	// pages: each call of ShowChanges; pageCloses: the Neovim of each
	// call of CloseChanges.
	pages    []pageCall
	selected []bool // each call of SelectedRow
	// elsewhere: the focus is not in the list (ListActive).
	elsewhere  bool
	pageCloses []window.Editor
	// cols and last: the sessions on screen and the one used last, when a
	// test gives them (Screen); besides: each call of ShowCodeBeside and
	// ShowAgentBeside; needs: what each Neovim answers, by pane (Need).
	cols    []window.Column
	last    int
	moves   int // of the focus (Screen)
	besides []shownCode
	needs   map[string]int
}

// beside is what stands beside the list: the panes of the code and of the
// agent, "" for none, and which of the two has the focus.
type beside struct{ code, agent, focus string }

// show puts the panes of session id beside the list, with the focus in
// focus.
func (f *fakeWindow) show(id, focus string) {
	f.front = beside{focus: focus}
	for _, e := range f.editors {
		if e.ID == id {
			f.front.code = e.Pane
		}
	}
	for _, a := range f.agents {
		if a.ID == id {
			f.front.agent = a.Pane
		}
	}
	f.code = true
}

// newCode starts a Neovim for ses.
func (f *fakeWindow) newCode(ses window.Session) {
	f.nvims++
	f.editors = append(f.editors, window.Editor{Session: ses, Pane: "%n" + strconv.Itoa(f.nvims)})
}

func (f *fakeWindow) ShowAgent(id string, _ int) error {
	f.agentAt = append(f.agentAt, id)
	f.show(id, "agent")
	return nil
}

func (f *fakeWindow) Whole() error {
	f.wholes++
	f.zoomed = false
	return nil
}

func (f *fakeWindow) ZoomList() error {
	f.zooms++
	f.zoomed = true
	return nil
}

func (f *fakeWindow) Say(text string) error {
	f.said = append(f.said, text)
	return nil
}

// startCall is one call of StartAgent.
type startCall struct {
	window.Session
	argv  []string
	listW int
}

// fakeAgentPid is the process of the first agent that the fake window
// starts; each next one has the next number.
const fakeAgentPid = 4101

func (f *fakeWindow) StartAgent(ses window.Session, argv []string, listW int) error {
	f.starts = append(f.starts, startCall{ses, argv, listW})
	pane := "%a" + strconv.Itoa(len(f.starts))
	ses = ses.InPane(pane)
	f.agents = append(f.agents, window.Agent{Session: ses, Pane: pane, Pid: fakeAgentPid + len(f.starts) - 1})
	f.editors = append(f.editors, window.Editor{Session: ses, Pane: "%c" + strconv.Itoa(len(f.starts))})
	f.show(ses.ID, "agent")
	return nil
}

func (f *fakeWindow) RestartAgent(a window.Agent, ses window.Session, argv []string, listW int) error {
	f.restarts = append(f.restarts, startCall{ses, argv, listW})
	i := slices.IndexFunc(f.agents, func(o window.Agent) bool { return o.Pane == a.Pane })
	ses = ses.InPane(a.Pane)
	f.agents[i] = window.Agent{Session: ses, Pane: a.Pane, Pid: fakeAgentPid + len(f.starts) + len(f.restarts)}
	if e := slices.IndexFunc(f.editors, func(e window.Editor) bool { return e.ID == a.ID }); e >= 0 {
		f.editors[e].ID = ses.ID
	} else {
		f.newCode(ses)
	}
	f.show(ses.ID, "agent")
	return nil
}

func (f *fakeWindow) PutAway(a window.Agent) error {
	f.putAway = append(f.putAway, a.Pane)
	f.agents = slices.DeleteFunc(f.agents, func(o window.Agent) bool { return o.Pane == a.Pane })
	if f.front.agent == a.Pane {
		f.front = beside{}
		f.code = false
	}
	return nil
}

func (f *fakeWindow) Agents() ([]window.Agent, error) {
	return slices.Clone(f.agents), nil
}

func (f *fakeWindow) AssignAgent(a window.Agent, ses window.Session) error {
	i := slices.IndexFunc(f.agents, func(o window.Agent) bool { return o.Pane == a.Pane })
	f.agents[i].Session = ses
	return nil
}

// AwaitPaneExit and AwaitAgent tell of an end that has come, and else say
// that the window no longer answers, so that a list with the fake waits for
// nothing; a test asks them again once something has ended, or sends the
// messages itself.
func (f *fakeWindow) AwaitPaneExit() error {
	if f.exits == 0 {
		return errors.New("no window")
	}
	f.exits--
	return nil
}

func (f *fakeWindow) AwaitAgent(a window.Agent) error {
	if slices.ContainsFunc(f.agents, func(o window.Agent) bool { return o.Pane == a.Pane && o.Dead }) {
		return nil
	}
	return errors.New("no window")
}

func (f *fakeWindow) EvenAgent() error {
	f.evened++
	return nil
}

// endCall is one call of End.
type endCall struct {
	window.Editor
	waits bool
}

func (f *fakeWindow) Editors() ([]window.Editor, error) { return slices.Clone(f.editors), nil }

func (f *fakeWindow) Assign(e window.Editor, ses window.Session) error {
	i := slices.IndexFunc(f.editors, func(o window.Editor) bool { return o.Pane == e.Pane })
	f.editors[i].Session = ses
	return nil
}

func (f *fakeWindow) SetBar(pane string, b window.Bar) error {
	if f.bars == nil {
		f.bars = map[string]window.Bar{}
	}
	f.bars[pane] = b
	f.barCalls++
	return nil
}

func (f *fakeWindow) SetListBar(b window.Bar) error { return f.SetBar(listBarKey, b) }

func (f *fakeWindow) SetGround(pane string, st window.Style) error {
	if f.grounds == nil {
		f.grounds = map[string]window.Style{}
	}
	f.grounds[pane] = st
	return nil
}

func (f *fakeWindow) Unsaved(ctx context.Context, sock string) ([]string, error) {
	if files, ok := f.unsaved[sock]; ok {
		return files, nil
	}
	<-ctx.Done()
	return nil, ctx.Err()
}

// pageCall is one call of ShowChanges.
type pageCall struct {
	window.Editor
	window.Page
}

func (f *fakeWindow) ShowChanges(_ context.Context, e window.Editor, p window.Page) error {
	f.pages = append(f.pages, pageCall{e, p})
	return nil
}

func (f *fakeWindow) ListActive() (bool, error) { return !f.elsewhere, nil }

func (f *fakeWindow) CloseChanges(_ context.Context, e window.Editor) error {
	f.pageCloses = append(f.pageCloses, e)
	return nil
}

func (f *fakeWindow) End(e window.Editor, waits bool) { f.ends = append(f.ends, endCall{e, waits}) }

func (f *fakeWindow) Kill(e window.Editor) error {
	f.kills = append(f.kills, e)
	return f.killErr
}

func (f *fakeWindow) EndAgent(a window.Agent) { f.agentEnds = append(f.agentEnds, a) }

func (f *fakeWindow) KillAgent(a window.Agent) error {
	f.agentKills = append(f.agentKills, a)
	return f.killErr
}

func (f *fakeWindow) Close() error {
	f.closed++
	return nil
}

func (f *fakeWindow) Layout() (int, bool, bool, error) { return f.width, f.code, f.zoomed, nil }

func (f *fakeWindow) FocusCode() error {
	f.focused++
	return nil
}

func (f *fakeWindow) FocusAgent() error {
	f.toAgent++
	return nil
}

func (f *fakeWindow) Tidy(window.Screen) error { return nil }

func (f *fakeWindow) Hide(int) error {
	f.hides++
	return nil
}

func (f *fakeWindow) RecordJump(before window.Screen) error {
	f.jumps = append(f.jumps, before)
	return nil
}

// NextStep returns the last of steps, the latest, and drops those that
// exited says ended, by the session of the column it would bring back.
func (f *fakeWindow) NextStep(ended func(id string) bool) (window.Undone, bool, error) {
	for len(f.steps) > 0 && ended(f.steps[len(f.steps)-1].Before.ID) {
		f.steps = f.steps[:len(f.steps)-1]
	}
	if len(f.steps) == 0 {
		return window.Undone{}, false, nil
	}
	return f.steps[len(f.steps)-1], true, nil
}

func (f *fakeWindow) Undo(u window.Undone, _ int) error {
	f.undone = append(f.undone, u)
	f.steps = f.steps[:len(f.steps)-1]
	return nil
}

func (f *fakeWindow) Palette() (bool, error) { return f.palette, nil }

func (f *fakeWindow) AwaitClients() error { return errors.New("no window") }

func (f *fakeWindow) AwaitFocus() error { return errors.New("no window") }

func (f *fakeWindow) Colours(c window.Colours) error {
	f.colours = append(f.colours, c)
	return nil
}

func (f *fakeWindow) AskKeys(its []window.Item) error {
	f.asked = its
	return nil
}

func (f *fakeWindow) SelectedRow(yes bool) error {
	f.selected = append(f.selected, yes)
	return nil
}

func (f *fakeWindow) ShowCode(ses window.Session, listW int) error {
	f.shown = append(f.shown, shownCode{ses, listW})
	if !slices.ContainsFunc(f.editors, func(e window.Editor) bool { return e.ID == ses.ID }) {
		f.newCode(ses)
	}
	f.show(ses.ID, "code")
	return nil
}

// Screen is what stands beside the list as one column, or the columns of
// cols with the one of last used last when a test gives them.
func (f *fakeWindow) Screen() (window.Screen, error) {
	sc := window.Screen{Width: f.width, List: "%0", Focus: "%0", Columns: f.cols, Last: f.last, Moves: strconv.Itoa(f.moves)}
	if f.elsewhere {
		sc.Focus = "%elsewhere"
	}
	if f.cols == nil {
		sc.Last = -1
		if c := (window.Column{Code: f.front.code, Agent: f.front.agent}); c.Code != "" || c.Agent != "" {
			for _, e := range f.editors {
				if e.Pane == c.Code {
					c.ID = e.ID
				}
			}
			for _, a := range f.agents {
				if a.Pane == c.Agent {
					c.ID = a.ID
				}
			}
			sc.Columns, sc.Last = []window.Column{c}, 0
		}
	}
	for i := range sc.Columns {
		if i == sc.Last {
			sc.Used = append([]int{i}, sc.Used...)
		} else {
			sc.Used = append(sc.Used, i)
		}
	}
	return sc, nil
}

// ShowCodeBeside and ShowAgentBeside record the session they show, which then
// stands right of the session used last.
func (f *fakeWindow) ShowCodeBeside(ses window.Session, listW int) error {
	f.besides = append(f.besides, shownCode{ses, listW})
	return nil
}

func (f *fakeWindow) ShowAgentBeside(id string, listW int) error {
	f.besides = append(f.besides, shownCode{window.Session{ID: id}, listW})
	return nil
}

// Need answers what needs holds for the pane of e, and else waits until ctx
// ends, as a Neovim that does not answer.
func (f *fakeWindow) Need(ctx context.Context, e window.Editor) (int, error) {
	if n, ok := f.needs[e.Pane]; ok {
		return n, nil
	}
	<-ctx.Done()
	return 0, ctx.Err()
}

func (f *fakeWindow) FitList(listW int) error {
	f.fits = append(f.fits, listW)
	return nil
}

// lastFit is the width the list last gave its pane, or 0.
func (f *fakeWindow) lastFit() int {
	if len(f.fits) == 0 {
		return 0
	}
	return f.fits[len(f.fits)-1]
}

// answered is m in a terminal that has reported its background, that of
// nord, so that a key press does not ask for it again (unanswered).
func answered(m Model) Model {
	m.background = nord.background
	return m
}

// inWindow is the model of the list in the window f, in a pane w wide below
// its title bar in a terminal h high, after the hub sent evs.
func inWindow(f *fakeWindow, w, h int, evs ...feed.Event) Model {
	m := answered(Model{home: home, clock: clockAt(now), win: f})
	m = update(m, paneOf(w, h))
	return update(m, listMsg(hub.List{Sessions: evs}))
}

// longName makes its row need 70 columns beside the widest status of
// drawn(), `compacting`: mark, icon, name, gap and status.
var longName = strings.Repeat("x", 70-ansi.StringWidth(markNone+iconBusy+iconGap+colGap+"compacting"))

// Beside code the list's pane is as wide as its rows need and one space, at
// most a third of the window rounded down; past that, names give way and
// every status stays whole (requirement "The list stands beside the code",
// scenarios "120 by 36", "200 by 50", "A long name" and "A long name on a
// wide window"; requirement "The list's pane is its terminal"; task 3.2).
func TestListWidthBesideCode(t *testing.T) {
	long := feed.Event{SessionID: "f000", Name: longName, Status: session.StatusWorking}
	const audit = "Nightly dependency audit" // drawn()'s longest name
	for _, c := range []struct {
		name  string
		w, h  int
		evs   []feed.Event
		listW int
		cut   []string // the names that end in …
	}{
		// The rows keep room for the mark of a session on screen
		// (onScreenW), so that drawn()'s widest needs 42 columns.
		{"120x36", largeW, largeH, drawn(), 40, []string{audit}},
		{"200x50", 200, 50, drawn(), 42, nil},
		{"long name at 120", largeW, largeH, append(drawn(), long), 40, []string{longName, audit}},
		{"long name at 200", 200, 50, append(drawn(), long), 66, []string{longName}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeWindow{width: c.w, code: true}
			m := inWindow(f, c.w, c.h, c.evs...)
			if got := f.lastFit(); got != c.listW {
				t.Fatalf("list's pane set to %d columns, want %d", got, c.listW)
			}
			// tmux gives the pane its width, less the line above the panes.
			m = update(m, tea.WindowSizeMsg{Width: c.listW, Height: c.h - 1})
			if n := len(f.fits); n != 1 {
				t.Errorf("list's pane set %d times, want once: %v", n, f.fits)
			}
			for _, l := range strings.Split(plain(m), "\n") {
				if ansi.StringWidth(l) > c.listW {
					t.Errorf("line %q is wider than the pane, %d", l, c.listW)
				}
			}
			for i, r := range m.rows {
				row := listRows(m)[i]
				if !strings.HasSuffix(row, listStatus(r)) {
					t.Errorf("row %q, want its status %q whole", row, listStatus(r))
				}
				cut := slices.Contains(c.cut, r.name)
				if cut == strings.Contains(row, r.name) || cut != strings.Contains(row, tail) {
					t.Errorf("row %q: want the name cut with %s: %v", row, tail, cut)
				}
			}
		})
	}
}

// A list from the hub with a longer name widens the list's pane, up to a
// third of the window, with no key pressed (requirement "The widths follow
// the list and the window", scenario "A longer name arrives"; task 3.2).
func TestLongerNameArrives(t *testing.T) {
	f := &fakeWindow{width: 200, code: true}
	m := inWindow(f, 200, 50, drawn()...)
	m = update(m, tea.WindowSizeMsg{Width: f.lastFit(), Height: 49})
	longer := "a-session-name-longer-than-every-other"
	update(m, listMsg(hub.List{Sessions: append(drawn(), feed.Event{SessionID: "f000", Name: longer, Status: session.StatusWorking})}))
	want := ansi.StringWidth(markNone+iconWorking+iconGap+longer+colGap+"compacting"+sidePad) + onScreenW
	if got := f.fits; len(got) != 2 || got[1] != want {
		t.Errorf("list's pane set to %v, want 42 and then %d", got, want)
	}
}

// besideList says whether the details of drawn()'s first session stand
// beside the list's first session, under the empty row at the top of both.
func besideList(m Model) bool { return strings.HasSuffix(below(m)[1], "9-tui-list") }

// Without code the list keeps its own layout over the whole window and sets
// no width; when the code closes, the list takes the whole window again
// (requirement "Without code the list takes the whole window"; requirement
// "An editor the user ends leaves its place"; task 3.8).
func TestNoCodeWholeWindow(t *testing.T) {
	f := &fakeWindow{width: largeW}
	m := inWindow(f, largeW, largeH, drawn()...)
	if f.fits != nil {
		t.Errorf("list's pane set to %v without code, want nothing", f.fits)
	}
	if !besideList(m) {
		t.Errorf("no code open: want the details beside the list, got\n%s", plain(m))
	}
	f.code = true
	m = update(m, tea.WindowSizeMsg{Width: 40, Height: largeH - 1})
	f.code = false // the Neovim ended and tmux gave the list the whole window
	m = update(m, tea.WindowSizeMsg{Width: largeW, Height: largeH})
	if m.code || !besideList(m) {
		t.Errorf("code closed: want the details beside the list again, got\n%s", plain(m))
	}
}

// While code is open the details are below the list, also on a pane of 80
// columns or more (requirement "On a narrow terminal the details go below
// the list", scenario "Beside code on a wide window"; D6).
func TestDetailsBelowBesideCode(t *testing.T) {
	f := &fakeWindow{width: 240, code: true}
	m := inWindow(f, splitWidth, 50, drawn()...)
	if besideList(m) {
		t.Errorf("details beside the list, want them below:\n%s", plain(m))
	}
	if detailLines(m)[0] != iconPermission+iconGap+"9-tui-list" {
		t.Errorf("want the details of 9-tui-list right below the list:\n%s", plain(m))
	}
}

// enter shows the selected session's code with its id, its cleaned name and
// its folder as the hub sent it, with the list's pane at the width of
// TestListWidthBesideCode (requirement "Enter opens the session's code in
// its own Neovim"; tasks 3.3 and 3.7).
func TestEnterShowsCode(t *testing.T) {
	cwd := t.TempDir()
	f := &fakeWindow{width: largeW}
	m := inWindow(f, largeW, largeH, append(drawn(), feed.Event{
		SessionID: "0000", Name: "#(x)\x1b[31m", Status: session.StatusWaitingPermission, CWD: cwd,
		StartedAt: at("2026-12-24T00:00:00Z"),
	})...)
	m = press(m, "enter")
	want := shownCode{window.Session{ID: "0000", Name: "#(x)\uFFFD[31m", Folder: cwd}, 40}
	if len(f.shown) != 1 || f.shown[0] != want {
		t.Fatalf("ShowCode called %v, want %v", f.shown, want)
	}
	if !m.code || besideList(m) {
		t.Errorf("code open: want the details below the list, got\n%s", plain(m))
	}
}

// A session whose folder is gone, or that runs on another machine, says so
// in place of the details until the next key, and nothing starts; another
// machine wins also when the same folder exists here (requirement "A
// session that cannot be opened says why", scenarios "Folder gone" and
// "Another machine"; task 3.5).
func TestCannotOpen(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "gone")
	for _, c := range []struct {
		name string
		ev   feed.Event
		want string
	}{
		{"folder gone", feed.Event{CWD: gone}, "The folder of one is gone: " + gone},
		{"another machine", feed.Event{CWD: t.TempDir(), Machine: "laptop-b"}, "one runs on laptop-b, so its code is not on this machine."},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.ev.SessionID, c.ev.Name, c.ev.Status = "a", "one", session.StatusWorking
			f := &fakeWindow{width: largeW}
			m := inWindow(f, largeW, largeH, c.ev)
			m = press(m, "enter")
			if f.shown != nil {
				t.Errorf("ShowCode called %v, want nothing started", f.shown)
			}
			if got := joined(detailLines(m)); got != c.want {
				t.Errorf("details read %q, want %q", got, c.want)
			}
			if got := joined(detailLines(press(m, "j"))); got == c.want {
				t.Error("the message stays after the next key")
			}
		})
	}
}

// ctrl-l in the list moves the focus to the code when code is open and
// does nothing otherwise; ctrl-h does nothing (requirement "ctrl-l moves
// from the list to the code", scenarios "From the list to the code" and "No
// code open"; task 4.2).
func TestCtrlLMovesToCode(t *testing.T) {
	for _, code := range []bool{false, true} {
		f := &fakeWindow{width: largeW, code: code}
		m := inWindow(f, largeW, largeH, drawn()...)
		next := press(m, "ctrl+h", "ctrl+l")
		if want := map[bool]int{false: 0, true: 1}[code]; f.focused != want {
			t.Errorf("code open %v: FocusCode called %d times, want %d", code, f.focused, want)
		}
		if next.screen() != m.screen() {
			t.Errorf("code open %v: ctrl-h or ctrl-l changed the list's screen", code)
		}
	}
}

// While one pane fills the window the list hands over each width, also the
// one it has, because an earlier one may wait for the end of full screen
// (requirement "The widths follow the list and the window"; the window
// waits, TestWidthAfterFullScreen of cmd/aphelion).
func TestFitWhileZoomed(t *testing.T) {
	f := &fakeWindow{width: largeW, code: true, zoomed: true}
	m := inWindow(f, largeW/thirds, largeH, drawn()...)
	update(m, listMsg(hub.List{Sessions: drawn()}))
	if want := []int{40, 40}; !slices.Equal(f.fits, want) {
		t.Errorf("the list handed over the widths %v, want %v", f.fits, want)
	}
}

// The window gets the styles of its key line and lines from the list's
// scheme, GitHub Light on a light terminal and Moonfly on a dark one: the
// key line in quiet text on the bar surface, louder where quiet text falls
// short there, its keys bold in blue and their words in soft text, the lines
// in the bar's colour on it and the edge of the focus in the focus surface's
// on it; and no colour with NO_COLOR, the keys still bold (window-look
// requirements "The window takes its colours from a scheme", "Louder text
// where a colour falls short", scenario "Quiet text on a bar", "The key line
// tells keys and words apart", scenario "Keys and words", "The area with the
// focus is marked" and "Without colour the icons and words carry
// everything"); what the window says in place of the key line looks like the
// key line's words, and not like the terminal's yellow that tmux draws it
// in by itself ("The window takes its colours from a scheme").
func TestWindowColours(t *testing.T) {
	style := func(fg, bg string, bold bool) window.Style {
		return window.Style{Fg: lipgloss.Color(fg), Bg: lipgloss.Color(bg), Bold: bold}
	}
	const lightBar, darkBar = "#D1D9E0", "#2E2E2E"
	for _, c := range []struct {
		th      theme
		noColor bool
		want    window.Colours
	}{
		{latte, false, window.Colours{
			Status:  style("#454C54", lightBar, false),
			Key:     style("#0550AE", lightBar, true),
			Word:    style("#454C54", lightBar, false),
			Border:  style(lightBar, lightBar, false),
			Focus:   style("#80CCFF", "#80CCFF", false),
			Message: style("#454C54", lightBar, false),
		}},
		{nord, false, window.Colours{
			Status:  style("#9E9E9E", darkBar, false),
			Key:     style("#80A0FF", darkBar, true),
			Word:    style("#B2B2B2", darkBar, false),
			Border:  style(darkBar, darkBar, false),
			Focus:   style("#4D5D8D", "#4D5D8D", false),
			Message: style("#B2B2B2", darkBar, false),
		}},
		{latte, true, window.Colours{Key: window.Style{Bold: true}}},
	} {
		f := &fakeWindow{width: largeW}
		m := inWindow(f, largeW, largeH, drawn()...)
		m.noColor = c.noColor
		m = reported(m, c.th)
		if got := f.colours[len(f.colours)-1]; got != c.want {
			t.Errorf("%v, NO_COLOR %v: the window got %+v, want %+v", c.th, c.noColor, got, c.want)
		}
	}
}

// The window hears whether a row is selected once each time that it changes,
// so that the key line names enter and d only where they do something (tui
// requirement "The key line names the keys of the pane with the focus",
// scenario "No session in the list").
func TestTheKeyLineHearsOfASelectedRow(t *testing.T) {
	f := &fakeWindow{width: smallW}
	m := inWindow(f, smallW, smallH)
	if f.selected != nil {
		t.Errorf("without a session the window heard %v", f.selected)
	}
	one := listMsg(hub.List{Sessions: []feed.Event{hubLists("a", session.StatusWorking, 0)}})
	m = update(m, one)
	m = update(m, one)
	update(m, listMsg(hub.List{}))
	if want := []bool{true, false}; !slices.Equal(f.selected, want) {
		t.Errorf("the window heard %v, want %v", f.selected, want)
	}
}
