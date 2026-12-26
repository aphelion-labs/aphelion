// Package notmux removes TMUX and TMUX_PANE from aphelion's environment
// before any package of a library can use them. lipgloss detects colours
// when it is initialised, and when TMUX is set that runs `tmux info`, which
// reaches the user's tmux server; aphelion never contacts it (draft ADR
// 0023, requirement "The window runs on a tmux server of aphelion's own").
// The value TMUX had stays in Outer, which no library reads.
//
// The command imports this package, which imports only os. Go initialises
// packages in the order of their import paths, each once its imports are
// (The Go Programming Language Specification, "Package initialization"), so
// this one runs before github.com/charmbracelet/colorprofile, which imports
// os too and sorts after it, and so before lipgloss, which needs
// colorprofile.
package notmux

import "os"

// Outer is the value TMUX had when aphelion started, "" when it was not set:
// it names the tmux server and the session of the terminal that aphelion
// runs in, so that `aphelion tui` can tell when that is its own window
// (requirement "The window does not open inside itself"). A package's
// variables are initialised before its init runs (The Go Programming
// Language Specification, "Package initialization").
var Outer = os.Getenv("TMUX")

func init() {
	for _, v := range []string{"TMUX", "TMUX_PANE"} {
		if err := os.Unsetenv(v); err != nil {
			panic(err)
		}
	}
}
