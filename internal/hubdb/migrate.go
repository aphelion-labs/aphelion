package hubdb

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
)

// embedded holds the numbered migrations, migrations/<n>_<what>.sql from 1
// up without a gap; migration n brings the schema to version n (owner
// decision 3, issue #3, 2026-12-25; draft ADR 0028).
//
//go:embed migrations/*.sql
var embedded embed.FS

// migrations is the SQL of each migration, migration n at index n-1.
var migrations = load(embedded)

// load reads the migrations of fsys, and panics if they are not numbered
// from 1 up without a gap: the binary is built wrong then.
func load(fsys fs.FS) []string {
	entries, err := fs.ReadDir(fsys, "migrations")
	if err != nil {
		panic(err)
	}
	migs := make([]string, len(entries))
	for _, e := range entries {
		num, _, _ := strings.Cut(e.Name(), "_")
		n, err := strconv.Atoi(num)
		if err != nil || n < 1 || n > len(migs) || migs[n-1] != "" {
			panic(fmt.Sprintf("hubdb: migration %q is not numbered 1 to %d without a gap", e.Name(), len(migs)))
		}
		data, err := fs.ReadFile(fsys, "migrations/"+e.Name())
		if err != nil {
			panic(err)
		}
		migs[n-1] = string(data)
	}
	return migs
}

// migrate applies the migrations after the file's version in order, each in
// one transaction together with its new version, so that a migration is
// applied completely or not at all (requirement "The database schema changes
// by numbered migrations"). It first turns on the WAL journal, a write, so it
// runs only after check.
func migrate(db *sql.DB, path string, migs []string) *OffError {
	if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
		return openOff(path, err)
	}
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return openOff(path, err)
	}
	for v := version + 1; v <= len(migs); v++ {
		if err := apply(db, v, migs[v-1]); err != nil {
			return migrationOff(path, version, v, err)
		}
		version = v
	}
	return nil
}

// apply runs migration v in one transaction that also sets user_version to v.
func apply(db *sql.DB, v int, migration string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(migration); err != nil {
		return err
	}
	// PRAGMA takes no parameter; v is an int.
	if _, err := tx.Exec("PRAGMA user_version = " + strconv.Itoa(v)); err != nil {
		return err
	}
	return tx.Commit()
}
