package hubdb

import (
	"fmt"
	"path/filepath"
)

// OffError is why the database cannot be used. Its Error is the message on
// standard error at the start, and its Answer the error of each call that
// needs the database (requirement "A strong message says what is off";
// design.md of change 98, D1).
type OffError struct {
	msg string
}

// What is off while the database cannot be used; it names every feature
// that needs it, knowledge first (design.md of change 98, D1; design.md of
// change 3, D7; requirement "Knowledge is off while the database cannot be
// used").
const offWhat = "KNOWLEDGE AND PROJECTS ARE OFF."

// What the features that need the database cannot do while it is off.
const offCannot = "Notes can neither be saved nor searched, and repositories can neither join nor leave a project."

// The remedies of the reasons, each followed by "then restart the daemon",
// because the database stays off until then.
const (
	todoCopy   = "Put back a copy of the file, or move it away to start with an empty one"
	todoUpdate = "Update aphelion, or move the file away to start with an empty one"
	todoReport = "Report this as a bug in aphelion, or move the file away to start with an empty one"
)

// unchanged ends the message of a file the daemon checked and left alone.
const unchanged = " The data in the file was not changed."

func (e *OffError) Error() string { return e.msg }

// Answer is the error of a call that needs the database: the message, and
// that nothing was read or saved.
func (e *OffError) Answer() string {
	return e.msg + " Nothing was read or saved. Tell your user."
}

// newOff builds the message: what is off, the file and the reason, what the
// features cannot do, and what to do.
func newOff(path, reason, todo, tail string) *OffError {
	return &OffError{msg: fmt.Sprintf("%s The database %s %s. %s %s, then restart the daemon.%s",
		offWhat, path, reason, offCannot, todo, tail)}
}

// placeOff: the file or its directory cannot be created or opened.
func placeOff(path string, err error) *OffError {
	return newOff(path, fmt.Sprintf("cannot be opened or created (%v)", err),
		"Make sure that your account can create and write "+filepath.Dir(path), "")
}

// noPlaceOff: the file has no place, because neither HOME nor XDG_DATA_HOME
// is an absolute path (Path; design.md of change 3, D7).
func noPlaceOff(path string) *OffError {
	return newOff(path, "has no place, because neither HOME nor XDG_DATA_HOME is set to an absolute path",
		"Set HOME or XDG_DATA_HOME to an absolute path", "")
}

// notDatabaseOff: the file is not an SQLite database.
func notDatabaseOff(path string, err error) *OffError {
	return newOff(path, fmt.Sprintf("is not an SQLite database (%v)", err), todoCopy, unchanged)
}

// damagedOff: PRAGMA quick_check found damage, such as overwritten pages.
func damagedOff(path, found string) *OffError {
	return newOff(path, "is damaged ("+found+")", todoCopy, unchanged)
}

// newerOff: a newer aphelion wrote the file.
func newerOff(path string, version, known int) *OffError {
	return newOff(path, fmt.Sprintf("was written by a newer aphelion (schema %d, this one knows up to %d)", version, known),
		todoUpdate, unchanged)
}

// migrationOff: the migration to schema to failed and was undone, so the
// file stays at schema from, with its data.
func migrationOff(path string, from, to int, err error) *OffError {
	return newOff(path, fmt.Sprintf("could not be updated from schema %d to %d (%v); it stays at schema %d with its data", from, to, err, from),
		todoReport, "")
}

// laterOff: SQLite reported damage during a call after the start.
func laterOff(path string, err error) *OffError {
	return newOff(path, fmt.Sprintf("turned out to be damaged while the daemon ran (%v)", err), todoCopy, "")
}
