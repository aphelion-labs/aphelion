package kb

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The notes and questions of the search experiment
// (~/DEV/aphelion-poc/08-knowledge-search/, 2026-12-25): its 41 notes are
// the 13 active decisions and notes of the PoC 03 demo data and the 28 of
// testdata/search_notes.json; testdata/search_questions.json holds 49
// questions, 43 of them with a right note.
type (
	experimentNote struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Body  string `json:"body"`
		Tags  string `json:"tags"`
		Refs  string `json:"refs"` // a file path, or ""
	}
	experimentQuestion struct {
		Q    string   `json:"q"`
		Want []string `json:"want"` // the ids of right notes; none for a question without an answer
		Alt  []string `json:"alt"`  // other wordings
	}
)

// minRightInThree is how many of the 43 questions with a right note have one
// among the first 3 results with the rules of D5 (design.md of change 3,
// D5, "What it finds").
const minRightInThree = 38

func readJSON(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

// The search finds a right note among the first 3 for at least as many
// questions of the experiment as its script did (task 4.7).
func TestSearchExperiment(t *testing.T) {
	empty := newShop(t, false).size(t)
	d := newDemo(t)
	d.call(t, demoScene5)
	d.clock.set(t, "2026-10-14T16:22:00Z")
	d.link(t, LinkRequest{Folder: d.folder, From: d.ids["note-11"], Label: Contradicts, To: d.ids["note-8"]})
	var notes []experimentNote
	readJSON(t, "search_notes.json", &notes)
	d.clock.set(t, "2026-10-15T09:00:00Z")
	for _, n := range notes {
		req := WriteRequest{Folder: d.folder, Title: n.Title, Body: n.Body, Tags: strings.Fields(n.Tags)}
		if n.Refs != "" {
			req.Files = []string{n.Refs}
		}
		d.ids[n.ID] = d.write(t, req).Node.ID
	}
	var questions []experimentQuestion
	readJSON(t, "search_questions.json", &questions)

	right := func(q []string, want []string) bool {
		res := d.search(t, SearchRequest{Folder: d.folder, Q: q, Count: 3})
		return slices.ContainsFunc(res.Results, func(r Result) bool {
			return slices.ContainsFunc(want, func(w string) bool { return d.ids[w] == r.ID })
		})
	}
	asked, found, reworded, rewordedFound := 0, 0, 0, 0
	for _, q := range questions {
		if len(q.Want) == 0 {
			continue
		}
		asked++
		if right([]string{q.Q}, q.Want) {
			found++
		} else {
			t.Logf("no right note among the first 3: %q", q.Q)
		}
		if len(q.Alt) > 0 {
			reworded++
			if right(append([]string{q.Q}, q.Alt...), q.Want) {
				rewordedFound++
			}
		}
	}
	t.Logf("a right note among the first 3 for %d of %d questions; in three wordings for %d of %d", found, asked, rewordedFound, reworded)
	if found < minRightInThree {
		t.Errorf("a right note among the first 3 for %d of %d questions, want at least %d", found, asked, minRightInThree)
	}

	// The size of the database against that of the text (task 3.2).
	var text int64
	if err := d.db.QueryRow(`SELECT (SELECT sum(length(CAST(title AS BLOB)) + length(CAST(body AS BLOB))) FROM nodes)
		+ (SELECT sum(length(CAST(tag AS BLOB))) FROM tags)`).Scan(&text); err != nil {
		t.Fatal(err)
	}
	t.Logf("database %d bytes, %d bytes when empty; text of the titles, bodies, names and tags %d bytes",
		d.size(t), empty, text)
}

// size is how large the database is, with what the WAL holds.
func (s *shop) size(t *testing.T) int64 {
	t.Helper()
	var n int64
	if err := s.db.QueryRow("SELECT page_count * page_size FROM pragma_page_count(), pragma_page_size()").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
