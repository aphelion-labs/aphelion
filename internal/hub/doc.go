// Package hub serves the current state of agent sessions to local clients
// (ADR 0009, ADR 0017). It holds the newest session list in memory only
// (ADR 0018) and answers GET /sessions and GET /sessions/watch. It passes
// the list on to the tickets service and answers GET /tickets and GET
// /tickets/watch from it (draft ADR 0031). It takes feed events and imports
// no agent adapter (ADR 0013). It also serves the project calls of
// internal/project from the hub's database (draft ADR 0029), and the
// knowledge calls of internal/kb (ADR 0006).
package hub
