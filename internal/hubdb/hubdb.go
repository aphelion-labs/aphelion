package hubdb

import (
	"database/sql"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// The database file is <data dir>/aphelion/hub.db, and the data dir is
// ~/.local/share when XDG_DATA_HOME is unset, empty or not absolute (owner
// decision, issue #3, 2026-12-25; requirement "The database is in the user's
// data directory"; XDG Base Directory specification).
const (
	dataDirDefault = ".local/share"
	dbDir          = "aphelion"
	dbFile         = "hub.db"
)

// Modes of the database's directory and file, so that no other account
// except root can read them; SQLite gives its WAL and shared-memory files the
// mode of the database file (owner decision, issue #3, 2026-12-25; ADR 0017;
// draft ADR 0028).
const (
	dirPerm  fs.FileMode = 0o700
	filePerm fs.FileMode = 0o600
)

// primaryCode masks an extended SQLite result code down to its primary code,
// the low eight bits (https://www.sqlite.org/rescode.html).
const primaryCode = 0xff

// Path returns the database file for dataHome, the value of XDG_DATA_HOME,
// and home, the user's home directory.
func Path(dataHome, home string) string {
	if !filepath.IsAbs(dataHome) {
		dataHome = filepath.Join(home, dataDirDefault)
	}
	return filepath.Join(dataHome, dbDir, dbFile)
}

// DB is the hub's database, or the reason it cannot be used. Create it with
// Open; it is safe for concurrent use.
type DB struct {
	path string
	db   *sql.DB // the one connection that writes; nil when the file could not be used at the start
	read *sql.DB // the connections that only read; nil when db is

	mu  sync.Mutex
	off *OffError // set once, never cleared until the daemon starts again
}

// Open opens the database file at path with one connection that writes,
// foreign keys and the WAL journal, applies the missing migrations, and lets
// reads have connections of their own. It never fails:
// a file that cannot be used gives a DB that is off, whose Off says why
// (owner decision 11, issue #3, 2026-12-25). The file is checked for damage
// and for a newer schema before anything is written to it.
func Open(path string) *DB { return open(path, migrations) }

func open(path string, migs []string) *DB {
	// A relative path comes from a HOME that is unset or relative. It is
	// refused, so that no mode of the working directory changes.
	if !filepath.IsAbs(path) {
		return &DB{path: path, off: noPlaceOff(path)}
	}
	if err := prepare(path); err != nil {
		return &DB{path: path, off: placeOff(path, err)}
	}
	// As a URI with the path escaped, because the driver cuts a plain path at
	// its first "?".
	uri := "file:" + (&url.URL{Path: path}).EscapedPath()
	db, err := sql.Open("sqlite", uri+"?_pragma=foreign_keys(1)")
	if err != nil {
		return &DB{path: path, off: placeOff(path, err)}
	}
	// One connection does every write, so that no two writes race (draft ADR
	// 0028).
	db.SetMaxOpenConns(1)
	off := check(db, path, len(migs))
	if off == nil {
		off = migrate(db, path, migs)
	}
	if off != nil {
		_ = db.Close()
		return &DB{path: path, off: off}
	}
	// The connections that read are opened when a call needs one, so nobody
	// waits for another one's read, and no number is chosen: in WAL mode
	// readers and the one writer do not wait for each other
	// (https://www.sqlite.org/wal.html#concurrency; draft ADR 0028).
	read, err := sql.Open("sqlite", uri+"?mode=ro")
	if err != nil {
		_ = db.Close()
		return &DB{path: path, off: placeOff(path, err)}
	}
	return &DB{path: path, db: db, read: read}
}

// prepare creates the directory of path with mode 0700 and the file with
// mode 0600, and gives both those modes if they existed. It writes no data:
// SQLite reads an empty file as an empty database. path is absolute.
func prepare(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return err
	}
	// MkdirAll leaves the mode of a directory that exists as it is.
	if err := os.Chmod(dir, dirPerm); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE, filePerm)
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Chmod(path, filePerm)
}

// check reads the whole file with PRAGMA quick_check, and its schema version,
// and writes nothing (https://www.sqlite.org/pragma.html#pragma_quick_check).
// quick_check(1) stops at the first problem: the message names the damage,
// and the user's remedy is the same for one problem or many.
func check(db *sql.DB, path string, known int) *OffError {
	var found string
	if err := db.QueryRow("PRAGMA quick_check(1)").Scan(&found); err != nil {
		return openOff(path, err)
	}
	if found != "ok" {
		// The message is one line.
		return damagedOff(path, strings.Join(strings.Fields(found), " "))
	}
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return openOff(path, err)
	}
	if version > known {
		return newerOff(path, version, known)
	}
	return nil
}

// openOff is the off state for an error met while the file is checked.
func openOff(path string, err error) *OffError {
	if code, ok := sqliteCode(err); ok {
		switch code {
		case sqlite3.SQLITE_NOTADB:
			return notDatabaseOff(path, err)
		case sqlite3.SQLITE_CORRUPT:
			return damagedOff(path, err.Error())
		}
	}
	return placeOff(path, err)
}

// sqliteCode returns the primary SQLite result code of err, if it has one.
func sqliteCode(err error) (int, bool) {
	var e *sqlite.Error
	if !errors.As(err, &e) {
		return 0, false
	}
	return e.Code() & primaryCode, true
}

// Off returns why the database cannot be used, or nil when it can.
func (d *DB) Off() *OffError {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.off
}

// SQL returns the connection that writes, or the *OffError when the database
// cannot be used. A handler that gets the error answers 503 with its Answer.
// A transaction on it holds up every other write until it ends.
func (d *DB) SQL() (*sql.DB, error) {
	if off := d.Off(); off != nil {
		return nil, off
	}
	return d.db, nil
}

// Read returns the connections that only read, or the *OffError as SQL does.
// A transaction on one sees everything that was written before it began, and
// neither waits for a write nor holds one up (requirement "Reading never
// waits for writing").
func (d *DB) Read() (*sql.DB, error) {
	if off := d.Off(); off != nil {
		return nil, off
	}
	return d.read, nil
}

// Check returns err unchanged, unless SQLite reports with it that the file
// is damaged or not a database: then the database is off from now on, until
// the daemon starts again, and Check returns the *OffError (requirement "A
// database that cannot be used turns off only what needs it", scenario
// "Damage found later").
func (d *DB) Check(err error) error {
	code, ok := sqliteCode(err)
	if !ok || (code != sqlite3.SQLITE_CORRUPT && code != sqlite3.SQLITE_NOTADB) {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.off == nil {
		d.off = laterOff(d.path, err)
	}
	return d.off
}

// Close closes the database, if it was opened: the connections that read
// first, so that the last one to close can write, and brings the WAL journal
// back into the file. It does not wait for a read that is going on.
func (d *DB) Close() error {
	if d.db == nil {
		return nil
	}
	return errors.Join(d.read.Close(), d.db.Close())
}
