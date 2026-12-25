// Package notmux removes TMUX and TMUX_PANE from aphelion's environment
// before any package of a library can use them. lipgloss detects colours
// when it is initialised, and when TMUX is set that runs `tmux info`, which
// reaches the user's tmux server; aphelion never contacts it (draft ADR
// 0023, requirement "The window runs on a tmux server of aphelion's own").
//
// The command imports this package, which imports only os. Go initialises
// packages in the order of their import paths, each once its imports are
// (The Go Programming Language Specification, "Package initialization"), so
// this one runs before github.com/charmbracelet/colorprofile, which imports
// os too and sorts after it, and so before lipgloss, which needs
// colorprofile.
package notmux

import "os"

func init() {
	for _, v := range []string{"TMUX", "TMUX_PANE"} {
		if err := os.Unsetenv(v); err != nil {
			panic(err)
		}
	}
}
