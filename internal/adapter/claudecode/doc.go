// Package claudecode is the Claude Code adapter: it reads the session
// registry, transcripts and hook log, receives Claude Code hooks, applies the
// ADR 0008 status rules and implements session.Source. Every Claude Code
// detail lives in this package, and only cmd/aphelion imports it (ADR 0013).
package claudecode
