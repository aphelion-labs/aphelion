package window

import (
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
// \$); the title the line above the code shows (requirement "The code's
// title names its session"); and the id of the Neovim process with the
// buffers, which Neovim stores itself (Aphelion.record of editor.lua;
// requirement "Nothing of the window runs after quitting").
const (
	optSession  = "@aphelion_session"
	optName     = "@aphelion_name"
	optCodeIn   = "@aphelion_code_folder"
	optAgentPID = "@aphelion_agent_pid"
	optTitle    = "@aphelion_title"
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
		{optTitle, drawn(ses.Name)},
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
func drawn(s string) string { return argument(strings.ReplaceAll(s, "#", "##")) }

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

// FitList sets the list's pane to listW columns; the code takes the rest
// (requirement "The list stands beside the code"). While one pane fills the
// window it waits until that ends, because resize-pane would end it
// (requirement "The widths follow the list and the window").
func (s Server) FitList(listW int) error { return s.run(fit(listW)...) }

// layoutHook is tmux's hook that runs when full screen starts or ends, among
// other changes of the window's layout.
const layoutHook = "window-layout-changed"

// fit are the tmux commands of FitList: a hook that sets the width at the
// first change of the layout that finds no pane in full screen and then
// removes itself, and the same at once. The hook is one per window, so the
// newest width wins.
func fit(listW int) []string {
	const whole = "#{?window_zoomed_flag,0,1}"
	set := "set-hook -u -w -t " + shownWindow + " " + layoutHook + " ; resize-pane -t " + listPane + " -x " + strconv.Itoa(listW)
	return []string{
		"set-hook", "-w", "-t", shownWindow, layoutHook, "if-shell -F -t " + shownWindow + " '" + whole + "' '" + set + "'", ";",
		"if-shell", "-F", "-t", shownWindow, whole, set,
	}
}

// HideTitle removes the line above the panes, which ShowCode shows, once no
// code is beside the list (requirement "Without code the list takes the
// whole window").
func (s Server) HideTitle() error {
	return s.run("set-option", "-w", "-t", shownWindow, "pane-border-status", "off")
}

// FocusCode moves the focus to the code beside the list (requirement
// "ctrl-l moves from the list to the code"). tmux shows the whole window
// again when one pane filled it (requirement "alt-s is full screen and
// back").
func (s Server) FocusCode() error { return s.run("select-pane", "-t", codePane) }

// ShowCode shows the Neovim of ses beside the list, with the list's pane
// listW columns wide, and moves the focus to it. When the session has no
// Neovim yet, it starts one in the session's folder, with its name as the
// title. The Neovim shown before goes to a window of its own and keeps
// running (requirements "Enter opens the session's code in its own Neovim"
// and "Each opened session keeps its Neovim").
func (s Server) ShowCode(ses Session, listW int) error {
	out, err := s.Command("list-panes", "-s", "-t", sessionName,
		"-F", "#{window_index}.#{pane_index} #{pane_id} #{"+optSession+"}").Output()
	if err != nil {
		return fmt.Errorf("ask tmux for the panes: %w", err)
	}
	var pane, shown string // the session's Neovim, and the code beside the list
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(line)
		if f[0] != "0.0" && strings.HasPrefix(f[0], "0.") {
			shown = f[1]
		}
		if len(f) == 3 && f[2] == inHex(ses.ID) {
			pane = f[1]
		}
	}
	var start []string
	if pane == "" {
		if pane, start, err = s.newEditor(ses); err != nil {
			return err
		}
	}
	cmds := []string{"set-option", "-w", "-t", shownWindow, "pane-border-status", "top", ";"}
	switch shown {
	case pane:
	case "":
		cmds = append(cmds, "join-pane", "-d", "-h", "-s", pane, "-t", listPane, ";")
	default:
		cmds = append(cmds, "swap-pane", "-d", "-s", pane, "-t", shown, ";")
	}
	cmds = append(append(cmds, "select-pane", "-t", pane, ";"), fit(listW)...)
	if start == nil {
		return s.run(cmds...)
	}
	// Neovim starts last, in a pane that has its size: one whose terminal
	// changes its size while it starts can miss that, as 0.7.0 does.
	if err := s.run(append(append(cmds, ";"), start...)...); err != nil {
		_ = s.run("kill-pane", "-t", pane)
		return fmt.Errorf("start Neovim for %s: %w", ses.Name, err)
	}
	return nil
}

// newEditor makes a pane for the Neovim of ses, in a window of its own, out
// of sight, and returns it with the tmux commands that start Neovim in it.
// Neovim's socket is named after the pane's number, which tmux chooses, so
// that no socket name comes from a session (requirement "Socket names never
// come from sessions"). The pane starts with cat, which waits without
// reading or writing a file, because the number is known only once the pane
// exists; Neovim then replaces it.
func (s Server) newEditor(ses Session) (pane string, start []string, err error) {
	out, err := s.Command("new-window", "-d", "-P", "-F", "#{pane_id}", "--", "cat").Output()
	if err != nil {
		return "", nil, fmt.Errorf("start a window for the code of %s: %w", ses.Name, err)
	}
	pane = strings.TrimSpace(string(out))
	sock := s.editorSocket(pane)
	// Pane numbers start again with a new tmux server, so a socket of this
	// name is one that a Neovim of an earlier server left behind; Neovim
	// would refuse to start on it.
	if err := os.Remove(sock); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", nil, errors.Join(err, s.run("kill-pane", "-t", pane))
	}
	return pane, append([]string{
		"set-option", "-s", optFolder, argument(ses.Folder), ";",
		"respawn-pane", "-k", "-t", pane, "-c", "#{" + optFolder + "}",
		"--", "nvim", "--listen", sock, "--cmd", s.editorCmd(pane), ";",
	}, belongs(pane, ses)...), nil
}

// editorCmd is the command line that Neovim runs with --cmd in pane:
// editorLua, a call that maps the keys of Keys that Neovim takes, and a
// call that records Neovim's process id in the pane's option optPid. Their
// tmux commands name this server with -S, so they reach no other tmux
// server (design.md D1 and D3). --cmd takes one command line, and Neovim
// 0.7's help of :lua says nothing about line breaks in it, so the Lua goes
// in as one Lua string on one line, which Lua 5.1's loadstring runs (draft
// ADR 0025).
func (s Server) editorCmd(pane string) string {
	var maps []string
	for _, k := range Keys {
		if k.Vim == "" {
			continue
		}
		m := "{lhs=" + luaString(k.Vim) + ",split=" + luaString(k.Split) + ",desc=" + luaString(k.Code)
		if k.Edge != nil {
			var edge []string
			for _, a := range append([]string{"tmux", "-S", s.Socket}, k.Edge...) {
				edge = append(edge, luaString(a))
			}
			m += ",edge={" + strings.Join(edge, ",") + "}"
		}
		maps = append(maps, m+"}")
	}
	var record []string
	for _, a := range []string{"tmux", "-S", s.Socket, "set-option", "-p", "-t", pane, optPid} {
		record = append(record, luaString(a))
	}
	chunk := editorLua + "\nAphelion.keys({" + strings.Join(maps, ",") + "})\n" +
		"Aphelion.record({" + strings.Join(record, ",") + "})\n"
	return `lua assert(loadstring(` + luaString(chunk) + `, "=aphelion"))()`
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
