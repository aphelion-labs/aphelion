package main

// Tests of the situations in which only the code or only the agent of a
// session is there, has ended, or belongs to another process, where tmux
// decides what the list hears and what is on screen (design.md of change 10,
// D10). internal/tui goes through every situation with a stand-in for tmux.

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// step is one line of a story: what happens, and what the window then shows.
type step struct {
	// do is a word of act.do and what it is about.
	do string
	// beside is what stands beside the list, from top to bottom: "code",
	// "new" for code that was not there before, "agent" for the agent
	// started last while it runs, "ended" once it has ended; * marks the
	// focus.
	beside string
	// rows are the rows of the list, with their status, separated by "; ".
	rows string
	// says is a text that the window shows too.
	says string
}

const (
	isGone    = "The folder of app is gone:"
	sesIsGone = "The folder of ses is gone:"
	elsewhere = "ses is answered in its own terminal."
	isShown   = "Waiting for your answer alt-g answer it \U000F024B" // whole, from the status to the folder's icon
	isHidden  = "enter show it, then alt-g answer it"
)

// stories are the situations, each reached as a user reaches it. A story
// whose name ends in "no daemon" has none, so the list hears only from tmux.
var stories = []struct {
	name  string
	steps []step
}{
	{"the Neovim ends first, no daemon", []step{
		{"agent app", "new agent*", "app agent open", ""},
		{":q", "agent", "app agent open", ""},
		{"end", "ended", "app agent ended", ""},
		{"resize", "ended", "app agent ended", ""},
		{"enter app", "new* ended", "app agent ended", ""},
		{":q", "", "", ""},
	}},
	{"the agent ends first, no daemon", []step{
		{"agent app", "new agent*", "app agent open", ""},
		{"end", "code ended*", "app agent ended", ""},
		{":q", "", "", ""},
	}},
	{"the agent ends out of sight, no daemon", []step{
		{"agent app", "new agent*", "app agent open", ""},
		{":q", "agent", "app agent open", ""},
		{"agent other", "new agent*", "app agent open; other agent open", ""},
		{"end first", "code agent*", "app agent ended; other agent open", ""},
		{"enter app", "new* ended?", "app agent ended; other agent open", ""},
	}},
	{"the Neovim ends first, with a hub", []step{
		{"agent app", "new agent*", "app agent open", ""},
		{"hub runs", "code agent*", "ses working", ""},
		{":q", "agent", "ses working", ""},
		{"end", "ended", "ses working", ""},
		{"hub exited", "ended", "ses exited", ""},
		{"hub nothing", "ended", "ses agent ended", ""},
		{"again ses", "new agent*", "app agent open", ""},
	}},
	{"the folder goes, no daemon", []step{
		{"agent app", "new agent*", "app agent open", ""},
		{":q", "agent", "app agent open", ""},
		{"gone", "agent", "app agent open", ""},
		{"enter app", "agent*", "app agent open", isGone},
		{"end", "ended*", "app agent ended", isGone},
		{"enter app", "ended*", "app agent ended", isGone},
	}},
	{"the folder of an agent out of sight goes, no daemon", []step{
		{"agent other", "new agent*", "other agent open", ""},
		{"agent app", "new agent*", "app agent open; other agent open", ""},
		{":q", "agent", "app agent open; other agent open", ""},
		{"gone", "agent", "app agent open; other agent open", ""},
		{"enter other", "code* agent?", "app agent open; other agent open", ""},
		{"enter app", "agent*", "app agent open; other agent open", isGone},
	}},
	{"another process has the ended agent's session", []step{
		{"agent app", "new agent*", "app agent open", ""},
		{"hub runs", "code agent*", "ses working", ""},
		{"end", "code ended*", "ses working", ""},
		{"hub elsewhere", "code ended*", "ses question", ""},
		{"alt-n", "code* ended", "ses question", elsewhere},
		{":q", "", "ses question", ""},
	}},
	{"another process has the session of an ended agent without code", []step{
		{"agent app", "new agent*", "app agent open", ""},
		{"hub runs", "code agent*", "ses working", ""},
		{":q", "agent", "ses working", ""},
		{"end", "ended", "ses working", ""},
		{"hub elsewhere", "ended", "ses question", ""},
		{"gone", "ended", "ses question", ""},
		{"alt-n", "ended*", "ses question", elsewhere},
		{"enter ses", "ended*", "ses question", sesIsGone},
	}},
	{"another process has the running agent's session", []step{
		{"agent app", "new agent*", "app agent open", ""},
		{"hub waits", "code agent*", "ses question", ""},
		{"hub elsewhere", "code agent*", "ses question; ses agent open", ""},
		{"alt-n", "new*", "ses question; ses agent open", elsewhere},
		{"enter 2", "code* agent", "ses question; ses agent open", ""},
		{"end", "code* ended", "ses question; ses agent ended", ""},
	}},
	{"an agent without code waits", []step{
		{"agent app", "new agent*", "app agent open", ""},
		{"hub waits", "code agent*", "ses question", isShown},
		{":q", "agent", "ses question", ""},
		{"agent other", "new agent*", "ses question; other agent open", isHidden},
		{"alt-n", "agent?*", "ses question; other agent open", isShown},
	}},
	{"an agent takes over a session with code", []step{
		{"hub other", "", "ses working", ""},
		{"enter ses", "new*", "ses working", ""},
		{"hub exited", "code*", "ses exited", ""},
		{"agent other", "new agent*", "ses exited; other agent open", ""},
		{"hub runs", "code agent*", "ses working; ses code open", ""},
		{"enter 2", "code*", "ses working; ses code open", ""},
		{"enter ses", "code* agent", "ses working; ses code open", ""},
	}},
}

// act is the window in which a story happens.
type act struct {
	t          *testing.T
	e          *windowEnv
	a          fakeAgent
	h          *hub.Hub // nil without a daemon
	user, priv tmuxServer
	folders    map[string]string // by the word of the story; app is the one of the session "ses"
	pids       []string          // of the agents, in the order they started
	codes      []string          // the panes of the Neovims seen so far
	lines      int               // the height of the terminal
}

// do makes what a step says happen.
func (c *act) do(what string) {
	c.t.Helper()
	word, about, _ := strings.Cut(what, " ")
	switch word {
	case "agent": // starts an agent in the folder about
		c.pids = append(c.pids, startAgentIn(c.t, c.a, c.user, c.priv, c.folderOf(about)))
	case "again": // starts one on the row about, with the folder kept
		c.selects(about)
		before := len(c.a.started(c.t))
		typeKeys(c.user, "a")
		folderQuestion(c.t, c.priv)
		typeKeys(c.user, "Enter")
		c.pids = append(c.pids, agentStarted(c.t, c.a, c.priv, before))
	case "enter": // on the row about, a name or a number
		c.selects(about)
		typeKeys(c.user, "Enter")
	case ":q":
		typeKeys(c.user, "M-w")
		focusIs(c.t, c.priv, "0")
		typeKeys(c.user, "C-l")
		focusIs(c.t, c.priv, "1")
		typeKeys(c.user, "-l", ":q")
		typeKeys(c.user, "Enter")
	case "alt-n":
		typeKeys(c.user, "M-n")
	case "end": // the agent, or the first one, as when it crashes
		pid := c.pids[len(c.pids)-1]
		if about == "first" {
			pid = c.pids[0]
		}
		n, err := strconv.Atoi(pid)
		if err != nil {
			c.t.Fatal(err)
		}
		if err := syscall.Kill(n, syscall.SIGKILL); err != nil {
			c.t.Fatal(err)
		}
	case "gone": // the folder app
		if err := os.RemoveAll(c.folderOf("app")); err != nil {
			c.t.Fatal(err)
		}
	case "resize": // the terminal, so that the list looks at the window again
		c.lines++
		c.user.run("resize-window", "-t", "user", "-y", strconv.Itoa(c.lines))
		want := strconv.Itoa(c.lines - 1) // above the key line
		waitUntil(c.t, "a window of "+want+" lines", func() (bool, string) {
			out := c.priv.format(listPane, "#{window_height}")
			return out == want, out
		})
	case "hub":
		c.hubSays(about)
	default:
		c.t.Fatalf("a story says %q", what)
	}
}

// folderOf is the folder of a word of the story, which the first use
// creates.
func (c *act) folderOf(word string) string {
	c.t.Helper()
	if c.folders[word] == "" {
		c.folders[word] = c.e.folder(c.t, word)
	}
	return c.folders[word]
}

// hubSays makes the hub list the session "ses": as the one of the agent
// started last, which works ("runs") or waits ("waits") or has exited, as
// one of another process, which waits ("elsewhere") or works ("other"), or
// not at all ("nothing").
func (c *act) hubSays(what string) {
	c.t.Helper()
	pid, status := strconv.Itoa(os.Getpid()), session.StatusWorking
	if len(c.pids) > 0 && what != "elsewhere" {
		pid = c.pids[len(c.pids)-1]
	}
	switch what {
	case "waits", "elsewhere":
		status = session.StatusWaitingQuestion
	case "exited":
		status = session.StatusExited
	}
	var evs []feed.Event
	if what != "nothing" {
		evs = append(evs, waitingSession(c.t, "s", "ses", status, pid, c.folderOf("app"), 0))
	}
	publish(c.t, c.h, evs...)
}

// rows are the rows of the list as it draws them, each its name and status.
func (c *act) rows() []string {
	out, _ := c.priv.try("capture-pane", "-p", "-t", listPane)
	var rows []string
	for _, r := range shownRows(out) {
		rows = append(rows, r.text)
	}
	return rows
}

// selects goes to the list and selects the row about, a name or a number
// counted from 1.
func (c *act) selects(about string) {
	c.t.Helper()
	typeKeys(c.user, "M-w")
	focusIs(c.t, c.priv, "0")
	rows := c.rows()
	i := slices.IndexFunc(rows, func(r string) bool { return strings.HasPrefix(r, about+" ") })
	if n, err := strconv.Atoi(about); err == nil {
		i = n - 1
	}
	if i < 0 || i >= len(rows) {
		c.t.Fatalf("no row %s in %q", about, rows)
	}
	for range rows {
		typeKeys(c.user, "k")
	}
	for range i {
		typeKeys(c.user, "j")
	}
}

// beside is what stands beside the list, in the words of step.beside, and
// the panes of its code; "agent?" and "ended?" are an agent that is not the
// one started last.
func (c *act) beside() (words string, codes []string) {
	out, _ := c.priv.try("list-panes", "-t", "aphelion:0", "-F", "#{pane_id} #{pane_pid} #{pane_dead} #{pane_active} #{?@aphelion_session,code,}#{?@aphelion_agent,agent,}")
	var all []string
	for l := range strings.SplitSeq(out, "\n") {
		f := strings.Fields(l)
		if len(f) < 5 { // the list
			continue
		}
		w := f[4]
		switch {
		case w == "code":
			codes = append(codes, f[0])
			if !slices.Contains(c.codes, f[0]) {
				w = "new"
			}
		case f[2] == "1":
			w = "ended"
		}
		if f[4] == "agent" && f[1] != c.pids[len(c.pids)-1] {
			w += "?"
		}
		if f[3] == "1" {
			w += "*"
		}
		all = append(all, w)
	}
	return strings.Join(all, " "), codes
}

// Each story, step by step, in a window with the real tmux and Neovim: what
// stands beside the list and what the rows say after each step, and that the
// list hears of each end by itself (requirements "An agent that ended keeps
// its last screen", "A started agent keeps a row", "Enter shows a session's
// agent with its code", "An ended agent is started again in its place", "A
// session that another process runs is not the agent's" and "The code of a
// session that an agent takes over keeps a row").
func TestStories(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	for _, story := range stories {
		t.Run(story.name, func(t *testing.T) {
			t.Parallel()
			e := newWindowEnv(t)
			c := &act{t: t, e: e, a: withStandIn(t, e), folders: map[string]string{}}
			c.lines, _ = strconv.Atoi(termHeight)
			first := listShown
			if !strings.HasSuffix(story.name, "no daemon") {
				c.h, first = serveHub(t, e), noSessions
			}
			c.user, c.priv = openWindow(t, e, tmux, termWidth, termHeight, first)
			for i, s := range story.steps {
				c.do(s.do)
				waitUntil(t, "step "+strconv.Itoa(i+1)+", "+s.do+": beside the list "+s.beside+", rows "+s.rows, func() (bool, string) {
					beside, _ := c.beside()
					rows := strings.Join(c.rows(), "; ")
					return beside == s.beside && rows == s.rows, "beside the list " + beside + ", rows " + rows
				})
				if s.says != "" {
					waitUntil(t, "step "+strconv.Itoa(i+1)+", "+s.do+": the window says "+s.says, func() (bool, string) {
						ok, saw := showsWrapped(c.priv, s.says)
						return ok || strings.Contains(lastLine(c.user), s.says), saw
					})
				}
				_, codes := c.beside()
				c.codes = append(c.codes, codes...)
			}
		})
	}
}
