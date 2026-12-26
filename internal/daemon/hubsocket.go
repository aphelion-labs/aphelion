package daemon

import (
	"errors"
	"io/fs"
	"net"
	"os"
	"path/filepath"
)

// The hub's socket is <runtime dir>/aphelion/hub.sock (owner decision, issue
// #2, 2026-12-24; requirement "Only the user's own account can reach the
// hub").
// The hook socket is hooks.sock beside it (owner decision, issue #10,
// 2026-12-26, OD 1; requirement "Hooks also arrive over a private socket",
// draft ADR 0035).
const (
	hubDir     = "aphelion"
	hubSocket  = "hub.sock"
	hookSocket = "hooks.sock"
)

// Modes of the hub's socket and its directory, so that the kernel refuses
// every other account except root (ADR 0017).
const (
	hubDirPerm    fs.FileMode = 0o700
	hubSocketPerm fs.FileMode = 0o600
)

// HubSocket returns the path of the hub's socket under runtimeDir, the value
// of XDG_RUNTIME_DIR, or "" when it is not set: then the hub is off and no
// socket is opened elsewhere (owner decision, issue #2, 2026-12-24).
func HubSocket(runtimeDir string) string {
	if runtimeDir == "" {
		return ""
	}
	return filepath.Join(runtimeDir, hubDir, hubSocket)
}

// HookSocket returns the path of the hook socket under runtimeDir, the value
// of XDG_RUNTIME_DIR, or "" when it is not set: then there is no hook socket
// (requirement "Without XDG_RUNTIME_DIR there is no hook socket").
func HookSocket(runtimeDir string) string {
	if runtimeDir == "" {
		return ""
	}
	return filepath.Join(runtimeDir, hubDir, hookSocket)
}

// listenHub listens on the Unix socket at path, with mode 0600 in a
// directory with mode 0700. The caller holds the hook address, which only
// one daemon on a machine can, so a file already at path was left by a
// daemon that was killed and is replaced (ADR 0017). Closing the listener
// removes the socket file.
func listenHub(path string) (net.Listener, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, hubDirPerm); err != nil {
		return nil, err
	}
	// MkdirAll leaves the mode of a directory that exists as it is.
	if err := os.Chmod(dir, hubDirPerm); err != nil {
		return nil, err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, hubSocketPerm); err != nil {
		_ = ln.Close()
		return nil, err
	}
	return ln, nil
}
