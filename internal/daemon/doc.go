// Package daemon is the run loop of aphelion daemon: it watches the files
// each source names, coalesces changes, rescans on an interval, feeds the
// snapshots through the differ to the writer, and runs the hook listener
// that mounts each source's hook handler (ADR 0013, ADR 0014). It imports no
// agent adapter.
package daemon
