// Package window runs aphelion's window: the session list beside the user's
// own Neovim, arranged by a tmux server of aphelion's own (ADR 0022, draft
// ADR 0023). Every tmux command goes to that server through its socket in
// the hub's private folder, never to the user's tmux.
package window

import (
	"errors"
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/colorprofile"

	"github.com/aphelion-labs/aphelion/internal/notmux"
)

// socketName is the file name of the window's tmux socket in the hub's
// folder, $XDG_RUNTIME_DIR/aphelion/ (design.md D1, ADR 0023).
const socketName = "tmux.sock"

// sessionName names the one tmux session that holds the window; a second
// `aphelion tui` attaches to it (requirement "Closing the terminal closes
// nothing").
const sessionName = "aphelion"

// escapeTime is how long the server waits after Esc for the rest of a key
// such as alt-s, in milliseconds: tmux's own default from 3.5 on; before, it
// is 500, in which Esc and a fast s are taken for alt-s (tmux CHANGES, "FROM
// 3.4 TO 3.5"; ADR 0023, "Server"). It is not 0, because over a slow
// connection the two bytes of alt-s can arrive apart.
const escapeTime = "10"

// assumePasteTime switches tmux's guess off that keys which follow each other
// within so many milliseconds, 1 by default, are pasted: it hands those to
// the pane without looking at its own keys, and so loses an alt-w that
// arrives together with the text typed before it, as over a slow connection
// (`man tmux`, assume-paste-time; requirement "alt-w goes to the list from
// anywhere"; docs/tmux-and-neovim.md).
const assumePasteTime = "0"

// Server is aphelion's own tmux server, reached only through Socket.
type Server struct {
	Socket string // the path of the server's socket
}

// New returns the window's tmux server whose socket is in dir, the hub's
// folder.
func New(dir string) Server { return Server{Socket: filepath.Join(dir, socketName)} }

// Open shows the window on this terminal until the terminal leaves it. It
// first checks for tmux and Neovim and the private folder dir, then attaches
// to the window when it already runs, and otherwise starts the server with
// list, a program and its arguments, in the window's first pane
// (requirement "The window runs on a tmux server of aphelion's own"). When
// the terminal closes, this process ends with it and the window keeps
// running (requirement "Closing the terminal closes nothing"); when the
// window ends, it removes the sockets (requirement "Nothing of the window
// runs after quitting"). A list that ended while code is open is started
// again before attaching, and an error that ended the list is returned. In a
// terminal inside the window itself, it refuses before anything starts
// (requirement "The window does not open inside itself").
func Open(dir string, list []string) error {
	s := New(dir)
	if s.surrounds(notmux.Outer) {
		return errInside
	}
	tmux, err := s.CheckPrograms()
	if err != nil {
		return err
	}
	if err := PrepareDir(dir); err != nil {
		return err
	}
	runs, err := s.runs()
	switch {
	case err != nil:
		return err
	case runs:
		if err := s.restoreList(list); err != nil {
			return fmt.Errorf("start the list again: %w", err)
		}
		err = onTerminal(s.Command(append(paletteFlag(), "attach-session", "-t", sessionName)...))
	default:
		err = onTerminal(s.Command(append(paletteFlag(), startArgs(tmux, list)...)...))
	}
	listErr := s.listError()
	runs, runsErr := s.runs()
	switch {
	case runsErr != nil: // the window may still run, so its sockets stay
		return errors.Join(err, listErr, runsErr)
	case runs:
		if listErr != nil {
			listErr = fmt.Errorf("the list ended: %w\nThe code you opened stays open with its unsaved edits; aphelion tui shows it again", listErr)
		}
		return errors.Join(err, listErr)
	}
	return errors.Join(err, listErr, s.removeSockets())
}

// errInside is why the window does not open in a terminal inside it, such as
// one of its Neovim's :terminal, which would show the window in itself
// (requirement "The window does not open inside itself").
var errInside = errors.New("aphelion tui is already running here: this terminal is inside its window")

// surrounds says whether outer, the value TMUX had when aphelion started,
// names this server, so that the terminal is inside the window. tmux sets
// TMUX to the path of its socket, its process id and the session, separated
// by commas, and takes the path as all before the first comma
// (environ_for_session in tmux's environ.c, main in tmux.c). The paths
// compare as files, so another spelling of the same path counts too; a
// path that names no file is not this server.
func (s Server) surrounds(outer string) bool {
	path, _, _ := strings.Cut(outer, ",")
	theirs, err := os.Stat(path)
	if err != nil {
		return false
	}
	ours, err := os.Stat(s.Socket)
	return err == nil && os.SameFile(theirs, ours)
}

// noWindow are tmux's words for a window that does not run: without its
// session, without any session, as for the moment between the window's end
// and the server's, without its server or its socket, or with a server that
// is ending (cmd-find.c and client.c of tmux).
var noWindow = []string{"can't find session", "no current target", "no server running", "No such file or directory", "server exited"}

// runs says whether the window runs, as tmux answers. The error says that
// tmux could not tell: it did not start, or the server runs but does not
// talk to it, as after an upgrade of tmux.
func (s Server) runs() (bool, error) {
	err := s.run("has-session", "-t", sessionName)
	switch {
	case err == nil:
		return true, nil
	case slices.ContainsFunc(noWindow, func(words string) bool { return strings.Contains(err.Error(), words) }):
		return false, nil
	}
	return false, fmt.Errorf("ask tmux whether the window runs: %w", err)
}

// Command is tmux with args on this server: `-S` names its socket, and TMUX
// and TMUX_PANE are removed from the environment, so the command can reach
// no other tmux server, also from inside the user's tmux (design.md D1).
func (s Server) Command(args ...string) *exec.Cmd {
	cmd := exec.Command("tmux", append([]string{"-S", s.Socket}, args...)...)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "TMUX=") && !strings.HasPrefix(kv, "TMUX_PANE=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	return cmd
}

// settings are aphelion's tmux settings, given as commands when the server
// starts, so that no settings file is written (design.md D1). With no prefix
// key and none of tmux's default keys, in any of its key tables, every key
// reaches the program in the pane, and the user's own prefix reaches the
// user's tmux when the window runs inside it (ADR 0022). With escapeTime,
// Esc reaches Neovim at once and is no alt. `focus-events on`
// lets Neovim notice files that change on disk, and `set-clipboard on`
// passes a copy that a program makes with OSC 52 on to the terminal (owner
// decision, issue #79, 2026-12-25, OD 5). Each move of the focus is recorded
// (usedHook). tmux binds the keys of Keys that
// it handles in every pane. Every pane has a title bar at its top, the list's
// too, which shows the bar the list made for it (SetBar; window-look
// requirement "Each area has a title bar"), and the status line is the key
// line, with the format of the kind of pane with the focus, expanded again
// so that it names only the keys that do something there, or the keys of
// the question the list asks while the list has the focus (AskKeys;
// requirement "The key line names the keys of the pane with the focus";
// draft ADR 0054), whose items leave by their Rank where the window is too
// narrow for them (LineFormat); both are cut with … where they do not fit
// all the same, as tmux cuts a list. Until the list sends its colours (Colours), tmux draws them all
// without colour, the keys of the key line bold. The edge of the
// pane with the focus is coloured over its whole length also where the
// window has two panes, where tmux from 3.3 on colours only half of it
// unless pane-border-indicators is off; tmux 3.2a has no such option and
// colours all of it beside a title bar (screen_redraw_pane_border; window-look
// requirement "The area with the focus is marked"). From extendedKeysTmux on,
// tmux, its version, asks every terminal for keys in their long form and
// passes them on to a program that asks for them, so that an agent tells
// shift-enter and ctrl-enter apart from enter; every terminal, so also the
// user's own tmux, which tmux's own list of terminals does not give them
// (owner decision, issue #137, 2026-12-28; draft ADR 0059; requirement "The
// window passes on keys in their long form"). It never asks for the kitty
// keyboard protocol.
func settings(tmux string) [][]string {
	set := [][]string{
		{"set-option", "-g", "prefix", "None"},
		{"unbind-key", "-a", "-T", "prefix"},
		{"unbind-key", "-a", "-T", "root"},
		{"unbind-key", "-a", "-T", "copy-mode"},
		{"unbind-key", "-a", "-T", "copy-mode-vi"},
	}
	for _, k := range Keys {
		if k.Tmux != nil {
			set = append(set, append([]string{"bind-key", "-n"}, k.Tmux...))
		}
	}
	for _, h := range usedHooks {
		set = append(set, []string{"set-hook", "-g", h, usedHook})
	}
	taken := edgesBefore
	if atLeast(tmux, narrowEdgesTmux) {
		taken = edges
	}
	set = append(set, []string{"set-option", "-g", optEdges, taken})
	if atLeast(tmux, extendedKeysTmux) {
		set = append(set,
			[]string{"set-option", "-s", "extended-keys", "on"},
			[]string{"set-option", "-as", "terminal-features", "*:extkeys"},
		)
	}
	return append(set,
		[]string{"set-option", "-s", "escape-time", escapeTime},
		[]string{"set-option", "-g", "assume-paste-time", assumePasteTime},
		[]string{"set-option", "-g", "focus-events", "on"},
		[]string{"set-option", "-s", "set-clipboard", "on"},
		[]string{"set-hook", "-g", "pane-exited", "wait-for -S " + exitedChannel},
		[]string{"set-hook", "-g", "pane-exited[1]", heirHook},
		[]string{"set-hook", "-g", "client-attached", "wait-for -S " + clientsChannel},
		[]string{"set-hook", "-g", "client-detached", "wait-for -S " + clientsChannel},
		[]string{"set-option", "-g", "pane-border-status", "top"},
		[]string{"set-option", "-gq", "pane-border-indicators", "off"},
		[]string{"set-option", "-g", "pane-border-format", cutList(barFormat)},
		[]string{"set-option", "-g", optKeysList, LineFormat(Keys, func(k Key) Does { return k.List })},
		[]string{"set-option", "-g", optKeysCode, LineFormat(Keys, func(k Key) Does { return k.Code })},
		[]string{"set-option", "-g", optKeysAgent, LineFormat(Keys, func(k Key) Does { return k.Agent })},
		[]string{
			"set-option", "-g", "status-format[0]",
			cutList(keyLead + "#{?" + optKeysAsked + ",#{E:" + optKeysAsked + "},#{?" + optAgent + ",#{E:" + optKeysAgent + "}," +
				"#{?" + optSession + ",#{E:" + optKeysCode + "},#{E:" + optKeysList + "}}}}"),
		},
		[]string{"set-option", "-g", "status-style", "default"},
		[]string{"set-option", "-g", optKeyStyle, Style{Bold: true}.tmux()},
		[]string{"set-option", "-g", optWordStyle, Style{}.tmux()},
		[]string{"set-option", "-g", "pane-border-style", "default"},
		[]string{"set-option", "-g", "pane-active-border-style", "default"},
		[]string{"set-option", "-g", "message-style", "default"},
	)
}

// exitedChannel is the tmux channel of wait-for that the hook pane-exited
// signals when the program of a pane has ended and its pane is gone.
const exitedChannel = "aphelion-pane-exited"

// AwaitPaneExit returns once a pane of the window has gone because its
// program ended, such as a Neovim after :q, also one that went before
// AwaitPaneExit waits, because tmux keeps a signal that no one waits for yet
// (cmd-wait-for.c). Without it the list would hear of the end only when its
// own pane changes its size with it, which it does not above an agent or out
// of sight (requirement "An agent that ended keeps its last screen", scenario
// "Put away"). The error says that tmux no longer answers, as when the
// window has ended.
func (s Server) AwaitPaneExit() error { return s.run("wait-for", exitedChannel) }

// clientsChannel is the tmux channel of wait-for that the hooks
// client-attached and client-detached signal when a terminal shows the
// window or has left it.
const clientsChannel = "aphelion-clients"

// AwaitClients returns once a terminal shows the window, except for the one
// that started it, or has left it, also one that did so before AwaitClients
// waits, as in AwaitPaneExit (window-look requirement "The terminal's
// background chooses the scheme"). The error says that tmux no longer
// answers, as when the window has ended.
func (s Server) AwaitClients() error { return s.run("wait-for", clientsChannel) }

// Palette says whether at least one terminal shows the window and tmux takes
// every one that does for a terminal with 256 colours, the feature 256 of
// paletteFlag or of a terminal that tmux recognises. For another, tmux turns
// a colour into one of the terminal's own 16 or 8, whose contrast nobody
// knows, so the window then draws no colour (colour_256to16 and tty_check_fg
// of tmux; window-look requirement "With fewer than 256 colours the window
// draws no colour"; ADR 0050, ADR 0051).
func (s Server) Palette() (bool, error) {
	out, err := s.Command("list-clients", "-t", sessionName, "-F", "#{client_termfeatures}").Output()
	if err != nil {
		return false, fmt.Errorf("ask tmux which terminals show the window: %w", err)
	}
	// One line for each terminal, its features separated by commas; without
	// any terminal one empty line is left, which has no 256 either.
	for features := range strings.SplitSeq(strings.TrimSuffix(string(out), "\n"), "\n") {
		if !slices.Contains(strings.Split(features, ","), "256") {
			return false, nil
		}
	}
	return true, nil
}

// paletteFlag makes tmux take this terminal for one with 256 colours when
// its environment says that it has as many or more, as the list would take
// it without a window. Otherwise the terminal is what tmux makes of it.
func paletteFlag() []string {
	if colorprofile.Env(os.Environ()) < colorprofile.ANSI256 {
		return nil
	}
	return []string{"-2"}
}

// Pane options of each pane's title bar, which the list makes (Bar).
const (
	optBarOn    = "@aphelion_bar_on"
	optBarOff   = "@aphelion_bar_off"
	optWhereOn  = "@aphelion_where_on"
	optWhereOff = "@aphelion_where_off"
	optRoom     = "@aphelion_room"
	optShortOn  = "@aphelion_short_on"
	optShortOff = "@aphelion_short_off"
	optShort    = "@aphelion_short"
	optBarName  = "@aphelion_bar_name"
	optBarState = "@aphelion_bar_state"
)

// optEdges is the global option with how many cells of a pane's width tmux
// keeps for the edge around a title: two before it, and up to 3.5a two after
// it (screen_redraw_make_pane_status in tmux's screen-redraw.c: sx - 4 at
// tags 3.2a to 3.5a, sx - 2 from narrowEdgesTmux on). titleRoom is what is
// left for the title, as a format of tmux.
const (
	optEdges        = "@aphelion_edges"
	edgesBefore     = "4"
	edges           = "2"
	narrowEdgesTmux = "3.6"
	titleRoom       = "#{e|-|:#{pane_width},#{" + optEdges + "}}"
)

// barFormat is the title bar at the top of a pane: the bar the list made for
// it with or without the focus, and its folder where the pane is at least
// as wide as the bar needs with it, so that the folder goes before the
// session's name is cut (window-look requirements "Each area has a title
// bar" and "The area with the focus is marked";
// requirements "The code's title names its session" and "The agent's title
// names its session").
var barFormat = "#{?pane_active," + BarFormat(true) + "," + BarFormat(false) + "}"

// BarFormat is barFormat with the focus or without: the bar's short form
// where it has one and the pane has no room for the whole one (agents
// requirement "In a narrow title the state keeps its icon"; requirement "The
// code's title names its session").
func BarFormat(focus bool) string {
	bar, where, short := optBarOff, optWhereOff, optShortOff
	if focus {
		bar, where, short = optBarOn, optWhereOn, optShortOn
	}
	return "#{?#{e|<:" + titleRoom + ",#{" + optShort + "}},#{E:" + short + "}," +
		"#{" + bar + "}" + whereFormat + "#{" + where + "},}}"
}

// Fits is yes where a title of width cells has room, and else no, as a format
// of tmux for a Bar's short form. Both are formats too, with each comma
// outside #{} written as #, because it would end them.
func Fits(width int, yes, no string) string {
	return "#{?#{e|>=:" + titleRoom + "," + strconv.Itoa(width) + "}," + yes + "," + no + "}"
}

// BarName and BarState are Bar.Name and Bar.State in a Bar's short form. tmux
// reads the value of an option that a format names as text, whatever stands
// in it (requirement "Text from sessions is only text to tmux").
const (
	BarName  = "#{" + optBarName + "}"
	BarState = "#{" + optBarState + "}"
)

// ShortName is BarName shortened at the right to the title's room less rest
// cells, with mark after it, whose width is not counted.
func ShortName(rest int, mark string) string {
	return "#{=/#{e|-|:" + titleRoom + "," + strconv.Itoa(rest) + "}/" + mark + ":" + optBarName + "}"
}

// whereFormat starts a condition that holds where the pane has room for the
// folder; an empty optRoom, as the list's, counts as no width, as does an
// empty optShort.
const whereFormat = "#{?#{e|>=:#{pane_width},#{" + optRoom + "}},"

// Bar is a pane's title bar as the list draws it, each part a format of
// tmux in which text from sessions went through Literal.
type Bar struct {
	On, Off           string // the bar with and without the focus, without the folder
	WhereOn, WhereOff string // the folder, after On and after Off
	Room              int    // the narrowest pane that shows the folder
	// ShortOn and ShortOff are the bar where a title of Short cells has no
	// room, made with Fits, BarName, ShortName and BarState; Short is 0 for
	// the list's, which has none. Name is the session's name and State the
	// word of its state, for those three.
	ShortOn, ShortOff string
	Short             int
	Name, State       string
}

// SetBar gives pane, a pane's id, its title bar b.
func (s Server) SetBar(pane string, b Bar) error {
	var cmds []string
	for _, o := range [][2]string{
		{optBarOn, b.On},
		{optBarOff, b.Off},
		{optWhereOn, b.WhereOn},
		{optWhereOff, b.WhereOff},
		{optRoom, strconv.Itoa(b.Room)},
		{optShortOn, b.ShortOn},
		{optShortOff, b.ShortOff},
		{optShort, strconv.Itoa(b.Short)},
		{optBarName, Literal(b.Name)},
		{optBarState, Literal(b.State)},
	} {
		if cmds != nil {
			cmds = append(cmds, ";")
		}
		cmds = append(cmds, "set-option", "-p", "-t", pane, o[0], argument(o[1]))
	}
	return s.run(cmds...)
}

// SetListBar gives the list's pane its title bar b.
func (s Server) SetListBar(b Bar) error { return s.SetBar(listPane, b) }

// SetGround gives pane, an agent's pane, the style st for the cells to which
// the agent gives no colour of its own, as tmux's window-style of that pane;
// the zero Style gives it none (window-look requirement "The agent's pane
// takes the scheme's background").
func (s Server) SetGround(pane string, st Style) error {
	return s.run("set-option", "-p", "-t", pane, "window-style", st.tmux())
}

// Literal is text from a session as tmux draws it in a format: each #
// doubled, which tmux draws as one #, so that the text is never a format, a
// style or a command (requirement "Text from sessions is only text to tmux").
func Literal(s string) string { return strings.ReplaceAll(s, "#", "##") }

// Global options with the key line's format for each kind of pane, and
// options of the list's pane: the keys of the question it asks, "" while it
// asks none, what each of them does, by its place after optAskedDoes, and
// whether one of its rows is selected, "" while it has none
// (requirement "The key line names the keys of the pane with the focus";
// draft ADR 0024, draft ADR 0054).
const (
	optKeysList  = "@aphelion_keys_list"
	optKeysCode  = "@aphelion_keys_code"
	optKeysAgent = "@aphelion_keys_agent"
	optKeysAsked = "@aphelion_keys_asked"
	optAskedDoes = "@aphelion_asked_does_"
	optSelected  = "@aphelion_selected"
)

// SelectedRow says whether a row of the list is selected, so that the key
// line names the keys that act on it (requirement "The key line names the
// keys of the pane with the focus", scenario "No session in the list").
func (s Server) SelectedRow(yes bool) error {
	value := ""
	if yes {
		value = "1"
	}
	return s.run("set-option", "-p", "-t", listPane, optSelected, value)
}

// AskKeys shows the keys of a question that the list asks, its, on the key
// line while the list has the focus; none shows the list's own keys again
// (requirement "One line shows aphelion's keys", scenario "A question"). What
// an item does is plain text, also with a session's name in it: each goes
// into an option of its own, which the line only names, because the status
// line expands optKeysAsked as a format and a time, in which a # and a %
// have a meaning, but not the value of an option that it names (requirement
// "Text from sessions is only text to tmux").
func (s Server) AskKeys(its []Item) error {
	var cmds []string
	named := slices.Clone(its)
	for i, it := range its {
		opt := optAskedDoes + strconv.Itoa(i)
		cmds = append(cmds, "set-option", "-p", "-t", listPane, opt, drawn(it.Does), ";")
		named[i].Does = "#{" + opt + "}"
	}
	return s.run(append(cmds, "set-option", "-p", "-t", listPane, optKeysAsked, itemsFormat(named))...)
}

// cutList is the tmux format f drawn as a list, which tmux cuts at the right
// edge and ends with the marker … where it does not fit (`man tmux`,
// "STYLES", list=right-marker; requirement "One line shows aphelion's
// keys").
func cutList(f string) string {
	return "#[align=left list=on]" + f + "#[list=right-marker]…#[nolist]"
}

// Style is a style of tmux: a text colour and a background, each tmux's
// default when nil, and bold.
type Style struct {
	Fg, Bg color.Color
	Bold   bool
}

// Colours are the styles in which tmux draws its own parts of the window,
// from the list's colour scheme; the zero Colours draws them without colour
// (window-look requirements "The window takes its colours from a scheme" and
// "Without colour the icons and words carry everything").
type Colours struct {
	Status Style // the key line, and its ` · `
	Key    Style // a key's name in the key line
	Word   Style // what a key does in the key line
	Border Style // the lines between the panes
	Focus  Style // the edge of the pane with the focus (focusEdge)
	// Message is what the window says in place of the key line (Say),
	// which tmux would otherwise draw in the terminal's own yellow.
	Message Style
}

// focusEdge is c.Focus as tmux's style of the edge of the pane with the
// focus, but c.Border for the code while an agent stands below it: tmux
// counts the line of the agent's title bar as the code's edge too, so the
// edge would run past the code and colour the cells before the agent's
// title, and the code's title bar alone marks it (window-look requirement
// "The area with the focus is marked"; design.md of change 125, D 3). Full screen, no agent is in sight.
// In a column only the code's agent stands below the code (Screen), so code
// that is not at the bottom has its agent below it.
func focusEdge(c Colours) string {
	in := func(st Style) string { return strings.ReplaceAll(st.tmux(), ",", " ") } // a comma ends a part of the condition
	return "#{?#{&&:#{&&:#{?pane_at_bottom,0,1},#{" + optSession + "}},#{==:#{window_zoomed_flag},0}}," + in(c.Border) + "," + in(c.Focus) + "}"
}

// Colours gives tmux the styles c (ADR 0051, draft ADR 0054).
func (s Server) Colours(c Colours) error {
	return s.run("set-option", "-g", "status-style", c.Status.tmux(), ";",
		"set-option", "-g", optKeyStyle, c.Key.tmux(), ";",
		"set-option", "-g", optWordStyle, c.Word.tmux(), ";",
		"set-option", "-g", "pane-border-style", c.Border.tmux(), ";",
		"set-option", "-g", "pane-active-border-style", focusEdge(c), ";",
		"set-option", "-g", "message-style", c.Message.tmux())
}

// Format is text, a format of tmux, drawn in the style st and nothing of the
// style before it.
func (st Style) Format(text string) string { return "#[default]#[" + st.tmux() + "]" + text }

// tmux is st as tmux writes a style, each colour as #RRGGBB, which tmux
// rounds by its own rule where a terminal has only 256 colours (design.md
// of change 125, D 6), or "default" for a style without colour or bold.
func (st Style) tmux() string {
	var parts []string
	for _, c := range []struct {
		key string
		c   color.Color
	}{{"fg", st.Fg}, {"bg", st.Bg}} {
		if c.c != nil {
			rgba := color.RGBAModel.Convert(c.c).(color.RGBA)
			parts = append(parts, fmt.Sprintf("%s=#%02x%02x%02x", c.key, rgba.R, rgba.G, rgba.B))
		}
	}
	if st.Bold {
		parts = append(parts, "bold")
	}
	if len(parts) == 0 {
		return "default"
	}
	return strings.Join(parts, ",")
}

// startArgs starts the server without reading any configuration file
// (`-f /dev/null`), applies the settings for tmux, its version, and opens
// the window's session on this terminal with list as the program of its
// first pane, given as an argument list so no shell runs (design.md D4).
func startArgs(tmux string, list []string) []string {
	args := []string{"-f", os.DevNull}
	for _, c := range settings(tmux) {
		args = append(append(args, c...), ";")
	}
	return append(append(args, "new-session", "-s", sessionName, "--"), list...)
}

// onTerminal runs cmd on this process's terminal.
func onTerminal(cmd *exec.Cmd) error {
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
