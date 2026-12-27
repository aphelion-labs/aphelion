package mcp

import (
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

// provenanceOf is the provenance in v at the path of fields.
func provenanceOf(v map[string]any, path ...string) map[string]any {
	for _, k := range path {
		v, _ = v[k].(map[string]any)
	}
	return v
}

// Requirement "A write records the calling session", scenario "Provenance
// of a write": the note that the tool wrote carries, read back from the hub,
// the session's agent and id, source agent, the daemon's machine and the
// repository of the folder; and link, tag, supersede and retract record the
// same session.
func TestWriteRecordsTheCallingSession(t *testing.T) {
	t.Parallel()
	root := realDir(t, t.TempDir())
	web := gitRepo(t, filepath.Join(root, "shop-web"))
	h := newHub(t, session("s-1", web))
	cs := connect(t, Config{Socket: h.sock, Folder: web, Caller: byID("s-1")})
	id := idOf(answer(t, cs, "write", map[string]any{"title": "Checkout times out after 30 seconds"}))
	other := idOf(answer(t, cs, "write", map[string]any{"title": "Checkout retries twice"}))

	got := h.direct(t, "/kb/node", url.Values{"folder": {web}, "id": {id}})
	p := provenanceOf(got, "node", "provenance")
	for field, want := range map[string]string{
		"agent": "claude-code", "session": "s-1", "source": "agent", "machine": testMachine, "repository": "shop-web", "branch": "main",
	} {
		if p[field] != want {
			t.Errorf("provenance %s is %v, want %s", field, p[field], want)
		}
	}
	if p["commit"] == "" {
		t.Errorf("provenance %v has no commit", p)
	}

	for _, c := range []struct {
		tool string
		args map[string]any
		path []string // to the provenance in the answer
	}{
		{"link", map[string]any{"from": id, "to": other}, []string{"link", "provenance"}},
		{"tag", map[string]any{"node": id, "tags": []string{"#checkout"}}, nil},
		{"supersede", map[string]any{"old": other, "new": id}, []string{"link", "provenance"}},
		{"retract", map[string]any{"node": id}, []string{"retraction", "provenance"}},
	} {
		v := answer(t, cs, c.tool, c.args)
		p := provenanceOf(v, c.path...)
		if c.tool == "tag" {
			tags, _ := v["tags"].([]any)
			last, _ := tags[len(tags)-1].(map[string]any)
			p = provenanceOf(last, "provenance")
		}
		if p["agent"] != "claude-code" || p["session"] != "s-1" || p["source"] != "agent" {
			t.Errorf("%s: provenance %v, want the agent, session and source of s-1", c.tool, p)
		}
	}
}

// Same requirement, scenario "Folder without git": the note carries the
// session's provenance and an empty branch and commit.
func TestWriteWithoutGit(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	id := idOf(answer(t, cs, "write", map[string]any{"title": "Refunds take five days"}))
	p := provenanceOf(h.direct(t, "/kb/node", url.Values{"folder": {folder}, "id": {id}}), "node", "provenance")
	if p["agent"] != "claude-code" || p["session"] != "s-1" || p["branch"] != "" || p["commit"] != "" {
		t.Errorf("provenance %v, want s-1 with an empty branch and commit", p)
	}
}

// Requirement "Replacing is said with one tool", scenario "Link with
// replaces": the call is refused as invalid and no node is closed.
func TestLinkWithReplaces(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	h := newHub(t, session("s-1", folder))
	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	old := idOf(answer(t, cs, "write", map[string]any{"title": "Card payments go through Stripe"}))
	newer := idOf(answer(t, cs, "write", map[string]any{"title": "Card payments go through Adyen"}))
	text, isErr := call(t, cs, "link", map[string]any{"from": newer, "label": "replaces", "to": old})
	if !isErr || !strings.Contains(text, "validating") {
		t.Errorf("link with replaces: %q (error %v), want it refused as invalid", text, isErr)
	}
	if got := provenanceOf(h.direct(t, "/kb/node", url.Values{"folder": {folder}, "id": {old}}), "node"); got["status"] != "active" {
		t.Errorf("%s is %v after the refused link, want active", old, got["status"])
	}
}

// Requirement "Knowledge answers are the hub's answers", scenario "Closing
// a note": retract on a note that another agent wrote closes it on the
// record with the calling session's provenance.
func TestClosingANote(t *testing.T) {
	t.Parallel()
	folder := realDir(t, t.TempDir())
	other := session("s-other", folder)
	other.Agent = "opencode"
	h := newHub(t, session("s-1", folder), other)
	theirs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-other")})
	id := idOf(answer(t, theirs, "write", map[string]any{"title": "Refunds take ten days"}))

	cs := connect(t, Config{Socket: h.sock, Folder: folder, Caller: byID("s-1")})
	answer(t, cs, "retract", map[string]any{"node": id})
	got := h.direct(t, "/kb/node", url.Values{"folder": {folder}, "id": {id}})
	if n := provenanceOf(got, "node"); n["status"] != "retracted" {
		t.Errorf("%s is %v, want retracted", id, n["status"])
	}
	if p := provenanceOf(got, "retraction", "provenance"); p["agent"] != "claude-code" || p["session"] != "s-1" || p["source"] != "agent" {
		t.Errorf("retraction of %s: provenance %v, want that of s-1", id, p)
	}
	if p := provenanceOf(got, "node", "provenance"); p["session"] != "s-other" {
		t.Errorf("%s: provenance %v, want that of its writer s-other", id, p)
	}
}
