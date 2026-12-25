package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/fsnotify/fsnotify"

	"github.com/aphelion-labs/aphelion/internal/hub"
)

// watchURL is the hub's watch call (ADR 0017). The client dials the socket
// whatever the host, so the host name is ignored.
const watchURL = "http://hub/sessions/watch"

// What the hub's connection tells the model.
type (
	stateMsg state    // the connection is in this state, with no list
	listMsg  hub.List // a list from the hub, which replaces the one before
	errMsg   struct{ err error }
)

// follow tells the model on msgs what the hub at sock serves, and closes msgs
// when ctx ends. sock is "" when XDG_RUNTIME_DIR is not set.
//
// It watches the socket's parent folder and, once it exists, the socket's
// folder, and tries to connect once after adding each watch and again on
// every event for the socket, never on a timer (draft ADR 0019).
func follow(ctx context.Context, sock string, msgs chan<- tea.Msg) {
	defer close(msgs)
	send := func(msg tea.Msg) bool {
		select {
		case msgs <- msg:
			return true
		case <-ctx.Done():
			return false
		}
	}
	if sock == "" {
		send(stateMsg(hubOff))
		return
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		send(errMsg{err})
		return
	}
	defer func() { _ = w.Close() }()
	dir := filepath.Dir(sock)
	if err := w.Add(filepath.Dir(dir)); err != nil {
		send(errMsg{fmt.Errorf("watch XDG_RUNTIME_DIR %s: %w", filepath.Dir(dir), err)})
		return
	}
	_ = w.Add(dir) // fails while the folder does not exist; its creation is watched

	client := &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", sock)
		},
	}}
	defer client.CloseIdleConnections()
	shown := starting
	// try connects once and follows the hub until the connection ends. A
	// refused connection means that no daemon runs; the screen says so
	// unless it already says that the daemon stopped.
	try := func() bool {
		next := noDaemon
		if stream(ctx, client, send) {
			next = stopped
		}
		if next == noDaemon && shown != starting {
			return ctx.Err() == nil
		}
		shown = next
		return send(stateMsg(next))
	}
	for ok := try(); ok; {
		select {
		case <-ctx.Done():
			return
		case ev := <-w.Events:
			switch {
			case ev.Name == dir && ev.Has(fsnotify.Create):
				_ = w.Add(dir)
				ok = try()
			case ev.Name == sock:
				ok = try()
			}
		case err := <-w.Errors:
			_ = err // events may have been lost, so look once more
			ok = try()
		}
	}
}

// stream follows GET /sessions/watch and sends each list until the
// connection ends. It reports whether it connected.
func stream(ctx context.Context, client *http.Client, send func(tea.Msg) bool) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, watchURL, nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	// A decoder, not a line scanner, so a list has no length limit.
	dec := json.NewDecoder(resp.Body)
	for {
		var l hub.List
		if err := dec.Decode(&l); err != nil || !send(listMsg(l)) {
			return true
		}
	}
}
