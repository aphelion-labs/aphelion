// Package hubdb is the hub's one SQLite database (ADR 0006, ADR 0018, draft
// ADR 0028): where its file is, the modes that keep it private, the check at
// the start, the numbered migrations embedded in the binary, and the "off"
// state that takes the place of a database that cannot be used.
package hubdb
