package tickets

import (
	"bytes"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cli/go-gh/v2/pkg/config"
)

// Made-up tokens by the name that the tests print instead of them.
var madeUp = map[string]string{
	"first":   "gho_madeupfirst00000000",
	"second":  "gho_madeupsecond0000000",
	"keyring": "gho_madeupkeyring000000",
}

const (
	signedOut = "{}\n"            // what gh leaves in hosts.yml after a logout
	malformed = "github.com: [\n" // not YAML
)

// TestMain keeps every test of the package away from the machine's own gh:
// its tokens, its files and, through the gh command, its keyring.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "aphelion-tickets-gh")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	for k, v := range map[string]string{
		"GH_TOKEN": "", "GITHUB_TOKEN": "", "GH_CONFIG_DIR": dir, "GH_PATH": filepath.Join(dir, "no-gh"),
	} {
		if err := os.Setenv(k, v); err != nil {
			panic(err)
		}
	}
	m.Run()
}

// hostsFile is hosts.yml as gh writes it without a keyring, with the token
// called name.
func hostsFile(name string) string {
	return "github.com:\n    users:\n        octocat:\n            oauth_token: " + madeUp[name] +
		"\n    user: octocat\n    oauth_token: " + madeUp[name] + "\n"
}

// newGhHarness is a harness that looks the token up as the daemon does, and
// a function that writes gh's hosts.yml in a new GH_CONFIG_DIR.
func newGhHarness(t *testing.T) (h *harness, writeHosts func(content string)) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("GH_CONFIG_DIR", dir)
	h = newHarness(t)
	h.svc.token = New(Options{}).token
	h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	return h, func(content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "hosts.yml"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// usedToken fetches and returns the name of the token that GitHub got, or
// "none" when the answer is no_credential and nothing was sent.
func (h *harness) usedToken() string {
	h.t.Helper()
	n := h.gh.count()
	a := h.fetch()
	for name, tok := range madeUp {
		if strings.Contains(mustJSON(h.t, a), tok) {
			h.t.Errorf("the answer holds the token %s", name)
		}
	}
	reqs := h.gh.requests()[n:]
	if p := a.Repos[0].Problem; p != nil && p.Reason == ReasonNoCredential && len(reqs) == 0 {
		return "none"
	}
	for name, tok := range madeUp {
		if len(reqs) > 0 && reqs[len(reqs)-1].Auth == "token "+tok {
			return name
		}
	}
	return "unknown"
}

// TestCredentialFollowsGh: each check uses what gh's hosts.yml holds then,
// without a restart, and logs nothing (scenario "Signing in while the daemon
// runs").
func TestCredentialFollowsGh(t *testing.T) {
	type step struct{ hosts, want string }
	for _, c := range []struct {
		name  string
		steps []step
	}{
		{"signing in", []step{{signedOut, "none"}, {hostsFile("first"), "first"}}},
		{"signing out", []step{{hostsFile("first"), "first"}, {signedOut, "none"}}},
		{"another token", []step{{hostsFile("first"), "first"}, {hostsFile("second"), "second"}}},
		{"signing in after a malformed file", []step{{malformed, "none"}, {hostsFile("first"), "first"}}},
		{"a file that becomes malformed", []step{{hostsFile("first"), "first"}, {malformed, "none"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var logged bytes.Buffer
			log.SetOutput(&logged)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })
			stderr := captureStderr(t)
			h, writeHosts := newGhHarness(t)
			for i, s := range c.steps {
				writeHosts(s.hosts)
				if got := h.usedToken(); got != s.want {
					t.Errorf("check %d used the token %q, want %q", i+1, got, s.want)
				}
			}
			if len(stderr())+logged.Len() != 0 {
				t.Error("something was logged")
			}
		})
	}
}

// TestCredentialOrder: the environment comes before hosts.yml, and that
// before the keyring, which only the gh command can read, as in gh
// (requirement "The credential is the one gh uses").
func TestCredentialOrder(t *testing.T) {
	h, writeHosts := newGhHarness(t)
	gh := filepath.Join(t.TempDir(), "gh")
	script := "#!/bin/sh\n[ \"$*\" = 'auth token --secure-storage --hostname github.com' ] && echo " + madeUp["keyring"] + "\n"
	if err := os.WriteFile(gh, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GH_PATH", gh)
	want := func(name string) {
		t.Helper()
		if got := h.usedToken(); got != name {
			t.Errorf("used the token %q, want %q", got, name)
		}
	}
	want("keyring")
	writeHosts(hostsFile("first"))
	want("first")
	t.Setenv("GITHUB_TOKEN", madeUp["second"])
	want("second")
	t.Setenv("GH_TOKEN", madeUp["keyring"])
	want("keyring")
}

// TestTokenStaysWithGitHubDespiteAPIHost: gh's setting api_host names
// another host that may have the token; the hub does not send it there
// (scenario "The token stays with GitHub").
func TestTokenStaysWithGitHubDespiteAPIHost(t *testing.T) {
	const elsewhere = "elsewhere.example"
	h, writeHosts := newGhHarness(t)
	writeHosts(hostsFile("first") + "    api_host: " + elsewhere + "\n")
	// go-gh reads the file once for the process, and may have done so.
	if err := config.Reload(nil); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		writeHosts(signedOut)
		if err := config.Reload(nil); err != nil {
			t.Error(err)
		}
	})
	h.gh.setHook(func(w http.ResponseWriter, r *http.Request) bool {
		if r.Host != elsewhere {
			http.Redirect(w, r, "http://"+elsewhere+"/x", http.StatusFound)
			return true
		}
		return false
	})
	h.fetch()
	var redirected int
	for _, r := range h.gh.requests() {
		if r.Host == elsewhere {
			redirected++
			if r.Auth != "" {
				t.Error("the other host got the token")
			}
		}
	}
	if redirected == 0 {
		t.Error("no request reached the other host")
	}
}
