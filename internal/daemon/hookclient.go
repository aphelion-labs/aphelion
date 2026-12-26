package daemon

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// hookHost is the Host of a hook sent over the hook socket. The socket checks
// no Host; this one only makes the request well formed (requirement "Hooks
// are accepted only at the receiver's own address", scenario "The private
// socket").
const hookHost = "localhost"

// SendHook reads one hook body of agent from in and sends it to POST
// /hooks/<agent> on the hook socket under runtimeDir, the value of
// XDG_RUNTIME_DIR. It sends only when the hub's folder there is a real
// folder of this user's with no access for group or others, and connects to
// nothing else: no other folder, no TCP address and no proxy (requirements
// "The hook command forwards each hook" and "The hook command sends only into
// the user's own folder", draft ADR 0035). A body over session.MaxHookBody
// is not sent. The error says why nothing was sent or what the daemon
// answered; `aphelion hook` drops it (requirement "The hook command never
// decides").
func SendHook(runtimeDir, agent string, in io.Reader) error {
	body, err := io.ReadAll(io.LimitReader(in, session.MaxHookBody+1))
	if err != nil {
		return err
	}
	if len(body) > session.MaxHookBody {
		return fmt.Errorf("hook body over %d bytes", session.MaxHookBody)
	}
	if runtimeDir == "" {
		return errors.New("XDG_RUNTIME_DIR is not set")
	}
	dir := filepath.Join(runtimeDir, hubDir)
	if err := checkOwnFolder(dir); err != nil {
		return err
	}
	sock := filepath.Join(dir, hookSocket)
	// A Transport of its own, whose Proxy is nil, so that no proxy variable
	// can send the hook anywhere else.
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", sock)
	}}
	defer tr.CloseIdleConnections()
	u := url.URL{Scheme: "http", Host: hookHost, Path: "/hooks/" + agent}
	req, err := http.NewRequest(http.MethodPost, u.String(), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Transport: tr}).Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("the daemon answered %s", resp.Status)
	}
	return nil
}

// checkOwnFolder fails unless dir is a folder, not a symbolic link, of this
// user's, with no permission for group or others, as the requirement "Hook
// log directory is private to the user" says of that folder.
func checkOwnFolder(dir string) error {
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	owner, known := fileOwner(fi)
	switch {
	case fi.Mode()&fs.ModeSymlink != 0:
		return fmt.Errorf("%s is a symbolic link", dir)
	case !fi.IsDir():
		return fmt.Errorf("%s is not a folder", dir)
	case !known:
		return fmt.Errorf("cannot tell who owns %s", dir)
	case owner != os.Getuid():
		return fmt.Errorf("%s belongs to user %d", dir, owner)
	case fi.Mode().Perm()&^hubDirPerm != 0:
		return fmt.Errorf("%s has mode %v, open to group or others", dir, fi.Mode().Perm())
	}
	return nil
}
