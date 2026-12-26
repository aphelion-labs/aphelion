package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aphelion-labs/aphelion/internal/adapter/claudecode"
	"github.com/aphelion-labs/aphelion/internal/daemon"
	"github.com/aphelion-labs/aphelion/internal/mcp"
)

// runMCP serves the agent tools for one agent session on stdin and stdout
// until the agent closes them (requirement "aphelion serves the agent tools
// over stdio"). It finds the hub's socket as callHub does, and reads the
// folder once, here, so that nothing the agent does later moves it
// (design.md of change 7, D6). Claude Code's adapter finds the calling
// session; it is the only adapter with tools so far (D6, draft ADR 0049).
func runMCP(ctx context.Context, args []string) error {
	cmd := flag.NewFlagSet("mcp", flag.ExitOnError)
	cmd.Usage = func() {
		_, _ = fmt.Fprint(cmd.Output(), "usage: aphelion mcp\n\nServes the agent tools over MCP on stdin and stdout, for the agent that starts it.\n")
	}
	_ = cmd.Parse(args)
	if cmd.NArg() > 0 {
		cmd.Usage()
		return errors.New("mcp takes no arguments")
	}
	folder, err := os.Getwd()
	if err != nil {
		return err
	}
	host, err := os.Hostname()
	if err != nil {
		return err
	}
	srv := mcp.New(mcp.Config{
		Version: version, Socket: daemon.HubSocket(os.Getenv("XDG_RUNTIME_DIR")),
		Folder: folder, Caller: claudecode.ThisCaller(host),
	})
	return srv.Run(ctx, &sdk.StdioTransport{})
}
