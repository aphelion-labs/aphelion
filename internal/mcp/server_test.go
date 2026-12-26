package mcp

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
)

// The nine tools, in the order of design.md, D2.
var toolNames = []string{"sessions", "search", "get", "neighbors", "write", "link", "tag", "supersede", "retract"}

// Requirement "aphelion serves the agent tools over stdio", scenario
// "Listing the tools": exactly the nine tools, each with a description and
// an input schema, from a server named aphelion.
func TestListingTheTools(t *testing.T) {
	cs := connect(t, Config{Version: "v-test", Folder: t.TempDir(), Caller: byID("s-1")})
	if got := cs.InitializeResult().ServerInfo.Name; got != "aphelion" {
		t.Errorf("server name %q, want aphelion", got)
	}
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
		if tool.Description == "" {
			t.Errorf("%s has no description", tool.Name)
		}
		schema, _ := tool.InputSchema.(map[string]any)
		if schema["type"] != "object" {
			b, _ := json.Marshal(tool.InputSchema)
			t.Errorf("%s: input schema %s is not an object's", tool.Name, b)
		}
	}
	slices.Sort(names)
	want := slices.Sorted(slices.Values(toolNames))
	if !slices.Equal(names, want) {
		t.Errorf("tools %q, want %q", names, want)
	}
}
