// Package tui is aphelion's terminal UI (ADR 0007): a live, keyboard-only
// list of the agent sessions on this machine. It reads only the hub's
// GET /sessions/watch on its Unix socket (ADR 0017), finds the socket by
// watching its path rather than retrying on a timer (draft ADR 0019), imports
// no adapter (ADR 0013), and writes nothing except to the terminal.
package tui
