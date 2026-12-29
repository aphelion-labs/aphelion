package window

import (
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// optAgent is the pane option that marks an agent's pane and holds its
// session's id in hex. An agent's pane has no optSession, so Editors never
// takes it for a Neovim; it shares optName and optCodeIn with the code's
// pane (design.md of change 10, D1).
const optAgent = "@aphelion_agent"

// Agent is one agent that the window started (design.md of change 10, D1;
// ADR 0036). tmux's own pane_pid says which process it is, so aphelion
// keeps no copy of it.
type Agent struct {
	Session        // its session, or the window's own for its pane while the hub lists none (InPane)
	Pane    string // its pane's number in tmux
	Pid     int    // its process, the pane's first (pane_pid)
	Dead    bool   // its process has ended and the pane stays
	Shown   bool   // its pane is in the window with the list, beside it (shownWindow)
}

// agentFormat is what Agents reads of a pane, in agentFields fields.
const (
	agentFormat = "#{pane_id} #{pane_pid} #{pane_dead} #{" + optAgent + "} #{" + optName + "} #{" + optCodeIn + "} #{==:#{window_index},0}"
	agentFields = 7
)

// ownID starts the session ids of the window's own (InPane). The NUL byte
// keeps them apart from the ids of sessions.
const ownID = "\x00pane "

// InPane is ses with the window's own session id for pane, which what runs
// there has while the hub lists no session for it: an agent, and the code
// above it, which shares the id so that both move together; or code whose
// session an agent brought other code to.
func (ses Session) InPane(pane string) Session {
	ses.ID = ownID + pane
	return ses
}

// OwnID says whether id is one of the window's own and no session's.
func OwnID(id string) bool { return strings.HasPrefix(id, ownID) }

// Agents lists the window's agents (requirements "An agent is the session of
// its process" and "A started agent keeps a row"). An agent has ended when
// its pane says so (pane_dead) or its process has: tmux up to 3.5a, built
// with utempter, can miss that (docs/tmux-and-neovim.md).
func (s Server) Agents() ([]Agent, error) {
	out, err := s.Command("list-panes", "-s", "-t", sessionName, "-F", agentFormat).Output()
	if err != nil {
		return nil, fmt.Errorf("ask tmux for the panes: %w", err)
	}
	var agents []Agent
	for line := range strings.SplitSeq(strings.TrimRight(string(out), "\n"), "\n") {
		f := strings.Split(line, " ")
		if len(f) != agentFields || f[3] == "" { // only an agent's pane has optAgent
			continue
		}
		a := Agent{Pane: f[0], Shown: f[6] == "1"}
		a.Pid, _ = strconv.Atoi(f[1])
		a.Dead = f[2] == "1" || hasEnded(a.Pid)
		for i, field := range []*string{&a.ID, &a.Name, &a.Folder} {
			text, err := hex.DecodeString(f[3+i])
			if err != nil {
				return nil, fmt.Errorf("the session in pane %s: %w", a.Pane, err)
			}
			*field = string(text)
		}
		agents = append(agents, a)
	}
	return agents, nil
}

// agentOptions are the tmux commands that write ses into the options of the
// agent's pane.
func agentOptions(pane string, ses Session) []string {
	var cmds []string
	for _, o := range [][]string{
		{optAgent, inHex(ses.ID)},
		{optName, inHex(ses.Name)},
		{optCodeIn, inHex(ses.Folder)},
	} {
		if cmds != nil {
			cmds = append(cmds, ";")
		}
		cmds = append(append(cmds, "set-option", "-p", "-t", pane), o...)
	}
	return cmds
}

// AssignAgent gives the agent a to the session ses, the one its process now
// runs (requirement "An agent is the session of its process"). The code
// above it is given with Assign.
func (s Server) AssignAgent(a Agent, ses Session) error { return s.run(agentOptions(a.Pane, ses)...) }

// minArgv: tmux runs a command of one word through a shell (spawn.c), and an
// agent never starts through one (design.md of change 10, D7), so it needs a
// program and at least one argument.
const minArgv = 2

// StartAgent starts argv, the agent's program and its arguments, in the
// folder of ses, below a new Neovim in that folder, shows both beside the
// list, with the list's pane listW columns wide, and moves the focus to the
// agent (requirement "One key asks for a folder and starts an agent there";
// design.md of change 10, D1, D2 and D7). Until the hub lists its session,
// the two have the window's own session id for the agent's pane (InPane) and
// the name of ses. The agent's pane stays when the agent ends, with its last
// screen (D5).
func (s Server) StartAgent(ses Session, argv []string, listW int) error {
	if len(argv) < minArgv {
		return errors.New("an agent starts with a program and at least one argument, never through a shell")
	}
	code, err := s.newPane(ses.Name)
	if err != nil {
		return err
	}
	out, err := s.Command("split-window", "-d", "-v", "-t", code, "-P", "-F", "#{pane_id}", "--", "cat").Output()
	if err != nil {
		_ = s.run("kill-pane", "-t", code)
		return fmt.Errorf("start a pane for the agent in %s: %w", ses.Name, err)
	}
	agent := strings.TrimSpace(string(out))
	ses = ses.InPane(agent)
	start, err := s.editorStart(code, ses)
	if err == nil {
		err = s.run(append(append(belongs(code, ses), ";"), agentOptions(agent, ses)...)...)
	}
	if err == nil {
		start = append(append(start, ";"), agentStart(agent, ses.Folder, argv)...)
		err = s.show(code, agent, agent, listW, false, start)
	}
	if err != nil {
		_ = s.run("kill-pane", "-t", code, ";", "kill-pane", "-t", agent)
		return fmt.Errorf("start the agent in %s: %w", ses.Name, err)
	}
	return nil
}

// RestartAgent starts argv, as StartAgent does, in the pane of the ended
// agent a, below the same Neovim, which keeps its buffers, or below a new
// one when that has ended, in the folder of ses, shows both beside the list,
// with the list's pane listW columns wide, and moves the focus to the agent
// (requirement "An ended agent is started again in its place"; design.md of
// change 10, D5 and OD 8). The two then have the window's own session id for
// the agent's pane and the name of ses, as after StartAgent, until the hub
// lists the new agent's session.
func (s Server) RestartAgent(a Agent, ses Session, argv []string, listW int) error {
	if len(argv) < minArgv {
		return errors.New("an agent starts with a program and at least one argument, never through a shell")
	}
	eds, err := s.Editors()
	if err != nil {
		return err
	}
	ses = ses.InPane(a.Pane)
	start := append(append(agentOptions(a.Pane, ses), ";"), agentStart(a.Pane, ses.Folder, argv)...)
	var code, newCode string
	for _, e := range eds {
		if e.ID == a.ID {
			code = e.Pane
			c := ses
			c.Folder = e.Folder
			start = append(append(start, ";"), belongs(code, c)...)
		}
	}
	if code == "" {
		var startCode []string
		if newCode, startCode, err = s.newCode(ses, a.Pane); err != nil {
			return err
		}
		code, start = newCode, append(append(startCode, ";"), start...)
	}
	if err := s.show(code, a.Pane, a.Pane, listW, false, start); err != nil {
		if newCode != "" {
			_ = s.run("kill-pane", "-t", newCode)
		}
		return fmt.Errorf("start the agent in %s again: %w", ses.Name, err)
	}
	return nil
}

// PutAway closes the pane of the ended agent a once the Neovim above it has
// ended too (requirement "An agent that ended keeps its last screen",
// scenario "Put away"). When it has the focus, that goes to its heir first,
// because tmux would choose a pane, such as the agent beside it, and runs no
// pane-exited for a pane that is killed (heirHook).
func (s Server) PutAway(a Agent) error {
	sc, err := s.Screen()
	if err != nil {
		return err
	}
	cmds := []string{"kill-pane", "-t", a.Pane}
	if sc.Focus == a.Pane {
		cmds = append([]string{"select-pane", "-t", sc.heir(a.Pane), ";"}, cmds...)
	}
	return s.run(cmds...)
}

// agentStart are the tmux commands that start argv in the agent's pane, in
// folder, given through optFolder as Neovim's is and each argument through
// argument, so that neither a shell nor tmux's formats read the folder or an
// argument (requirement "Nothing from outside reaches the
// agent's command line"). remain-on-exit keeps the pane when the agent ends;
// tmux's own line about an ended pane would push the first line of its
// screen out, so remain-on-exit-format is empty where tmux has it, from 3.3
// on, and -q lets 3.2a ignore it (design.md of change 10, D5).
func agentStart(pane, folder string, argv []string) []string {
	cmds := []string{
		"set-option", "-p", "-t", pane, "remain-on-exit", "on", ";",
		"set-option", "-q", "-p", "-t", pane, "remain-on-exit-format", "", ";",
		"set-option", "-s", optFolder, argument(folder), ";",
		"respawn-pane", "-k", "-t", pane, "-c", "#{" + optFolder + "}", "--",
	}
	for _, a := range argv {
		cmds = append(cmds, argument(a))
	}
	return cmds
}

// ShowAgent shows the agent of the session id, below its code when its
// Neovim runs, as ShowCode places them, with the list's pane listW columns
// wide, and moves the focus to the agent (requirement "alt-n goes to the
// next agent that waits"). It starts no Neovim.
func (s Server) ShowAgent(id string, listW int) error { return s.showAgent(id, listW, false) }

// ShowAgentBeside is ShowAgent in a new column right of the session used
// last, for a session whose code cannot open, as ShowCodeBeside places code
// (side-by-side requirement "ctrl-v starts what enter would start").
func (s Server) ShowAgentBeside(id string, listW int) error { return s.showAgent(id, listW, true) }

// showAgent is ShowAgent, with beside ShowAgentBeside.
func (s Server) showAgent(id string, listW int, beside bool) error {
	ps, err := s.panes()
	if err != nil {
		return err
	}
	code, agent := ps.of(id)
	if agent == "" {
		return errors.New("the window has no agent of this session")
	}
	return s.show(code, agent, agent, listW, beside, nil)
}

// Whole brings back the whole window when one pane fills it (requirement
// "alt-n goes to the next agent that waits").
func (s Server) Whole() error {
	return s.run("if-shell", "-F", "-t", shownWindow, "#{window_zoomed_flag}", "resize-pane -Z -t "+shownWindow)
}

// ZoomList fills the window with the list's pane, as alt-s does there, so
// that the key help is not cut; the panes beside it keep their sizes while
// they are hidden (tui requirement "The key help fills the window"; design.md
// of change 138, D 1).
func (s Server) ZoomList() error { return s.run("resize-pane", "-Z", "-t", listPane) }

// optMessage is the server option through which Say gives display-message
// its text: display-message expands the text it is given, but not the
// value of an option that the text names (design.md of change 10, "What was
// tried and what was read", item 6).
const optMessage = "@aphelion_message"

// Say shows text, which may hold a session's name, in place of the key line
// of the terminal used last until its next key: display-message -d 0 sets
// no time (requirement "alt-n on a session started elsewhere says where it
// is answered"; ADR 0001; design.md of change 10, D4). tmux draws no pane's
// output while it shows a message, unless -C asks it to, from tmux 3.6 on;
// an older tmux refuses -C, and Say then shows the message without it
// (ADR 0057).
func (s Server) Say(text string) error {
	set := []string{"set-option", "-s", optMessage, drawn(text), ";", "display-message", "-d", "0"}
	if s.run(slices.Concat(set, []string{"-C", "#{" + optMessage + "}"})...) == nil {
		return nil
	}
	return s.run(slices.Concat(set, []string{"#{" + optMessage + "}"})...)
}

// halves: the code and the agent share the height above the key line
// evenly, the agent taking the odd line (owner decision, issue #10,
// 2026-12-26, OD 7; draft ADR 0037).
const halves = 2

// titles are the title lines of the code and the agent, one above each,
// which tmux draws within the window's height (requirement "The agent stands
// below its code", scenario "120 by 36").
const titles = 2

// EvenAgent shares the height of the code and the agent of each session on
// screen evenly (agentHeight), once no pane fills the window, as FitList
// does (requirement "The agent stands below its code"; agents requirement
// "Each session on screen keeps its agent below its code"). The height comes
// from the window's, because a pane in full screen has all of it. With no
// agent below code there is nothing to share.
func (s Server) EvenAgent() error {
	sc, err := s.Screen()
	if err != nil {
		return err
	}
	var cmds []string
	for _, c := range sc.Columns {
		if c.Code != "" && c.Agent != "" {
			cmds = append(cmds, "resize-pane -t "+c.Agent+" -y "+strconv.Itoa(agentHeight(sc.Height)))
		}
	}
	if cmds == nil {
		return nil
	}
	return s.run(onceWhole(evenHook, strings.Join(cmds, " ; "))...)
}
