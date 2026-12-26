//go:build linux

// The recorded inputs need the fake /proc, which only Linux liveness reads.

package main

import (
	"bytes"
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/hubdb"
)

// A daemon whose database cannot be used starts, says on standard error that
// knowledge and projects are off, with the file and the reason, still serves
// the sessions, and leaves the data in the file alone (requirements "A
// database that cannot be used turns off only what needs it" and "Knowledge
// is off while the database cannot be used", scenario "Message at the
// start").
func TestDaemonHubDatabaseOff(t *testing.T) {
	for _, tc := range []struct {
		name   string
		make   func(t *testing.T, path string)
		reason string
		same   bool // the file must stay byte for byte as it was
	}{
		{"text file", textFile, "is not an SQLite database", true},
		{"overwritten pages", overwritten, "is damaged", true},
		{"newer", newerDB, "was written by a newer aphelion", true},
		{"failed migration", failingDB, "could not be updated from schema 0 to 1", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dataDir := t.TempDir()
			path := hubdb.Path(dataDir, "")
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			tc.make(t, path)
			before := readAll(t, path)

			var logs syncBuffer
			log.SetOutput(&logs)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })
			claudeDir, hookDir := copyRecorded(t)
			_, done, sock := startHub(t, claudeDir, hookDir, t.TempDir(), dataDir, recordedSessions)
			got := fetchHub(t, sock)
			interrupt(t, done)

			if len(got) != recordedSessions {
				t.Errorf("hub serves %d sessions, want %d", len(got), recordedSessions)
			}
			for _, want := range []string{
				"KNOWLEDGE AND PROJECTS ARE OFF. The database " + path + " " + tc.reason,
				"Notes can neither be saved nor searched", "then restart the daemon",
			} {
				if !strings.Contains(logs.String(), want) {
					t.Errorf("standard error %q does not say %q", logs.String(), want)
				}
			}
			if tc.same && !bytes.Equal(readAll(t, path), before) {
				t.Error("the file changed")
			}
		})
	}
}

// A failed migration leaves the file at the schema it had, with its rows.
func TestDaemonHubFailedMigrationKeepsFile(t *testing.T) {
	dataDir := t.TempDir()
	path := hubdb.Path(dataDir, "")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	failingDB(t, path)
	log.SetOutput(&syncBuffer{})
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	claudeDir, hookDir := copyRecorded(t)
	_, done, _ := startHub(t, claudeDir, hookDir, t.TempDir(), dataDir, recordedSessions)
	interrupt(t, done)
	db := rawDB(t, path)
	if got := intQuery(t, db, "PRAGMA user_version"); got != 0 {
		t.Errorf("user_version %d, want 0", got)
	}
	if got := intQuery(t, db, "SELECT count(*) FROM repositories"); got != 1 {
		t.Errorf("%d rows, want 1", got)
	}
}

func readAll(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// rawDB opens path as any SQLite client would.
func rawDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func execSQL(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	if _, err := db.Exec(query); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func intQuery(t *testing.T, db *sql.DB, query string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query).Scan(&n); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

// textFile writes notes in plain text under the database's name.
func textFile(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, bytes.Repeat([]byte("the shop's notes, not a database\n"), 100), 0o600); err != nil {
		t.Fatal(err)
	}
}

// filledDB makes a database at path with a table of rows over many pages.
func filledDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db := rawDB(t, path)
	execSQL(t, db, "CREATE TABLE notes (id INTEGER PRIMARY KEY, body TEXT NOT NULL)")
	execSQL(t, db, "WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 200) INSERT INTO notes (body) SELECT printf('%0500d', i) FROM n")
	return db
}

// overwritten makes a database and overwrites pages 3 to 6, which hold
// rows; SQLite's default page size is 4096 bytes
// (https://www.sqlite.org/pragma.html#pragma_page_size).
func overwritten(t *testing.T, path string) {
	t.Helper()
	if err := filledDB(t, path).Close(); err != nil {
		t.Fatal(err)
	}
	data := readAll(t, path)
	const pageSize = 4096
	for i := 2 * pageSize; i < 6*pageSize; i++ {
		data[i] = 0xa5
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// newerDB makes a database of the schema after the newest this binary
// knows.
func newerDB(t *testing.T, path string) {
	t.Helper()
	d := hubdb.Open(path)
	db, err := d.SQL()
	if err != nil {
		t.Fatal(err)
	}
	newest := intQuery(t, db, "PRAGMA user_version")
	execSQL(t, db, "INSERT INTO repositories (folder, project, name) VALUES ('/code/shop-web', 'shop', 'shop-web')")
	execSQL(t, db, "PRAGMA journal_mode = DELETE")
	execSQL(t, db, "PRAGMA user_version = "+strconv.Itoa(newest+1))
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
}

// failingDB makes a database at schema 0 that already has the table that
// migration 1 creates, so that migration 1 fails.
func failingDB(t *testing.T, path string) {
	t.Helper()
	db := rawDB(t, path)
	execSQL(t, db, "CREATE TABLE repositories (folder TEXT)")
	execSQL(t, db, "INSERT INTO repositories VALUES ('/code/shop-web')")
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}
