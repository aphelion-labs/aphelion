package daemon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"slices"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
	"github.com/aphelion-labs/aphelion/internal/kb"
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/tickets"
)

// HookAddr is the hook listener's address: loopback only and no
// authentication (owner decision of 2026-12-23, ADR 0014, requirement "Hook
// receiver never makes a decision").
const HookAddr = "127.0.0.1:18787"

// hookRoute is the pattern each hook receiver is mounted at, with its agent
// name appended (ADR 0014).
const hookRoute = "POST /hooks/"

// Config is what Run needs. Production callers set Coalesce, Rescan and
// HookAddr to the constants of this package; tests shorten them.
type Config struct {
	Sources   []session.Source
	Out       io.Writer // the feed, one NDJSON event per line
	Machine   string    // the host name written into every event
	Now       func() time.Time
	Logf      func(format string, args ...any) // non-fatal errors
	HookAddr  string
	HubSocket string // the hub's Unix socket, from HubSocket; "" turns the hub off
	HubDB     string // the hub's database file, from hubdb.Path; opened only while the hub is on
	// Tickets replaces what the hub's tickets reach outside the process; its
	// zero value means GitHub, gh's token, git and the system clock.
	Tickets  tickets.Options
	Coalesce time.Duration
	Rescan   time.Duration
}

// Run serves the hook listener, the hub and the hook socket, and writes the
// feed of every source to c.Out until ctx is done; it then returns nil, even
// if a write to c.Out is blocked. It fails at once if the hook address or a
// socket cannot be listened on, for example because another daemon holds the hook
// address, and stops with an error if the feed cannot be written.
func Run(ctx context.Context, c Config) error {
	ln, err := net.Listen("tcp", c.HookAddr)
	if err != nil {
		return fmt.Errorf("hook listener: %w", err)
	}
	c.Logf("hook listener on %s", ln.Addr())
	// The hook address is taken first: only then is a socket file at the
	// hub's path known to be left over (ADR 0017).
	var hb *hub.Hub
	var hubLn, hookLn net.Listener
	if c.HubSocket == "" {
		c.Logf("hub is off: XDG_RUNTIME_DIR is not set")
	} else {
		if hubLn, err = listenHub(c.HubSocket); err != nil {
			_ = ln.Close()
			return fmt.Errorf("hub: %w", err)
		}
		c.Logf("hub on %s", c.HubSocket)
		// Hooks also arrive beside the hub, while it is on (requirement "Hooks
		// also arrive over a private socket", draft ADR 0035).
		hookSock := filepath.Join(filepath.Dir(c.HubSocket), hookSocket)
		if hookLn, err = listenHub(hookSock); err != nil {
			_ = hubLn.Close()
			_ = ln.Close()
			return fmt.Errorf("hook socket: %w", err)
		}
		c.Logf("hook socket on %s", hookSock)
		// The database is opened once the hub's socket is up. One that
		// cannot be used turns off only what needs it, and says so
		// (requirement "A database that cannot be used turns off only what
		// needs it", draft ADR 0028).
		db := hubdb.Open(c.HubDB)
		defer func() {
			if err := db.Close(); err != nil {
				c.Logf("hub database: %v", err)
			}
		}()
		if off := db.Off(); off != nil {
			c.Logf("%v", off)
		}
		// The tickets look for nothing until a client asks (requirement
		// "Tickets are an extra"). The knowledge base stores the machine's
		// name and the daemon's clock with what it records (ADR 0006).
		hb = hub.New(tickets.New(c.Tickets), db, kb.New(db, c.Machine, c.Now))
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	servers := []*http.Server{{Handler: hookMux(ln.Addr().String(), c.Sources)}}
	if hb != nil {
		servers = append(servers, &http.Server{Handler: hb.Handler()}, &http.Server{Handler: hookRoutes(c.Sources)})
	}
	served := make(chan error, len(servers))
	go serve(servers[0], ln, "hook listener", served, cancel)
	if hb != nil {
		go serve(servers[1], hubLn, "hub", served, cancel)
		go serve(servers[2], hookLn, "hook socket", served, cancel)
	}

	differ := feed.Differ{Machine: c.Machine}
	out := feed.NewWriter(c.Out)
	w := watcher{sources: c.Sources, coalesce: c.Coalesce, rescan: c.Rescan, now: c.Now, logf: c.Logf}
	ran := make(chan error, 1)
	go func() {
		ran <- w.run(ctx, func(ss []session.Session, now time.Time) error {
			evs := differ.Next(ss, now)
			// The hub is updated first, so a reader of c.Out that has
			// stalled does not hold it back (design.md, "Risks").
			if listed, changed := differ.Listed(); hb != nil && changed {
				if err := hb.Publish(listed); err != nil {
					return fmt.Errorf("hub: %w", err)
				}
			}
			return out.Write(evs...)
		})
	}()
	select {
	case err = <-ran:
	case <-ctx.Done():
		// run is not waited for: a write to a reader that has stalled never
		// returns. A pipe takes a line of up to PIPE_BUF bytes whole or not at
		// all, so the abandoned write leaves no partial line there; only a
		// longer last line can be cut, a limit the owner accepted (OD 2 (a),
		// issue #45; requirement "A stalled reader does not hold the daemon
		// at exit").
	}
	// The hook address is freed last: closing the hub removes its socket file,
	// which a daemon that already holds the address could have replaced.
	for _, srv := range slices.Backward(servers) {
		_ = srv.Close()
	}
	for range servers {
		if serr := <-served; serr != nil && err == nil {
			err = serr
		}
	}
	return err
}

// serve runs srv on ln, sends the result, named after what, to served, and
// then calls cancel, so the daemon stops when a listener fails.
func serve(srv *http.Server, ln net.Listener, what string, served chan<- error, cancel func()) {
	err := srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	} else if err != nil {
		err = fmt.Errorf("%s: %w", what, err)
	}
	served <- err
	cancel()
}

// hookRoutes mounts the hook handler of each source that receives hooks at
// POST /hooks/<agent> (ADR 0014). The hook socket serves it as it is: no web
// page can reach a Unix socket, so it checks no Host (requirement "Hooks are
// accepted only at the receiver's own address", draft ADR 0035).
func hookRoutes(sources []session.Source) *http.ServeMux {
	mux := http.NewServeMux()
	for _, src := range sources {
		if r, ok := src.(session.HookReceiver); ok {
			mux.Handle(hookRoute+r.Agent(), r.HookHandler())
		}
	}
	return mux
}

// hookMux is hookRoutes for the TCP listener. It refuses a request whose
// Host is not exactly addr, the listener's own address, so that a web page
// whose name is rebound to the loopback address cannot post hooks
// (requirement "Hooks are accepted only at the receiver's own address",
// draft ADR 0027). The answer is 421 Misdirected Request, the client error
// for a request this server is not the one to answer (RFC 9110, section
// 15.5.20).
func hookMux(addr string, sources []session.Source) http.Handler {
	mux := hookRoutes(sources)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr {
			http.Error(w, "expected Host "+addr, http.StatusMisdirectedRequest)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
