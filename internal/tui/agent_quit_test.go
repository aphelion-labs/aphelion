package tui

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/aphelion-labs/aphelion/internal/window"
)

// The agents of the window in the tests of quitting: hubDocsAgent runs for
// the session hub-docs of drawn(), which is working; endedAgent has ended,
// and its pane stays.
var (
	hubDocsAgent = window.Agent{Session: window.Session{ID: "4d02", Name: "hub-docs"}, Pane: "%3", Pid: fakeAgentPid}
	endedAgent   = window.Agent{Session: window.Session{Name: "gone"}.InPane("%4"), Pane: "%4", Pid: fakeAgentPid + 1, Dead: true}
)

// askedWithAgent is the list in a window with A's code open and the agents
// agents, after q, once A has answered.
func askedWithAgent(t *testing.T, eds []window.Editor, agents ...window.Agent) (Model, *fakeWindow) {
	t.Helper()
	f := &fakeWindow{
		width: smallW, code: true, editors: eds, agents: agents,
		unsaved: map[string][]string{editorA.Socket: {"internal/hub/hub.go"}},
	}
	m := press(inWindow(f, smallW, smallH, drawn()...), "q")
	if m.asking == nil {
		t.Fatal("q with a Neovim or an agent running does not ask")
	}
	t.Cleanup(m.asking.stop)
	for range eds {
		m = update(m, m.asking.next())
	}
	return m, f
}

// runAll runs cmd and each command of the batches it returns, and returns
// the messages that are not batches, in order.
func runAll(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	b, ok := msg.(tea.BatchMsg)
	if !ok {
		return []tea.Msg{msg}
	}
	var msgs []tea.Msg
	for _, c := range b {
		msgs = append(msgs, runAll(c)...)
	}
	return msgs
}

// q names each running agent with its session and status, after the
// unsaved files and before the open code, and not an agent that has ended;
// n keeps every agent (requirement "Quitting asks and closes everything",
// scenarios "A running agent" and "Keep working"; task 5.2).
func TestQuitNamesAgents(t *testing.T) {
	m, f := askedWithAgent(t, []window.Editor{editorA}, hubDocsAgent, endedAgent)
	screen := stripRight(plain(m))
	want := unsavedLabel + "\n  " + unsavedItem("internal/hub/hub.go", "session-a") + "\n\n" +
		labelAgents + "\n  hub-docs  working\n\n" +
		labelOpen + "\n  session-a\n\n" + yes + spaces(len(otherKey)-len(yes)) + keyGap + quitLoseOne + "\n" + asksKeys
	if !strings.Contains(screen, want) {
		t.Errorf("the question does not show\n%s\nbut\n%s", want, screen)
	}
	if _, question, _ := strings.Cut(screen, labelUnsaved); strings.Contains(question, "gone") {
		t.Errorf("the question names the agent that has ended:\n%s", screen)
	}
	kept := press(m, "n")
	if kept.asking != nil || kept.closing || len(f.agentEnds) > 0 || len(f.agentKills) > 0 || f.closed > 0 {
		t.Errorf("n does not keep the agent: ends %v, kills %v, closed %d", f.agentEnds, f.agentKills, f.closed)
	}
}

// y asks every agent to end at once, together with the first Neovim and
// before it has ended; the list names the Neovims and then the agents not
// ended yet, and its last line says that y ends them; y then kills the
// Neovim being ended and every agent not ended yet; the list quits only once
// both have ended (requirements "Quitting lets each agent end by itself",
// scenarios "An agent that does not end" and "An agent and a hanging
// Neovim", and "Quitting lets each Neovim end by itself"; task 5.2).
func TestQuitYesEndsAgents(t *testing.T) {
	m, f := askedWithAgent(t, []window.Editor{editorA}, hubDocsAgent)
	next, cmd := m.Update(keyPress(yes))
	m = next.(Model)
	if names, last := notEnded(m); !slices.Equal(names, []string{"session-a", "hub-docs  agent"}) || last != "y ends session-a and every agent now" {
		t.Errorf("after y, the pane names %q and ends with %q:\n%s", names, last, plain(m))
	}
	msgs := runAll(cmd)
	if !slices.Equal(f.agentEnds, []window.Agent{hubDocsAgent}) || !slices.Equal(f.ends, []endCall{{editorA, false}}) || len(msgs) != 2 {
		t.Fatalf("y ends the agents %v and the Neovims %v, with %v, want the agent and A at once", f.agentEnds, f.ends, msgs)
	}

	next, cmd = m.Update(keyPress(yes))
	m = next.(Model)
	if cmd != nil || !slices.Equal(f.kills, []window.Editor{editorA}) || !slices.Equal(f.agentKills, []window.Agent{hubDocsAgent}) {
		t.Errorf("the second y kills %v and the agents %v, want A and the agent", f.kills, f.agentKills)
	}
	var endedA tea.Msg
	for _, msg := range msgs {
		if _, ok := msg.(endedMsg); ok {
			endedA = msg
		}
	}
	next, cmd = m.Update(endedA)
	m = next.(Model)
	if names, last := notEnded(m); cmd != nil || !slices.Equal(names, []string{"hub-docs  agent"}) || last != "y ends every agent now" {
		t.Errorf("once A has ended, the pane names %q and ends with %q (%v):\n%s", names, last, cmd, plain(m))
	}
	next, cmd = m.Update(agentEndedMsg{q: m.asking, pane: hubDocsAgent.Pane})
	if cmd == nil || !reflect.DeepEqual(cmd(), tea.Quit()) {
		t.Fatal("the list does not quit once the Neovim and the agent have ended")
	}
	if err := next.(Model).finish(); err != nil || f.closed != 1 {
		t.Errorf("after quitting, Close is called %d times (%v), want once", f.closed, err)
	}
}

// With only an agent running, q asks, y ends it, and the list quits once it
// has ended; a y while it ends kills it, and an end of another question
// changes nothing.
func TestQuitOnlyAgent(t *testing.T) {
	m, f := askedWithAgent(t, nil, hubDocsAgent)
	next, cmd := m.Update(keyPress(yes))
	m = next.(Model)
	if names, last := notEnded(m); !slices.Equal(names, []string{"hub-docs  agent"}) || last != "y ends every agent now" {
		t.Errorf("after y, the pane names %q and ends with %q:\n%s", names, last, plain(m))
	}
	msgs := runAll(cmd)
	if len(msgs) != 1 || !slices.Equal(f.agentEnds, []window.Agent{hubDocsAgent}) {
		t.Fatalf("y gives %v and ends %v, want the agent's end", msgs, f.agentEnds)
	}
	if _, cmd := m.Update(agentEndedMsg{q: &question{}, pane: hubDocsAgent.Pane}); cmd != nil {
		t.Error("the end of another question's agent quits")
	}
	if _, cmd := m.Update(keyPress(yes)); cmd != nil || !slices.Equal(f.agentKills, []window.Agent{hubDocsAgent}) {
		t.Errorf("y while the agent ends kills %v, want the agent", f.agentKills)
	}
	if _, cmd := m.Update(msgs[0]); cmd == nil || !reflect.DeepEqual(cmd(), tea.Quit()) {
		t.Fatal("the list does not quit once the agent has ended")
	}
}

// When a kill fails, the list quits and closes the window, which kills
// those not ended yet.
func TestQuitAgentKillFails(t *testing.T) {
	m, f := askedWithAgent(t, nil, hubDocsAgent)
	next, _ := m.Update(keyPress(yes))
	f.killErr = fmt.Errorf("gone wrong")
	next, cmd := next.(Model).Update(keyPress(yes))
	if cmd == nil || !reflect.DeepEqual(cmd(), tea.Quit()) {
		t.Fatal("y does not quit when the kill fails")
	}
	if err := next.(Model).finish(); err != nil || f.closed != 1 {
		t.Errorf("after quitting, Close is called %d times (%v), want once", f.closed, err)
	}
}

// With no Neovim and only an agent that has ended, before the list has put
// its pane away, q quits at once and closes the window, which that pane
// would keep open (requirement "Quitting asks and closes everything").
func TestQuitEndedAgentOnly(t *testing.T) {
	f := &fakeWindow{width: smallW, code: true}
	m := inWindow(f, smallW, smallH, drawn()...)
	f.agents = []window.Agent{endedAgent}
	next, cmd := m.Update(keyPress("q"))
	m = next.(Model)
	if cmd == nil || !reflect.DeepEqual(cmd(), tea.Quit()) || m.asking != nil {
		t.Fatal("q with only an ended agent does not quit at once")
	}
	if err := m.finish(); err != nil || f.closed != 1 {
		t.Errorf("after quitting, Close is called %d times (%v), want once", f.closed, err)
	}
}

// However small the list's pane is, y quits only where the question names
// or counts every running agent, after those that have not answered and
// before the open code (requirement "The quit question leaves nothing out";
// task 5.2).
func TestQuitCountsAgents(t *testing.T) {
	const agents, open, tall = 12, 3, 60
	f := &fakeWindow{width: smallW, code: true, unsaved: map[string][]string{}}
	var want []string
	for i := range agents {
		name := fmt.Sprintf("a%02d", i)
		f.agents = append(f.agents, window.Agent{Session: window.Session{ID: name, Name: name}, Pane: fmt.Sprintf("%%a%d", i), Pid: fakeAgentPid + i})
		want = append(want, name+colGap+statusAgentOpen)
	}
	for i := range open {
		e := window.Editor{Session: window.Session{ID: fmt.Sprintf("c%d", i), Name: fmt.Sprintf("c%d", i)}, Pane: fmt.Sprintf("%%%d", i), Socket: fmt.Sprintf("/run/nvim-%d.sock", i)}
		f.editors = append(f.editors, e)
		f.unsaved[e.Socket] = nil
	}
	for h := 1; h <= tall; h++ {
		m := press(inWindow(f, smallW/thirds, h, drawn()...), "q")
		t.Cleanup(m.asking.stop)
		for range open {
			m = update(m, m.asking.next())
		}
		screen := plain(m)
		if _, cmd := m.Update(keyPress(yes)); cmd == nil {
			if h == tall {
				t.Errorf("%d lines: y does not quit:\n%s", h, screen)
			}
			continue
		}
		names, more := partOf(screen, labelAgents)
		if len(names)+more != agents || !slices.Equal(names, want[:len(names)]) {
			t.Errorf("%d lines: the agents are named %q and %d more counted, want %d:\n%s", h, names, more, agents, screen)
		}
		if a, o := strings.Index(screen, labelAgents), strings.Index(screen, labelOpen); a < 0 || o < a {
			t.Errorf("%d lines: agents at %d, open at %d, want agents first:\n%s", h, a, o, screen)
		}
	}
}
