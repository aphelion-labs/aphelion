package tui

import (
	"fmt"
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

// The table of situations (design.md of change 10, D10): what became of the
// code and of the agent of one session, what the hub says of the session,
// and whether its folder is still there. The tests below go through every
// combination, so that a new one is one more word here.
var (
	// pasts are what happened to the two programs, in this order: "code"
	// opens the code of a session started elsewhere, "agent" starts an agent
	// below new code, ":q" ends the code's Neovim and "end" the agent, and
	// "enter" opens the code again.
	pasts = []string{
		"", "code", "code :q", "agent", "agent :q", "agent end", "agent :q end", "agent end :q",
		"agent :q enter end", "agent :q end enter", "agent :q end enter :q",
	}
	// says are what the hub says of the session in the end: that it waits,
	// as "live" in the process it had and as "other" in another one, or that
	// it exited, nothing, or there is no daemon.
	says = []string{"live", "exited", "unlisted", "other", "no daemon"}
)

// situation is one row of the table.
type situation struct {
	past, says string
	gone       bool // the folder is gone
	// early: the hub says so before a program ends, not after it, so that
	// the list hears of the end only from tmux.
	early bool
	// never: the hub never listed the session.
	never bool
}

func (s situation) String() string {
	name := strings.ReplaceAll(s.past, " ", "+") + "," + strings.ReplaceAll(s.says, " ", "-")
	if s.gone {
		name += ",gone"
	}
	if s.early {
		name += ",early"
	}
	if s.never {
		name += ",never"
	}
	return name
}

// situations are all rows of the table that can be reached. Only an agent
// can run that the hub never listed; the hub then says nothing of it.
func situations() []situation {
	var all []situation
	for _, past := range pasts {
		for _, say := range says {
			for _, gone := range []bool{false, true} {
				for _, early := range []bool{false, true} {
					all = append(all, situation{past: past, says: say, gone: gone, early: early})
					if strings.HasPrefix(past, "agent") && (say == "unlisted" || say == "no daemon") {
						all = append(all, situation{past: past, says: say, gone: gone, early: early, never: true})
					}
				}
			}
		}
	}
	return all
}

// The processes of the session in the table: of one started elsewhere, and
// of the one that runs it later in the situations "other".
const elsewherePid, otherPid = 7, 4999

// stage is the list in a fake window, brought into a situation, with what
// the requirements then say of the code and the agent.
type stage struct {
	t   *testing.T
	m   Model
	f   *fakeWindow
	sit situation
	dir string
	// waits are what the list waits for: run again after each event, as the
	// real ones return when it has come.
	waits []tea.Cmd
	// code and agent: the window has the session's Neovim and agent; ended:
	// the agent has ended; own: the two do not belong to the session that the
	// hub lists, because it never listed theirs or another process runs it.
	code, agent, ended, own bool
}

// send hands msg to the list.
func (s *stage) send(msg tea.Msg) {
	next, cmd := s.m.Update(msg)
	s.m = next.(Model)
	if cmd != nil {
		s.waits = append(s.waits, cmd)
	}
}

// hear lets the list hear of what has ended.
func (s *stage) hear() {
	waits := s.waits
	s.waits = nil
	for len(waits) > 0 {
		cmd := waits[0]
		waits = waits[1:]
		switch msg := cmd().(type) {
		case nil:
			s.waits = append(s.waits, cmd)
		case tea.BatchMsg:
			waits = append(waits, msg...)
		default:
			s.send(msg)
		}
	}
}

// lists sends the hub's list with the session in status, run by pid.
func (s *stage) lists(status string, pid int) {
	s.send(listMsg(hub.List{Sessions: []feed.Event{
		{SessionID: "s", Name: "ses", Status: status, PID: pid, CWD: s.dir, Machine: thisHost},
	}}))
}

// hubSays makes the hub say what the situation says.
func (s *stage) hubSays() {
	pid := elsewherePid
	if strings.HasPrefix(s.sit.past, "agent") {
		pid = fakeAgentPid
	}
	switch s.sit.says {
	case "live":
		s.lists(session.StatusWaitingQuestion, pid)
	case "exited":
		s.lists(session.StatusExited, pid)
	case "other":
		s.lists(session.StatusWaitingQuestion, otherPid)
		s.own = s.own || s.agent && !s.ended
	case "unlisted":
		s.send(listMsg(hub.List{}))
	default:
		s.send(stateMsg(noDaemon))
	}
}

// happens makes one word of a past happen, and notes what the requirements
// say of it: a Neovim that ends takes an agent that ended before with it.
func (s *stage) happens(what string) {
	switch what {
	case "code":
		s.lists(session.StatusWorking, elsewherePid)
		s.send(keyPress("enter"))
		s.code = true
	case "agent":
		s.send(keyPress("a"))
		m, cmd := enter(s.m)
		s.m = m
		s.send(started(s.t, cmd))
		s.code, s.agent, s.own = true, true, s.sit.never
		if !s.sit.never {
			s.lists(session.StatusWorking, fakeAgentPid)
		}
	case "enter": // on the row of the agent and its code
		s.m.sel = len(s.m.rows) - 1
		s.m.selID = s.m.rows[s.m.sel].id
		s.send(keyPress("enter"))
		s.code = true
	case ":q":
		if s.f.front.code == s.f.editors[0].Pane {
			s.f.front.code = ""
			s.f.code = s.f.front.agent != ""
		}
		s.f.editors = nil
		s.f.exits++
		s.hear()
		s.code, s.agent = false, s.agent && !s.ended
	case "end":
		s.f.agents[0].Dead = true
		s.hear()
		s.ended = true
	}
}

// enact is a new list in the situation sit. The stand-in for the agent is on
// PATH.
func enact(t *testing.T, sit situation) *stage {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "app")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	msgs := make(chan tea.Msg)
	close(msgs) // the tests send what the hub says themselves
	f := &fakeWindow{width: largeW}
	s := &stage{t: t, f: f, sit: sit, dir: dir}
	s.m = answered(Model{home: home, clock: clockAt(now), win: f, host: thisHost, here: dir, agent: agentName, agentArgs: []string{"--settings"}, msgs: msgs})
	s.waits = []tea.Cmd{s.m.paneExit}
	s.send(tea.WindowSizeMsg{Width: largeW, Height: largeH})
	past := strings.Fields(sit.past)
	first := min(1, len(past))
	for _, what := range past[:first] {
		s.happens(what)
	}
	if sit.early {
		s.hubSays()
	}
	for _, what := range past[first:] {
		s.happens(what)
	}
	if !sit.early {
		s.hubSays()
	}
	if sit.gone {
		if err := os.Remove(dir); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

// place is a row that the requirements ask for: its text, and whether enter
// on it finds a Neovim and an agent of the window.
type place struct {
	text        string
	code, agent bool
}

// places are the rows that the requirements ask for: the session's as the
// hub lists it, and a grey one for the code and agent that belong to no
// listed session (requirements "Each row shows the session as the hub serves
// it", "Open code keeps a row", "A started agent keeps a row" and "A session
// that another process runs is not the agent's").
func (s *stage) places() []place {
	var want []place
	status := map[string]string{"live": session.StatusWaitingQuestion, "other": session.StatusWaitingQuestion, "exited": session.StatusExited}[s.sit.says]
	if status != "" {
		want = append(want, place{"ses " + status, s.code && !s.own, s.agent && !s.own})
	}
	if !s.code && !s.agent || status != "" && !s.own {
		return want
	}
	name, text := "ses ", statusCode
	if s.sit.never {
		name = "app "
	}
	switch {
	case s.agent && s.ended:
		text = statusAgentEnded
	case s.agent:
		text = statusAgentOpen
	}
	return append(want, place{name + text, s.code, s.agent})
}

// missing stands for the pane of a program that should be there and is not.
const missing = "missing"

// agentPane is the pane of the session's agent.
func (s *stage) agentPane() string {
	if len(s.f.agents) == 0 {
		return missing
	}
	return s.f.agents[0].Pane
}

// newestCode is the pane of the Neovim that started last.
func (s *stage) newestCode() string {
	if len(s.f.editors) == 0 {
		return missing
	}
	return s.f.editors[len(s.f.editors)-1].Pane
}

// panes are the panes of the window's Neovims and agents.
func (f *fakeWindow) panes() []string {
	var all []string
	for _, e := range f.editors {
		all = append(all, e.Pane)
	}
	for _, a := range f.agents {
		all = append(all, a.Pane)
	}
	return all
}

// each runs check in every situation of the table, on a list of its own.
func each(t *testing.T, check func(t *testing.T, s *stage)) {
	t.Helper()
	standIn(t)
	for _, sit := range situations() {
		t.Run(sit.String(), func(t *testing.T) { check(t, enact(t, sit)) })
	}
}

// eachRow runs check for each row in every situation, with the row selected,
// each on a list of its own.
func eachRow(t *testing.T, check func(t *testing.T, s *stage, p place)) {
	t.Helper()
	each(t, func(t *testing.T, s *stage) {
		for i, p := range s.places() {
			s := enact(t, s.sit)
			if i >= len(s.m.rows) {
				t.Errorf("there is no row %q", p.text)
				continue
			}
			s.m.sel, s.m.selID = i, s.m.rows[i].id
			check(t, s, p)
		}
	})
}

// showsRow fails t unless what stands beside the list is what enter on row p
// shows: the Neovim that runs, or a new one, with the agent below it, and
// the focus in the code; without a Neovim and with the folder gone, the
// agent alone with the focus, and why. before was there before.
func (s *stage) showsRow(t *testing.T, p place, before beside, nvims int) {
	t.Helper()
	want, started := beside{focus: "code"}, 0
	if p.agent {
		want.agent = s.agentPane()
	}
	why := ""
	switch {
	case p.code:
		want.code = s.newestCode()
	case !s.sit.gone:
		want.code, started = s.newestCode(), 1
	default:
		why = "The folder of " + s.m.rows[s.m.sel].name + " is gone: " + s.dir
		if want.focus = "agent"; !p.agent {
			want = before
		}
	}
	if s.f.front != want || s.f.nvims-nvims != started || s.m.note != why {
		t.Errorf("%s: beside the list stands %+v, %d Neovims were started and the list says %q; want %+v, %d and %q",
			p.text, s.f.front, s.f.nvims-nvims, s.m.note, want, started, why)
	}
}

// The rows say what the hub says, or what the window knows, also right
// after a program has ended with nothing but tmux to tell of it; the code
// and the agent stay beside the list, but for a Neovim that ended and an
// agent that had ended below it; and the same list once more changes
// nothing (requirements "A started agent keeps a row" and "An agent that
// ended keeps its last screen", with those of places).
func TestSituationRows(t *testing.T) {
	each(t, func(t *testing.T, s *stage) {
		for _, when := range []string{"", "after the same list once more, "} {
			if when != "" {
				s.hubSays()
			}
			var got, want []string
			for _, r := range s.m.rows {
				got = append(got, r.name+" "+r.status)
			}
			for _, p := range s.places() {
				want = append(want, p.text)
			}
			if !slices.Equal(got, want) {
				t.Errorf("%sthe rows are %q, want %q", when, got, want)
			}
			if (s.f.front.code != "") != s.code || (s.f.front.agent != "") != s.agent || len(s.f.editors)+len(s.f.agents) != len(strings.Fields(s.f.front.code+" "+s.f.front.agent)) {
				t.Errorf("%sbeside the list stands %+v, want code %v and agent %v", when, s.f.front, s.code, s.agent)
			}
		}
	})
}

// enter on each row shows its code and agent, and starts a Neovim only where
// it can; whatever the window holds is reached from some row (requirements
// "Enter opens the session's code in its own Neovim", "Enter shows a
// session's agent with its code" and "A session that cannot be opened says
// why").
func TestSituationEnter(t *testing.T) {
	eachRow(t, func(t *testing.T, s *stage, p place) {
		before, nvims := s.f.front, s.f.nvims
		s.send(keyPress("enter"))
		s.showsRow(t, p, before, nvims)
	})
	each(t, func(t *testing.T, s *stage) {
		left := s.f.panes()
		for i := range s.m.rows {
			s := enact(t, s.sit)
			s.m.sel, s.m.selID = i, s.m.rows[i].id
			s.send(keyPress("enter"))
			left = slices.DeleteFunc(left, func(p string) bool { return p == s.f.front.code || p == s.f.front.agent })
		}
		if len(left) > 0 {
			t.Errorf("enter on no row shows the panes %q; the rows are %q", left, rowTexts(s.m))
		}
	})
}

// a and then enter, with the folder kept, start an ended agent again in its
// place, below its code or below a new Neovim, and every other one in a
// place of its own; with the folder gone they start nothing (requirements
// "An ended agent is started again in its place", "One key asks for a folder
// and starts an agent there" and "The folder is taken as written").
func TestSituationAgain(t *testing.T) {
	eachRow(t, func(t *testing.T, s *stage, p place) {
		starts, nvims, code := len(s.f.starts), s.f.nvims, s.f.front.code
		s.send(keyPress("a"))
		m, cmd := enter(s.m)
		s.m = m
		if s.sit.gone {
			if s.m.folder == nil || s.m.folder.why != folderMissing || cmd != nil {
				t.Errorf("%s: with the folder gone, enter does not say so in the question", p.text)
			}
			return
		}
		s.send(started(t, cmd))
		again := p.agent && s.ended
		if len(s.f.restarts) == 1 != again || len(s.f.starts)-starts == 1 == again {
			t.Fatalf("%s: %d agents started again and %d anew, want again: %v", p.text, len(s.f.restarts), len(s.f.starts)-starts, again)
		}
		if s.f.front.focus != "agent" || s.f.front.agent == "" || s.f.front.code == "" {
			t.Errorf("%s: beside the list stands %+v, want the new agent below code, with the focus", p.text, s.f.front)
		}
		if again && (s.f.front.agent != s.agentPane() || (s.f.front.code == code) != p.code || (s.f.nvims == nvims) != p.code) {
			t.Errorf("%s: the agent runs in %+v, want the ended agent's place below the same code %q, or a new Neovim", p.text, s.f.front, code)
		}
	})
}

// alt-n goes to the agent of the window that runs the waiting session, also
// when it has just ended and the hub does not know yet; for a session of
// another process it does what enter does and says where the session is
// answered; with nobody waiting it says so (requirements "alt-n goes to the
// next agent that waits", "alt-n on a session started elsewhere says where
// it is answered" and "A session that another process runs is not the
// agent's").
func TestSituationAltN(t *testing.T) {
	each(t, func(t *testing.T, s *stage) {
		before, nvims := s.f.front, s.f.nvims
		s.send(altN)
		var said []string
		switch waits := s.sit.says == "live" || s.sit.says == "other"; {
		case !waits:
			said = []string{noneWaits}
			if s.f.front != before {
				t.Errorf("with nobody waiting, %+v became %+v", before, s.f.front)
			}
		case s.agent && s.sit.says == "live":
			if want := (beside{before.code, s.agentPane(), "agent"}); s.f.front != want || s.f.nvims != nvims {
				t.Errorf("beside the list stands %+v, want %+v and no new Neovim", s.f.front, want)
			}
		default:
			said = []string{fmt.Sprintf(answeredElsewhere, "ses")}
			s.showsRow(t, s.places()[0], before, nvims)
		}
		if !slices.Equal(s.f.said, said) {
			t.Errorf("alt-n says %q, want %q", s.f.said, said)
		}
	})
}

// q asks while a Neovim or an agent runs, and names both; with neither it
// quits at once, and closes the window when the pane of an ended agent is
// still there (requirement "Quitting asks and closes everything").
func TestSituationQuit(t *testing.T) {
	each(t, func(t *testing.T, s *stage) {
		s.send(keyPress("q"))
		runs := s.agent && !s.ended
		if !s.code && !runs {
			if s.m.asking != nil || s.m.closing != s.agent {
				t.Errorf("q asks %v and closes the window %v, want no question and %v", s.m.asking != nil, s.m.closing, s.agent)
			}
			return
		}
		if s.m.asking == nil {
			t.Fatal("q does not ask")
		}
		t.Cleanup(s.m.asking.stop)
		if (len(s.m.asking.editors) == 1) != s.code || (len(s.m.asking.agents) == 1) != runs {
			t.Errorf("q names %d Neovims and %d agents, want code %v and agent %v", len(s.m.asking.editors), len(s.m.asking.agents), s.code, runs)
		}
	})
}

// An agent that ends while the quit question names it leaves the question,
// and y then quits with nothing left to end (requirement "Quitting asks and
// closes everything").
func TestAgentEndsInQuitQuestion(t *testing.T) {
	standIn(t)
	s := enact(t, situation{past: "agent :q", says: "unlisted"})
	s.send(keyPress("q"))
	if s.m.asking == nil || !strings.Contains(plain(s.m), labelAgents) {
		t.Fatalf("q does not name the agent:\n%s", plain(s.m))
	}
	t.Cleanup(s.m.asking.stop)
	s.happens("end")
	if strings.Contains(plain(s.m), labelAgents) {
		t.Errorf("the question still names the agent that has ended:\n%s", plain(s.m))
	}
	next, cmd := s.m.Update(keyPress(yes))
	if s.m = next.(Model); cmd == nil || !s.m.closing {
		t.Fatal("y does not quit")
	}
	if _, quits := cmd().(tea.QuitMsg); !quits {
		t.Error("y does not quit at once")
	}
}

// An agent can take over a session that the window knows already, as when
// the user resumes a conversation in it: the session's row then shows that
// agent with the code above it, and the code and the agent that the session
// had before keep a row of their own (requirement "The code of a session
// that an agent takes over keeps a row"). Nothing gets lost.
func TestAgentTakesSession(t *testing.T) {
	standIn(t)
	for _, had := range []string{"code", "agent", "agent :q", "agent end", "agent :q end"} {
		for _, bare := range []bool{false, true} { // the new agent's own Neovim has ended
			t.Run(fmt.Sprintf("%s,bare=%v", had, bare), func(t *testing.T) {
				s := enact(t, situation{past: had, says: "exited"})
				old := s.f.panes()
				s.send(keyPress("j"))
				s.m.selID = "" // no session is selected, so the window's folder is filled in
				other := t.TempDir()
				s.m.here = other
				s.send(keyPress("a"))
				m, cmd := enter(s.m)
				s.m = m
				s.send(started(t, cmd))
				taker := s.f.agents[len(s.f.agents)-1]
				code := s.f.front.code
				if bare {
					s.f.editors = slices.DeleteFunc(s.f.editors, func(e window.Editor) bool { return e.Pane == code })
					s.f.exits++
					s.hear()
				}
				s.lists(session.StatusWorking, taker.Pid)
				reached := map[string]string{}
				for i := range s.m.rows {
					s.m.sel, s.m.selID = i, s.m.rows[i].id
					row, nvims := s.m.rows[i].name+" "+s.m.rows[i].status, s.f.nvims
					s.send(keyPress("enter"))
					if s.f.nvims == nvims {
						reached[s.f.front.code] = row
					}
					reached[s.f.front.agent] = row
				}
				if got := reached[taker.Pane]; got != "ses working" {
					t.Errorf("the agent that runs the session is reached from the row %q", got)
				}
				if got := reached[code]; !bare && got != "ses working" {
					t.Errorf("the code above that agent is reached from the row %q", got)
				}
				for _, p := range old {
					if reached[p] == "" {
						t.Errorf("no row reaches the pane %s that the session had before; the rows are %q", p, rowTexts(s.m))
					}
				}
			})
		}
	}
}
