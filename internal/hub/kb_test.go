package hub_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/hubdb"
)

// kbGet sends GET path with the parameters q and returns the status and the
// answer as generic JSON.
func kbGet(t *testing.T, c *http.Client, path string, q url.Values) (int, map[string]any) {
	t.Helper()
	resp, err := c.Get("http://hub" + path + "?" + q.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var v map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return resp.StatusCode, v
}

// kbWriter makes the bodies of the calls that store something: the folder
// and the caller, with the fields of the call.
type kbWriter map[string]any

func (w kbWriter) body(t *testing.T, fields map[string]any) string {
	t.Helper()
	m := maps.Clone(map[string]any(w))
	maps.Copy(m, fields)
	return body(t, m)
}

// nodeID is the id of the node of a write's answer.
func nodeID(t *testing.T, v map[string]any) string {
	t.Helper()
	n, _ := v["node"].(map[string]any)
	id, _ := n["id"].(string)
	if id == "" {
		t.Fatalf("answer %v holds no node id", v)
	}
	return id
}

// Each knowledge call answers on the hub's socket, with 200 and with each
// status of a refusal: 400 for invalid input, 404 for an unknown node and
// 409 for a conflict with what is stored (requirements "Knowledge calls are
// served by the hub" and "A refused call stores nothing and says why";
// design.md of change 3, D7).
func TestKnowledgeCalls(t *testing.T) {
	root := realDir(t, t.TempDir())
	web := realDir(t, filepath.Join(root, "shop-web"))
	c := serveSocket(t, hubdb.Path(root, ""))
	w := kbWriter{"folder": web, "agent": "claude-code", "session": "s-1", "source": "agent"}

	status, v := post(t, c, "/kb/write", w.body(t, map[string]any{
		"label": "decision", "title": "Card payments go through Stripe", "body": "We use Stripe Checkout for every card payment.",
		"tags": []string{"payments", "#Checkout"}, "files": []string{"src/pay.ts"},
	}))
	if status != http.StatusOK {
		t.Fatalf("write: %d %v", status, v)
	}
	stripe := nodeID(t, v)
	_, v = post(t, c, "/kb/write", w.body(t, map[string]any{
		"title": "Stripe retries a webhook for three days", "body": "A failed webhook is sent again for up to three days.",
	}))
	webhook := nodeID(t, v)
	_, v = post(t, c, "/kb/write", w.body(t, map[string]any{
		"label": "decision", "title": "Card payments go through Adyen", "body": "Adyen replaces Stripe for every card payment.",
	}))
	adyen := nodeID(t, v)

	for _, tc := range []struct {
		name, method, path string
		body               string     // for POST
		query              url.Values // for GET
		status             int
		want               string // a part of the answer
	}{
		{
			"write answers tags with #", "POST", "/kb/write", w.body(t, map[string]any{"title": "Refunds take five days", "tags": []string{"payments"}}),
			nil, http.StatusOK, `"tags":["#payments"]`,
		},
		{"write without a title", "POST", "/kb/write", w.body(t, map[string]any{"body": "no title"}), nil, http.StatusBadRequest, "title is missing"},
		{
			"write without an agent", "POST", "/kb/write", body(t, map[string]any{"folder": web, "title": "x", "session": "s", "source": "agent"}),
			nil, http.StatusBadRequest, "agent is missing",
		},
		{"write with an unknown label", "POST", "/kb/write", w.body(t, map[string]any{"label": "bug", "title": "x"}), nil, http.StatusBadRequest, "ADR 0030"},
		{"write that is not JSON", "POST", "/kb/write", "a note", nil, http.StatusBadRequest, "not a JSON object"},
		{
			"write with a link to an unknown node", "POST", "/kb/write", w.body(t, map[string]any{"title": "x", "links": []map[string]string{{"to": "note-999"}}}),
			nil, http.StatusNotFound, "there is no node note-999",
		},
		{"link", "POST", "/kb/link", w.body(t, map[string]any{"from": webhook, "label": "depends on", "to": stripe}), nil, http.StatusOK, `"label":"depends on"`},
		{"link again", "POST", "/kb/link", w.body(t, map[string]any{"from": webhook, "label": "depends on", "to": stripe}), nil, http.StatusConflict, "exists already"},
		{"link to itself", "POST", "/kb/link", w.body(t, map[string]any{"from": stripe, "to": stripe}), nil, http.StatusBadRequest, "linked to itself"},
		{"link to an unknown node", "POST", "/kb/link", w.body(t, map[string]any{"from": stripe, "to": "dec-999"}), nil, http.StatusNotFound, "dec-999"},
		{"link to a name", "POST", "/kb/link", w.body(t, map[string]any{"from": stripe, "label": "about", "name": "Stripe"}), nil, http.StatusOK, `"created":true`},
		{"tag", "POST", "/kb/tag", w.body(t, map[string]any{"node": stripe, "tags": []string{"refunds"}}), nil, http.StatusOK, `"tag":"#refunds"`},
		{"tag without tags", "POST", "/kb/tag", w.body(t, map[string]any{"node": stripe}), nil, http.StatusBadRequest, "tags are missing"},
		{"node", "GET", "/kb/node", "", url.Values{"folder": {web}, "id": {stripe}}, http.StatusOK, `"#checkout"`},
		{"node of a file", "GET", "/kb/node", "", url.Values{"folder": {web}, "file": {"src/pay.ts"}}, http.StatusOK, `"name":"src/pay.ts"`},
		{"node of a name", "GET", "/kb/node", "", url.Values{"folder": {web}, "name": {"Stripe"}}, http.StatusOK, `"label":"thing"`},
		{"unknown node", "GET", "/kb/node", "", url.Values{"folder": {web}, "id": {"note-999"}}, http.StatusNotFound, "there is no node note-999"},
		{"node by id and name", "GET", "/kb/node", "", url.Values{"folder": {web}, "id": {stripe}, "name": {"Stripe"}}, http.StatusBadRequest, "exactly one of"},
		{"node without folder", "GET", "/kb/node", "", url.Values{"id": {stripe}}, http.StatusBadRequest, "folder is missing"},
		{"neighbors", "GET", "/kb/neighbors", "", url.Values{"folder": {web}, "id": {stripe}}, http.StatusOK, `"label":"depends on"`},
		{"neighbors of one label", "GET", "/kb/neighbors", "", url.Values{"folder": {web}, "id": {stripe}, "label": {"about"}}, http.StatusOK, `"name":"src/pay.ts"`},
		{"neighbors of an unknown label", "GET", "/kb/neighbors", "", url.Values{"folder": {web}, "id": {stripe}, "label": {"uses"}}, http.StatusBadRequest, "not a label of a link"},
		{"search", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"stripe card"}}, http.StatusOK, `"with_all_words":2`},
		{"search in two phrasings", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"adyen", "webhook"}}, http.StatusOK, `"q":"webhook"`},
		{"search for one label", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"stripe"}, "label": {"note"}}, http.StatusOK, `"matches":1`},
		{"search for two labels", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"stripe"}, "label": {"note", "decision"}}, http.StatusOK, `"matches":3`},
		{"search with count and start", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"stripe"}, "count": {"1"}, "start": {"2"}}, http.StatusOK, `"next_start":3`},
		{"search of one file", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"payments"}, "file": {"src/pay.ts"}}, http.StatusOK, `"matches":1`},
		{"search of one repository", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"stripe"}, "repository": {"shop-api"}}, http.StatusOK, `"matches":0`},
		{"search without q", "GET", "/kb/search", "", url.Values{"folder": {web}}, http.StatusBadRequest, "q is missing"},
		{"search for 0 results", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"stripe"}, "count": {"0"}}, http.StatusBadRequest, `"error":"count`},
		{"search for many results", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"stripe"}, "start": {"many"}}, http.StatusBadRequest, `"error":"start`},
		{"search with an unknown view", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"stripe"}, "view": {"all"}}, http.StatusBadRequest, "is not one of"},
		{"supersede", "POST", "/kb/supersede", w.body(t, map[string]any{"old": stripe, "new": adyen}), nil, http.StatusOK, `"status":"superseded"`},
		{"supersede again", "POST", "/kb/supersede", w.body(t, map[string]any{"old": stripe, "new": adyen}), nil, http.StatusConflict, "superseded already"},
		{"search hides what was superseded", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"stripe"}, "label": {"decision"}}, http.StatusOK, `"reason":"superseded"`},
		{"search of the history", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"stripe"}, "label": {"decision"}, "view": {"history"}}, http.StatusOK, `"superseded_by"`},
		{"search as of a time", "GET", "/kb/search", "", url.Values{"folder": {web}, "q": {"stripe"}, "view": {"as_of"}, "at": {"2000-01-01T00:00:00Z"}}, http.StatusOK, `"reason":"not yet recorded"`},
		{"retract", "POST", "/kb/retract", w.body(t, map[string]any{"node": webhook}), nil, http.StatusOK, `"status":"retracted"`},
		{"retract again", "POST", "/kb/retract", w.body(t, map[string]any{"node": webhook}), nil, http.StatusConflict, "retracted already"},
		{"retract an unknown node", "POST", "/kb/retract", w.body(t, map[string]any{"node": "note-999"}), nil, http.StatusNotFound, "note-999"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var status int
			var v map[string]any
			if tc.method == "POST" {
				status, v = post(t, c, tc.path, tc.body)
			} else {
				status, v = kbGet(t, c, tc.path, tc.query)
			}
			if status != tc.status || !strings.Contains(body(t, v), tc.want) {
				t.Errorf("%s %s %s%s: %d %v, want %d with %q", tc.method, tc.path, tc.body, tc.query.Encode(), status, v, tc.status, tc.want)
			}
			if status != http.StatusOK && v["error"] == nil {
				t.Errorf("answer %v has no error", v)
			}
		})
	}
}

// A query that cannot be read is refused with 400, and a call with another
// method is not served.
func TestKnowledgeCallsRefuseOtherRequests(t *testing.T) {
	c := serveSocket(t, hubdb.Path(t.TempDir(), ""))
	resp, err := c.Get("http://hub/kb/search?q=%zz")
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	err = json.NewDecoder(resp.Body).Decode(&v)
	_ = resp.Body.Close()
	if err != nil || resp.StatusCode != http.StatusBadRequest || v["error"] == nil {
		t.Errorf("GET /kb/search?q=%%zz: %s %v (%v), want 400 with an error", resp.Status, v, err)
	}
	for _, call := range []struct{ method, path string }{{"GET", "/kb/write"}, {"POST", "/kb/node"}, {"POST", "/kb/search"}} {
		req, err := http.NewRequest(call.method, "http://hub"+call.path, strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("%s %s: %s, want 405", call.method, call.path, resp.Status)
		}
	}
}

// A request of 10,485,760 bytes is read, and one of a byte more is refused
// with 413 and changes nothing, wherever the bytes are (requirement "Requests
// are limited in size").
func TestRequestsAreLimitedInSize(t *testing.T) {
	const limit = 10_485_760
	root := realDir(t, t.TempDir())
	c := serveSocket(t, hubdb.Path(root, ""))
	w := kbWriter{"folder": root, "agent": "claude-code", "session": "s-1", "source": "agent"}
	write := w.body(t, map[string]any{"title": "Stripe retries a webhook"})
	join := body(t, map[string]any{"folder": root, "project": "shop"})
	for path, req := range map[string]string{"/kb/write": write, "/projects/join": join} {
		for name, tooLarge := range map[string]string{
			"after the object": req + strings.Repeat(" ", limit+1-len(req)),
			"in the object":    `{"x": "` + strings.Repeat("x", limit) + `"}`,
		} {
			status, v := post(t, c, path, tooLarge)
			if msg, _ := v["error"].(string); status != http.StatusRequestEntityTooLarge || !strings.Contains(msg, "10485760 bytes") {
				t.Errorf("POST %s, too large %s: %d %v, want 413 with the limit", path, name, status, v)
			}
		}
	}
	search := url.Values{"folder": {root}, "q": {"stripe"}}
	if status, v := kbGet(t, c, "/kb/search", search); status != http.StatusOK || v["matches"] != 0.0 || v["project"] != root {
		t.Errorf("after the refused requests: %d %v, want nothing stored and no project", status, v)
	}
	for path, req := range map[string]string{"/kb/write": write, "/projects/join": join} {
		if status, v := post(t, c, path, req+strings.Repeat(" ", limit-len(req))); status != http.StatusOK {
			t.Errorf("POST %s of %d bytes: %d %v, want 200", path, limit, status, v)
		}
	}
}

// A client that closes its connection ends its call, also one that waits for
// its turn to write, and nothing of it is stored (requirement "A caller that
// leaves stops its work", scenario "Client leaves during a write").
func TestClientLeavesDuringAWrite(t *testing.T) {
	root := realDir(t, t.TempDir())
	db := hubdb.Open(hubdb.Path(root, ""))
	t.Cleanup(func() { _ = db.Close() })
	ended := make(chan struct{}, 1)
	c := serveHub(t, db, func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h.ServeHTTP(w, r)
			ended <- struct{}{}
		})
	})
	sqlDB, err := db.SQL()
	if err != nil {
		t.Fatal(err)
	}
	busy, err := sqlDB.Begin() // another write goes on until the end of the test
	if err != nil {
		t.Fatal(err)
	}
	w := kbWriter{"folder": root, "agent": "claude-code", "session": "s-1", "source": "agent"}
	write := w.body(t, map[string]any{"title": "Stripe retries a webhook"})
	// With and without a length that the server knows beforehand.
	for name, reader := range map[string]io.Reader{"length": strings.NewReader(write), "chunks": io.MultiReader(strings.NewReader(write))} {
		waiting := sqlDB.Stats().WaitCount
		ctx, leave := context.WithCancel(context.Background())
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://hub/kb/write", reader)
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			for sqlDB.Stats().WaitCount == waiting {
				time.Sleep(time.Millisecond)
			}
			leave()
		}()
		if resp, err := c.Do(req); err == nil {
			_ = resp.Body.Close()
			t.Fatalf("%s: answered %s while another write went on", name, resp.Status)
		}
		<-ended // the call has ended, although the other write has not
	}
	if err := busy.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, v := kbGet(t, c, "/kb/search", url.Values{"folder": {root}, "q": {"stripe"}}); v["matches"] != 0.0 {
		t.Errorf("a write whose client left was stored: %v", v)
	}
}

// While the database cannot be used, every knowledge call answers 503 with
// the message of the off state, which says that knowledge is off (requirement
// "Knowledge is off while the database cannot be used", scenario "Message on
// a call").
func TestKnowledgeCallsWhileDatabaseOff(t *testing.T) {
	root := realDir(t, t.TempDir())
	path := hubdb.Path(root, "")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.Repeat([]byte("the shop's notes, not a database\n"), 100), 0o600); err != nil {
		t.Fatal(err)
	}
	c := serveSocket(t, path)
	w := kbWriter{"folder": root, "agent": "claude-code", "session": "s-1", "source": "agent"}
	q := url.Values{"folder": {root}, "id": {"note-1"}, "q": {"stripe"}}
	answers := map[string]func() (int, map[string]any){}
	for call, fields := range map[string]map[string]any{
		"/kb/write": {"title": "Card payments go through Stripe"}, "/kb/link": {"from": "note-1", "to": "note-2"},
		"/kb/tag": {"node": "note-1", "tags": []string{"payments"}}, "/kb/supersede": {"old": "note-1", "new": "note-2"},
		"/kb/retract": {"node": "note-1"},
	} {
		answers["POST "+call] = func() (int, map[string]any) { return post(t, c, call, w.body(t, fields)) }
	}
	for _, call := range []string{"/kb/node", "/kb/neighbors", "/kb/search"} {
		answers["GET "+call] = func() (int, map[string]any) { return kbGet(t, c, call, q) }
	}
	for call, send := range answers {
		status, v := send()
		msg, _ := v["error"].(string)
		if status != http.StatusServiceUnavailable {
			t.Errorf("%s: status %d, want 503", call, status)
		}
		for _, want := range []string{
			"KNOWLEDGE AND PROJECTS ARE OFF. The database " + path, "Notes can neither be saved nor searched",
			"Nothing was read or saved. Tell your user.",
		} {
			if !strings.Contains(msg, want) {
				t.Errorf("%s: error %q does not say %q", call, msg, want)
			}
		}
	}
}

// A search finds a note by a word of its title with nothing configured: no
// language model, no outside service, nothing downloaded (requirement
// "Search needs no language model and no network", AC10). The hub has no
// setting for any of these, so the test gives it none.
func TestKnowledgeSearchNeedsNothingConfigured(t *testing.T) {
	root := realDir(t, t.TempDir())
	c := serveSocket(t, hubdb.Path(root, ""))
	w := kbWriter{"folder": root, "agent": "claude-code", "session": "s-1", "source": "agent"}
	_, v := post(t, c, "/kb/write", w.body(t, map[string]any{"title": "Checkout times out after 30 seconds"}))
	id := nodeID(t, v)
	status, v := kbGet(t, c, "/kb/search", url.Values{"folder": {root}, "q": {"checkout"}})
	results, _ := v["results"].([]any)
	if status != http.StatusOK || len(results) != 1 || results[0].(map[string]any)["id"] != id {
		t.Errorf("search: %d %v, want %s as the one result", status, v, id)
	}
}
