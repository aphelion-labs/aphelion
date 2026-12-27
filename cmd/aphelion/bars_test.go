package main

// Tests of the title bars that tmux draws at the top of the list, the code
// and the agent (issue #125), on tmux servers of their own, with a real
// Neovim and a stand-in for the agent.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// iconQuestion is the icon of waiting: question (draft ADR 0053, "Icons").
const iconQuestion = "\U000F0186"

// topLine is the first line of the user's terminal, which holds the title
// bars of the list and of the code beside it.
func topLine(user tmuxServer) string {
	top, _, _ := strings.Cut(user.run("capture-pane", "-p", "-t", userPane), "\n")
	return top
}

// topShows waits until the first line of the user's terminal holds each of
// want, but for spaces at its end, which capture-pane leaves out at the end
// of the line, and none of not.
func topShows(t *testing.T, user tmuxServer, want []string, not ...string) {
	t.Helper()
	waitUntil(t, fmt.Sprintf("the first line holds %q and not %q", want, not), func() (bool, string) {
		top := topLine(user)
		for _, w := range want {
			if !strings.Contains(top, strings.TrimRight(w, " ")) {
				return false, top
			}
		}
		for _, n := range not {
			if strings.Contains(top, n) {
				return false, top
			}
		}
		return true, top
	})
}

// The list's title bar shows its icon, Sessions, the number of sessions and
// the waiting count, and drops the number first and then the word where its
// pane is narrow; the code's names Code, the session and its folder, which
// goes before the name is cut; the agent's names Agent, the session and its
// state, waiting as a badge (window-look requirements "Each area has a title
// bar", scenario "Three areas", and "The list's title bar counts the
// sessions", scenarios "The list's title bar" and "A narrow list";
// requirement "The code's title names its session", scenarios "Title" and "A
// narrow bar"; agents requirement "The agent's title names its session",
// scenario "Waiting").
func TestTitleBars(t *testing.T) {
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	long := e.folder(t, "a-folder-whose-name-is-long-enough-to-leave-the-title-bar-first")
	var evs []feed.Event
	for i := range 8 {
		ev := codeSession(t, fmt.Sprint("s", i), fmt.Sprint("session-", i), long)
		if i < 3 {
			ev.Status = session.StatusWaitingPermission
		}
		evs = append(evs, ev)
	}
	h := serveHub(t, e, evs...)
	user, priv := openWindow(t, e, tmux, "60", termHeight, "session-0")
	topShows(t, user, []string{"── " + iconList + " Sessions  8  3 waiting "})

	user.run("resize-window", "-t", "user", "-x", "30")
	topShows(t, user, []string{iconList + " Sessions   3 waiting "}, " 8 ")
	user.run("resize-window", "-t", "user", "-x", "20")
	topShows(t, user, []string{iconList + "   3 waiting "}, "Sessions")

	user.run("resize-window", "-t", "user", "-x", "200")
	openCode(t, e, priv)
	topShows(t, user, []string{codeTitle("session-0") + "  " + iconFolder + " " + long})
	user.run("resize-window", "-t", "user", "-x", "120")
	topShows(t, user, []string{codeTitle("session-0")}, iconFolder)

	pid := startAgentIn(t, a, user, priv, e.folder(t, "agent"))
	publish(t, h, append(evs, waitingSession(t, "ag", "the-agent", session.StatusWaitingQuestion, pid, long, 0))...)
	agentTitleLine(t, user, agentTitle("the-agent")+" "+iconQuestion+" question ")
}
