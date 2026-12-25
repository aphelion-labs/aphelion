// Package tickets serves the open GitHub issues and pull requests of the
// repositories that sessions run in, with their check runs and the sessions
// that work each one (draft ADR 0031, draft ADR 0032). It asks GitHub only
// while a client waits or follows, through a client that can only send GET,
// keeps what it learned in memory only, and logs nothing (ADR 0033).
//
// It imports neither internal/hub nor any adapter (ADR 0013): the hub passes
// its session list in as []Session and serves the Answer.
package tickets
