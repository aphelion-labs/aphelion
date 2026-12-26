package hub_test

import (
	"encoding/json"
	"fmt"
	"net/http"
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
