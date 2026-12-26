package tickets

import (
	"bytes"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/cli/go-gh/v2/pkg/api"
)

// TestOtherMethodsAreRefused: every method but GET, and a go-gh GraphQL
// query, fails before anything reaches the server (AC1, requirement "The
// GitHub client only reads", scenario "Other methods are refused").
func TestOtherMethodsAreRefused(t *testing.T) {
	gh := newFakeGitHub(t)
	opts := clientOptions(testToken, gh.transport())
	client, err := api.NewHTTPClient(opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodHead, http.MethodOptions} {
		req, err := http.NewRequestWithContext(t.Context(), method, testBase+"/repos/octo-org/octo-repo/issues", strings.NewReader(`{"title":"x"}`))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			t.Errorf("%s: no error", method)
		} else if !errors.Is(err, errNotRead) {
			t.Errorf("%s: error %v, want errNotRead", method, err)
		}
	}

	gql, err := api.NewGraphQLClient(api.ClientOptions{
		Host: opts.Host, AuthToken: opts.AuthToken, Transport: opts.Transport, LogIgnoreEnv: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	var out struct{ Viewer struct{ Login string } }
	if err := gql.Do(`query { viewer { login } }`, nil, &out); err == nil || !strings.Contains(err.Error(), errNotRead.Error()) {
		t.Errorf("GraphQL query: error %v, want errNotRead", err)
	}

	if n := gh.count(); n != 0 {
		t.Errorf("the server received %d requests, want none", n)
	}
}

// TestCheckOnlyReads: a check of a repository with issues, pull requests and
// check runs sends only GETs (scenario "A check only reads").
func TestCheckOnlyReads(t *testing.T) {
	h := newHarness(t)
	h.octo("main", func(r *fakeRepo) {
		r.issues = []fakeIssue{{Number: 12, Title: "Login times out"}}
		r.pulls = []fakePull{{Number: 19, Head: "login-timeout", SHA: "abc"}}
		r.runs["abc"] = []fakeRun{{Name: "build", Status: "completed", Conclusion: strp("success")}}
	})
	h.fetch()
	reqs := h.gh.requests()
	if len(reqs) != 3 {
		t.Fatalf("requests %v, want 3", reqs)
	}
	for _, r := range reqs {
		if r.Method != http.MethodGet {
			t.Errorf("%s %s, want GET", r.Method, r.URI)
		}
	}
}

// TestRedirectToAnotherHostCarriesNoToken: GitHub's host gets the token; a
// host that a redirect names does not (requirement "The credential is the
// one gh uses", scenario "The token stays with GitHub").
func TestRedirectToAnotherHostCarriesNoToken(t *testing.T) {
	gh := newFakeGitHub(t)
	gh.setHook(func(w http.ResponseWriter, r *http.Request) bool {
		if r.Host == "api.github.com" {
			http.Redirect(w, r, "http://elsewhere.example/x", http.StatusFound)
			return true
		}
		_, _ = w.Write([]byte(`[]`))
		return true
	})
	client, err := api.NewHTTPClient(clientOptions(testToken, gh.transport()))
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, testBase+"/repos/octo-org/octo-repo/issues", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	reqs := gh.requests()
	if len(reqs) != 2 {
		t.Fatalf("requests %v, want 2", reqs)
	}
	if reqs[0].Auth != "token "+testToken {
		t.Errorf("GitHub got Authorization %q, want the token", reqs[0].Auth)
	}
	if reqs[1].Host != "elsewhere.example" || reqs[1].Auth != "" {
		t.Errorf("the other host got %+v, want no Authorization", reqs[1])
	}
}

// TestNoCredential: without a token nothing is sent and the repository has
// the problem no_credential and no entries (scenario "No credential").
func TestNoCredential(t *testing.T) {
	h := newHarness(t)
	h.setToken("")
	h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	a := h.fetch()
	if n := h.gh.count(); n != 0 {
		t.Errorf("%d requests, want none", n)
	}
	if len(a.Repos) != 1 || a.Repos[0].Repo != octo || a.Repos[0].CheckedAt != nil ||
		a.Repos[0].Problem == nil || a.Repos[0].Problem.Reason != ReasonNoCredential {
		t.Errorf("repos %s, want %s with no_credential", mustJSON(t, a.Repos), octo)
	}
	if len(a.Tickets) != 0 {
		t.Errorf("tickets %s, want none", mustJSON(t, a.Tickets))
	}
}

// TestTokenAppearsBetweenFetches: the token is looked up at each check, so a
// sign-in works without a restart (scenario "Signing in while the daemon
// runs").
func TestTokenAppearsBetweenFetches(t *testing.T) {
	h := newHarness(t)
	h.setToken("")
	h.octo("main", func(r *fakeRepo) { r.issues = []fakeIssue{{Number: 12}} })
	if a := h.fetch(); a.Repos[0].Problem == nil {
		t.Fatalf("first fetch %s, want no_credential", mustJSON(t, a))
	}
	h.setToken(testToken)
	a := h.fetch()
	if a.Repos[0].Problem != nil || len(a.Tickets) != 1 {
		t.Errorf("second fetch %s, want issue 12 and no problem", mustJSON(t, a))
	}
	if reqs := h.gh.requests(); len(reqs) == 0 || reqs[0].Auth != "token "+testToken {
		t.Errorf("requests %v, want the new token", reqs)
	}
}

// TestUnauthorizedKeepsTokenOut: after a 401 the token is in neither the
// answer nor any log, even with GH_DEBUG set (scenario "The token stays with
// GitHub").
func TestUnauthorizedKeepsTokenOut(t *testing.T) {
	t.Setenv("GH_DEBUG", "api")
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	stderr := captureStderr(t)

	h := newHarness(t)
	h.octo("main", func(*fakeRepo) {})
	h.gh.setHook(func(w http.ResponseWriter, _ *http.Request) bool {
		http.Error(w, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
		return true
	})
	a := h.fetch()
	if p := a.Repos[0].Problem; p == nil || p.Reason != ReasonError || !strings.Contains(p.Text, "401") {
		t.Errorf("problem %s, want error naming 401", mustJSON(t, p))
	}
	if strings.Contains(mustJSON(t, a), testToken) {
		t.Error("the answer holds the token")
	}
	if out := stderr(); out != "" || logged.Len() != 0 {
		t.Errorf("logged %q and %q, want nothing", out, logged.String())
	}
}

// captureStderr sends os.Stderr to a pipe until the returned function is
// called, which returns what was written.
func captureStderr(t *testing.T) func() string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	restored := false
	restore := func() string {
		if restored {
			return ""
		}
		restored = true
		os.Stderr = old
		_ = w.Close()
		return <-done
	}
	t.Cleanup(func() { restore() })
	return restore
}

func TestNextLink(t *testing.T) {
	h := http.Header{}
	h.Add("Link", `<https://api.github.com/x?page=2>; rel="next", <https://api.github.com/x?page=5>; rel="last"`)
	if got := nextLink(h); got != "https://api.github.com/x?page=2" {
		t.Errorf("next %q", got)
	}
	h.Set("Link", `<https://api.github.com/x?page=1>; rel="prev"`)
	if got := nextLink(h); got != "" {
		t.Errorf("next %q, want none", got)
	}
}
