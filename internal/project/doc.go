// Package project knows which repositories form a project (draft ADR 0029):
// it recognises the repository of a folder, finds its project, reads its
// branch and commit, puts it into a project or takes it out again, and
// serves POST /projects/join and POST /projects/leave. The
// grouping is kept only in the hub's database (internal/hubdb), never in a
// file of a repository.
package project
