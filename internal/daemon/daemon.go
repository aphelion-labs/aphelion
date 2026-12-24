package daemon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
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
	Sources  []session.Source
	Out      io.Writer // the feed, one NDJSON event per line
	Machine  string    // the host name written into every event
	Now      func() time.Time
	Logf     func(format string, args ...any) // non-fatal errors
	HookAddr string
	Coalesce time.Duration
	Rescan   time.Duration
}

// Run serves the hook listener and writes the feed of every source to
// c.Out until ctx is done; it then returns nil, even if a write to c.Out is
// blocked. It fails at once if the hook address cannot be listened on, for
// example because another daemon holds it, and stops with an error if the
// feed cannot be written.
func Run(ctx context.Context, c Config) error {
	ln, err := net.Listen("tcp", c.HookAddr)
	if err != nil {
		return fmt.Errorf("hook listener: %w", err)
	}
	c.Logf("hook listener on %s", ln.Addr())
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	srv := &http.Server{Handler: hookMux(c.Sources)}
	served := make(chan error, 1)
	go func() {
		err := srv.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		served <- err
		cancel()
	}()

	differ := feed.Differ{Machine: c.Machine}
	out := feed.NewWriter(c.Out)
	w := watcher{sources: c.Sources, coalesce: c.Coalesce, rescan: c.Rescan, now: c.Now, logf: c.Logf}
	ran := make(chan error, 1)
	go func() {
		ran <- w.run(ctx, func(ss []session.Session, now time.Time) error {
			return out.Write(differ.Next(ss, now)...)
		})
	}()
	select {
	case err = <-ran:
	case <-ctx.Done():
		// run is not waited for: a write to a reader that has stalled never
		// returns. A pipe takes a line of up to PIPE_BUF bytes whole or not at
		// all, so the abandoned write leaves no partial line there.
	}
	_ = srv.Close()
	if serr := <-served; serr != nil && err == nil {
		err = fmt.Errorf("hook listener: %w", serr)
	}
	return err
}

// hookMux mounts the hook handler of each source that receives hooks at
// POST /hooks/<agent> (ADR 0014).
func hookMux(sources []session.Source) *http.ServeMux {
	mux := http.NewServeMux()
	for _, src := range sources {
		if r, ok := src.(session.HookReceiver); ok {
			mux.Handle(hookRoute+r.Agent(), r.HookHandler())
		}
	}
	return mux
}
