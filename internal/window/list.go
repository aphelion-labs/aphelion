package window

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// optListError is the server option that holds why the list ended, in hex,
// until the `aphelion tui` on the terminal has read it (ADR 0023,
// "When the list ends by itself").
const optListError = "@aphelion_list_error"

// firstPane is the place of the list's pane in the session: the window and
// the pane of listPane.
const firstPane = "0.0"

// EndList ends the list's pane when the list ended with err, and gives err
// to the `aphelion tui` on each terminal that shows the window, which ends
// with it and prints it (Open): what the list itself prints goes with its
// pane. The server waits for that also when no code is open and it has no
// session left (`exit-empty off`). With no terminal there is no one to tell.
// EndList returns err.
func (s Server) EndList(err error) error {
	if err == nil {
		return nil
	}
	if clients, cerr := s.Command("list-clients", "-t", sessionName).Output(); cerr != nil || len(clients) == 0 {
		return err
	}
	_ = s.run("set-option", "-s", "exit-empty", "off", ";",
		"set-option", "-s", optListError, hex.EncodeToString([]byte(err.Error())), ";",
		"detach-client", "-s", sessionName, ";",
		"kill-pane", "-t", listPane)
	return err
}

// listError is the error that EndList left, or nil, and lets the server end
// again once it has no session.
func (s Server) listError() error {
	out, _ := s.Command("show-options", "-sqv", optListError).Output() // no server, no error
	text, err := hex.DecodeString(strings.TrimSpace(string(out)))
	if err != nil || len(text) == 0 {
		return nil
	}
	_ = s.run("set-option", "-s", "-u", optListError, ";", "set-option", "-s", "exit-empty", "on")
	return errors.New(string(text))
}

// restoreList starts list again in the window's first pane when the list
// has ended and code is still open: left of the sessions on screen, over
// the window's whole height (-f), or in a window
// of its own when only code out of sight is left (requirement "Closing the
// terminal closes nothing").
func (s Server) restoreList(list []string) error {
	out, err := s.Command("list-panes", "-s", "-t", sessionName,
		"-F", "#{window_index}.#{pane_index} #{"+optSession+"}#{"+optAgent+"}").Output()
	if err != nil {
		return fmt.Errorf("ask tmux for the panes: %w", err)
	}
	start := []string{"new-window", "-t", shownWindow}
	for line := range strings.SplitSeq(strings.TrimRight(string(out), "\n"), "\n") {
		place, code, _ := strings.Cut(line, " ")
		if place != firstPane {
			continue
		}
		if code == "" { // the list runs
			return nil
		}
		start = []string{"split-window", "-f", "-h", "-b", "-t", listPane}
	}
	return s.run(append(append(start, "--"), list...)...)
}
