package kb

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/aphelion-labs/aphelion/internal/hubdb"
	"github.com/aphelion-labs/aphelion/internal/project"
)

// timeLayout is how times are stored and answered: UTC RFC 3339 to the
// second, so that text order is time order (design.md of change 3, D6;
// requirement "Nodes and links have two time axes").
const timeLayout = "2006-01-02T15:04:05Z"

// KB serves the knowledge base from the hub's database. Create it with New;
// it is safe for concurrent use. What a call stores, it stores in one
// transaction on the one connection that writes, which also keeps ids and
// things free of races. That transaction holds up every other write, so
// everything else happens outside it: reading the disk, and looking for what
// is similar, on connections that wait for no write (draft ADR 0028).
type KB struct {
	db      *hubdb.DB
	machine string           // the daemon's machine name, as in the feed
	now     func() time.Time // the hub's clock; tests replace it (D6)
}

// New returns the knowledge base in db. machine is the name that is stored
// with everything as its machine, and now the clock of recorded_at and
// expired_at.
func New(db *hubdb.DB, machine string, now func() time.Time) *KB {
	return &KB{db: db, machine: machine, now: now}
}

// Error is a refused call, which stored nothing, with its HTTP status: 400
// for invalid input, 404 for a node that does not exist or is in another
// project, 409 for a conflict with what is stored (requirement "A refused
// call stores nothing and says why"). A call can also fail with the
// *hubdb.OffError of a database that cannot be used, which is answered with
// 503.
type Error struct {
	Status int
	Msg    string
}

func (e *Error) Error() string { return e.Msg }

func invalid(format string, args ...any) error {
	return &Error{http.StatusBadRequest, fmt.Sprintf(format, args...)}
}

func notFound(format string, args ...any) error {
	return &Error{http.StatusNotFound, fmt.Sprintf(format, args...)}
}

func conflict(format string, args ...any) error {
	return &Error{http.StatusConflict, fmt.Sprintf(format, args...)}
}

// inTx runs f in one transaction on the connection that writes and commits
// it if f succeeds, so that a refused or failed call stores nothing
// (requirement "A write is all or nothing"). A query outside the transaction
// would wait for ever for that one connection.
func (k *KB) inTx(ctx context.Context, f func(*sql.Tx) error) error { return k.run(ctx, k.db.SQL, f) }

// readTx runs f in one transaction on a connection that only reads: f sees
// everything that was written before it began, waits for no write and holds
// none up (requirement "Reading never waits for writing").
func (k *KB) readTx(ctx context.Context, f func(*sql.Tx) error) error {
	return k.run(ctx, k.db.Read, f)
}

// run runs f in a transaction on one of conns, until ctx ends. A reason that
// SQLite reports goes through DB.Check, as in the project calls.
func (k *KB) run(ctx context.Context, conns func() (*sql.DB, error), f func(*sql.Tx) error) error {
	db, err := conns()
	if err != nil {
		return err
	}
	err = func() error {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()
		if err := f(tx); err != nil {
			return err
		}
		return tx.Commit()
	}()
	return k.db.Check(err)
}

// Caller is who makes a call that stores something (requirement "The hub
// fills in what it knows itself"): the agent, its session, and where the
// call comes from, one of agent, hook and import.
type Caller struct {
	Agent   string `json:"agent"`
	Session string `json:"session"`
	Source  string `json:"source"`
}

// check refuses a call without agent or source, or without session unless
// its source is import (requirement "The hub fills in what it knows itself").
func (c Caller) check() error {
	switch {
	case strings.TrimSpace(c.Agent) == "":
		return invalid("agent is missing: say which agent makes the call. Nothing was saved.")
	case !slices.Contains(sources, c.Source):
		return invalid("source %q is not one of %s. Nothing was saved.", c.Source, strings.Join(sources, ", "))
	case strings.TrimSpace(c.Session) == "" && c.Source != sourceImport:
		return invalid("session is missing: give the agent's session, which only source %s may leave out. Nothing was saved.",
			sourceImport)
	}
	return nil
}

// place is where the folder of a call is on the disk.
type place struct {
	folder string // the call's folder with its links followed
	stands string // the repository's main folder (project.Recognise)
	stop   string // where the search for the repository stopped
}

// placeOf recognises the call's folder. It reads only the disk, so that a
// call which stores something can do it before its transaction.
func placeOf(folder string) (place, error) {
	if folder == "" {
		return place{}, invalid("folder is missing: give the absolute path of the folder the call is made for. Nothing was saved.")
	}
	stands, stop, err := project.Recognise(folder)
	if err != nil {
		return place{}, invalid("folder cannot be used: %v. Nothing was saved.", err)
	}
	resolved, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return place{}, invalid("folder cannot be used: %v. Nothing was saved.", err)
	}
	return place{folder: resolved, stands: stands, stop: stop}, nil
}

// scope is where a call works: its place, and the project of the repository
// that its folder stands for (requirement "Every call works inside the
// project of its folder").
type scope struct {
	place
	project string
	repo    int64 // the repository's row; 0 before anything was stored from it
}

// scope finds the project of p. It adds nothing.
func (p place) scope(ctx context.Context, tx *sql.Tx) (scope, error) {
	name, id, err := project.Of(ctx, tx, p.stands)
	return scope{place: p, project: name, repo: id}, err
}

// scopeOf is the scope of a call that only reads.
func scopeOf(ctx context.Context, tx *sql.Tx, folder string) (scope, error) {
	p, err := placeOf(folder)
	if err != nil {
		return scope{}, err
	}
	return p.scope(ctx, tx)
}

// stamp is the provenance and the time of a call that stores something
// (requirement "Everything stored carries provenance"; ADR 0006).
type stamp struct {
	at                     string // recorded_at, and valid_from of links and new things
	repo                   int64  // the call's repository row
	agent, session, source string
	machine                string
	branch, commit         string
}

// store runs f in the one transaction of a call that stores something: with
// the row of the call's repository, added if it has none, which the first
// write from it does (design.md of change 3, D3), and with the stamp of the
// call, whose branch and commit come from the folder's own git directory
// (D10) and are read before the transaction.
func (k *KB) store(ctx context.Context, p place, c Caller, f func(tx *sql.Tx, sc scope, st stamp) error) error {
	branch, commit := project.Head(p.stop)
	return k.inTx(ctx, func(tx *sql.Tx) error {
		sc, err := p.scope(ctx, tx)
		if err != nil {
			return err
		}
		if sc.repo, err = project.AddRepository(ctx, tx, p.stands); err != nil {
			return err
		}
		return f(tx, sc, stamp{
			at: k.timestamp(), repo: sc.repo,
			agent: c.Agent, session: c.Session, source: c.Source,
			machine: k.machine, branch: branch, commit: commit,
		})
	})
}

// timestamp is the hub's clock now, as it is stored.
func (k *KB) timestamp() string { return k.now().UTC().Format(timeLayout) }

// parseTime accepts RFC 3339 with any offset and returns it as it is stored
// (D6).
func parseTime(what, s string) (string, error) {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return "", invalid("%s %q is not a time in RFC 3339, such as 2026-10-02T15:10:00Z. Nothing was saved.", what, s)
	}
	return t.UTC().Format(timeLayout), nil
}
