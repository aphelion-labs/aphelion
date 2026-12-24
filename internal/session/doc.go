// Package session holds the agent-neutral view of every coding-agent session
// on this machine: the Session and Activity types, the status and kind
// values, the Source interface that each agent adapter implements, and the
// optional HookReceiver interface through which a source receives hooks
// (ADR 0013). Nothing in this package knows about a specific agent.
package session
