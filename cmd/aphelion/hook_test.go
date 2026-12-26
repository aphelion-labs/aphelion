//go:build linux

// The daemon in these tests reads the recorded inputs, which need the fake
// /proc that only Linux liveness reads.

package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/daemon"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// Hook bodies as Claude Code sends them, cut to what the tests need.
const (
	permissionHook = `{"session_id":"` + permDemo + `","hook_event_name":"PermissionRequest","tool_name":"Bash"}`
	questionHook   = `{"session_id":"` + permDemo + `","hook_event_name":"PreToolUse","tool_name":"AskUserQuestion"}`
)

// markByte is what the test's own last connection sends to a stand-in
// listener; every connection before it was made by the command.
const markByte = 'M'

// hookLines returns the lines of permDemo's hook log in hookDir.
func hookLines(t *testing.T, hookDir string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(hookDir, permDemo+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

// A PermissionRequest hook for Bash over the hook socket, with Host
// localhost, gets an empty 2xx and one record in the session's hook log
// (daemon requirement "Hooks also arrive over a private socket", scenario
// "A hook over the socket").
func TestHookSocketRecordsHook(t *testing.T) {
	claudeDir, hookDir := copyRecorded(t)
	runtime := t.TempDir()
	_, done, _ := startHub(t, claudeDir, hookDir, runtime, t.TempDir(), recordedSessions)
	defer interrupt(t, done)
	before := hookLines(t, hookDir)

	sock := daemon.HookSocket(runtime)
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", sock)
	}}
	defer tr.CloseIdleConnections()
	resp, err := (&http.Client{Transport: tr}).Post("http://localhost/hooks/claude-code", "application/json", strings.NewReader(permissionHook))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode/100 != 2 || len(b) != 0 {
		t.Errorf("hook over the socket: %d %q, want an empty 2xx", resp.StatusCode, b)
	}
	after := hookLines(t, hookDir)
	if len(after) != len(before)+1 || !strings.Contains(after[len(after)-1], `"event":"PermissionRequest"`) {
		t.Errorf("hook log has %d lines, last %q; want one more, for PermissionRequest", len(after), after[len(after)-1])
	}
}

// runHookCommand runs `aphelion hook claude-code` with body on stdin and,
// as its whole environment, env, whose proxy variables name the TCP
// stand-in. It fails the test unless the command exits 0 and writes nothing
// (requirement "The hook command never decides").
func runHookCommand(t *testing.T, env []string, body []byte, tcp *standIn) {
	t.Helper()
	proxy := "http://" + tcp.ln.Addr().String()
	cmd := exec.Command(aphelionBinary(t), "hook", "claude-code")
	cmd.Env = append([]string{"HTTP_PROXY=" + proxy, "HTTPS_PROXY=" + proxy, "ALL_PROXY=" + proxy, "NO_PROXY="}, env...)
	cmd.Stdin = bytes.NewReader(body)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Errorf("aphelion hook: %v, want exit status 0", err)
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Errorf("aphelion hook wrote %q and %q, want nothing", stdout.String(), stderr.String())
	}
}

// standIn is a listener that counts the connections made to it.
type standIn struct {
	ln    net.Listener
	first chan byte // the first byte of each connection, 0 for none
}

// listenStandIn listens on network and addr and counts connections.
func listenStandIn(t *testing.T, network, addr string) *standIn {
	t.Helper()
	ln, err := net.Listen(network, addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	s := &standIn{ln: ln, first: make(chan byte, 1)}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			b := make([]byte, 1)
			if n, _ := c.Read(b); n == 0 {
				b[0] = 0
			}
			_ = c.Close()
			s.first <- b[0]
		}
	}()
	return s
}

// tcpStandIn listens where the daemon's TCP listener would, or, when that
// address is taken, for example by the developer's own daemon, on a free
// port; the proxy variables of runHookCommand name it either way.
func tcpStandIn(t *testing.T) *standIn {
	t.Helper()
	if ln, err := net.Listen("tcp", daemon.HookAddr); err == nil {
		_ = ln.Close()
		return listenStandIn(t, "tcp", daemon.HookAddr)
	}
	t.Logf("%s is taken; the TCP stand-in listens on a free port", daemon.HookAddr)
	return listenStandIn(t, "tcp", "127.0.0.1:0")
}

// connections returns how many connections were made to s before now. The
// kernel hands connections to Accept in the order they were made, so every
// one before the test's own marked one was made earlier.
func (s *standIn) connections(t *testing.T) int {
	t.Helper()
	c, err := net.Dial(s.ln.Addr().Network(), s.ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Write([]byte{markByte}); err != nil {
		t.Fatal(err)
	}
	_ = c.Close()
	n := 0
	for receive(t, s.first) != markByte {
		n++
	}
	return n
}

// receive waits for the next value of c.
func receive(t *testing.T, c <-chan byte) byte {
	t.Helper()
	select {
	case b := <-c:
		return b
	case <-time.After(waitFor):
		t.Fatalf("no connection within %s", waitFor)
		return 0
	}
}

// hubFolder makes the hub's folder under a new runtime folder with mode
// perm, and returns the runtime folder.
func hubFolder(t *testing.T, perm os.FileMode) string {
	t.Helper()
	runtime := t.TempDir()
	dir := filepath.Dir(daemon.HookSocket(runtime))
	if err := os.Mkdir(dir, perm); err != nil {
		t.Fatal(err)
	}
	// Mkdir applies the umask.
	if err := os.Chmod(dir, perm); err != nil {
		t.Fatal(err)
	}
	return runtime
}

// aphelion hook claude-code sends a PreToolUse hook for AskUserQuestion to
// the daemon, which records it (requirement "The hook command forwards each
// hook", scenario "Forwarded"; requirement "The hook command never decides",
// scenario "Answered").
func TestHookCommandForwards(t *testing.T) {
	claudeDir, hookDir := copyRecorded(t)
	runtime := t.TempDir()
	_, done, _ := startHub(t, claudeDir, hookDir, runtime, t.TempDir(), recordedSessions)
	defer interrupt(t, done)
	before := hookLines(t, hookDir)
	tcp := listenStandIn(t, "tcp", "127.0.0.1:0")

	runHookCommand(t, []string{"XDG_RUNTIME_DIR=" + runtime}, []byte(questionHook), tcp)
	after := hookLines(t, hookDir)
	if len(after) != len(before)+1 || !strings.Contains(after[len(after)-1], `"tool_name":"AskUserQuestion"`) {
		t.Errorf("hook log has %d lines, last %q; want one more, for AskUserQuestion", len(after), after[len(after)-1])
	}
	if n := tcp.connections(t); n != 0 {
		t.Errorf("%d connections to the TCP stand-in, want none", n)
	}
}

// Where the command must not send, it sends to nobody: neither to a program
// listening on hooks.sock nor to one on the TCP address, and it exits 0 and
// writes nothing (requirement "The hook command sends only into the user's
// own folder", scenarios "No runtime folder in the agent's environment" and
// "A folder open to others"; requirement "The hook command never decides",
// scenarios "No daemon" and "Body over the limit").
func TestHookCommandSendsNowhere(t *testing.T) {
	over := []byte(`{"session_id":"s1","hook_event_name":"Stop","tool_input":"` +
		strings.Repeat("x", session.MaxHookBody) + `"}`)
	for _, c := range []struct {
		name   string
		perm   os.FileMode
		listen bool // a program listens on hooks.sock
		noXDG  bool // XDG_RUNTIME_DIR is not set
		body   []byte
	}{
		{name: "no XDG_RUNTIME_DIR", perm: 0o700, listen: true, noXDG: true, body: []byte(questionHook)},
		{name: "folder of mode 0777", perm: 0o777, listen: true, body: []byte(questionHook)},
		{name: "no daemon", perm: 0o700, body: []byte(questionHook)},
		{name: "body over the limit", perm: 0o700, listen: true, body: over},
	} {
		t.Run(c.name, func(t *testing.T) {
			runtime := hubFolder(t, c.perm)
			var sock *standIn
			if c.listen {
				sock = listenStandIn(t, "unix", daemon.HookSocket(runtime))
			}
			tcp := tcpStandIn(t)
			env := []string{"XDG_RUNTIME_DIR=" + runtime}
			if c.noXDG {
				env = nil
			}
			runHookCommand(t, env, c.body, tcp)
			if sock != nil {
				if n := sock.connections(t); n != 0 {
					t.Errorf("%d connections to hooks.sock, want none", n)
				}
			}
			if n := tcp.connections(t); n != 0 {
				t.Errorf("%d connections to the TCP stand-in, want none", n)
			}
		})
	}
}

// A body the daemon refuses still leaves the command at exit 0 with nothing
// written (requirement "The hook command never decides").
func TestHookCommandRefusedBody(t *testing.T) {
	runtime := hubFolder(t, 0o700)
	ln, err := net.Listen("unix", daemon.HookSocket(runtime))
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan string, 1)
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got <- r.URL.Path
		http.Error(w, "refused", http.StatusBadRequest)
	})}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		if err := srv.Close(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			t.Error(err)
		}
	}()

	tcp := tcpStandIn(t)
	runHookCommand(t, []string{"XDG_RUNTIME_DIR=" + runtime}, []byte(`{"not":"a hook"}`), tcp)
	select {
	case p := <-got:
		if p != "/hooks/claude-code" {
			t.Errorf("the command posted to %s, want /hooks/claude-code", p)
		}
	default:
		t.Error("the command sent nothing to the socket")
	}
	if n := tcp.connections(t); n != 0 {
		t.Errorf("%d connections to the TCP stand-in, want none", n)
	}
}
