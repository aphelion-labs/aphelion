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

// unsetEnv removes the variable k until the test ends.
func unsetEnv(t *testing.T, k string) {
	t.Helper()
	t.Setenv(k, "") // restores it after the test
	if err := os.Unsetenv(k); err != nil {
		t.Fatal(err)
	}
}

// Without HOME the daemon starts when CLAUDE_CONFIG_DIR is set. With an
// absolute XDG_DATA_HOME a project can be joined; without one the sessions
// are served, and what needs the database is off with a message that says to
// set HOME or XDG_DATA_HOME (requirement "A database that cannot be used
// turns off only what needs it"; design.md of change 3, D7).
func TestDaemonWithoutHome(t *testing.T) {
	for _, withData := range []bool{true, false} {
		t.Run("XDG_DATA_HOME set "+strconv.FormatBool(withData), func(t *testing.T) {
			var logs syncBuffer
			log.SetOutput(&logs)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })
			claudeDir, _ := copyRecorded(t)
			runtimeDir := t.TempDir()
			copyHooks(t, filepath.Join(runtimeDir, "aphelion", "hooks", "claude-code"))
			t.Setenv("XDG_RUNTIME_DIR", runtimeDir)
			t.Setenv("CLAUDE_CONFIG_DIR", claudeDir)
			unsetEnv(t, "XDG_DATA_HOME")
			if withData {
				t.Setenv("XDG_DATA_HOME", t.TempDir())
			}
			unsetEnv(t, "HOME")
			work := t.TempDir()
			t.Chdir(work)

			env, err := defaultDaemonEnv()
			if err != nil {
				t.Fatalf("defaultDaemonEnv without HOME: %v", err)
			}
			env.proc, env.machine, env.hookAddr = os.DirFS(filepath.Join(recorded, "proc")), "test", "127.0.0.1:0"
			var out syncBuffer
			done := startEnv(env, &out)
			waitLines(t, &out, recordedSessions, done)
			got := fetchHub(t, env.hubSocket)
			folder := t.TempDir()
			if withData {
				if joined := projectOK(t, folder, "join", "shop"); !strings.HasPrefix(joined, "Created project shop.") {
					t.Errorf("join printed %q, want the project created", joined)
				}
			} else {
				projectFails(t, folder, []string{"join", "shop"}, "KNOWLEDGE AND PROJECTS ARE OFF.",
					"Set HOME or XDG_DATA_HOME to an absolute path", "Nothing was read or saved. Tell your user.")
			}
			interrupt(t, done)

			if len(got) != recordedSessions {
				t.Errorf("hub serves %d sessions, want %d", len(got), recordedSessions)
			}
			if said := strings.Contains(logs.String(), "Set HOME or XDG_DATA_HOME"); said == withData {
				t.Errorf("standard error %q, want it to say to set HOME or XDG_DATA_HOME only without XDG_DATA_HOME", logs.String())
			}
			if entries, err := os.ReadDir(work); err != nil || len(entries) != 0 {
				t.Errorf("working directory holds %v (%v), want nothing", entries, err)
			}
		})
	}
}

// Where the Claude Code directory needs HOME, because CLAUDE_CONFIG_DIR is
// not set, the daemon still refuses to start (design.md of change 3, D7).
func TestDaemonNeedsHomeForClaudeDir(t *testing.T) {
	unsetEnv(t, "CLAUDE_CONFIG_DIR")
	unsetEnv(t, "HOME")
	if env, err := defaultDaemonEnv(); err == nil {
		t.Errorf("defaultDaemonEnv without HOME and CLAUDE_CONFIG_DIR = %+v, want an error", env)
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
