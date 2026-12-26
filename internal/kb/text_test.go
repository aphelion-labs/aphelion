package kb

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// post makes the call path of the hub with body, which is JSON text as a
// client sends it, and decodes the answer into res.
func (s *shop) post(t *testing.T, path, body string, res any) int {
	t.Helper()
	return s.serve(t, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)), res)
}

// ask makes the reading call path of the hub with the parameters v.
func (s *shop) ask(t *testing.T, path string, v url.Values, res any) int {
	t.Helper()
	return s.serve(t, httptest.NewRequest(http.MethodGet, path+"?"+v.Encode(), nil), res)
}

func (s *shop) serve(t *testing.T, req *http.Request, res any) int {
	t.Helper()
	rec := httptest.NewRecorder()
	s.kb.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &s.refusal); err != nil {
			t.Fatal(err)
		}
		return rec.Code
	}
	if err := json.Unmarshal(rec.Body.Bytes(), res); err != nil {
		t.Fatal(err)
	}
	return rec.Code
}

// strange are characters that FTS5, its tokenizer or JSON treat specially,
// each as JSON writes it: control characters, half of a surrogate pair,
// characters without a width or that turn the direction of the text, soft
// hyphens, marks without a letter, characters that no script uses, and the
// characters of FTS5's own syntax.
var strange = map[string]string{
	"NUL": `\u0000`, "start of heading": `\u0001`, "backspace": `\b`, "escape": `\u001b`, "delete": `\u007f`, "next line": `\u0085`,
	"first half of a pair": `\ud83d`, "second half of a pair": `\ude00`, "replacement": `\ufffd`,
	"soft hyphen": `\u00ad`, "zero-width space": `\u200b`, "zero-width joiner": `\u200d`, "byte order mark": `\ufeff`,
	"right to left": `\u202e`, "isolate": `\u2066`, "accent": `\u0301`, "enclosing circle": `\u20dd`,
	"private use": `\ue0b0`, "noncharacter": `\uffff`, "last character": `\udbff\udfff`,
	"quote": `\"`, "star": `*`, "apostrophe": `'`, "caret": `^`, "colon": `:`, "backslash": `\\`,
}

// Requirement "No text makes a call fail": every strange character, inside,
// before and after a word and alone, in every field and every query. What
// was written comes back as it was, and its other words are found.
func TestStrangeCharacters(t *testing.T) {
	s := newShop(t, false)
	folder, _ := json.Marshal(s.web)
	n := 0
	for name, c := range strange {
		n++
		word := fmt.Sprintf("tariff%d", n) // only this note holds it
		var char string
		if err := json.Unmarshal([]byte(`"`+c+`"`), &char); err != nil {
			t.Fatal(err)
		}
		// Names and tags with U+FFFD are refused with 400 (requirement "A
		// name that could stand for another one is refused").
		named := !strings.ContainsRune(char, '\uFFFD')
		text := strings.ReplaceAll("in_side _before after_ _ __ ", "_", c) + word
		body := fmt.Sprintf(`{"folder": %s, "agent": "claude%s", "session": "%ss", "source": "agent", "title": "%s", "body": "%s"`, folder, c, c, text, text)
		if named {
			body += strings.ReplaceAll(`, "tags": ["a_b", "x_"], "about": ["a_b", "_b", "b_"], "files": ["src/a_b.go"]`, "_", c)
		}
		var res WriteResult
		if code := s.post(t, "/kb/write", body+"}", &res); code != http.StatusOK {
			t.Errorf("write with %s: %d", name, code)
			continue
		}
		want := strings.ReplaceAll("in_side _before after_ _ __ ", "_", char) + word
		if res.Node.Title != want || res.Node.Body != want {
			t.Errorf("with %s the title came back as %q and the body as %q, want %q", name, res.Node.Title, res.Node.Body, want)
		}
		for _, q := range []string{"in_side", "_before", "after_", "_", "no_where", "in_sid", "_ tariff"} {
			q = strings.ReplaceAll(q, "_", char)
			for param, ok := range map[string]bool{
				"": true, "name": named && strings.TrimSpace(q) != "", "file": named && strings.TrimSpace(q) != "", "repository": named,
			} {
				v := url.Values{"folder": {s.web}, "q": {q}}
				if param != "" {
					v.Set(param, q)
				}
				var found SearchResult
				if code := s.ask(t, "/kb/search", v, &found); ok != (code == http.StatusOK) || code >= http.StatusInternalServerError {
					t.Errorf("search with %s as %q, %s: %d", name, q, param, code)
				}
			}
		}
		if got := s.find(t, char+word+char); len(got.Results) != 1 || got.Results[0].ID != res.Node.ID {
			t.Errorf("a search for the last word between %s finds %q, want the note", name, titles(got.Results))
		}
	}
}

// Requirement "No text makes a call fail", scenario "Pasted program output":
// what a program printed is stored as it is and found by its words, and so
// are bytes that are not text in a query.
func TestPastedOutput(t *testing.T) {
	s := newShop(t, false)
	out := "\x1b[1mELF\x1b[0m\x00\x01 build\x00id=7f3a \x00\x00 panic: runtime\x00error\r\n" +
		strings.Repeat("deadbeef", 5000) + "\n" + strings.Repeat("\u0301", 300) + "\n--- \"*()\" ---"
	res := s.write(t, WriteRequest{Folder: s.web, Title: "output of the crash", Body: out, Tags: []string{"core\x00dump"}, About: []string{"a\x00out"}})
	if got := s.get(t, s.web, res.Node.ID).Node.Body; got != out {
		t.Errorf("the body came back with %d bytes, want the %d written", len(got), len(out))
	}
	for _, q := range []string{"panic", "error", "runtime\x00error", "build\x00id", "runtime error", strings.Repeat("deadbeef", 5000)} {
		if got := s.find(t, q); got.WithAllWords != 1 || explained(got)[0] != strings.Fields(q)[0]+"=whole" {
			t.Errorf("search %.40q: %d with all words, %.80q", q, got.WithAllWords, explained(got))
		}
	}
	for _, name := range []string{"a\x00out", "a\x00ou"} {
		if got := s.search(t, SearchRequest{Q: []string{"crash"}, Name: name}); len(got.Results) != 1 {
			t.Errorf("narrowed to %q: %d results", name, len(got.Results))
		}
	}
	if got := s.find(t, "pan\xffic \xed\xa0\x80 crash"); len(got.Results) != 1 {
		t.Errorf("bytes that are not text in a query: %d results", len(got.Results))
	}
}

// Requirement "A refused call stores nothing and says why": only a call that
// stores something says that it stored nothing.
func TestRefusalOfARead(t *testing.T) {
	s := newShop(t, false)
	for _, v := range []url.Values{
		{"id": {"note-9"}},
		{"id": {"nine"}},
		{"name": {"Stripe"}},
		{"name": {"\uFFFD"}},
		{"file": {"\uFFFD"}},
		{"file": {" "}},
		{"id": {"note-9"}, "folder": {"shop-web"}},
		{"id": {"note-9"}, "folder": {s.web + "/gone"}},
	} {
		if !v.Has("folder") {
			v.Set("folder", s.web)
		}
		for _, path := range []string{"/kb/node", "/kb/neighbors"} {
			if code := s.ask(t, path, v, nil); code != http.StatusNotFound && code != http.StatusBadRequest || s.refusal["error"] == "" ||
				strings.Contains(s.refusal["error"], "saved") {
				t.Errorf("GET %s %v: %d %q", path, v, code, s.refusal["error"])
			}
		}
	}
	for param, bad := range map[string]string{"at": "yesterday", "repository": "\uFFFD", "name": " ", "folder": ""} {
		v := url.Values{"folder": {s.web}, "q": {"x"}}
		v.Set(param, bad)
		if param == "at" {
			v.Set("view", ViewAsOf)
		}
		if code := s.ask(t, "/kb/search", v, nil); code != http.StatusBadRequest || strings.Contains(s.refusal["error"], "saved") {
			t.Errorf("GET /kb/search with %s %q: %d %q", param, bad, code, s.refusal["error"])
		}
	}
	if code := s.post(t, "/kb/retract", `{"folder": "`+s.web+`", "agent": "a", "session": "s", "source": "agent", "node": "note-9"}`, nil); code != http.StatusNotFound ||
		s.refusal["error"] != "there is no node note-9. Nothing was saved." {
		t.Errorf("POST /kb/retract: %d %q", code, s.refusal["error"])
	}
}
