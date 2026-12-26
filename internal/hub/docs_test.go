package hub_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/hubdb"
)

// projectsDoc is the users' page about projects, whose examples of the
// calls this test sends.
const projectsDoc = "../../docs/projects.md"

// docRequest matches a curl line of the page, and docAnswer the JSON block
// after it, its answer.
var (
	docRequest = regexp.MustCompile(`(?m)^curl .* -d '(\{.*\})' http://hub(/projects/\w+)$`)
	docAnswer  = regexp.MustCompile("(?s)```json\n(.*?)\n```")
)

// Each example request of docs/projects.md, sent in order, gets an answer
// of the documented shape (tasks.md of change 98, 4.1).
func TestProjectsDocExamples(t *testing.T) {
	data, err := os.ReadFile(projectsDoc)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	// The examples are under /home/ana; the folders the test makes are
	// under root.
	root := realDir(t, t.TempDir())
	for _, f := range []string{"shop-web", "shop-api"} {
		realDir(t, filepath.Join(root, "code", f))
	}
	c := serveSocket(t, hubdb.Path(root, ""))

	sent := map[string]bool{}
	for _, m := range docRequest.FindAllStringSubmatchIndex(doc, -1) {
		body, path := doc[m[2]:m[3]], doc[m[4]:m[5]]
		sent[path] = true
		ans := docAnswer.FindStringSubmatch(doc[m[1]:])
		if ans == nil {
			t.Fatalf("no answer after the example %s", body)
		}
		var want map[string]any
		if err := json.Unmarshal([]byte(ans[1]), &want); err != nil {
			t.Fatalf("documented answer %s: %v", ans[1], err)
		}
		status, got := post(t, c, path, strings.ReplaceAll(body, "/home/ana", root))
		if _, isError := want["error"]; isError == (status == http.StatusOK) {
			t.Errorf("POST %s %s: status %d for the documented answer %s", path, body, status, ans[1])
		}
		if g, w := shape(got), shape(want); g != w {
			t.Errorf("POST %s %s: answer of shape %s, documented %s", path, body, g, w)
		}
	}
	if !sent["/projects/join"] || !sent["/projects/leave"] {
		t.Errorf("examples sent to %v, want both calls", sent)
	}
}

// knowledgeDoc is the users' page about the knowledge base, whose examples
// of the calls TestKnowledgeDocExamples sends.
const knowledgeDoc = "../../docs/knowledge.md"

// kbRequest matches a curl line of the knowledge page: a POST with its body,
// or a GET with its parameters; kbParam matches one parameter.
var (
	kbRequest = regexp.MustCompile(`(?m)^curl .*?(?: -d '(\{.*\})' http://hub(/kb/\w+)| -G http://hub(/kb/\w+)((?: --data-urlencode '[^']*')*))$`)
	kbParam   = regexp.MustCompile(`--data-urlencode '([^=']*)=([^']*)'`)
)

// Each example request of docs/knowledge.md, sent in order, gets an answer
// of the documented shape, and the examples show every knowledge call
// (tasks.md of change 3, 5.3).
func TestKnowledgeDocExamples(t *testing.T) {
	data, err := os.ReadFile(knowledgeDoc)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	root := realDir(t, t.TempDir())
	c := serveSocket(t, hubdb.Path(root, ""))
	// The page's examples are in the project shop of docs/projects.md.
	for _, f := range []string{"shop-web", "shop-api"} {
		folder := realDir(t, filepath.Join(root, "code", f))
		if status, v := post(t, c, "/projects/join", body(t, map[string]string{"folder": folder, "project": "shop"})); status != http.StatusOK {
			t.Fatalf("join %s: %d %v", f, status, v)
		}
	}
	home := func(s string) string { return strings.ReplaceAll(s, "/home/ana", root) }

	sent := map[string]bool{}
	for _, m := range kbRequest.FindAllStringSubmatchIndex(doc, -1) {
		var path, req string
		var status int
		var got map[string]any
		if m[2] >= 0 {
			req, path = doc[m[2]:m[3]], doc[m[4]:m[5]]
			status, got = post(t, c, path, home(req))
		} else {
			path, req = doc[m[6]:m[7]], doc[m[8]:m[9]]
			q := url.Values{}
			for _, p := range kbParam.FindAllStringSubmatch(req, -1) {
				q.Add(p[1], home(p[2]))
			}
			status, got = kbGet(t, c, path, q)
		}
		sent[path] = true
		ans := docAnswer.FindStringSubmatch(doc[m[1]:])
		if ans == nil {
			t.Fatalf("no answer after the example %s %s", path, req)
		}
		var want map[string]any
		if err := json.Unmarshal([]byte(ans[1]), &want); err != nil {
			t.Fatalf("documented answer %s: %v", ans[1], err)
		}
		if _, isError := want["error"]; isError == (status == http.StatusOK) {
			t.Errorf("%s %s: status %d for the documented answer %s", path, req, status, ans[1])
		}
		if g, w := shape(without(got, want, timesAndProvenance)), shape(want); g != w {
			t.Errorf("%s %s: answer of shape %s, documented %s", path, req, g, w)
		}
	}
	for _, call := range []string{"write", "link", "tag", "supersede", "retract", "node", "neighbors", "search"} {
		if !sent["/kb/"+call] {
			t.Errorf("no example of /kb/%s; examples sent to %v", call, sent)
		}
	}
}

// timesAndProvenance are the fields that the answers of the knowledge page
// may leave out: the page shows them in full once and says that every node,
// link, tag and retraction carries them.
var timesAndProvenance = []string{"provenance", "recorded_at", "expired_at", "valid_from", "valid_to"}

// without returns got without the keys of omit that want leaves out at the
// same place, so that shape compares the rest. An array is compared with the
// first element of want.
func without(got, want any, omit []string) any {
	switch g := got.(type) {
	case map[string]any:
		w, _ := want.(map[string]any)
		out := map[string]any{}
		for k, v := range g {
			wv, ok := w[k]
			if !ok && slices.Contains(omit, k) {
				continue
			}
			out[k] = without(v, wv, omit)
		}
		return out
	case []any:
		var first any
		if w, _ := want.([]any); len(w) > 0 {
			first = w[0]
		}
		out := make([]any, len(g))
		for i, v := range g {
			out[i] = without(v, first, omit)
		}
		return out
	default:
		return got
	}
}

// shape describes v by its keys and the kinds of their values, and an array
// by its first element.
func shape(v any) string {
	switch v := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = k + ":" + shape(v[k])
		}
		return "{" + strings.Join(parts, ",") + "}"
	case []any:
		if len(v) == 0 {
			return "[]"
		}
		return "[" + shape(v[0]) + "]"
	default:
		return fmt.Sprintf("%T", v)
	}
}
