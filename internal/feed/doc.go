// Package feed turns session snapshots into the agent-neutral
// aphelion.session.v0 event stream (ADR 0009): the event type, the differ
// that emits an event only on a meaningful change, and the NDJSON writer
// (ADR 0013).
package feed
