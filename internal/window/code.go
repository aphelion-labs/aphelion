package window

import (
	"cmp"
	_ "embed" // editorLua
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
)

// editorLua is aphelion's part of each Neovim of the window, given on its
// command line (design.md D3).
//
//go:embed editor.lua
var editorLua string

// The window's tmux targets: the first window of aphelion's session shows
// the list in its first pane and the code beside it; each Neovim out of
// sight has a window of its own (design.md D2).
const (
	shownWindow = sessionName + ":0"
	listPane    = shownWindow + ".0"
	codePane    = shownWindow + ".1"
	agentPane   = shownWindow + ".2" // below the code, when both are shown (arrange)
)

// Session is the session that the code in a Neovim belongs to.
type Session struct {
	ID, Name string
	Folder   string // where its Neovim started
	AgentPID int    // the process of its agent; 0 when it is not known or had ended
}

// Pane options of each Neovim's pane: its Session, which so outlives the
// list and its session's place in it (requirement "Open code keeps a row"),
// the texts in hex so that tmux gives them back as they are (3.4 prints $ as
// \$); and the id of the Neovim process with the buffers, which Neovim
// stores itself (Aphelion.record of editor.lua; requirement "Nothing of the
// window runs after quitting").
const (
	optSession  = "@aphelion_session"
	optName     = "@aphelion_name"
	optCodeIn   = "@aphelion_code_folder"
	optAgentPID = "@aphelion_agent_pid"
	optPid      = "@aphelion_pid"
)

// editorFormat is what Editors reads of a pane, in editorFields fields.
const (
	editorFormat = "#{pane_id} #{" + optPid + "} #{" + optAgentPID + "} #{" + optSession + "} #{" + optName + "} #{" + optCodeIn + "}"
	editorFields = 6
)

// inHex is s so that no character of it means anything to tmux.
func inHex(s string) string { return hex.EncodeToString([]byte(s)) }

// belongs are the tmux commands that write ses into the options of pane.
func belongs(pane string, ses Session) []string {
	var cmds []string
	for _, o := range [][]string{
		{optSession, inHex(ses.ID)},
		{optName, inHex(ses.Name)},
		{optCodeIn, inHex(ses.Folder)},
		{optAgentPID, strconv.Itoa(ses.AgentPID)},
	} {
		if cmds != nil {
			cmds = append(cmds, ";")
		}
		cmds = append(append(cmds, "set-option", "-p", "-t", pane), o...)
	}
	return cmds
}

// Assign gives the Neovim e to ses: its session under a new name, or the
// session that took over its session's process (requirement "Open code
// follows its process to a new session").
func (s Server) Assign(e Editor, ses Session) error { return s.run(belongs(e.Pane, ses)...) }

// optFolder is the server option through which a new Neovim gets its folder:
// respawn-pane -c expands what it is given as a format, in which # and #[
// have no escape that every tmux reads alike (format_expand1 in format.c),
// but not the value of an option that the format names.
const optFolder = "@aphelion_folder"

// argument is s, text from a session, as an argument of a tmux command: a
// last ; gets a \ before it, without which it ends the command, also in an
// argument of its own (cmd_parse_from_arguments in tmux's cmd-parse.y;
// requirement "Text from sessions is only text to tmux").
func argument(s string) string {
	if rest, ok := strings.CutSuffix(s, ";"); ok {
		return rest + `\;`
	}
	return s
}

// drawn is s, text from a session, as an argument that tmux draws: each # is
// doubled, which tmux draws as one #, so s is never a format, a style or a
// command (design.md D4, requirement "Text from sessions is only text to
// tmux").
func drawn(s string) string { return argument(Literal(s)) }

// Layout reports the width of the window, whether code is shown beside the
// list, and whether one pane fills the window (requirement "alt-s is full
// screen and back").
func (s Server) Layout() (width int, code, zoomed bool, err error) {
	out, err := s.Command("display-message", "-p", "-t", shownWindow,
		"#{window_width} #{window_panes} #{window_zoomed_flag}").Output()
	if err != nil {
		return 0, false, false, fmt.Errorf("ask tmux for the window's size: %w", err)
	}
	w, rest, _ := strings.Cut(strings.TrimSpace(string(out)), " ")
	panes, zoom, _ := strings.Cut(rest, " ")
	width, err = strconv.Atoi(w)
	if err != nil {
		return 0, false, false, fmt.Errorf("tmux reports the window's width as %q", w)
	}
	return width, panes != "1", zoom == "1", nil
}

// ListActive says whether the list's pane has the focus in the window, also
// while the terminal itself has not (changes requirement "The page never
// takes the focus from where the user is").
func (s Server) ListActive() (bool, error) {
	out, err := s.Command("display-message", "-p", "-t", listPane, "#{pane_active}").Output()
	if err != nil {
		return false, fmt.Errorf("ask tmux for the pane with the focus: %w", err)
	}
	return strings.TrimSpace(string(out)) == "1", nil
}

// FitList sets the list's pane to listW columns; the code takes the rest
// (requirement "The list stands beside the code"). While one pane fills the
// window it waits until that ends, because resize-pane would end it
// (requirement "The widths follow the list and the window").
func (s Server) FitList(listW int) error { return s.run(fit(listW)...) }

// layoutHook is tmux's hook that runs when full screen starts or ends, among
// other changes of the window's layout.
const layoutHook = "window-layout-changed"

// whole is a tmux format that is 1 while no pane fills the window.
const whole = "#{?window_zoomed_flag,0,1}"

// The places in layoutHook, a list in tmux, of the hooks of fit and of
// EvenAgent, so that neither replaces the other.
const (
	fitHook  = layoutHook + "[0]"
	evenHook = layoutHook + "[1]"
)

// onceWhole are the tmux commands that run cmd, a tmux command, once no pane
// fills the window: a hook at the place hook that runs it at the first
// change of the layout that finds no pane in full screen and then removes
// itself, and the same at once. The hook is one per place, so the newest cmd
// wins.
func onceWhole(hook, cmd string) []string {
	run := "set-hook -u -w -t " + shownWindow + " " + hook + " ; " + cmd
	return []string{
		"set-hook", "-w", "-t", shownWindow, hook, "if-shell -F -t " + shownWindow + " '" + whole + "' '" + run + "'", ";",
		"if-shell", "-F", "-t", shownWindow, whole, run,
	}
}

// fit are the tmux commands of FitList.
func fit(listW int) []string {
	return onceWhole(fitHook, "resize-pane -t "+listPane+" -x "+strconv.Itoa(listW))
}

// FocusCode moves the focus to the code beside the list (requirement
// "ctrl-l moves from the list to the code"). tmux shows the whole window
// again when one pane filled it (requirement "alt-s is full screen and
// back").
func (s Server) FocusCode() error { return s.run("select-pane", "-t", codePane) }

// ShowCode shows the Neovim of ses beside the list, with the agent that the
// window started for it below it, with the list's pane listW columns wide,
// and moves the focus to the code. When the session has no Neovim, it
// starts one in the session's folder, with its name as the title, above its
// agent when it has one. The Neovim and agent shown before go to a window of
// their own and keep running (requirements "Enter opens the session's code
// in its own Neovim", "Each opened session keeps its Neovim" and "Enter
// shows a session's agent with its code").
func (s Server) ShowCode(ses Session, listW int) error {
	ps, err := s.panes()
	if err != nil {
		return err
	}
	code, agent := ps.of(ses.ID)
	if code != "" {
		return s.show(code, agent, code, listW, nil)
	}
	code, start, err := s.newCode(ses, agent)
	if err != nil {
		return err
	}
	if err := s.show(code, agent, code, listW, start); err != nil {
		_ = s.run("kill-pane", "-t", code)
		return fmt.Errorf("start Neovim for %s: %w", ses.Name, err)
	}
	return nil
}

// newCode makes a pane for a new Neovim of ses, out of sight or, when agent
// is not "", above that pane of the session's agent, whose Neovim has ended
// (requirement "Enter shows a session's agent with its code"). It returns
// the pane and the tmux commands that start the Neovim there. The pane has
// its session before it gets its place, so that arrange and EvenAgent know
// it for the code.
func (s Server) newCode(ses Session, agent string) (code string, start []string, err error) {
	if code, err = s.newPane(ses.Name); err != nil {
		return "", nil, err
	}
	start, err = s.editorStart(code, ses)
	if err == nil {
		place := belongs(code, ses)
		if agent != "" {
			place = append(place, ";", "join-pane", "-d", "-v", "-b", "-s", code, "-t", agent)
		}
		err = s.run(place...)
	}
	if err != nil {
		_ = s.run("kill-pane", "-t", code)
		return "", nil, fmt.Errorf("make a place for the Neovim of %s: %w", ses.Name, err)
	}
	return code, start, nil
}

// show shows code and agent, the panes of one session, either of them ""
// when the session has none, beside the list, with the list's pane listW
// columns wide, moves the focus to focus, shares the height between them
// and then runs the tmux commands start. The panes shown before go to the
// window that code or agent leaves. Programs start last, in panes that have
// their size: one whose terminal changes its size while it starts can miss
// that, as Neovim 0.7.0 does. A new pane has its session already (belongs,
// agentOptions).
func (s Server) show(code, agent, focus string, listW int, start []string) error {
	ps, err := s.panes()
	if err != nil {
		return err
	}
	cmds := ps.arrange(code, agent)
	cmds = append(append(cmds, "select-pane", "-t", focus, ";"), fit(listW)...)
	if err := s.run(cmds...); err != nil {
		return err
	}
	if err := s.EvenAgent(); err != nil {
		return err
	}
	if start == nil {
		return nil
	}
	return s.run(start...)
}

// pane is one pane of the window's session, as panes reads it.
type pane struct {
	id          string
	shown       bool   // in the window with the list, beside it
	code, agent string // the hex session id of a Neovim's pane (optSession) or of an agent's (optAgent)
}

// panes are the panes of the window's session.
type panes []pane

// paneFields are the fields of each line that panes reads.
const paneFields = 4

// panes lists the panes of the window's session, without the list's.
func (s Server) panes() (panes, error) {
	out, err := s.Command("list-panes", "-s", "-t", sessionName,
		"-F", "#{window_index}.#{pane_index} #{pane_id} #{"+optSession+"} #{"+optAgent+"}").Output()
	if err != nil {
		return nil, fmt.Errorf("ask tmux for the panes: %w", err)
	}
	var ps panes
	for line := range strings.SplitSeq(strings.TrimRight(string(out), "\n"), "\n") {
		f := strings.Split(line, " ")
		if len(f) != paneFields || f[0] == firstPane && f[2] == "" && f[3] == "" {
			continue
		}
		ps = append(ps, pane{id: f[1], shown: strings.HasPrefix(f[0], "0."), code: f[2], agent: f[3]})
	}
	return ps, nil
}

// of returns the panes of the Neovim and of the agent of session id, each ""
// when it has none.
func (ps panes) of(id string) (code, agent string) {
	for _, p := range ps {
		switch inHex(id) {
		case p.code:
			code = p.id
		case p.agent:
			agent = p.id
		}
	}
	return code, agent
}

// arrange are the tmux commands that bring code and agent, the panes of one
// session, beside the list, the agent below the code, and the panes shown
// before into the window that they leave, in the same order (design.md of
// change 10, D2). The first pane of each pair, the code or else the agent,
// takes the place of the other's first pane; the second pane goes below
// the first one, or each takes the other's place when both have one.
func (ps panes) arrange(code, agent string) []string {
	var shownCode, shownAgent string
	for _, p := range ps {
		switch {
		case !p.shown:
		case p.code != "":
			shownCode = p.id
		case p.agent != "":
			shownAgent = p.id
		}
	}
	first, shownFirst := cmp.Or(code, agent), cmp.Or(shownCode, shownAgent)
	var second, shownSecond string
	if code != "" {
		second = agent
	}
	if shownCode != "" {
		shownSecond = shownAgent
	}
	var cmds []string
	switch shownFirst {
	case first:
		return nil
	case "":
		cmds = append(cmds, "join-pane", "-d", "-h", "-s", first, "-t", listPane, ";")
	default:
		cmds = append(cmds, "swap-pane", "-d", "-s", first, "-t", shownFirst, ";")
	}
	switch {
	case second != "" && shownSecond != "":
		cmds = append(cmds, "swap-pane", "-d", "-s", second, "-t", shownSecond, ";")
	case second != "":
		cmds = append(cmds, "join-pane", "-d", "-v", "-s", second, "-t", first, ";")
	case shownSecond != "":
		cmds = append(cmds, "join-pane", "-d", "-v", "-s", shownSecond, "-t", shownFirst, ";")
	}
	return cmds
}

// newPane makes a pane in a window of its own, out of sight, for the program
// of the session name. The pane starts with cat, which waits without
// reading or writing a file, because a Neovim's socket is named after its
// pane's number, which is known only once the pane exists; the program
// then replaces cat.
func (s Server) newPane(name string) (string, error) {
	out, err := s.Command("new-window", "-d", "-P", "-F", "#{pane_id}", "--", "cat").Output()
	if err != nil {
		return "", fmt.Errorf("start a window for the code of %s: %w", name, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// editorStart returns the tmux commands that start the Neovim of ses in
// pane. Neovim's socket is named after the pane's number, which tmux
// chooses, so that no socket name comes from a session (requirement "Socket
// names never come from sessions").
func (s Server) editorStart(pane string, ses Session) ([]string, error) {
	sock := s.editorSocket(pane)
	// Pane numbers start again with a new tmux server, so a socket of this
	// name is one that a Neovim of an earlier server left behind; Neovim
	// would refuse to start on it.
	if err := os.Remove(sock); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return []string{
		"set-option", "-s", optFolder, argument(ses.Folder), ";",
		"respawn-pane", "-k", "-t", pane, "-c", "#{" + optFolder + "}",
		"--", "nvim", "--listen", sock, "--cmd", s.editorCmd(pane),
	}, nil
}

// editorCmd is the command line that Neovim runs with --cmd in pane:
// editorLua, a call that maps the keys of Keys that Neovim takes, a call
// that records Neovim's process id in the pane's option optPid, and a call
// that draws the window again once Neovim has drawn its first screen
// (Aphelion.drawn of editor.lua; ADR 0057). Their tmux commands name
// this server with -S, so they reach no other tmux server (design.md D1 and
// D3). --cmd takes one command line, and Neovim 0.7's help of :lua says
// nothing about line breaks in it, so the Lua goes in as one Lua string on
// one line, which Lua 5.1's loadstring runs (docs/tmux-and-neovim.md).
func (s Server) editorCmd(pane string) string {
	var maps []string
	for _, k := range Keys {
		if k.Vim == "" {
			continue
		}
		m := "{lhs=" + luaString(k.Vim) + ",split=" + luaString(k.Split) + ",desc=" + luaString(k.Code.Text)
		if k.Edge != nil {
			var edge []string
			for _, a := range append([]string{"tmux", "-S", s.Socket}, k.Edge...) {
				edge = append(edge, luaString(a))
			}
			m += ",edge={" + strings.Join(edge, ",") + "}"
		}
		maps = append(maps, m+"}")
	}
	var record, recorded, redraw []string
	for _, a := range []string{"tmux", "-S", s.Socket, "set-option", "-p", "-t", pane, optPid} {
		record = append(record, luaString(a))
	}
	for _, a := range []string{";", "wait-for", "-S", recordedChannel(pane)} {
		recorded = append(recorded, luaString(a))
	}
	for _, a := range []string{"tmux", "-S", s.Socket, "refresh-client"} {
		redraw = append(redraw, luaString(a))
	}
	chunk := withoutComments(editorLua) + "\nAphelion.keys({" + strings.Join(maps, ",") + "})\n" +
		"Aphelion.record({" + strings.Join(record, ",") + "},{" + strings.Join(recorded, ",") + "})\n" +
		"Aphelion.drawn({" + strings.Join(redraw, ",") + "})\n"
	return `lua assert(loadstring(` + luaString(chunk) + `, "=aphelion"))()`
}

// withoutComments is lua without its lines that hold only a comment. The
// tmux commands that start a Neovim and an agent go to the server as one
// message, which tmux's client refuses as "command too long" beyond the
// size of a message (client_main in client.c, MAX_IMSGSIZE of imsg.h,
// 16384 bytes, tmux 3.2 to 3.6), and editor.lua's comments are half of the
// Lua (issue #80, 2026-12-28).
// No string of editor.lua spans lines, so no such line is inside one.
func withoutComments(lua string) string {
	var code []string
	for l := range strings.SplitSeq(lua, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "--") {
			code = append(code, l)
		}
	}
	return strings.Join(code, "\n")
}

// luaString is s as a Lua string literal of printable ASCII: every other
// byte, the quote and the backslash are escaped, the others as \ddd, which
// stands for the byte ddd (Lua 5.1 reference manual, 2.1).
func luaString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range []byte(s) {
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c < ' ' || c > '~':
			fmt.Fprintf(&b, `\%03d`, c)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// run runs tmux with args on this server and returns what tmux says when it
// fails.
func (s Server) run(args ...string) error {
	out, err := s.Command(args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
