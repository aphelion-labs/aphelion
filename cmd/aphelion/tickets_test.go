//go:build linux

// The recorded inputs need the fake /proc, which only Linux liveness reads,
// and the listener check reads the real /proc.

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"maps"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/daemon"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
	"github.com/aphelion-labs/aphelion/internal/tickets"
)

// ticketBranch is the branch of a recorded session (idle-demo) and the head
// branch of the fake API's pull request 19.
const ticketBranch = "docs-pass"

type apiReq struct{ Method, Host, Path, IfNoneMatch, Auth string }

// fakeAPI is GitHub's REST API, with ETags and 304s, for octo-org/octo-repo:
// open issue 12, and open pull request 19 from ticketBranch, which fixes 12
// and has one check run. It listens on a Unix socket, so the process opens
// no TCP socket for it, and records every request.
type fakeAPI struct {
	sock string

	mu   sync.Mutex
	reqs []apiReq
	// looks counts the calls for the origin of a folder and for the token.
	looks int
}

func newFakeAPI(t *testing.T) *fakeAPI {
	t.Helper()
	api := &fakeAPI{sock: filepath.Join(t.TempDir(), "api.sock")}
	ln, err := net.Listen("unix", api.sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: api}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	return api
}

func (a *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	a.reqs = append(a.reqs, apiReq{r.Method, r.Host, r.URL.Path, r.Header.Get("If-None-Match"), r.Header.Get("Authorization")})
	a.mu.Unlock()
	const repo = `{"full_name":"octo-org/octo-repo","default_branch":"main"}`
	var body string
	switch r.URL.Path {
	case "/repos/octo-org/octo-repo/issues":
		body = `[{"number":12,"title":"Login times out","state":"open","labels":[{"name":"bug"}],` +
			`"html_url":"https://github.com/octo-org/octo-repo/issues/12","updated_at":"2026-12-25T09:00:00Z"}]`
	case "/repos/octo-org/octo-repo/pulls":
		body = `[{"number":19,"title":"Docs pass","state":"open","labels":[],` +
			`"html_url":"https://github.com/octo-org/octo-repo/pull/19","updated_at":"2026-12-25T09:30:00Z",` +
			`"draft":false,"body_text":"fixes #12","head":{"ref":"` + ticketBranch + `","sha":"c0ffee","repo":` + repo + `},` +
			`"base":{"ref":"main","repo":` + repo + `}}]`
	case "/repos/octo-org/octo-repo/commits/c0ffee/check-runs":
		body = `{"total_count":1,"check_runs":[{"name":"build","status":"completed","conclusion":"success"}]}`
	default:
		http.NotFound(w, r)
		return
	}
	sum := sha256.Sum256([]byte(body))
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	w.Header().Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	_, _ = w.Write([]byte(body))
}

func (a *fakeAPI) requests() []apiReq {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.reqs)
}

func (a *fakeAPI) looked() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.looks
}

// options make the daemon's tickets read the fake API with a token, and
// every session folder a clone of octo-org/octo-repo.
func (a *fakeAPI) options(t *testing.T) tickets.Options {
	t.Helper()
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", a.sock)
	}}
	t.Cleanup(tr.CloseIdleConnections)
	return tickets.Options{
		BaseURL:   "http://api.github.com",
		Transport: tr,
		Token: func() string {
			a.mu.Lock()
			defer a.mu.Unlock()
			a.looks++
			return "gho_test"
		},
		Origin: func(context.Context, string) (string, error) {
			a.mu.Lock()
			defer a.mu.Unlock()
			a.looks++
			return "git@github.com:octo-org/octo-repo.git", nil
		},
	}
}

// hubGet gets path from the hub's socket.
func hubGet(t *testing.T, sock, path string) []byte {
	t.Helper()
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", sock)
	}}
	defer tr.CloseIdleConnections()
	resp, err := (&http.Client{Transport: tr}).Get("http://hub" + path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var b json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&b); err != nil {
		t.Fatal(err)
	}
	return b
}

func fetchTickets(t *testing.T, sock string) tickets.Answer {
	t.Helper()
	var a tickets.Answer
	if err := json.Unmarshal(hubGet(t, sock, "/tickets"), &a); err != nil {
		t.Fatal(err)
	}
	return a
}

// startLog is a line the daemon logs at start; nothing else is logged in
// these tests.
var startLog = regexp.MustCompile(`^\d{4}/\d\d/\d\d \d\d:\d\d:\d\d (hook listener on|hub on|hook socket on) \S+$`)

// captureLog sends the standard logger to a buffer until the test ends.
func captureLog(t *testing.T) *syncBuffer {
	t.Helper()
	var logs syncBuffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &logs
}

func onlyStartLog(t *testing.T, logs string) {
	t.Helper()
	for l := range strings.SplitSeq(strings.TrimSuffix(logs, "\n"), "\n") {
		if !startLog.MatchString(l) {
			t.Errorf("log line %q; want only the lines of the start", l)
		}
	}
}

func onlyHookListener(t *testing.T, logs string) {
	t.Helper()
	m := regexp.MustCompile(`hook listener on (\S+)`).FindStringSubmatch(logs)
	if m == nil {
		t.Fatalf("no hook address in the log %q", logs)
	}
	if got, want := netSockets(t), []string{"tcp " + m[1] + " " + tcpListen}; !slices.Equal(got, want) {
		t.Errorf("TCP and UDP sockets of the process %q, want only the hook listener %q", got, want)
	}
}

// The daemon serves the tickets of its sessions' repository from a fake
// GitHub: it looks for nothing before a client asks, sends only GETs to the
// API, listens only on its hook address, writes only its socket, the hook
// log and the hub's database, which holds nothing from GitHub, and after a
// restart asks again without an ETag (requirements "Hub runs inside the
// daemon with no network", "Tickets are never written to disk").
func TestDaemonServesTickets(t *testing.T) {
	logs := captureLog(t)
	runtimeDir, dataDir := t.TempDir(), t.TempDir()
	claudeDir, _ := copyRecorded(t)
	hookDir := filepath.Join(runtimeDir, "aphelion", "hooks", "claude-code")
	copyHooks(t, hookDir)
	api := newFakeAPI(t)
	// gh's and the user's own folders: nothing may be written under them.
	home := t.TempDir()
	for _, v := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "GH_CONFIG_DIR", "TMPDIR"} {
		t.Setenv(v, filepath.Join(home, v))
	}
	runtimeBefore, claudeBefore := files(t, runtimeDir), files(t, claudeDir)
	env := recordedEnv(claudeDir, hookDir)
	env.hubSocket = daemon.HubSocket(runtimeDir)
	env.hubDB = hubdb.Path(dataDir, "")
	env.tickets = api.options(t)

	var out syncBuffer
	done := startEnv(env, &out)
	waitLines(t, &out, recordedSessions, done)
	var working []tickets.Session // the sessions on ticketBranch
	var list struct{ Sessions []tickets.Session }
	if err := json.Unmarshal(hubGet(t, env.hubSocket, "/sessions"), &list); err != nil {
		t.Fatal(err)
	}
	for _, s := range list.Sessions {
		if s.Branch == ticketBranch {
			working = append(working, s)
		}
	}
	if len(working) == 0 {
		t.Fatalf("no recorded session on %s", ticketBranch)
	}
	if n, reqs := api.looked(), api.requests(); n != 0 || len(reqs) != 0 {
		t.Fatalf("before a client asked: %d origin or token lookups and requests %v, want none", n, reqs)
	}

	a := fetchTickets(t, env.hubSocket)
	if len(a.Repos) != 1 || a.Repos[0].Repo != "github.com/octo-org/octo-repo" || a.Repos[0].Problem != nil || a.Repos[0].CheckedAt == nil {
		t.Errorf("repos %+v, want octo-repo checked without a problem", a.Repos)
	}
	if len(a.Tickets) != 2 || a.Tickets[0].Number != 12 || a.Tickets[1].Number != 19 {
		t.Fatalf("tickets %+v, want issue 12 and pull request 19", a.Tickets)
	}
	for _, tk := range a.Tickets {
		if !reflect.DeepEqual(tk.Sessions, working) {
			t.Errorf("%s %d is worked by %+v, want %+v", tk.Kind, tk.Number, tk.Sessions, working)
		}
	}
	firstRun := len(api.requests())
	fetchTickets(t, env.hubSocket)
	if len(api.requests()) == firstRun {
		t.Error("no request for the second fetch")
	}
	for _, r := range api.requests()[firstRun:] {
		if r.IfNoneMatch == "" {
			t.Errorf("repeat request %s without an ETag", r.Path)
		}
	}
	onlyHookListener(t, logs.String())
	running := files(t, runtimeDir)
	interrupt(t, done)
	wantRunning := maps.Clone(runtimeBefore)
	wantRunning[filepath.Join("aphelion", "hub.sock")] = "socket"
	wantRunning[filepath.Join("aphelion", "hooks.sock")] = "socket"
	if !reflect.DeepEqual(running, wantRunning) {
		t.Errorf("files under XDG_RUNTIME_DIR while running:\n%v\nwant\n%v", running, wantRunning)
	}

	// The restarted daemon knows no ETag.
	env.tickets = api.options(t)
	var again syncBuffer
	done = startEnv(env, &again)
	waitLines(t, &again, recordedSessions, done)
	before := len(api.requests())
	if a := fetchTickets(t, env.hubSocket); len(a.Tickets) != 2 {
		t.Errorf("after the restart tickets %+v, want issue 12 and pull request 19", a.Tickets)
	}
	reqs := api.requests()
	if len(reqs) == before {
		t.Error("no request after the restart")
	}
	for _, r := range reqs[before:] {
		if r.IfNoneMatch != "" {
			t.Errorf("request %s after the restart sent the ETag %s", r.Path, r.IfNoneMatch)
		}
	}
	interrupt(t, done)

	for _, r := range reqs {
		if r.Method != http.MethodGet || r.Host != "api.github.com" ||
			!strings.HasPrefix(r.Path, "/repos/octo-org/octo-repo/") || r.Auth != "token gho_test" {
			t.Errorf("request %+v, want a GET to the API of octo-org/octo-repo with the token", r)
		}
	}
	if after := files(t, runtimeDir); !reflect.DeepEqual(after, runtimeBefore) {
		t.Errorf("files under XDG_RUNTIME_DIR after the runs:\n%v\nwant\n%v", after, runtimeBefore)
	}
	db := filepath.Join("aphelion", "hub.db")
	if after := slices.Sorted(maps.Keys(files(t, dataDir))); !slices.Equal(after, []string{db}) {
		t.Errorf("files under the data directory after the runs %q, want %q", after, db)
	}
	if tables := tableRows(t, filepath.Join(dataDir, db)); !reflect.DeepEqual(tables, emptyTables()) {
		t.Errorf("tables and their rows %v, want only the empty tables of the migrations %v", tables, emptyTables())
	}
	if after := files(t, claudeDir); !reflect.DeepEqual(after, claudeBefore) {
		t.Error("files under the Claude Code directory changed")
	}
	if ents, err := os.ReadDir(home); err != nil || len(ents) != 0 {
		t.Errorf("written under HOME and the XDG and gh folders: %v %v", ents, err)
	}
	onlyStartLog(t, logs.String())
}

// With every session in a folder without git and no credential, the daemon
// as it runs on any machine serves the sessions as before and two empty
// lists of tickets, sends nothing and logs nothing about it (ADR 0033,
// requirement "Tickets are an extra").
func TestDaemonTicketsWithoutGitOrCredential(t *testing.T) {
	logs := captureLog(t)
	// No token in the environment, in gh's configuration or from gh itself.
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("GH_CONFIG_DIR", t.TempDir())
	t.Setenv("GH_PATH", filepath.Join(t.TempDir(), "no-gh"))
	claudeDir, hookDir := copyRecorded(t)
	// The recorded sessions' folders, which hold no repository.
	const recordedWork = "/home/dev/work"
	if _, err := os.Stat(recordedWork); !errors.Is(err, os.ErrNotExist) {
		t.Skipf("%s exists on this machine and may hold a repository", recordedWork)
	}
	out, done, sock := startHub(t, claudeDir, hookDir, t.TempDir(), t.TempDir(), recordedSessions)

	if got := string(hubGet(t, sock, "/tickets")); got != `{"repos":[],"tickets":[]}` {
		t.Errorf("tickets %s, want two empty lists", got)
	}
	got := fetchHub(t, sock)
	onlyHookListener(t, logs.String())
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
	onlyStartLog(t, logs.String())
}
