//go:build linux

// The daemon runs over the recorded inputs, which need the fake /proc that
// only Linux liveness reads.

package main

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

// kbCall sends a knowledge call to the hub's socket sock, a POST with body
// when body is not "", else a GET, and decodes the answer into ans.
func kbCall(t *testing.T, sock, path, body string, ans any) int {
	t.Helper()
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", sock)
	}}
	defer tr.CloseIdleConnections()
	c := &http.Client{Transport: tr}
	var resp *http.Response
	var err error
	if body != "" {
		resp, err = c.Post("http://hub"+path, "application/json", strings.NewReader(body))
	} else {
		resp, err = c.Get("http://hub" + path)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if err := json.NewDecoder(resp.Body).Decode(ans); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return resp.StatusCode
}

// The daemon serves the knowledge calls with its machine name, and a note is
// still there after the daemon stops and starts again on the same database
// (requirement "Knowledge calls are served by the hub", scenario "Notes
// survive a restart").
func TestKnowledgeSurvivesRestart(t *testing.T) {
	folder := t.TempDir()
	log.SetOutput(&syncBuffer{})
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	runtimeDir, dataDir := t.TempDir(), t.TempDir()
	claudeDir, hookDir := copyRecorded(t)
	_, done, sock := startHub(t, claudeDir, hookDir, runtimeDir, dataDir, recordedSessions)
	var written struct {
		Node struct {
			ID string `json:"id"`
		} `json:"node"`
	}
	b, err := json.Marshal(map[string]any{
		"folder": folder, "agent": "claude-code", "session": "s-1", "source": "agent",
		"title": "Checkout times out after 30 seconds", "tags": []string{"checkout"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if status := kbCall(t, sock, "/kb/write", string(b), &written); status != http.StatusOK {
		t.Fatalf("write: status %d", status)
	}
	interrupt(t, done)

	_, done, sock = startHub(t, claudeDir, hookDir, runtimeDir, dataDir, recordedSessions)
	defer interrupt(t, done)
	var got struct {
		Node struct {
			Title      string   `json:"title"`
			Tags       []string `json:"tags"`
			Provenance struct {
				Machine string `json:"machine"`
			} `json:"provenance"`
		} `json:"node"`
	}
	q := url.Values{"folder": {folder}, "id": {written.Node.ID}}
	status := kbCall(t, sock, "/kb/node?"+q.Encode(), "", &got)
	n := got.Node
	if status != http.StatusOK || n.Title != "Checkout times out after 30 seconds" ||
		len(n.Tags) != 1 || n.Tags[0] != "#checkout" || n.Provenance.Machine != "test" {
		t.Errorf("get %s after a restart: status %d, node %+v, want the note with the machine test", written.Node.ID, status, n)
	}
}
