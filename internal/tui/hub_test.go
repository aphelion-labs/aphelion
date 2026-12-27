package tui

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// names are the names of the drawings' sessions.
func names() []string {
	var out []string
	for _, ev := range drawn() {
		out = append(out, ev.Name)
	}
	return out
}

// showsNoSession reports whether screen names none of the drawings' sessions.
func showsNoSession(screen string) bool {
	for _, n := range names() {
		if strings.Contains(screen, n) {
			return false
		}
	}
	return true
}

// Without XDG_RUNTIME_DIR there is no socket, and the screen says that the
// hub is off (requirement "Without a daemon the screen says how to start
// one", scenario "No runtime folder").
func TestHubOff(t *testing.T) {
	tm, shot := run(t, "", smallW, smallH)
	shot.waitText(t, "XDG_RUNTIME_DIR is not set")
	quit(t, tm)
}

// A socket file left by a killed daemon refuses connections, so the screen
// says that no daemon runs, and a new daemon's sessions appear with no key
// pressed (scenarios "Start before the daemon" and "Socket left by a killed
// daemon").
func TestLeftoverSocketThenDaemon(t *testing.T) {
	sock := sockIn(shortDir(t))
	if err := os.MkdirAll(filepath.Dir(sock), 0o700); err != nil {
		t.Fatal(err)
	}
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: sock, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	ln.SetUnlinkOnClose(false) // as a killed daemon leaves it
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(sock); err != nil {
		t.Fatalf("no leftover socket file: %v", err)
	}

	tm, shot := run(t, sock, smallW, smallH)
	screen := shot.waitText(t, "aphelion daemon >/dev/null")
	if !strings.Contains(screen, "No aphelion daemon is running") {
		t.Errorf("screen does not say that no daemon runs:\n%s", screen)
	}
	serve(t, sock, drawn()[:2]...)
	shot.waitText(t, sessionsBar+"2")
	quit(t, tm)
}

// A daemon that started before the list is shown at once, by the attempt
// after the watch is added (design D1).
func TestSocketBeforeList(t *testing.T) {
	sock := sockIn(shortDir(t))
	serve(t, sock, drawn()...)
	tm, shot := run(t, sock, smallW, smallH)
	shot.waitText(t, sessionsBar+"6")
	quit(t, tm)
}

// A socket that already serves when its folder appears is found by the
// attempt after the watch on the folder is added: the folder is moved into
// place with the socket in it, so no event for the socket follows (design
// D1).
func TestSocketBeforeFolderWatch(t *testing.T) {
	runtime := shortDir(t)
	sock := sockIn(runtime)
	tm, shot := run(t, sock, smallW, smallH)
	shot.waitText(t, "no daemon")

	staged := sockIn(shortDir(t))
	serve(t, staged, drawn()...)
	if err := os.Rename(filepath.Dir(staged), filepath.Dir(sock)); err != nil {
		t.Fatal(err)
	}
	shot.waitText(t, sessionsBar+"6")
	quit(t, tm)
}

// When the hub stops, the list is gone at once and the screen says that the
// daemon stopped; a daemon that starts again is shown with no key pressed
// (requirement "A daemon that stops is shown as gone").
func TestHubStopsAndComesBack(t *testing.T) {
	sock := sockIn(shortDir(t))
	h := serve(t, sock, drawn()...)
	tm, shot := run(t, sock, smallW, smallH)
	shot.waitText(t, sessionsBar+"6")

	h.stop()
	screen := shot.waitText(t, "daemon stopped")
	if !showsNoSession(screen) {
		t.Errorf("a session is still shown after the daemon stopped:\n%s", screen)
	}

	serve(t, sock, drawn()[:3]...)
	shot.waitText(t, sessionsBar+"3")
	quit(t, tm)
}

// Each list the hub sends replaces the one on screen with no key pressed: a
// status change and a session that leaves (requirement "The list follows the
// hub without a key press", AC3).
func TestListFollowsHub(t *testing.T) {
	sock := sockIn(shortDir(t))
	evs := drawn()
	h := serve(t, sock, evs...)
	tm, shot := run(t, sock, smallW, smallH)
	shot.waitText(t, sessionsBar+"6   2 waiting")

	docs := indexOf(evs, "hub-docs")
	evs[docs].Status = session.StatusWaitingQuestion
	h.publish(t, evs...)
	screen := shot.waitText(t, sessionsBar+"6   3 waiting")
	if line := lineOf(screen, "hub-docs"); !strings.Contains(line, " "+iconQuestion+iconGap+"hub-docs") || !strings.Contains(line, "question") {
		t.Errorf("hub-docs row %q, want it to read question with the icon of waiting", line)
	}

	exited := indexOf(evs, "old-port-test")
	h.publish(t, append(evs[:exited:exited], evs[exited+1:]...)...)
	screen = shot.waitText(t, sessionsBar+"5")
	if strings.Contains(screen, "old-port-test") {
		t.Errorf("the session that left is still shown:\n%s", screen)
	}
	quit(t, tm)
}

// indexOf is the index of the session named name in evs.
func indexOf(evs []feed.Event, name string) int {
	for i, ev := range evs {
		if ev.Name == name {
			return i
		}
	}
	panic("no session " + name)
}

// lineOf is the first line of screen that holds text, or "".
func lineOf(screen, text string) string {
	for l := range strings.SplitSeq(screen, "\n") {
		if strings.Contains(l, text) {
			return l
		}
	}
	return ""
}
