package hub

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
	"github.com/aphelion-labs/aphelion/internal/kb"
	"github.com/aphelion-labs/aphelion/internal/project"
	"github.com/aphelion-labs/aphelion/internal/tickets"
)

// List is the answer to GET /sessions and each line of GET /sessions/watch:
// every session the daemon lists now, each as the last feed event written
// for it, unchanged (requirements "Clients can fetch every session" and
// "Sessions are served as unchanged feed events").
type List struct {
	Sessions []feed.Event `json:"sessions"`
}

// Hub holds the newest session list and a signal that it changed. It keeps
// no queue: a client that is ready for more gets the newest list and skips
// the ones in between (requirement "A slow client gets the newest list",
// ADR 0017). Create it with New; it is safe for concurrent use.
type Hub struct {
	tickets *tickets.Service
	db      *hubdb.DB // serves the project calls
	kb      *kb.KB    // serves the knowledge calls

	mu      sync.Mutex
	line    []byte        // the newest list as one JSON line; nil before the first Publish
	changed chan struct{} // closed, and replaced, by each Publish
}

// New returns a hub that has no list yet, serves the tickets of tk, the
// project calls from db and the knowledge calls of k; requests for the list
// wait for the first Publish.
func New(tk *tickets.Service, db *hubdb.DB, k *kb.KB) *Hub {
	return &Hub{tickets: tk, db: db, kb: k, changed: make(chan struct{})}
}

// Publish replaces the list with evs, passes it on to the tickets and wakes
// every waiting request. It never waits for a client, and sends nothing to
// GitHub by itself.
func (h *Hub) Publish(evs []feed.Event) error {
	if evs == nil {
		evs = []feed.Event{} // an empty list, not null
	}
	line, err := json.Marshal(List{Sessions: evs})
	if err != nil {
		return err
	}
	line = append(line, '\n')
	ss := make([]tickets.Session, 0, len(evs))
	for _, ev := range evs {
		ss = append(ss, tickets.Session{SessionID: ev.SessionID, Agent: ev.Agent, Machine: ev.Machine, CWD: ev.CWD, Branch: ev.Branch})
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.line = line
	h.tickets.SetSessions(ss)
	close(h.changed)
	h.changed = make(chan struct{})
	return nil
}

// current returns the newest list, nil before the first Publish, and a
// channel that is closed once a newer list is published.
func (h *Hub) current() ([]byte, <-chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.line, h.changed
}

// next waits until changed is closed and returns the list then current; ok
// is false if ctx ended first.
func (h *Hub) next(ctx context.Context, changed <-chan struct{}) (line []byte, newer <-chan struct{}, ok bool) {
	select {
	case <-ctx.Done():
		return nil, nil, false
	case <-changed:
		line, newer = h.current()
		return line, newer, true
	}
}

// maxBody is the largest request body that the hub reads, 10 MB read as
// 10,485,760 bytes: the owner's limit for hook bodies (issue #45, 2026-12-24
// and 2026-12-25), for the same reason, to protect the daemon's memory. Only
// the user's own account can connect (ADR 0017), but an agent in a downloaded
// folder runs as that account too (requirement "Requests are limited in
// size").
const maxBody = 10 << 20

// Handler serves GET /sessions, GET /sessions/watch, GET /tickets, GET
// /tickets/watch, POST /projects/join and POST /projects/leave (design.md of
// change 98, D3), and the knowledge calls under /kb/ (design.md of change 3,
// D7). A body over maxBody fails to be read with an *http.MaxBytesError,
// which the calls answer with 413. It does not know what it listens on.
func (h *Hub) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /sessions", h.fetch)
	mux.HandleFunc("GET /sessions/watch", h.watch)
	mux.HandleFunc("GET /tickets", h.fetchTickets)
	mux.HandleFunc("GET /tickets/watch", h.watchTickets)
	mux.Handle("POST /projects/join", project.HandleJoin(h.db, kb.Moved))
	mux.Handle("POST /projects/leave", project.HandleLeave(h.db, kb.Moved))
	mux.Handle("/kb/", h.kb.Handler())
	return http.MaxBytesHandler(mux, maxBody)
}

// ticketLine is a tickets answer as one JSON line.
func ticketLine(a tickets.Answer) ([]byte, error) {
	line, err := json.Marshal(a)
	return append(line, '\n'), err
}

// fetchTickets answers once the check that the request starts or joins has
// ended, or at once when there is nothing to check (requirement "Clients can
// fetch the tickets"). It ends without an answer when the client leaves.
func (h *Hub) fetchTickets(w http.ResponseWriter, r *http.Request) {
	a, err := h.tickets.Fetch(r.Context())
	if err != nil {
		return
	}
	line, err := ticketLine(a)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(line)
}

// watchTickets sends the tickets as a fetch would, and the whole answer again
// after every change, one per line (requirement "Clients can follow the
// tickets"). While a write to a slow client is blocked, newer answers replace
// each other in the tickets service; the next write sends the newest.
func (h *Hub) watchTickets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-ndjson")
	rc := http.NewResponseController(w)
	if err := rc.Flush(); err != nil {
		return
	}
	for a := range h.tickets.Follow(r.Context()) {
		line, err := ticketLine(a)
		if err != nil {
			return
		}
		if _, err := w.Write(line); err != nil {
			return
		}
		if err := rc.Flush(); err != nil {
			return
		}
	}
}

// fetch answers with the newest list. Before the first Publish it waits, so
// an empty list always means that there are no sessions (requirement
// "Clients can fetch every session").
func (h *Hub) fetch(w http.ResponseWriter, r *http.Request) {
	line, changed := h.current()
	for line == nil {
		var ok bool
		if line, changed, ok = h.next(r.Context(), changed); !ok {
			return
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(line)
}

// watch sends the newest list at once, or after the first Publish, and the
// newest list again after every change, one per line (requirement "Clients
// can follow changes"). While a write to a slow client is blocked, newer
// lists replace each other in the hub; the next write sends the newest.
func (h *Hub) watch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-ndjson")
	rc := http.NewResponseController(w)
	// The headers go out at once, so a client knows it is following even
	// before the first list.
	if err := rc.Flush(); err != nil {
		return
	}
	line, changed := h.current()
	for {
		if line != nil {
			if _, err := w.Write(line); err != nil {
				return
			}
			if err := rc.Flush(); err != nil {
				return
			}
		}
		var ok bool
		if line, changed, ok = h.next(r.Context(), changed); !ok {
			return
		}
	}
}
