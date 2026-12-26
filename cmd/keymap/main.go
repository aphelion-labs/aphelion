// Command keymap writes the keys of internal/window/keys.go into the keyboard
// map, docs/keyboard-map/index.html, and changes nothing else in it (issue
// 115). Run it from the root of the repository: make keymap.
package main

import (
	"fmt"
	"os"

	"github.com/aphelion-labs/aphelion/internal/keymap"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// pageMode is the usual mode of a file of the repository: the owner writes it,
// everyone reads it (git keeps only the executable bit).
const pageMode = 0o644

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	page, err := os.ReadFile(keymap.PagePath)
	if err != nil {
		return err
	}
	out, err := keymap.Sync(page, window.Keys)
	if err != nil {
		return err
	}
	return os.WriteFile(keymap.PagePath, out, pageMode) //nolint:gosec // a page of the repository, read by everyone
}
