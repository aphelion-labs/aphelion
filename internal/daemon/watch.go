package daemon

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// Snapshot timing (requirement "Changes are noticed from file events and a
// rescan").
const (
	// Coalesce is how long the daemon waits after the first file event before
	// taking a snapshot; events in that window ride along, so a busy session
	// causes at most one snapshot per window (owner decision 5).
	Coalesce = 500 * time.Millisecond
	// Rescan is the interval of snapshots taken without file events, which
	// notice a process that died without removing its files, a passed
	// retention window and watch paths that did not exist before (owner
	// decision 1).
	Rescan = 2 * time.Second
)

// watcher takes snapshots of its sources: once at start, after each
// coalesced burst of file events under their watch paths, and on every
// rescan tick.
type watcher struct {
	sources  []session.Source
	coalesce time.Duration
	rescan   time.Duration
	now      func() time.Time
	logf     func(format string, args ...any)
}

// run calls emit with each snapshot, all sources together, until ctx is done
// or emit fails. A snapshot that fails is logged and skipped, so one bad
// source cannot make the others' sessions look ended.
func (w *watcher) run(ctx context.Context, emit func([]session.Session, time.Time) error) error {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("file watcher: %w", err)
	}
	defer func() { _ = fsw.Close() }()
	ticker := time.NewTicker(w.rescan)
	defer ticker.Stop()

	snap := func() error {
		now := w.now()
		var all []session.Session
		for _, src := range w.sources {
			ss, err := src.Snapshot(now)
			if err != nil {
				w.logf("snapshot: %v", err)
				return nil
			}
			all = append(all, ss...)
		}
		// Watch paths may grow after a snapshot (session.Source).
		var paths []string
		for _, src := range w.sources {
			paths = append(paths, src.WatchPaths()...)
		}
		syncWatches(fsw, paths)
		return emit(all, now)
	}

	if err := snap(); err != nil {
		return err
	}
	var pending <-chan time.Time // non-nil while a coalesced snapshot is due
	for {
		var err error
		select {
		case <-ctx.Done():
			return nil
		case <-fsw.Events:
			if pending == nil {
				pending = time.After(w.coalesce)
			}
		case werr := <-fsw.Errors:
			w.logf("file watcher: %v", werr)
		case <-pending:
			pending = nil
			err = snap()
		case <-ticker.C:
			if pending == nil {
				err = snap()
			}
		}
		if err != nil {
			return err
		}
	}
}

// syncWatches makes fsw watch exactly paths. A path that does not exist yet
// is skipped and tried again on the next call; a watched directory that is
// deleted drops out of fsw's list, so it is added again once it is back.
func syncWatches(fsw *fsnotify.Watcher, paths []string) {
	have := fsw.WatchList()
	for _, p := range have {
		if !slices.Contains(paths, p) {
			_ = fsw.Remove(p)
		}
	}
	for _, p := range paths {
		if !slices.Contains(have, p) {
			_ = fsw.Add(p)
		}
	}
}
