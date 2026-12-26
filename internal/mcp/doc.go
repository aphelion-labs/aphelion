// Package mcp is the server of `aphelion mcp`: the agent tools, which give
// one agent session the sessions of its project and the project's knowledge
// base over MCP (ADR 0007, ADR 0009; draft ADRs 0046 to 0049). Every call
// asks the hub on its socket again and is made for the folder in which the
// server was started; the model names no folder, session or agent.
//
// It reads nothing but the hub's socket, imports no adapter and reads no
// file of any agent (ADR 0013): the adapter of the agent finds the calling
// session through the Caller that cmd/aphelion hands it.
package mcp
