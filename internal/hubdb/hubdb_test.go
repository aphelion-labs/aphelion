package hubdb

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

// dbPath is a database file in a fresh temporary data directory.
func dbPath(t *testing.T) string {
	t.Helper()
	return Path(t.TempDir(), "")
}

// The database is the file at the path, also when the path holds characters
// that mean something in SQLite's file names and URIs (requirement "Only the
// user's own account can read the database").
func TestPathWithSpecialCharacters(t *testing.T) {
	for _, name := range []string{"a?b", "a?mode=memory", "a#b", "a%41b", "a b", "file:a", "caf\xe9"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := Path(filepath.Join(dir, name), "")
			d := openOK(t, path, migrations)
			exec(t, d.db, "INSERT INTO repositories (folder, project, name) VALUES ('/a', 'shop', 'a')")
			if err := d.Close(); err != nil {
				t.Fatal(err)
			}
			if data := readFile(t, path); !bytes.HasPrefix(data, []byte("SQLite format 3")) {
				t.Errorf("%q holds %d bytes and is no database", path, len(data))
			}
			if got := mode(t, path); got != filePerm {
				t.Errorf("mode of %q is %o, want %o", path, got, filePerm)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 {
				t.Errorf("%q holds %v, want only %q", dir, entries, name)
			}
		})
	}
}

// openOK opens path with migs and fails the test if the database is off.
func openOK(t *testing.T, path string, migs []string) *DB {
	t.Helper()
	d := open(path, migs)
	if off := d.Off(); off != nil {
		t.Fatalf("database is off: %v", off)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

// raw opens path as any SQLite client would, with none of the hub's settings.
func raw(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func exec(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	if _, err := db.Exec(query); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func intOf(t *testing.T, db *sql.DB, query string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func mode(t *testing.T, path string) fs.FileMode {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode().Perm()
}

// The file is under XDG_DATA_HOME when it is absolute, and under
// ~/.local/share when it is unset, empty or relative (requirement "The
// database is in the user's data directory").
func TestPath(t *testing.T) {
	for _, tc := range []struct{ dataHome, want string }{
		{"/data/ana", "/data/ana/aphelion/hub.db"},
		{"", "/home/ana/.local/share/aphelion/hub.db"},
		{"data", "/home/ana/.local/share/aphelion/hub.db"},
	} {
		if got := Path(tc.dataHome, "/home/ana"); got != tc.want {
			t.Errorf("Path(%q, /home/ana) = %q, want %q", tc.dataHome, got, tc.want)
		}
	}
}

// Missing parent directories are created, and the database starts empty at
// the newest schema (scenario "First start").
func TestOpenCreatesParents(t *testing.T) {
	path := Path(filepath.Join(t.TempDir(), "a", "b"), "")
	d := openOK(t, path, migrations)
	db, err := d.SQL()
	if err != nil {
		t.Fatal(err)
	}
	if got := intOf(t, db, "SELECT count(*) FROM repositories"); got != 0 {
		t.Errorf("%d repositories in a new database, want 0", got)
	}
	if got := intOf(t, db, "PRAGMA user_version"); got != len(migrations) {
		t.Errorf("user_version %d, want %d", got, len(migrations))
	}
}

// One connection writes, with foreign keys and the WAL journal on (draft ADR
// 0028).
func TestOpenSettings(t *testing.T) {
	d := openOK(t, dbPath(t), migrations)
	db, _ := d.SQL()
	if got := db.Stats().MaxOpenConnections; got != 1 {
		t.Errorf("at most %d connections, want 1", got)
	}
	if got := intOf(t, db, "PRAGMA foreign_keys"); got != 1 {
		t.Errorf("foreign_keys %d, want 1", got)
	}
	var journal string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&journal); err != nil {
		t.Fatal(err)
	}
	if journal != "wal" {
		t.Errorf("journal_mode %q, want wal", journal)
	}
}

// After a write, the directory has mode 0700 and the file and its WAL and
// shared-memory files 0600 (scenario "Private files", AC1).
func TestModes(t *testing.T) {
	path := dbPath(t)
	d := openOK(t, path, migrations)
	db, _ := d.SQL()
	exec(t, db, "INSERT INTO repositories (folder, project, name) VALUES ('/code/shop-web', 'shop', 'shop-web')")
	if got := mode(t, filepath.Dir(path)); got != 0o700 {
		t.Errorf("directory mode %o, want 700", got)
	}
	for _, p := range []string{path, path + "-wal", path + "-shm"} {
		if got := mode(t, p); got != 0o600 {
			t.Errorf("%s mode %o, want 600", filepath.Base(p), got)
		}
	}
}

// A directory that existed with mode 0755 has mode 0700 once the database is
// open (scenario "Directory open to others", AC1).
func TestModesOfExistingDirectory(t *testing.T) {
	path := dbPath(t)
	if err := os.Mkdir(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Dir(path), 0o755); err != nil { // past the umask
		t.Fatal(err)
	}
	openOK(t, path, migrations)
	if got := mode(t, filepath.Dir(path)); got != 0o700 {
		t.Errorf("directory mode %o, want 700", got)
	}
}

const addShop = "INSERT INTO repositories (folder, project, name) VALUES ('/code/shop-web', 'shop', 'shop-web')"

// Reads do not wait for a write that is going on, and see all that was
// written before they began, and nothing after (requirement "Reading never
// waits for writing"). A test that waits does not end.
func TestReadBesideAWrite(t *testing.T) {
	d := openOK(t, dbPath(t), migrations)
	db, err := d.SQL()
	if err != nil {
		t.Fatal(err)
	}
	read, err := d.Read()
	if err != nil {
		t.Fatal(err)
	}
	const count = "SELECT count(*) FROM repositories"
	write, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := write.Exec(addShop); err != nil {
		t.Fatal(err)
	}
	// As many readers at a time as there are.
	var began []*sql.Tx
	for range 20 {
		tx, err := read.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback() }()
		began = append(began, tx)
	}
	held := func(tx *sql.Tx) (n int) {
		t.Helper()
		if err := tx.QueryRow(count).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, tx := range began {
		if n := held(tx); n != 0 {
			t.Errorf("%d rows of a write that is going on", n)
		}
	}
	if err := write.Commit(); err != nil {
		t.Fatal(err)
	}
	if got := intOf(t, read, count); got != 1 {
		t.Errorf("a read after the write sees %d rows, want 1", got)
	}
	for _, tx := range began {
		if n := held(tx); n != 0 {
			t.Errorf("a read that began before the write ended sees %d rows, want none in all of it", n)
		}
	}
}

// Every write is seen by the read after it, on whichever connection.
func TestReadSeesTheWriteBefore(t *testing.T) {
	d := openOK(t, dbPath(t), migrations)
	db, _ := d.SQL()
	read, _ := d.Read()
	for i := range 50 {
		exec(t, db, fmt.Sprintf("INSERT INTO repositories (folder, project, name) VALUES ('/%d', 'shop', '%d')", i, i))
		if got := intOf(t, read, "SELECT count(*) FROM repositories"); got != i+1 {
			t.Fatalf("a read after write %d sees %d rows", i+1, got)
		}
	}
}

// The connections of Read cannot write, but have the temporary tables that a
// search folds its words with.
func TestReadCannotWrite(t *testing.T) {
	d := openOK(t, dbPath(t), migrations)
	read, _ := d.Read()
	for _, q := range []string{addShop, "DELETE FROM repositories", "CREATE TABLE x (y)", "PRAGMA user_version = 9"} {
		if _, err := read.Exec(q); err == nil || !strings.Contains(err.Error(), "readonly") {
			t.Errorf("%s: %v, want an error that the database is read-only", q, err)
		}
	}
	tx, err := read.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, q := range []string{"CREATE VIRTUAL TABLE temp.fold USING fts5 (text)", "INSERT INTO temp.fold (text) VALUES ('a word')"} {
		if _, err := tx.Exec(q); err != nil {
			t.Errorf("%s: %v", q, err)
		}
	}
}

// Closing does not wait for a read that is going on, loses nothing, and
// leaves one file once all reads have ended.
func TestCloseDuringARead(t *testing.T) {
	for _, reading := range []bool{false, true} {
		path := dbPath(t)
		d := openOK(t, path, migrations)
		db, _ := d.SQL()
		read, _ := d.Read()
		exec(t, db, addShop)
		tx, err := read.Begin()
		if err != nil {
			t.Fatal(err)
		}
		var n int
		if err := tx.QueryRow("SELECT count(*) FROM repositories").Scan(&n); err != nil || n != 1 {
			t.Fatalf("%d rows, %v", n, err)
		}
		if !reading {
			_ = tx.Rollback()
		}
		if err := d.Close(); err != nil {
			t.Errorf("close with a read going on %v: %v", reading, err)
		}
		_ = tx.Rollback()
		if _, err := read.Begin(); err == nil {
			t.Error("a read began after the database was closed")
		}
		if _, err := os.Lstat(path + "-wal"); !reading && !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the WAL file is still there: %v", err)
		}
		again, _ := openOK(t, path, migrations).Read()
		if got := intOf(t, again, "SELECT count(*) FROM repositories"); got != 1 {
			t.Errorf("%d rows after opening again, want 1", got)
		}
	}
}

// Damage that a read meets turns off the reads and the writes.
func TestDamageFoundByARead(t *testing.T) {
	path := dbPath(t)
	d := openOK(t, path, migrations)
	db, _ := d.SQL()
	exec(t, db, "WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 500) "+
		"INSERT INTO repositories (folder, project, name) SELECT printf('/%0200d', i), 'shop', i FROM n")
	exec(t, db, "PRAGMA wal_checkpoint(TRUNCATE)")
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	// All but the first page, which holds the schema.
	const pageSize = 4096
	if _, err := f.WriteAt(bytes.Repeat([]byte{0xa5}, int(info.Size())-pageSize), pageSize); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	read, err := d.Read()
	if err != nil {
		t.Fatal(err)
	}
	var n int
	err = d.Check(read.QueryRow("SELECT count(*) FROM repositories WHERE name != ''").Scan(&n))
	var off *OffError
	if !errors.As(err, &off) {
		t.Fatalf("a read of the damaged file: %d rows, %v, want the off error", n, err)
	}
	wantOff(t, d, path, "turned out to be damaged while the daemon ran", todoCopy)
}

// extra are migrations that tests add after the real ones, as a later
// feature would: one changes the table of migration 1, one adds a table.
var extra = []string{
	"ALTER TABLE repositories ADD COLUMN note TEXT NOT NULL DEFAULT '';",
	"CREATE TABLE labels (repository INTEGER NOT NULL REFERENCES repositories (id), label TEXT NOT NULL);",
}

// From an empty database and from each earlier version, every missing
// migration is applied once and in order, and every row is kept (scenario
// "Older database").
func TestMigrateFromEachVersion(t *testing.T) {
	migs := append(append([]string{}, migrations...), extra...)
	for from := range len(migs) {
		path := dbPath(t)
		d := openOK(t, path, migs[:from])
		db, _ := d.SQL()
		rows := 0
		if from >= 1 {
			exec(t, db, "INSERT INTO repositories (folder, project, name) VALUES ('/code/shop-web', 'shop', 'shop-web'), ('/code/shop-api', 'shop', 'shop-api')")
			rows = 2
		}
		if err := d.Close(); err != nil {
			t.Fatal(err)
		}

		d = openOK(t, path, migs)
		db, _ = d.SQL()
		if got := intOf(t, db, "PRAGMA user_version"); got != len(migs) {
			t.Errorf("from %d: user_version %d, want %d", from, got, len(migs))
		}
		if got := intOf(t, db, "SELECT count(*) FROM repositories WHERE note = ''"); got != rows {
			t.Errorf("from %d: %d repositories, want %d", from, got, rows)
		}
		if got := intOf(t, db, "SELECT count(*) FROM labels"); got != 0 {
			t.Errorf("from %d: %d labels, want 0", from, got)
		}
	}
}

// The second migration adds the tables of the knowledge base, from an empty
// database and from one at version 1, whose rows in repositories are all
// kept with their ids (design.md of change 3, D8).
func TestKnowledgeMigration(t *testing.T) {
	for from := range 2 {
		t.Run("from "+strconv.Itoa(from), func(t *testing.T) {
			path := dbPath(t)
			d := openOK(t, path, migrations[:from])
			db, _ := d.SQL()
			if from == 1 {
				exec(t, db, "INSERT INTO repositories (id, folder, project, name) VALUES (3, '/code/shop-web', 'shop', 'shop-web'), (7, '/code/shop-api', 'shop', 'shop-api')")
			}
			if err := d.Close(); err != nil {
				t.Fatal(err)
			}

			d = openOK(t, path, migrations[:2])
			db, _ = d.SQL()
			if got := intOf(t, db, "PRAGMA user_version"); got != 2 {
				t.Errorf("user_version %d, want 2", got)
			}
			if from == 0 {
				exec(t, db, "INSERT INTO repositories (id, folder, project, name) VALUES (3, '/code/shop-web', 'shop', 'shop-web'), (7, '/code/shop-api', 'shop', 'shop-api')")
			}
			if got := intOf(t, db, "SELECT count(*) FROM repositories WHERE (id, folder) IN (VALUES (3, '/code/shop-web'), (7, '/code/shop-api'))"); got != 2 {
				t.Errorf("%d of the 2 repositories kept with their ids", got)
			}
			for _, table := range []string{"nodes", "links", "tags", "retractions", "words", "nodes_fts"} {
				if got := intOf(t, db, "SELECT count(*) FROM \""+table+"\""); got != 0 {
					t.Errorf("%d rows in %s, want 0", got, table)
				}
			}

			const node = `INSERT INTO nodes (id, repository_id, label, title, is_file, body, status, valid_from, recorded_at,
				agent, session, machine, branch, commit_sha, source) VALUES (%d, 7, '%s', '%s', %d, '', 'active',
				'2026-12-26T10:00:00Z', '2026-12-26T10:00:00Z', 'claude-code', 's1', 'ana-laptop', 'main', '', 'agent')`
			exec(t, db, fmt.Sprintf(node, 1, "note", "Connections to the café are pooled", 0))
			exec(t, db, fmt.Sprintf(node, 2, "thing", "src/db.go", 1))
			exec(t, db, fmt.Sprintf(node, 3, "thing", "src/db.go", 0)) // a name, not the file
			if _, err := db.Exec(fmt.Sprintf(node, 4, "thing", "src/db.go", 1)); err == nil {
				t.Error("a second thing with the same repository, is_file and name was stored")
			}
			const link = `INSERT INTO links (src, label, dst, valid_from, recorded_at, repository_id,
				agent, session, machine, branch, commit_sha, source) VALUES (1, 'about', %d, '2026-12-26T10:00:00Z',
				'2026-12-26T10:00:00Z', 3, 'claude-code', 's1', 'ana-laptop', '', '', 'agent')`
			exec(t, db, fmt.Sprintf(link, 2))
			for _, dst := range []int{2, 99} { // the same link again, and a node that does not exist
				if _, err := db.Exec(fmt.Sprintf(link, dst)); err == nil {
					t.Errorf("link to %d was stored", dst)
				}
			}

			// English endings and accents are folded (D5).
			exec(t, db, "INSERT INTO nodes_fts (rowid, title, body, tags, hidden) VALUES (1, 'Connections to the café are pooled', '', '', 'src/db.go')")
			if got := intOf(t, db, "SELECT rowid FROM nodes_fts WHERE nodes_fts MATCH 'connect AND cafe'"); got != 1 {
				t.Errorf("search found node %d, want 1", got)
			}
		})
	}
}

// The third migration opens again a decision whose replacement was retracted
// before it started, as version 2 left it, and lets the replaces link expire
// with the retract. It changes no other node: not a decision whose replacement
// is still planned or was retracted on its start. Every replaces link holds
// from the end of the decision that it closed, and links with other labels
// stay as they are (scenario "Retracted before its start by an earlier
// version" of the knowledge base).
func TestRetractedPlansMigration(t *testing.T) {
	path := dbPath(t)
	d := openOK(t, path, migrations[:2])
	db, _ := d.SQL()
	exec(t, db, "INSERT INTO repositories (id, folder, project, name) VALUES (1, '/code/shop-web', 'shop', 'shop-web')")
	const (
		call  = "2026-12-26T10:00:00Z"
		start = "2027-01-25T00:00:00Z"
	)
	for i, retractedAt := range []string{"2027-01-24T23:59:59Z", "", start} {
		old, nw := 2*i+1, 2*i+2
		const node = `INSERT INTO nodes (id, repository_id, label, title, is_file, body, status, valid_from, valid_to, recorded_at,
			expired_at, agent, session, machine, branch, commit_sha, source) VALUES (%d, 1, 'decision', 'rule', 0, '', '%s',
			'%s', nullif('%s', ''), '2026-12-01T00:00:00Z', nullif('%s', ''), 'claude', 's1', 'ana-laptop', '', '', 'agent')`
		status := "active"
		if retractedAt != "" {
			status = "retracted"
		}
		exec(t, db, fmt.Sprintf(node, old, "superseded", "2026-12-01T00:00:00Z", start, call))
		exec(t, db, fmt.Sprintf(node, nw, status, start, "", retractedAt))
		for _, label := range []string{"replaces", "related to"} {
			exec(t, db, fmt.Sprintf(`INSERT INTO links (src, label, dst, valid_from, recorded_at, repository_id, agent, session, machine,
				branch, commit_sha, source) VALUES (%d, '%s', %d, '%s', '%s', 1, 'claude', 's1', 'ana-laptop', '', '', 'agent')`, nw, label, old, call, call))
		}
	}
	const unchanged = "SELECT count(*) FROM nodes WHERE id IN (3, 5) AND status = 'superseded' AND valid_to = '" + start + "' AND expired_at = '" + call + "'" +
		" OR id IN (2, 6) AND status = 'retracted' AND expired_at IS NOT NULL OR id = 4 AND status = 'active'"
	if got := intOf(t, db, unchanged); got != 5 {
		t.Fatalf("%d of the 5 other rows are as they should be before the migration", got)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}

	d = openOK(t, path, migrations[:3])
	db, _ = d.SQL()
	if got := intOf(t, db, "SELECT count(*) FROM nodes WHERE id = 1 AND status = 'active' AND valid_to IS NULL AND expired_at IS NULL"); got != 1 {
		t.Error("the decision whose replacement was retracted before it started is not active again")
	}
	if got := intOf(t, db, unchanged); got != 5 {
		t.Errorf("%d of the 5 other rows are unchanged", got)
	}
	const links = "SELECT count(*) FROM links WHERE recorded_at = '" + call + "' AND "
	for what, want := range map[string]int{
		"label = 'replaces' AND valid_from = '" + start + "' AND src = 2 AND expired_at = '2027-01-24T23:59:59Z'": 1,
		"label = 'replaces' AND valid_from = '" + start + "' AND src IN (4, 6) AND expired_at IS NULL":            2,
		"label = 'related to' AND valid_from = '" + call + "' AND expired_at IS NULL":                             3,
	} {
		if got := intOf(t, db, links+what); got != want {
			t.Errorf("%d links where %s, want %d", got, what, want)
		}
	}
}

// wantOff checks that d is off with a message that says that knowledge and
// projects are off, names the file, the reason and what to do, and an answer
// that also says that nothing was read or saved (requirements "A strong
// message says what is off" and "Knowledge is off while the database cannot
// be used").
func wantOff(t *testing.T, d *DB, path, reason, todo string) {
	t.Helper()
	off := d.Off()
	if off == nil {
		t.Fatal("database is on, want off")
	}
	msg := off.Error()
	t.Log(msg)
	if !strings.HasPrefix(msg, "KNOWLEDGE AND PROJECTS ARE OFF. The database "+path+" "+reason) {
		t.Errorf("message %q does not start with what is off, the file and the reason", msg)
	}
	for _, want := range []string{
		"Notes can neither be saved nor searched, and repositories can neither join nor leave a project.",
		todo, "then restart the daemon",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("message %q does not say %q", msg, want)
		}
	}
	if want := msg + " Nothing was read or saved. Tell your user."; off.Answer() != want {
		t.Errorf("answer %q, want %q", off.Answer(), want)
	}
	if _, err := d.SQL(); !errors.Is(err, off) {
		t.Errorf("SQL() error %v, want the off error", err)
	}
	if _, err := d.Read(); !errors.Is(err, off) {
		t.Errorf("Read() error %v, want the off error", err)
	}
}

// A migration that fails part way is undone: the file stays at the version
// it had before it, with every row (scenario "A migration fails").
func TestMigrationFails(t *testing.T) {
	path := dbPath(t)
	d := openOK(t, path, migrations)
	db, _ := d.SQL()
	exec(t, db, "INSERT INTO repositories (folder, project, name) VALUES ('/code/shop-web', 'shop', 'shop-web')")
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}

	failing := "CREATE TABLE half (x INTEGER); INSERT INTO missing VALUES (1);"
	d = open(path, append(append([]string{}, migrations...), failing))
	last := len(migrations)
	wantOff(t, d, path, fmt.Sprintf("could not be updated from schema %d to %d", last, last+1), todoReport)
	if strings.Contains(d.Off().Error(), unchanged) {
		t.Errorf("message %q claims an unchanged file", d.Off())
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	db = raw(t, path)
	if got := intOf(t, db, "PRAGMA user_version"); got != last {
		t.Errorf("user_version %d after the failed migration, want %d", got, last)
	}
	if got := intOf(t, db, "SELECT count(*) FROM sqlite_schema WHERE name = 'half'"); got != 0 {
		t.Error("the failed migration left its table behind")
	}
	if got := intOf(t, db, "SELECT count(*) FROM repositories"); got != 1 {
		t.Errorf("%d repositories, want 1", got)
	}
}

// A text file under the database's name turns it off and stays byte for
// byte as it was (scenario "Damaged database", AC2).
func TestNotADatabase(t *testing.T) {
	path := dbPath(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	text := bytes.Repeat([]byte("these are the notes of a shop, not a database\n"), 100)
	if err := os.WriteFile(path, text, 0o600); err != nil {
		t.Fatal(err)
	}
	d := open(path, migrations)
	wantOff(t, d, path, "is not an SQLite database", todoCopy)
	wantUnchanged(t, d, path, text)
}

// wantUnchanged closes d and checks that the file holds data and that no
// file of SQLite is left beside it.
func wantUnchanged(t *testing.T, d *DB, path string, data []byte) {
	t.Helper()
	if !strings.HasSuffix(d.Off().Error(), unchanged) {
		t.Errorf("message %q does not say that the data was not changed", d.Off())
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, path), data) {
		t.Error("the file changed")
	}
	for _, side := range []string{"-wal", "-shm", "-journal"} {
		if _, err := os.Lstat(path + side); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s is there: %v", filepath.Base(path+side), err)
		}
	}
}

// filled makes a database file at path in the default rollback journal,
// with a table of rows that spans many pages.
func filled(t *testing.T, path string, version int) []byte {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	exec(t, db, "CREATE TABLE notes (id INTEGER PRIMARY KEY, body TEXT NOT NULL)")
	exec(t, db, "WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 200) INSERT INTO notes (body) SELECT printf('%0500d', i) FROM n")
	exec(t, db, "PRAGMA user_version = "+strconv.Itoa(version))
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	return readFile(t, path)
}

// A file with overwritten pages turns the database off and stays byte for
// byte as it was (scenario "Damaged database", AC2). SQLite either fails
// quick_check as malformed or lists what it found.
func TestOverwrittenPages(t *testing.T) {
	// Page size is 4096 bytes by default
	// (https://www.sqlite.org/pragma.html#pragma_page_size); pages 3 on hold
	// rows of notes.
	const pageSize = 4096
	for name, span := range map[string][2]int{
		"whole pages":   {2 * pageSize, 6 * pageSize},
		"cell pointers": {3*pageSize + 8, 3*pageSize + 16},
	} {
		t.Run(name, func(t *testing.T) {
			path := dbPath(t)
			data := filled(t, path, 1)
			for i := span[0]; i < span[1]; i++ {
				data[i] = 0xa5
			}
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
			d := open(path, migrations)
			wantOff(t, d, path, "is damaged (", todoCopy)
			wantUnchanged(t, d, path, data)
		})
	}
}

// A file of a newer schema turns the database off and keeps its version and
// every row (scenario "Newer database", AC2).
func TestNewerDatabase(t *testing.T) {
	path := dbPath(t)
	newer := len(migrations) + 1
	data := filled(t, path, newer)
	d := open(path, migrations)
	wantOff(t, d, path, fmt.Sprintf("was written by a newer aphelion (schema %d, this one knows up to %d)", newer, len(migrations)), todoUpdate)
	wantUnchanged(t, d, path, data)
	db := raw(t, path)
	if got := intOf(t, db, "PRAGMA user_version"); got != newer {
		t.Errorf("user_version %d, want %d", got, newer)
	}
	if got := intOf(t, db, "SELECT count(*) FROM notes"); got != 200 {
		t.Errorf("%d notes, want 200", got)
	}
}

// A place that cannot be created turns the database off (scenario
// "Directory that cannot be written").
func TestPlaceNotWritable(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root may write anywhere")
	}
	parent := t.TempDir()
	if err := os.Chmod(parent, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) })
	path := Path(parent, "")
	d := open(path, migrations)
	wantOff(t, d, path, "cannot be opened or created", "Make sure that your account can create and write "+filepath.Dir(path))
	if err := d.Close(); err != nil {
		t.Error(err)
	}
}

// A relative path, as from a relative or missing HOME, turns the database
// off with a message that says to set HOME or XDG_DATA_HOME, and leaves the
// working directory alone (design.md of change 3, D7).
func TestRelativePath(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, home := range []string{"home", ""} {
		path := Path("", home)
		d := open(path, migrations)
		wantOff(t, d, path, "has no place, because neither HOME nor XDG_DATA_HOME is set to an absolute path",
			"Set HOME or XDG_DATA_HOME to an absolute path, then restart the daemon.")
		if entries, err := os.ReadDir("."); err != nil || len(entries) != 0 {
			t.Errorf("working directory holds %v (%v), want nothing", entries, err)
		}
	}
}

// Damage that a call meets after the start turns the database off for good;
// other errors pass through (scenario "Damage found later").
func TestDamageFoundLater(t *testing.T) {
	path := dbPath(t)
	d := openOK(t, path, migrations)
	if err := d.Check(sql.ErrNoRows); !errors.Is(err, sql.ErrNoRows) || d.Off() != nil {
		t.Fatalf("Check(ErrNoRows) = %v with off %v, want ErrNoRows and on", err, d.Off())
	}

	// A real error of the driver: a text file is not a database.
	text := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(text, []byte(strings.Repeat("not a database\n", 100)), 0o600); err != nil {
		t.Fatal(err)
	}
	var v int
	damage := raw(t, text).QueryRow("PRAGMA user_version").Scan(&v)
	if damage == nil {
		t.Fatal("a text file reads as a database")
	}
	err := d.Check(damage)
	var off *OffError
	if !errors.As(err, &off) {
		t.Fatalf("Check(%v) = %v, want the off error", damage, err)
	}
	wantOff(t, d, path, "turned out to be damaged while the daemon ran", todoCopy)
	if err := d.Check(sql.ErrNoRows); !errors.Is(err, sql.ErrNoRows) || d.Off() != off {
		t.Errorf("after the damage Check(ErrNoRows) = %v with off %v, want ErrNoRows and still off", err, d.Off())
	}
}

// The embedded migrations are numbered from 1 without a gap; others panic.
func TestLoad(t *testing.T) {
	if len(migrations) == 0 || !strings.Contains(migrations[0], "CREATE TABLE repositories") {
		t.Errorf("migration 1 is %q, want the table repositories", migrations)
	}
	sqlFile := &fstest.MapFile{Data: []byte("SELECT 1;")}
	for name, fsys := range map[string]fstest.MapFS{
		"gap":       {"migrations/0001_a.sql": sqlFile, "migrations/0003_c.sql": sqlFile},
		"twice":     {"migrations/0001_a.sql": sqlFile, "migrations/1_b.sql": sqlFile},
		"no number": {"migrations/a.sql": sqlFile},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: load did not panic", name)
				}
			}()
			load(fsys)
		}()
	}
	got := load(fstest.MapFS{"migrations/0002_b.sql": {Data: []byte("b")}, "migrations/0001_a.sql": {Data: []byte("a")}})
	if strings.Join(got, ",") != "a,b" {
		t.Errorf("load = %q, want [a b]", got)
	}
}
