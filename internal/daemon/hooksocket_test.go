package daemon

import (
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// hookBody is a hook as Claude Code sends it, cut to what the tests need.
const hookBody = `{"session_id":"s1","hook_event_name":"PermissionRequest","tool_name":"Bash"}`

// hookReceiver is a source with session s1 that receives hooks for
// claude-code and hands each body to the test.
func hookReceiver() *receiverSource {
	src := &receiverSource{agent: "claude-code", got: make(chan string, 1)}
	src.set(working("s1"))
	return src
}

// postHookSocket posts hookBody to the hook socket at path with Host host,
// as `aphelion hook` does, and returns the status and the body of the answer.
func postHookSocket(t *testing.T, path, host string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, hubURL+"/hooks/claude-code", strings.NewReader(hookBody))
	if err != nil {
		t.Fatal(err)
	}
	req.Host = host
	req.Header.Set("Content-Type", "application/json")
	resp, err := unixClient(t, path).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// The hook socket has mode 0600 beside the hub's, in its folder of mode
// 0700, also when the folder was there with a wider mode (requirement
// "Hooks also arrive over a private socket", scenario "Mode of the socket").
func TestHookSocketModes(t *testing.T) {
	runtime := t.TempDir()
	sock := HookSocket(runtime)
	if err := os.Mkdir(filepath.Dir(sock), 0o755); err != nil {
		t.Fatal(err)
	}
	events, _ := runDaemon(t, hookReceiver(), withHub(t, HubSocket(runtime)))
	receive(t, events, "snapshot line")

	info, err := os.Lstat(sock)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Type() != fs.ModeSocket || info.Mode().Perm() != hubSocketPerm {
		t.Errorf("hook socket mode %s, want a socket with %s", info.Mode(), hubSocketPerm)
	}
	dir, err := os.Stat(filepath.Dir(sock))
	if err != nil {
		t.Fatal(err)
	}
	if dir.Mode().Perm() != hubDirPerm {
		t.Errorf("folder mode %s, want %s", dir.Mode().Perm(), hubDirPerm)
	}
}

// A hook on the socket reaches the handler with any Host, localhost
// included, and is answered with an empty 2xx (requirement "Hooks are
// accepted only at the receiver's own address", scenario "The private
// socket"; requirement "Hooks also arrive over a private socket", scenario
// "A hook over the socket").
func TestHookSocketChecksNoHost(t *testing.T) {
	runtime := t.TempDir()
	src := hookReceiver()
	events, _ := runDaemon(t, src, withHub(t, HubSocket(runtime)))
	receive(t, events, "snapshot line")

	code, body := postHookSocket(t, HookSocket(runtime), "localhost")
	if code/100 != 2 || body != "" {
		t.Errorf("hook over the socket: %d %q, want an empty 2xx", code, body)
	}
	if got := receive(t, src.got, "hook body"); got != hookBody {
		t.Errorf("handler got %q, want %q", got, hookBody)
	}
}

// A hook socket file left by a killed daemon is replaced (scenario "Socket
// file left behind").
func TestHookSocketReplacesLeftover(t *testing.T) {
	runtime := t.TempDir()
	sock := HookSocket(runtime)
	if err := os.MkdirAll(filepath.Dir(sock), hubDirPerm); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	ln.(*net.UnixListener).SetUnlinkOnClose(false) // as a killed process leaves it
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}

	src := hookReceiver()
	events, _ := runDaemon(t, src, withHub(t, HubSocket(runtime)))
	receive(t, events, "snapshot line")
	if code, _ := postHookSocket(t, sock, "localhost"); code/100 != 2 {
		t.Errorf("hook over the replaced socket: %d, want a 2xx", code)
	}
	receive(t, src.got, "hook body")
}

// Without XDG_RUNTIME_DIR there is no hook socket, and hooks still arrive
// over TCP (requirement "Without XDG_RUNTIME_DIR there is no hook socket",
// scenario "No runtime folder"). The temp folder, where a socket would go if
// any fallback existed, stays empty.
func TestNoHookSocketWithoutRuntimeDir(t *testing.T) {
	if got := HookSocket(""); got != "" {
		t.Fatalf("HookSocket(\"\") = %q, want no socket", got)
	}
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := free.Addr().String()
	_ = free.Close()

	src := hookReceiver()
	events, _ := runDaemon(t, src, withHub(t, ""), func(c *Config) { c.HookAddr = addr })
	receive(t, events, "snapshot line")
	resp, err := http.Post("http://"+addr+"/hooks/claude-code", "application/json", strings.NewReader(hookBody))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		t.Errorf("hook over TCP: %d, want a 2xx", resp.StatusCode)
	}
	receive(t, src.got, "hook body")
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Errorf("the temp folder holds %v, want nothing", left)
	}
}
