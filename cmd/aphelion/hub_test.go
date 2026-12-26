//go:build linux

// The recorded inputs need the fake /proc, which only Linux liveness reads,
// and the listener test reads the real /proc.

package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/daemon"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
)

// permDemo is the recorded session of pid 4266 (testdata/README.md).
const permDemo = "5b0f2c1e-8a4d-4c6b-9e21-3f7a1d2c4b55"

// tcpListen is the state column of a listening socket in /proc/net/tcp
// (TCP_LISTEN in the kernel's include/net/tcp_states.h).
const tcpListen = "0A"

// startHub starts aphelion daemon over a copy of the recorded inputs with
// the hub under runtimeDir and its database under dataDir, as
// defaultDaemonEnv would for that XDG_RUNTIME_DIR and XDG_DATA_HOME, and
// waits for the snapshot lines.
func startHub(t *testing.T, claudeDir, hookDir, runtimeDir, dataDir string, sessions int) (*syncBuffer, <-chan error, string) {
	t.Helper()
	env := recordedEnv(claudeDir, hookDir)
	env.hubSocket = daemon.HubSocket(runtimeDir)
	env.hubDB = hubdb.Path(dataDir, "")
	var out syncBuffer
	done := startEnv(env, &out)
	waitLines(t, &out, sessions, done)
	return &out, done, env.hubSocket
}

// fetchHub gets GET /sessions over the hub's socket, each session as generic
// JSON so that every field counts.
func fetchHub(t *testing.T, sock string) []map[string]any {
	t.Helper()
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", sock)
	}}
	defer tr.CloseIdleConnections()
	resp, err := (&http.Client{Transport: tr}).Get("http://hub/sessions")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var l struct {
		Sessions []map[string]any `json:"sessions"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&l); err != nil {
		t.Fatal(err)
	}
	return l.Sessions
}

// A client on the socket gets every session the daemon lists, each with the
// same values as the last line for it on stdout (requirement "Hub runs
// inside the daemon with no network", scenario "Nothing to set up").
func TestDaemonHubServesFeed(t *testing.T) {
	claudeDir, hookDir := copyRecorded(t)
	out, done, sock := startHub(t, claudeDir, hookDir, t.TempDir(), t.TempDir(), recordedSessions)
	got := fetchHub(t, sock)
	stdout := out.String()
	interrupt(t, done)

	last := map[string]map[string]any{}
	for line := range strings.SplitSeq(strings.TrimSuffix(stdout, "\n"), "\n") {
		var ev map[string]any
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatal(err)
		}
		last[ev["session_id"].(string)] = ev
	}
	if len(got) != recordedSessions || len(last) != recordedSessions {
		t.Fatalf("hub serves %d sessions and stdout names %d, want %d", len(got), len(last), recordedSessions)
	}
	for _, s := range got {
		id, _ := s["session_id"].(string)
		if !reflect.DeepEqual(s, last[id]) {
			t.Errorf("session %s:\nhub    %v\nstdout %v", id, s, last[id])
		}
	}
}

// With neither tmux nor nvim on PATH, the daemon starts and serves its
// sessions on the hub's socket (requirement "The window needs tmux and
// Neovim", scenario "The daemon needs neither"; task 2.2).
func TestDaemonNeedsNeitherTmuxNorNeovim(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, p := range []string{"tmux", "nvim"} {
		if _, err := exec.LookPath(p); err == nil {
			t.Fatalf("%s is still on PATH", p)
		}
	}
	claudeDir, hookDir := copyRecorded(t)
	_, done, sock := startHub(t, claudeDir, hookDir, t.TempDir(), t.TempDir(), recordedSessions)
	if got := fetchHub(t, sock); len(got) != recordedSessions {
		t.Errorf("hub serves %d sessions, want %d", len(got), recordedSessions)
	}
	interrupt(t, done)
}

// Without XDG_RUNTIME_DIR the daemon logs that the hub is off, writes the
// feed as usual, and creates no database (scenarios "No runtime directory"
// and "Hub off").
func TestDaemonHubOffWithoutRuntimeDir(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "")
	dataDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataDir)
	def, err := defaultDaemonEnv()
	if err != nil {
		t.Fatal(err)
	}
	if def.hubSocket != "" {
		t.Fatalf("hub socket %q without XDG_RUNTIME_DIR, want none", def.hubSocket)
	}
	var logs syncBuffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	claudeDir, hookDir := copyRecorded(t)
	env := recordedEnv(claudeDir, hookDir)
	env.hubSocket, env.hubDB = def.hubSocket, def.hubDB
	var out syncBuffer
	done := startEnv(env, &out)
	waitLines(t, &out, recordedSessions, done)
	interrupt(t, done)
	if !strings.Contains(logs.String(), "hub is off") {
		t.Errorf("log %q does not say that the hub is off", logs.String())
	}
	if entries, err := os.ReadDir(dataDir); err != nil || len(entries) != 0 {
		t.Errorf("XDG_DATA_HOME holds %v (%v), want nothing", entries, err)
	}
}

// With XDG_RUNTIME_DIR set the hub's socket is under it (owner decision,
// issue #2, 2026-12-24).
func TestDaemonHubSocketPath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", dir)
	env, err := defaultDaemonEnv()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "aphelion", "hub.sock"); env.hubSocket != want {
		t.Errorf("hub socket %q, want %q", env.hubSocket, want)
	}
}

// The hub's database is under XDG_DATA_HOME, and under ~/.local/share when
// that is unset or relative (scenarios "First start" and "Another data
// directory").
func TestDaemonHubDBPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for dataHome, want := range map[string]string{
		"/data/ana": "/data/ana/aphelion/hub.db",
		"":          filepath.Join(home, ".local", "share", "aphelion", "hub.db"),
		"data":      filepath.Join(home, ".local", "share", "aphelion", "hub.db"),
	} {
		t.Setenv("XDG_DATA_HOME", dataHome)
		env, err := defaultDaemonEnv()
		if err != nil {
			t.Fatal(err)
		}
		if env.hubDB != want {
			t.Errorf("XDG_DATA_HOME %q: database %q, want %q", dataHome, env.hubDB, want)
		}
	}
}

// The only TCP or UDP socket of the process is the hook listener (scenario
// "No network listener").
func TestDaemonOnlyNetworkListenerIsHookAddr(t *testing.T) {
	var logs syncBuffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	claudeDir, hookDir := copyRecorded(t)
	_, done, sock := startHub(t, claudeDir, hookDir, t.TempDir(), t.TempDir(), recordedSessions)
	fetchHub(t, sock) // the hub is serving
	got := netSockets(t)
	interrupt(t, done)

	m := regexp.MustCompile(`hook listener on (\S+)`).FindStringSubmatch(logs.String())
	if m == nil {
		t.Fatalf("no hook address in the log %q", logs.String())
	}
	if want := []string{"tcp " + m[1] + " " + tcpListen}; !slices.Equal(got, want) {
		t.Errorf("TCP and UDP sockets of the process %q, want only the hook listener %q", got, want)
	}
}

// netSockets lists this process's TCP and UDP sockets from /proc as
// "<proto> <local address> <state>".
func netSockets(t *testing.T) []string {
	t.Helper()
	own := map[string]bool{} // socket inodes of this process
	fds, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}
	for _, fd := range fds {
		target, err := os.Readlink(filepath.Join("/proc/self/fd", fd.Name()))
		if inode, ok := strings.CutPrefix(target, "socket:["); err == nil && ok {
			own[strings.TrimSuffix(inode, "]")] = true
		}
	}
	var out []string
	for _, proto := range []string{"tcp", "tcp6", "udp", "udp6"} {
		data, err := os.ReadFile(filepath.Join("/proc/self/net", proto))
		if errors.Is(err, fs.ErrNotExist) {
			continue // no IPv6
		}
		if err != nil {
			t.Fatal(err)
		}
		rows := strings.Split(strings.TrimSpace(string(data)), "\n")
		for _, row := range rows[1:] { // the first row names the columns
			f := strings.Fields(row)
			// Columns: sl local_address rem_address st ... uid timeout inode.
			const local, state, inode = 1, 3, 9
			if len(f) > inode && own[f[inode]] {
				out = append(out, proto+" "+procAddr(t, f[local])+" "+f[state])
			}
		}
	}
	return out
}

// procAddr turns an address of /proc/net/tcp, such as 0100007F:1F90, into
// 127.0.0.1:8080. The kernel prints the address as 32-bit words in host byte
// order and the port in hex.
func procAddr(t *testing.T, s string) string {
	t.Helper()
	hexIP, hexPort, _ := strings.Cut(s, ":")
	raw, err := hex.DecodeString(hexIP)
	if err != nil {
		t.Fatal(err)
	}
	const word = 4
	ip := make(net.IP, len(raw))
	for i := 0; i < len(raw); i += word {
		binary.NativeEndian.PutUint32(ip[i:], binary.BigEndian.Uint32(raw[i:]))
	}
	port, err := strconv.ParseUint(hexPort, 16, 16)
	if err != nil {
		t.Fatal(err)
	}
	return net.JoinHostPort(ip.String(), strconv.FormatUint(port, 10))
}

// After a restart with one session gone the hub does not serve it, and the
// daemon wrote no file other than its socket, the hook log and the database
// with SQLite's files beside it, and the database holds no session state
// (requirement "Hub keeps its state in memory only").
func TestDaemonHubRestartDropsGoneSession(t *testing.T) {
	runtimeDir, dataDir := t.TempDir(), t.TempDir()
	claudeDir, _ := copyRecorded(t)
	// The hook log where the daemon keeps it with XDG_RUNTIME_DIR set.
	hookDir := filepath.Join(runtimeDir, "aphelion", "hooks", "claude-code")
	copyHooks(t, hookDir)
	runtimeBefore, claudeBefore := files(t, runtimeDir), files(t, claudeDir)

	_, done, sock := startHub(t, claudeDir, hookDir, runtimeDir, dataDir, recordedSessions)
	if ids := sessionIDs(fetchHub(t, sock)); !slices.Contains(ids, permDemo) {
		t.Fatalf("first run serves %v, want %s among them", ids, permDemo)
	}
	running, dataRunning := files(t, runtimeDir), slices.Sorted(maps.Keys(files(t, dataDir)))
	interrupt(t, done)
	wantRunning := maps.Clone(runtimeBefore)
	wantRunning[filepath.Join("aphelion", "hub.sock")] = "socket"
	wantRunning[filepath.Join("aphelion", "hooks.sock")] = "socket"
	if !reflect.DeepEqual(running, wantRunning) {
		t.Errorf("files under XDG_RUNTIME_DIR while running:\n%v\nwant\n%v", running, wantRunning)
	}
	db := filepath.Join("aphelion", "hub.db")
	if want := []string{db, db + "-shm", db + "-wal"}; !slices.Equal(dataRunning, want) {
		t.Errorf("files under XDG_DATA_HOME while running %q, want %q", dataRunning, want)
	}
	if after := files(t, claudeDir); !reflect.DeepEqual(after, claudeBefore) {
		t.Errorf("files under the Claude Code directory changed during the first run")
	}

	// perm-demo goes away: its registry entry and its transcript.
	gone, err := filepath.Glob(filepath.Join(claudeDir, "sessions", "4266.*"))
	if err != nil || len(gone) == 0 {
		t.Fatalf("no registry files of pid 4266: %v", err)
	}
	gone = append(gone, filepath.Join(claudeDir, "projects", "-home-dev-work-perm-demo"))
	for _, p := range gone {
		if err := os.RemoveAll(p); err != nil {
			t.Fatal(err)
		}
	}
	claudeBefore = files(t, claudeDir)

	_, done, sock = startHub(t, claudeDir, hookDir, runtimeDir, dataDir, recordedSessions-1)
	ids := sessionIDs(fetchHub(t, sock))
	interrupt(t, done)
	if len(ids) != recordedSessions-1 || slices.Contains(ids, permDemo) {
		t.Errorf("after the restart the hub serves %v, want %d sessions without %s", ids, recordedSessions-1, permDemo)
	}
	if after := files(t, runtimeDir); !reflect.DeepEqual(after, runtimeBefore) {
		t.Errorf("files under XDG_RUNTIME_DIR after the runs:\n%v\nwant\n%v", after, runtimeBefore)
	}
	if after := files(t, claudeDir); !reflect.DeepEqual(after, claudeBefore) {
		t.Errorf("files under the Claude Code directory changed during the second run")
	}
	if after := slices.Sorted(maps.Keys(files(t, dataDir))); !slices.Equal(after, []string{db}) {
		t.Errorf("files under XDG_DATA_HOME after the runs %q, want %q", after, db)
	}
	if tables := tableRows(t, filepath.Join(dataDir, db)); !reflect.DeepEqual(tables, emptyTables()) {
		t.Errorf("tables and their rows %v, want only the empty tables of the migrations %v", tables, emptyTables())
	}
}

// emptyTables is what tableRows gives for a database that holds nothing.
func emptyTables() map[string]int {
	return map[string]int{"repositories": 0, "nodes": 0, "links": 0, "tags": 0, "retractions": 0, "words": 0, "nodes_fts": 0}
}

// tableRows opens the database file at path and counts the rows of each
// table, leaving out SQLite's own tables and those that a virtual table keeps
// for itself.
func tableRows(t *testing.T, path string) map[string]int {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	rows, err := db.Query("SELECT name FROM pragma_table_list WHERE schema = 'main' AND type IN ('table', 'virtual') AND name NOT LIKE 'sqlite\\_%' ESCAPE '\\'")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	out := map[string]int{}
	for _, name := range names {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM "` + name + `"`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		out[name] = n
	}
	return out
}

func sessionIDs(ss []map[string]any) []string {
	var ids []string
	for _, s := range ss {
		id, _ := s["session_id"].(string)
		ids = append(ids, id)
	}
	return ids
}

// files maps every file under dir, by its path relative to dir, to a hash of
// its content, or to "socket" for a socket.
func files(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if d.Type() == fs.ModeSocket {
			out[rel] = "socket"
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[rel] = fmt.Sprintf("%x", sha256.Sum256(data))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
