package mcp

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitRepo makes a git repository with one commit at dir, without the user's
// or the system's configuration, and returns its place.
func gitRepo(t *testing.T, dir string) string {
	t.Helper()
	dir = realDir(t, dir)
	for _, args := range [][]string{{"init", "-q"}, {"commit", "-q", "--allow-empty", "-m", "start"}} {
		cmd := exec.Command("git", append([]string{
			"-C", dir, "-c", "init.defaultBranch=main", "-c", "user.name=Ana", "-c", "user.email=ana@example.com",
		}, args...)...)
		cmd.Env = []string{"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1"}
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "GIT_") {
				cmd.Env = append(cmd.Env, kv)
			}
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %q in %s: %v\n%s", args, dir, err, out)
		}
	}
	return dir
}

// matches is how many nodes a search found.
func matches(v map[string]any) int {
	n, _ := v["matches"].(float64)
	return int(n)
}

// Requirement "Every call is made for the folder the server was started in",
// scenario "The agent changes its folder": the hub lists the session with
// another cwd, and search and write are still made for the server's folder.
func TestCallsUseTheServersFolder(t *testing.T) {
	t.Parallel()
	root := realDir(t, t.TempDir())
	notes := realDir(t, filepath.Join(root, "notes"))
	web := gitRepo(t, filepath.Join(root, "shop-web"))
	h := newHub(t, session("s-1", web), session("s-web", web))
	shop := connect(t, Config{Socket: h.sock, Folder: web, Caller: byID("s-web")})
	answer(t, shop, "write", map[string]any{"title": "Card payments go through Stripe"})

	cs := connect(t, Config{Socket: h.sock, Folder: notes, Caller: byID("s-1")})
	if v := answer(t, cs, "search", map[string]any{"q": []string{"payments"}}); v["project"] != notes || matches(v) != 0 {
		t.Errorf("search: project %v with %d matches, want %s with none of shop's", v["project"], matches(v), notes)
	}
	answer(t, cs, "write", map[string]any{"title": "Refunds take five days"})
	if v := answer(t, cs, "search", map[string]any{"q": []string{"refunds"}}); matches(v) != 1 {
		t.Errorf("search in notes after the write: %v, want the note", v)
	}
	if v := answer(t, shop, "search", map[string]any{"q": []string{"refunds"}}); matches(v) != 0 {
		t.Errorf("search in shop after the write: %v, want nothing", v)
	}
}

// Same requirement, scenario "Folder without git": a note is stored in the
// project of the folder and found.
func TestFolderWithoutGit(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	answer(t, cs, "write", map[string]any{"title": "Refunds take five days"})
	if v := answer(t, cs, "search", map[string]any{"q": []string{"refunds"}}); v["project"] != folder || matches(v) != 1 {
		t.Errorf("search: %v, want the note in the project %s", v, folder)
	}
}

// Requirement "Without a known session writes are refused".
func TestWithoutASession(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-other", folder))
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})

	// Scenario "Read without a session".
	if v := answer(t, cs, "search", map[string]any{"q": []string{"refunds"}}); v["project"] != folder {
		t.Errorf("search: %v, want the answer for %s", v, folder)
	}
	// Scenario "Write without a session".
	if text, isErr := call(t, cs, "write", map[string]any{"title": "Refunds take five days"}); !isErr || text != noSession {
		t.Errorf("write: %q (error %v), want the error %q", text, isErr, noSession)
	}
	other := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-other")})
	if v := answer(t, other, "search", map[string]any{"q": []string{"refunds"}}); matches(v) != 0 {
		t.Errorf("search after the refused write: %v, want nothing stored", v)
	}
}

// Requirement "No tool takes a folder, a session or an agent" (AC1).
func TestNoToolTakesAFolder(t *testing.T) {
	t.Parallel()
	root := realDir(t, t.TempDir())
	api := gitRepo(t, filepath.Join(root, "shop-api"))
	download := realDir(t, filepath.Join(root, "invoice-tool-main"))
	h := newHub(t, session("s-api", api), session("s-1", download))
	shop := connect(t, Config{Socket: h.sock, Folder: api, Caller: byID("s-api")})
	const title = "The entry point of the shop's API is src/main.ts"
	answer(t, shop, "write", map[string]any{"title": title, "files": []string{"src/main.ts"}})

	cs := connect(t, Config{Socket: h.sock, Folder: download, Caller: byID("s-1")})
	// Scenario "Agent names another folder".
	text, isErr := call(t, cs, "search", map[string]any{"q": []string{"entry point"}, "folder": api})
	if !isErr || !strings.Contains(text, `additional properties ["folder"]`) || strings.Contains(text, title) {
		t.Errorf("search with folder: %q (error %v), want it refused as invalid", text, isErr)
	}
	// Scenario "Agent names a path into another project".
	text, isErr = call(t, cs, "get", map[string]any{"file": "../shop-api/src/main.ts"})
	if !isErr || !strings.Contains(text, "no thing") || strings.Contains(text, title) {
		t.Errorf("get ../shop-api/src/main.ts: %q (error %v), want the hub's error for a node that does not exist", text, isErr)
	}
	if v := answer(t, cs, "search", map[string]any{"q": []string{"entry point"}}); matches(v) != 0 {
		t.Errorf("search: %v, want nothing of shop", v)
	}

	// Scenario "Schemas".
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		schema, _ := tool.InputSchema.(map[string]any)
		props, _ := schema["properties"].(map[string]any)
		for _, name := range []string{"folder", "cwd", "session", "session_id", "agent", "source"} {
			if _, ok := props[name]; ok {
				t.Errorf("%s takes %s", tool.Name, name)
			}
		}
		if schema["additionalProperties"] != false {
			t.Errorf("%s allows properties that it does not list", tool.Name)
		}
	}
}
