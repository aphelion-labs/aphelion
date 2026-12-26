package tickets

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/config"
)

const (
	// githubHost is the only host whose repositories are read (design.md,
	// Non-Goals; owner decision 1). go-gh sends the token only to it and its
	// subdomains (requirement "The credential is the one gh uses").
	githubHost = "github.com"
	// defaultBaseURL is the address of GitHub's REST API for githubHost.
	defaultBaseURL = "https://api.github.com"
	// noAnswerTimeout is how long a request may go without the beginning of
	// an answer before it counts as unreachable: GitHub itself ends a request
	// that takes it longer (requirement "A request without an answer ends";
	// GitHub, "Troubleshooting the REST API", "Timeouts").
	noAnswerTimeout = 10 * time.Second
	// leastRateLimitWait is the pause after a rate limit whose answer names
	// no time: the least GitHub allows (requirement "Checks pause on a rate
	// limit"; GitHub, "Rate limits for the REST API").
	leastRateLimitWait = time.Minute
	// perPage is the most entries GitHub puts on one page; somebody waits
	// for the answer, and fewer pages mean fewer requests (design.md D2;
	// GitHub, "Using pagination in the REST API").
	perPage = 100
	// textAccept asks for the text-only form of a pull request's body,
	// without hidden comments (requirement "Closing keywords count where
	// GitHub counts them"; design.md D4).
	textAccept = "application/vnd.github.text+json"
)

// errNotRead is the error for every request that is not a GET (requirement
// "The GitHub client only reads", draft ADR 0031).
var errNotRead = errors.New("tickets: the GitHub client only sends GET")

// readOnly refuses every method but GET before anything is sent. It sits
// under every request go-gh builds, the GraphQL client's POST included
// (design.md D1).
type readOnly struct{ next http.RoundTripper }

func (t readOnly) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != http.MethodGet {
		if req.Body != nil {
			_ = req.Body.Close() // a RoundTripper must close the body, even on error
		}
		return nil, fmt.Errorf("%w, not %s", errNotRead, req.Method)
	}
	return t.next.RoundTrip(req)
}

// ghToken returns the token that gh uses for github.com now, or "": from the
// environment, from hosts.yml, or from the keyring, which only the gh command
// can read. go-gh's auth.TokenForHost looks in the same places in the same
// order, but keeps its first reading of hosts.yml, or the error of it, for
// the life of the process (requirement "The credential is the one gh uses",
// scenario "Signing in while the daemon runs").
func ghToken() string {
	if t := cmp.Or(os.Getenv("GH_TOKEN"), os.Getenv("GITHUB_TOKEN")); t != "" {
		return t
	}
	if b, err := os.ReadFile(filepath.Join(config.ConfigDir(), "hosts.yml")); err == nil {
		if t, err := config.ReadFromString(string(b)).Get([]string{githubHost, "oauth_token"}); err == nil && t != "" {
			return t
		}
	}
	out, err := exec.Command(cmp.Or(os.Getenv("GH_PATH"), "gh"), "auth", "token", "--secure-storage", "--hostname", githubHost).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// clientOptions are the go-gh options of a client that sends token only to
// github.com and its subdomains, writes no cache to disk (EnableCache stays
// false) and ignores GH_DEBUG, so nothing reaches the daemon's log (design.md
// D1, requirement "Tickets are never written to disk"). APIHost is set so that
// go-gh does not read gh's api_host, another host that would get the token.
func clientOptions(token string, transport http.RoundTripper) api.ClientOptions {
	if transport == nil {
		transport = http.DefaultTransport
	}
	return api.ClientOptions{
		Host:         githubHost,
		APIHost:      "api." + githubHost,
		AuthToken:    token,
		Transport:    readOnly{next: transport},
		LogIgnoreEnv: true,
	}
}

// unreachableError: GitHub gave no answer (design.md D3, reason unreachable).
type unreachableError struct{}

func (unreachableError) Error() string { return "GitHub did not answer" }

// rateLimitError: GitHub refused for a rate limit until the time it named
// (design.md D3, reason rate_limited).
type rateLimitError struct{ until time.Time }

func (rateLimitError) Error() string { return "GitHub's rate limit" }

// statusError: GitHub answered with a status that is neither 200 nor 304, or
// with a body that could not be read (design.md D3, reason error).
type statusError struct{ text string }

func (e statusError) Error() string { return e.text }

// page is GitHub's last answer to one address, kept with its ETag and the
// address of the next page (requirement "Repeat requests are conditional").
type page struct {
	etag  string
	next  string
	items any // the decoded entries, a []T of the list's type
}

// reader sends the requests of one check, one at a time, and keeps the pages
// of one repository.
type reader struct {
	client *http.Client
	clock  Clock
	pages  map[string]*page // by address, from earlier checks
	used   map[string]bool  // addresses used in this check
}

// readAll reads every page of the list at addr, following each page's next
// link (design.md D2, step 5).
func readAll[T any](ctx context.Context, rd *reader, addr, accept string, decode func([]byte) ([]T, error)) ([]T, error) {
	all := []T{}
	for addr != "" {
		if rd.used[addr] {
			return nil, statusError{text: "GitHub's pages lead back to an earlier one"}
		}
		p, err := rd.page(ctx, addr, accept, func(b []byte) (any, error) { return decode(b) })
		if err != nil {
			return nil, err
		}
		all = append(all, p.items.([]T)...)
		addr = p.next
	}
	return all, nil
}

// page asks for one address with the ETag of its kept page. After a 304 it
// returns the kept page, which GitHub has just confirmed; after a 200 it
// replaces it.
func (rd *reader) page(ctx context.Context, addr, accept string, decode func([]byte) (any, error)) (*page, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, http.NoBody)
	if err != nil {
		return nil, statusError{text: "the address of a page is not valid"}
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	kept := rd.pages[addr]
	if kept != nil && kept.etag != "" {
		req.Header.Set("If-None-Match", kept.etag)
	}
	resp, body, err := rd.do(ctx, req)
	if err != nil {
		return nil, err
	}
	switch {
	case resp.StatusCode == http.StatusNotModified && kept != nil:
		rd.used[addr] = true
		return kept, nil
	case resp.StatusCode == http.StatusOK:
		items, err := decode(body)
		if err != nil {
			return nil, statusError{text: "GitHub's answer could not be read"}
		}
		p := &page{etag: resp.Header.Get("ETag"), next: nextLink(resp.Header), items: items}
		rd.pages[addr] = p
		rd.used[addr] = true
		return p, nil
	default:
		return nil, classify(resp, body, rd.clock.Now())
	}
}

// do sends req and reads its body. A request that has no answer begun after
// noAnswerTimeout is cancelled and counts as unreachable; one timer covers
// connecting too, and a body that is slow to arrive is accepted (design.md
// D3). When ctx ends first, do returns ctx's error, unless GitHub has already
// refused for a rate limit.
func (rd *reader) do(ctx context.Context, req *http.Request) (*http.Response, []byte, error) {
	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	timer := rd.clock.AfterFunc(noAnswerTimeout, cancel)
	resp, err := rd.client.Do(req.WithContext(reqCtx))
	inTime := timer.Stop()
	if err != nil {
		if ctx.Err() != nil {
			return nil, nil, ctx.Err()
		}
		return nil, nil, unreachableError{}
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil || !inTime {
		var limit rateLimitError
		if errors.As(classify(resp, body, rd.clock.Now()), &limit) {
			return nil, nil, limit // it holds for the next check too
		}
		if ctx.Err() != nil {
			return nil, nil, ctx.Err()
		}
		return nil, nil, unreachableError{}
	}
	return resp, body, nil
}

// classify turns an answer that is neither 200 nor 304 into an error. A 429
// is a rate limit; so is a 403 with retry-after, with x-ratelimit-remaining
// 0, or whose message names a rate limit. Anything else is an error with
// GitHub's status (design.md D3).
func classify(resp *http.Response, body []byte, now time.Time) error {
	if resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode == http.StatusForbidden && isRateLimit(resp.Header, body) {
		return rateLimitError{until: retryTime(resp.Header, now)}
	}
	return statusError{text: "GitHub answered " + resp.Status}
}

func isRateLimit(h http.Header, body []byte) bool {
	if h.Get("Retry-After") != "" || h.Get("X-Ratelimit-Remaining") == "0" {
		return true
	}
	var msg struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(body, &msg)
	return strings.Contains(strings.ToLower(msg.Message), "rate limit")
}

// retryTime is when requests may start again: after the seconds in
// retry-after, or at x-ratelimit-reset when x-ratelimit-remaining is 0, the
// later when both are given, else after leastRateLimitWait (requirement
// "Checks pause on a rate limit").
func retryTime(h http.Header, now time.Time) time.Time {
	var until time.Time
	if secs, err := strconv.Atoi(h.Get("Retry-After")); err == nil && secs >= 0 {
		until = now.Add(time.Duration(secs) * time.Second)
	}
	if h.Get("X-Ratelimit-Remaining") == "0" {
		if reset, err := strconv.ParseInt(h.Get("X-Ratelimit-Reset"), 10, 64); err == nil {
			if t := time.Unix(reset, 0); t.After(until) {
				until = t
			}
		}
	}
	if until.IsZero() {
		until = now.Add(leastRateLimitWait)
	}
	return until.UTC()
}

// nextLink returns the address that a Link header names rel="next", or "".
func nextLink(h http.Header) string {
	for _, v := range h.Values("Link") {
		for part := range strings.SplitSeq(v, ",") {
			target, params, ok := strings.Cut(part, ";")
			if !ok {
				continue
			}
			target = strings.TrimSpace(target)
			if !strings.HasPrefix(target, "<") || !strings.HasSuffix(target, ">") {
				continue
			}
			for p := range strings.SplitSeq(params, ";") {
				if strings.TrimSpace(p) == `rel="next"` {
					return target[1 : len(target)-1]
				}
			}
		}
	}
	return ""
}
