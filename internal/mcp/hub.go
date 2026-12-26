package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
)

// The errors of design.md, D8, that are not the hub's own words. notRunning
// takes what the tool could not reach.
const (
	noRuntimeDir = "aphelion cannot find its daemon here, because XDG_RUNTIME_DIR is not set. " +
		"Ask your user to start the agent from a normal login session. Nothing was read or saved."
	notRunning = "aphelion's daemon is not running, so %s cannot be reached. " +
		`Ask your user to start it with "aphelion daemon". Nothing was read or saved.`
	badFolder = "aphelion cannot work in this session's folder. Ask your user to start the agent in another one."
	noSession = "aphelion does not see this session, so it cannot say who wrote the note. " +
		"Try once more; if that does not help, tell your user. Nothing was saved."
)

// What a tool reaches, as notRunning names it.
const (
	theSessions  = "the sessions"
	theKnowledge = "the knowledge base"
)

// The errors that say tells the agent in the words above.
var (
	errNoRuntimeDir = errors.New("XDG_RUNTIME_DIR is not set")
	errNotRunning   = errors.New("no daemon listens on the hub's socket")
	errNoSession    = errors.New("no session listed is the caller")
)

// told is an error of the tool itself, in whole sentences that the agent
// reads as they are (design.md, D8).
type told string

func (t told) Error() string { return string(t) }

// refusal is an answer of the hub other than 200, with its message.
type refusal struct {
	status int
	msg    string
}

func (r *refusal) Error() string { return r.msg }

// hub calls the hub on its socket, anew for every call, so that a daemon
// that starts after the server is found (requirement "aphelion serves the
// agent tools over stdio", scenario "Daemon starts later").
type hub struct {
	sock string // "" when XDG_RUNTIME_DIR is not set
}

// get sends GET path with the parameters q and returns the hub's answer.
func (h hub) get(ctx context.Context, path string, q url.Values) ([]byte, error) {
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	return h.do(ctx, http.MethodGet, path, nil)
}

// fetch sends GET path with q and reads the hub's answer.
func (s *server) fetch(ctx context.Context, path string, q url.Values) (*value, error) {
	b, err := s.hub.get(ctx, path, q)
	if err != nil {
		return nil, err
	}
	return parse(b)
}

// post sends req as JSON to path and returns the hub's answer.
func (h hub) post(ctx context.Context, path string, req any) ([]byte, error) {
	b, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	return h.do(ctx, http.MethodPost, path, bytes.NewReader(b))
}

func (h hub) do(ctx context.Context, method, path string, body io.Reader) ([]byte, error) {
	if h.sock == "" {
		return nil, errNoRuntimeDir
	}
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", h.sock)
	}}
	defer tr.CloseIdleConnections()
	// The host name is ignored; the client dials the socket.
	req, err := http.NewRequestWithContext(ctx, method, "http://hub"+path, body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := (&http.Client{Transport: tr}).Do(req)
	// No socket, or one that nobody listens on any more (design.md, "Daemon
	// not running").
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED) {
		return nil, fmt.Errorf("%w: %w", errNotRunning, err)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(b, &e) != nil || e.Error == "" {
			e.Error = "the hub answered " + resp.Status + "."
		}
		return nil, &refusal{resp.StatusCode, e.Error}
	}
	return bytes.TrimSuffix(b, []byte("\n")), nil
}

// say is what a tool that reaches what tells the agent about err (design.md,
// D8; requirements "A tool says what to do when the daemon does not run" and
// "A tool passes on why the hub refused").
func say(err error, what string) string {
	var r *refusal
	switch {
	case errors.Is(err, errNoRuntimeDir):
		return noRuntimeDir
	case errors.Is(err, errNoSession):
		return noSession
	case errors.Is(err, errNotRunning):
		return fmt.Sprintf(notRunning, what)
	// The hub names the field first in a refusal about it: "folder is
	// missing: ..." or "folder cannot be used: ...".
	case errors.As(err, &r) && r.status == http.StatusBadRequest && strings.HasPrefix(r.msg, "folder "):
		return r.msg + " " + badFolder
	default:
		return err.Error()
	}
}
