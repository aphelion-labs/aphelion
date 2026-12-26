// Package kb is the knowledge base of a project (ADR 0006; draft ADRs 0030
// and 0034): decisions and notes that agents write, linked to each other and
// to the things they are about, with who wrote them and their full history,
// kept in the hub's database (internal/hubdb). Every call works inside the
// project of its folder (internal/project). Nothing is ever deleted.
//
// It imports no adapter (ADR 0013).
package kb
