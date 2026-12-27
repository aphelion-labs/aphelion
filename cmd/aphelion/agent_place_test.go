package main

// Tests of the agent's place below its code (issue #10), each on tmux
// servers of its own, with a real Neovim and a stand-in for the agent.

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// agentTitle is the start of the title bar above the agent of a session
// named name (requirement "The agent's title names its session").
func agentTitle(name string) string { return iconAgent + " Agent  " + name + " " }

// agentTitleLine waits until a line of the terminal shows the agent's title
// title, but for spaces at its end, which capture-pane leaves out at the end
// of a line, and returns that line with its styles.
func agentTitleLine(t *testing.T, user tmuxServer, title string) string {
	t.Helper()
	title = strings.TrimRight(title, " ")
	waitUntil(t, "the agent's title "+title, user.shows(userPane, title))
	for _, l := range strings.Split(user.run("capture-pane", "-p", "-e", "-t", userPane), "\n") {
		if strings.Contains(ansi.Strip(l), title) {
			return l
		}
	}
	t.Fatalf("no line with the title %q", title)
	return ""
}

// heights are the heights of the code beside the list and of the agent below
// it.
func heights(priv tmuxServer) string {
	c, _ := priv.try("display-message", "-p", "-t", codePane, "#{pane_height}")
	a, _ := priv.try("display-message", "-p", "-t", agentPane, "#{pane_height}")
	return c + " " + a
}

// heightsAre fails t unless the code beside the list is code lines high and
// the agent below it agent lines. It does not wait: the window gives the
// panes their heights before it starts a program in them, so heights that
// are wrong once the program runs are a fault, and nothing has to follow
// that would put them right.
func heightsAre(t *testing.T, priv tmuxServer, code, agent int) {
	t.Helper()
	if got, want := heights(priv), fmt.Sprint(code, " ", agent); got != want {
		t.Errorf("code and agent are %s lines high, want %s", got, want)
	}
}

// heightsBecome waits until they are so, after the terminal changed its size.
func heightsBecome(t *testing.T, priv tmuxServer, code, agent int) {
	t.Helper()
	want := fmt.Sprint(code, " ", agent)
	waitUntil(t, "code and agent "+want+" lines high", func() (bool, string) {
		got := heights(priv)
		return got == want, got
	})
}

// The code and the agent at 120x36, both
// below their title lines, share the height evenly, the agent taking the
// odd line (OD 7).
const codeLines, agentLines = 16, 17

// At 120x36 the code is 16 lines high and the agent below it 17; the
// agent's title is its folder's name, also when that holds a command, until
// the hub lists its session, and then the session's name, also with a
// style in it, drawn as written; showing session B and then A brings back
// A's agent with its process and its screen and sends it no key; and a
// session started elsewhere shows no agent pane (requirements "The agent
// stands below its code", "The agent's title names its session" and "Each
// started agent keeps running out of sight"; task 4.1).
func TestAgentBelowCode(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	h := serveHub(t, e)
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, noSessions)
	command := e.folder(t, "#(touch pwned)x")
	pidA := startAgentIn(t, a, user, priv, command)
	agentTitleLine(t, user, agentTitle("#(touch pwned)x"))
	heightsAre(t, priv, codeLines, agentLines)
	noFileNamed(t, e.base, "pwned")

	pid, err := strconv.Atoi(pidA)
	if err != nil {
		t.Fatal(err)
	}
	sesA := feed.Event{SessionID: "a", Name: "#[fg=red]x", Status: session.StatusWorking, PID: pid, CWD: command, Machine: host}
	publish(t, h, sesA)
	if l := agentTitleLine(t, user, agentTitle("#[fg=red]x")); strings.Contains(l, "\x1b[31m") {
		t.Errorf("the agent's title is drawn red: %q", l)
	}
	screen := priv.run("capture-pane", "-p", "-t", agentPane)

	pidB := startAgentIn(t, a, user, priv, e.folder(t, "b"))
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "k", "k", "Enter") // A is the first row
	waitUntil(t, "A's agent below the code", func() (bool, string) {
		out := priv.format(agentPane, "#{pane_pid}")
		return out == pidA, out
	})
	focusIs(t, priv, "1")
	if got := priv.run("capture-pane", "-p", "-t", agentPane); got != screen {
		t.Errorf("A's agent shows\n%s\nwant\n%s", got, screen)
	}
	if got := a.read(t, pidA); got != nil {
		t.Errorf("A's agent read %q, want no key", got)
	}
	if !strings.Contains(priv.run("list-panes", "-a", "-F", "#{pane_pid}"), pidB) {
		t.Errorf("B's agent %s no longer runs", pidB)
	}

	elsewhere := codeSession(t, "c", "elsewhere", e.folder(t, "c"))
	publish(t, h, sesA, elsewhere)
	rowReads(t, priv, "elsewhere", "working")
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "j", "Enter") // elsewhere is the row below A
	waitUntil(t, "only the code of elsewhere beside the list", func() (bool, string) {
		out := priv.format("aphelion:0", "#{window_panes} #{@aphelion_agent}")
		return out == "2 ", out
	})
}

// With the code and the agent of a session shown, ctrl-l in the list goes to
// the code, though the agent had the focus; enter shows both and moves the
// focus to the code; after :q the agent takes the code's place with the
// whole height, and ctrl-l in the list goes to it; enter then starts a new
// Neovim above the same agent, which read no key (requirements "ctrl-l
// moves from the list to the code", scenarios "Code and agent on screen"
// and "Only an agent on screen", "Enter shows a session's agent with its
// code", both scenarios, "Without code the list takes the whole window",
// scenario "The code ended above a running agent", and "An editor the user
// ends leaves its place", scenario ":q above an agent"; task 4.2).
func TestEnterAndQuitWithAgent(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	folder := e.folder(t, "app")
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	pid := startAgentIn(t, a, user, priv, folder)
	nvim := priv.format(codePane, "#{pane_pid}")

	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "C-l")
	focusIs(t, priv, "1")
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "Enter")
	focusIs(t, priv, "1")
	codeIs(t, priv, nvim, true)
	if got := priv.format(agentPane, "#{pane_pid}"); got != pid {
		t.Errorf("below the code runs %s, want the agent %s", got, pid)
	}

	typeKeys(user, "-l", ":q")
	typeKeys(user, "Enter")
	waitUntil(t, "the agent takes the code's place with the whole height", func() (bool, string) {
		out := priv.format(codePane, "#{window_panes} #{pane_pid} #{e|+:#{pane_height},1} #{window_height}")
		f := strings.Fields(out)
		return len(f) == 4 && f[0] == "2" && f[1] == pid && f[2] == f[3], out
	})
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "C-l")
	focusIs(t, priv, "1")

	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "Enter")
	waitUntil(t, "new code above the agent", func() (bool, string) {
		out := priv.format(codePane, "#{window_panes} #{pane_pid} #{?@aphelion_session,code,}")
		f := strings.Fields(out)
		return len(f) == 3 && f[0] == "3" && f[1] != nvim, out
	})
	sock := filepath.Join(e.private(), "nvim-"+strings.TrimPrefix(priv.format(codePane, "#{pane_id}"), "%")+".sock")
	waitUntil(t, "the new Neovim works in "+folder, func() (bool, string) {
		out, err := nvimExpr(e, sock, "getcwd()")
		return err == nil && out == folder, out
	})
	if got := priv.format(agentPane, "#{pane_pid}"); got != pid {
		t.Errorf("below the new Neovim runs %s, want the agent %s", got, pid)
	}
	focusIs(t, priv, "1")
	heightsAre(t, priv, codeLines, agentLines)
	if got := a.read(t, pid); got != nil {
		t.Errorf("the agent read %q, want no key", got)
	}
}

// The code and the agent share the height evenly after the terminal grew,
// line by line, as when its corner is dragged: tmux gives each such line to
// the code. They do so too when a pane filled the window meanwhile, which
// the new size does not end, and in a new terminal of another size
// (requirement "The agent stands below its code", scenarios "The terminal
// changes its size" and "The terminal changes its size in full screen").
func TestAgentHeightsFollowTerminal(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, listShown)
	startAgentIn(t, a, user, priv, e.folder(t, "app"))
	heightsAre(t, priv, codeLines, agentLines)

	lines, err := strconv.Atoi(termHeight)
	if err != nil {
		t.Fatal(err)
	}
	grow := func(by int) {
		t.Helper()
		for range by {
			lines++
			user.run("resize-window", "-t", "user", "-y", strconv.Itoa(lines))
			want := strconv.Itoa(lines - 1) // above the key line
			waitUntil(t, "a window of "+want+" lines", func() (bool, string) {
				out := priv.format(listPane, "#{window_height}")
				return out == want, out
			})
		}
	}
	grow(3) // to 39 lines: 36 without the key line and two title lines
	heightsBecome(t, priv, 18, 18)

	for _, c := range []struct {
		pane        string
		keys        []string // move the focus to pane, from the agent
		code, agent int
	}{
		{"2", nil, 19, 20},
		{"1", []string{"M-g"}, 21, 21},
		{"0", []string{"M-w"}, 22, 23},
	} {
		if c.keys != nil {
			typeKeys(user, c.keys...)
		}
		focusIs(t, priv, c.pane)
		typeKeys(user, "M-s")
		zoomedIs(t, priv, true)
		grow(3)
		// The list hands tmux the agent's height for when full screen ends;
		// without this wait it could still hear of the size after that.
		waitUntil(t, "tmux has the agent's height", func() (bool, string) {
			out := priv.run("show-hooks", "-w", "-t", "aphelion:0")
			return strings.Contains(out, "-y "+strconv.Itoa(c.agent)+"\""), out
		})
		zoomedIs(t, priv, true)
		typeKeys(user, "M-s")
		zoomedIs(t, priv, false)
		heightsBecome(t, priv, c.code, c.agent)
		typeKeys(user, "M-w")
		focusIs(t, priv, "0")
		typeKeys(user, "M-g")
		focusIs(t, priv, "2")
	}

	user.run("kill-session", "-t", "user")
	waitUntil(t, "the window has no client", func() (bool, string) {
		out, err := priv.try("list-clients")
		return err == nil && out == "", out
	})
	user.run("new-session", "-d", "-s", "user", "-x", termWidth, "-y", "30", "--", aphelionBinary(t), "tui")
	heightsBecome(t, priv, 13, 14)
}
