package kb

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// search runs req from shop-web unless it names a folder, and fails the test
// if it is refused.
func (s *shop) search(t *testing.T, req SearchRequest) SearchResult {
	t.Helper()
	if req.Folder == "" {
		req.Folder = s.web
	}
	res, err := s.kb.Search(context.Background(), req)
	if err != nil {
		t.Fatalf("search %+v: %v", req, err)
	}
	return res
}

// find searches for the phrasings q from shop-web.
func (s *shop) find(t *testing.T, q ...string) SearchResult {
	t.Helper()
	return s.search(t, SearchRequest{Q: q})
}

// titles returns the title of each result, or the name of a thing.
func titles[R interface{ title() string }](rs []R) []string {
	out := []string{}
	for _, r := range rs {
		out = append(out, r.title())
	}
	return out
}

func (r Result) title() string       { return r.Title + r.Name }
func (r HiddenResult) title() string { return r.Title + r.Name }

// explained returns how each word of every phrasing was found, as word=step
// or word=step(as ...).
func explained(res SearchResult) []string {
	var out []string
	for _, p := range res.Words {
		for _, w := range p.Words {
			s := w.Word + "=" + w.Found
			if len(w.As) > 0 {
				s += "(" + strings.Join(w.As, " ") + ")"
			}
			out = append(out, s)
		}
	}
	return out
}

// stepCase is a search in a shop that holds notes, written from shop-web,
// and what it finds: the titles of the results in order, how each word was
// found, and how many results hold all the words.
type stepCase struct {
	name  string
	notes []WriteRequest
	q     string
	want  []string
	words []string
	full  int
}

func runSteps(t *testing.T, cases []stepCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := newShop(t, false)
			for _, n := range c.notes {
				n.Folder = s.web
				s.write(t, n)
			}
			res := s.find(t, c.q)
			if got := titles(res.Results); !reflect.DeepEqual(got, c.want) {
				t.Errorf("results %q, want %q", got, c.want)
			}
			if got := explained(res); !reflect.DeepEqual(got, c.words) {
				t.Errorf("words %q, want %q", got, c.words)
			}
			if res.WithAllWords != c.full {
				t.Errorf("%d results hold all the words, want %d", res.WithAllWords, c.full)
			}
		})
	}
}

func titled(titles ...string) []WriteRequest {
	var out []WriteRequest
	for _, t := range titles {
		out = append(out, WriteRequest{Title: t})
	}
	return out
}

// Requirement "Each word is looked up in steps", every scenario.
func TestStepsForEachWord(t *testing.T) {
	t.Parallel()
	runSteps(t, []stepCase{
		{
			name: "English ending", notes: titled("the lease expires after 30 minutes"), q: "leases expired",
			want: []string{"the lease expires after 30 minutes"}, words: []string{"leases=whole", "expired=whole"}, full: 1,
		},
		{
			name: "beginning of a word", notes: titled("the invoices are created at night"), q: "invoi",
			want: []string{"the invoices are created at night"}, words: []string{"invoi=beginning(invoices)"}, full: 1,
		},
		{
			name: "typo", notes: titled("newsletter goes out on Tuesday"), q: "newsleter tuesday",
			want: []string{"newsletter goes out on Tuesday"}, words: []string{"newsleter=slip(newsletter)", "tuesday=whole"}, full: 1,
		},
		{
			name: "swapped letters", notes: titled("the upload needs a presigned link"), q: "presinged",
			want: []string{"the upload needs a presigned link"}, words: []string{"presinged=slip(presigned)"}, full: 1,
		},
		{
			name: "accent, asked without", notes: titled("the café opens at eight", "the cafe closes at six"), q: "cafe",
			want: []string{"the café opens at eight", "the cafe closes at six"}, words: []string{"cafe=whole"}, full: 2,
		},
		{
			name: "accent, asked with", notes: titled("the café opens at eight", "the cafe closes at six"), q: "café",
			want: []string{"the café opens at eight", "the cafe closes at six"}, words: []string{"café=whole"}, full: 2,
		},
		{
			name: "exact word wins", notes: titled("the cart keeps a lease", "workers leave at five"), q: "lease",
			want: []string{"the cart keeps a lease"}, words: []string{"lease=whole"}, full: 1,
		},
		{
			name: "only the last part of a name is unfinished", notes: titled("clean_response strips the headers"), q: "clean_resp",
			want: []string{"clean_response strips the headers"}, words: []string{"clean_resp=beginning(response)"}, full: 1,
		},
		{
			name: "each part of a name looked up by itself", notes: titled("clean_response strips the headers"), q: "resp_clean",
			want: []string{"clean_response strips the headers"}, words: []string{"resp_clean=parts(response clean)"}, full: 1,
		},
	})
}

// Requirement "Each word is looked up in steps", scenarios "Typo in the
// singular of a plural", "Typo in a plural" and "Typo in another form": a
// slip counts between the forms of a word. Which form was typed decides how
// much it may lose, so that no other word is found.
func TestSlipBetweenForms(t *testing.T) {
	t.Parallel()
	found := func(typed, title, as string) stepCase {
		return stepCase{
			name: typed + " finds " + as, notes: titled(title), q: typed,
			want: []string{title}, words: []string{typed + "=slip(" + as + ")"}, full: 1,
		}
	}
	none := func(typed, title string) stepCase {
		return stepCase{name: typed + " does not find " + title, notes: titled(title), q: typed, want: []string{}, words: []string{typed + "=none"}}
	}
	runSteps(t, []stepCase{
		// The note's word without its plural ending.
		found("sesion", "sessions expire at night", "sessions"),
		found("databse", "two databases on one disk", "databases"),
		found("qurey", "slow queries are logged", "queries"),
		found("procss", "the processes share a socket", "processes"),
		// The typed word without a plural s.
		found("sesions", "the session expires at night", "session"),
		found("invoces", "an invoice has a number", "invoice"),
		// The note's word without -ing or -ed.
		found("deplyo", "deploying takes an hour", "deploying"),
		found("migrte", "migrating keeps the rows", "migrating"),
		found("sotp", "stopping the daemon", "stopping"),
		found("deplyo", "it is deployed at night", "deployed"),
		found("migrte", "the rows are migrated", "migrated"),
		found("sotp", "the daemon stopped", "stopped"),
		found("retyr", "the call is retried", "retried"),
		// Two words with a slip and the same ending, as before.
		found("sesions", "sessions expire at night", "sessions"),
		found("deploiyng", "deploying takes an hour", "deploying"),
		// Words that only look like a form of another one.
		none("greed", "agree"),
		none("boring", "the bot"),
		none("soundness", "found"),
		none("glass", "glad"),
		// What an ending leaves is a word of two characters.
		none("ids", "ip"),
		none("nda", "ads"),
		// Digits are not touched in any form.
		none("8081", "the 8080s"),
		none("h265s", "h264"),
	})
}

// Requirement "A looser step never changes a number", both scenarios.
func TestNumbersAreNotChanged(t *testing.T) {
	t.Parallel()
	port := titled("the test server listens on port 8080")
	version := titled("needs version 1.27")
	runSteps(t, []stepCase{
		{name: "another port", notes: port, q: "8081", want: []string{}, words: []string{"8081=none"}},
		{name: "a digit less", notes: port, q: "808", want: []string{}, words: []string{"808=none"}},
		{
			name: "port and another number", notes: port, q: "port 8081",
			want: []string{"the test server listens on port 8080"}, words: []string{"port=whole", "8081=none"},
		},
		{name: "another version", notes: version, q: "1.2", want: []string{}, words: []string{"1.2=none"}},
		{name: "the version", notes: version, q: "1.27", want: []string{"needs version 1.27"}, words: []string{"1.27=whole"}, full: 1},
		{name: "a date", notes: titled("released on 2026-12-24"), q: "2026-12-25", want: []string{}, words: []string{"2026-12-25=none"}},
		{
			name: "a letter added to a number", notes: titled("the room number 42b"), q: "42",
			want: []string{"the room number 42b"}, words: []string{"42=beginning(42b)"}, full: 1,
		},
	})
}

// Requirement "Very short words are not guessed", both scenarios.
func TestShortWords(t *testing.T) {
	t.Parallel()
	runSteps(t, []stepCase{
		{name: "two characters", notes: titled("written in go"), q: "gp", want: []string{}, words: []string{"gp=none"}},
		{
			name: "one character", notes: titled("The plots are made with R", "Restart the server"), q: "R",
			want: []string{"The plots are made with R"}, words: []string{"R=whole"}, full: 1,
		},
		{name: "two characters begin a word", notes: titled("written in go"), q: "wr", want: []string{"written in go"}, words: []string{"wr=beginning(written)"}, full: 1},
	})
}

// Requirement "Names and paths are found by their parts", every scenario.
func TestNamesByParts(t *testing.T) {
	t.Parallel()
	picker := []WriteRequest{{Title: "breaks in Safari", Files: []string{"src/components/DatePicker.tsx"}}}
	user := titled("getUserById caches profiles")
	runSteps(t, []stepCase{
		{name: "file name", notes: picker, q: "DatePicker.tsx", want: []string{"breaks in Safari"}, words: []string{"DatePicker.tsx=whole"}, full: 1},
		{name: "part of a file name", notes: picker, q: "picker", want: []string{"breaks in Safari"}, words: []string{"picker=whole"}, full: 1},
		{
			name: "folders and the beginning of a name", notes: picker, q: "components/date",
			want: []string{"breaks in Safari"}, words: []string{"components/date=beginning(datepicker)"}, full: 1,
		},
		{name: "part of an identifier", notes: user, q: "getUser", want: []string{"getUserById caches profiles"}, words: []string{"getUser=whole"}, full: 1},
		{
			name: "words of an identifier", notes: user, q: "user profiles",
			want: []string{"getUserById caches profiles"}, words: []string{"user=whole", "profiles=whole"}, full: 1,
		},
		{
			name: "other way to write a name", notes: titled("order_total is a number of cents"), q: "orderTotal",
			want: []string{"order_total is a number of cents"}, words: []string{"orderTotal=whole"}, full: 1,
		},
		{
			name: "typo inside a name", notes: []WriteRequest{{Title: "one query for each row", Files: []string{"productService.ts"}}},
			q: "produtcService.ts", want: []string{"one query for each row"},
			words: []string{"produtcService.ts=parts(product Service ts)"}, full: 1,
		},
	})
}

// Requirement "Text without spaces between words is found", every
// scenario, and two scripts in one word.
func TestTextWithoutSpaces(t *testing.T) {
	t.Parallel()
	japanese := titled("検索結果は更新日時の新しい順に並べる")
	runSteps(t, []stepCase{
		{
			name: "query in Japanese", notes: japanese, q: "検索結果 並べる",
			want: []string{"検索結果は更新日時の新しい順に並べる"}, words: []string{"検索結果=whole", "並べる=whole"}, full: 1,
		},
		{
			name: "question in Japanese without spaces", notes: japanese, q: "検索結果はどの順に並べるか",
			want:  []string{"検索結果は更新日時の新しい順に並べる"},
			words: []string{"検索結果はどの順に並べるか=parts(検索 索結 結果 果は 順に に並 並べ べる)"},
		},
		{name: "one Chinese character", notes: titled("头像上传"), q: "像", want: []string{"头像上传"}, words: []string{"像=whole"}, full: 1},
		{name: "a Chinese word", notes: titled("头像上传"), q: "上传", want: []string{"头像上传"}, words: []string{"上传=whole"}, full: 1},
		{name: "Latin in Japanese", notes: titled("APIの設計"), q: "API", want: []string{"APIの設計"}, words: []string{"API=whole"}, full: 1},
		{name: "Thai", notes: titled("ค้นหาข้อความ"), q: "ข้อความ", want: []string{"ค้นหาข้อความ"}, words: []string{"ข้อความ=whole"}, full: 1},
	})
}

func TestOneSlip(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"sesion", "session", true},
		{"session", "sesion", true},
		{"presinged", "presigned", true},
		{"newsleter", "newsletter", true},
		{"leave", "lease", true},
		{"lease", "lease", false},
		{"lease", "leases", true},
		{"lease", "please", true},
		{"lease", "pleases", false},
		{"abcd", "badc", false},
		{"8081", "8080", false},
		{"v8080", "v808", false},
		{"8a", "a8", false},
		{"port8", "prot8", true},
	} {
		if got := oneSlip([]rune(c.a), []rune(c.b)); got != c.want {
			t.Errorf("oneSlip(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

// The list of common words is the 65 of D5 (draft ADR 0030).
func TestCommonWords(t *testing.T) {
	t.Parallel()
	if len(commonWords) != 65 {
		t.Errorf("%d common words, want the 65 of ADR 0030", len(commonWords))
	}
	for w, want := range map[string]bool{
		"the": true, "The": true, "what's": true, "doesn't": true, "can't": true, "it’s": true,
		"R": false, "C": false, "payment": false, "user's": false,
	} {
		if got := isCommon(w); got != want {
			t.Errorf("isCommon(%q) = %v, want %v", w, got, want)
		}
	}
}

// Requirement "Notes with all the words come first", both scenarios.
func TestAllWordsFirst(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	s.write(t, WriteRequest{Folder: s.web, Title: "payment payment payment", Body: "the payment page shows the payment " + strings.Repeat("payment ", 20)})
	s.write(t, WriteRequest{Folder: s.web, Title: "the payment webhook", Body: strings.Repeat("and more words ", 30)})
	res := s.search(t, SearchRequest{Q: []string{"payment webhook"}, Count: 10})
	if got := titles(res.Results); !reflect.DeepEqual(got, []string{"the payment webhook", "payment payment payment"}) {
		t.Fatalf("results %q", got)
	}
	if m := res.Results[0].Missing; len(m) != 0 {
		t.Errorf("the first result misses %q", m)
	}
	if m := res.Results[1].Missing; !reflect.DeepEqual(m, []string{"webhook"}) {
		t.Errorf("the second result misses %q, want webhook", m)
	}
	if res.Matches != 2 || res.WithAllWords != 1 || len(res.Next) != 0 {
		t.Errorf("matches %d, with all words %d, next %q", res.Matches, res.WithAllWords, res.Next)
	}

	s = newShop(t, false)
	s.note(t, s.web, "payment page")
	s.note(t, s.web, "refund form")
	res = s.find(t, "payment refund")
	if got := titles(res.Results); len(got) != 2 || res.WithAllWords != 0 {
		t.Fatalf("results %q, %d with all words", got, res.WithAllWords)
	}
	if len(res.Next) != 1 || !strings.Contains(res.Next[0], "No note holds all the words, so these are only partial matches") {
		t.Errorf("next %q does not say that these are partial matches", res.Next)
	}
}

// Requirement "Word order, age and use do not count", both scenarios.
func TestOrderAgeAndUse(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	s.note(t, s.web, "locale missing breaks the date picker in Safari")
	if res := s.find(t, "Safari picker locale"); res.WithAllWords != 1 || len(res.Results) != 1 {
		t.Errorf("word order: %+v", res)
	}
	s.clock.set(t, "2025-10-01T09:00:00Z")
	dec := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "checkout retries a declined card once"}).Node.ID
	s.clock.set(t, "2026-10-01T09:00:00Z")
	note := s.write(t, WriteRequest{Folder: s.web, Title: "card brands we accept"}).Node.ID
	for range 3 { // reading a node changes nothing
		s.get(t, s.web, note)
	}
	res := s.search(t, SearchRequest{Q: []string{"declined card retries"}, Count: 10})
	if len(res.Results) != 2 || res.Results[0].ID != dec || res.Results[1].ID != note {
		t.Errorf("results %+v, want %s before %s", titles(res.Results), dec, note)
	}
}

// Requirement "The answer says how each word was found", both scenarios.
func TestWordsOfTheAnswer(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	s.note(t, s.web, "newsletter goes out on Tuesday")
	if got := explained(s.find(t, "newsleter tuesday")); !reflect.DeepEqual(got, []string{"newsleter=slip(newsletter)", "tuesday=whole"}) {
		t.Errorf("words %q", got)
	}
	s.note(t, s.web, "checkout keeps the cart")
	res := s.find(t, "checkout kubernetes")
	if got := explained(res); !reflect.DeepEqual(got, []string{"checkout=whole", "kubernetes=none"}) {
		t.Errorf("words %q", got)
	}
	if got := titles(res.Results); !reflect.DeepEqual(got, []string{"checkout keeps the cart"}) || res.WithAllWords != 0 {
		t.Errorf("results %q, %d with all words", got, res.WithAllWords)
	}
	// A word used instead is named only as far as the results hold it.
	s.note(t, s.web, "newsletters are sent in bulk")
	res = s.search(t, SearchRequest{Q: []string{"newsleter tuesday"}, Count: 1})
	if got := explained(res); !reflect.DeepEqual(got, []string{"newsleter=slip(newsletter)", "tuesday=whole"}) {
		t.Errorf("words %q", got)
	}
	res = s.search(t, SearchRequest{Q: []string{"newsleters"}})
	if got := explained(res); !reflect.DeepEqual(got, []string{"newsleters=slip(newsletters)"}) {
		t.Errorf("words %q", got)
	}
}

// Requirement "Common English words are left out of the query", both
// scenarios.
func TestCommonWordsLeftOut(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	s.note(t, s.web, "payment webhook must be safe to repeat")
	res := s.find(t, "what's the payment webhook?")
	if res.WithAllWords != 1 || len(res.Results) != 1 {
		t.Errorf("results %q, %d with all words", titles(res.Results), res.WithAllWords)
	}
	if got := explained(res); !reflect.DeepEqual(got, []string{"what's=common", "the=common", "payment=whole", "webhook=whole"}) {
		t.Errorf("words %q", got)
	}
	res = s.find(t, "how to do it")
	if len(res.Results) != 0 || res.Matches != 0 {
		t.Errorf("results %q", titles(res.Results))
	}
	if len(res.Next) != 1 || !strings.Contains(res.Next[0], "only common words") {
		t.Errorf("next %q does not say that the query holds only common words", res.Next)
	}
}

// Requirement "No query can break the search", both scenarios (AC7).
func TestNoQueryBreaksTheSearch(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	s.note(t, s.web, `a b x y "quoted" NEAR(a b) col:term prefix* ^start {a b} -x +y AND OR NOT`)
	for _, q := range []string{
		`"unterminated`, "NEAR(a b)", "a AND OR NOT b", "col:term", "prefix*", "^start", "(a OR b", "{a b}", "-x +y",
		`*()"`, `""`, "", "   ", `a"b`, "NEAR", "AND", "x:", "*", "\x00", "a\u0301",
	} {
		if _, err := s.kb.Search(context.Background(), SearchRequest{Folder: s.web, Q: []string{q}}); err != nil {
			t.Errorf("search %q: %v", q, err)
		}
	}
	res := s.find(t, `*()"`)
	if len(res.Results) != 0 || res.Matches != 0 {
		t.Errorf("only punctuation found %q", titles(res.Results))
	}
}

// Requirement "A result shows what contradicts it", both scenarios.
func TestContradictedBy(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	ctx := context.Background()
	n8 := s.note(t, s.web, "tax is rounded per line")
	n11 := s.note(t, s.web, "rounding happens once per order")
	if _, err := s.kb.Link(ctx, LinkRequest{Folder: s.web, Caller: claude, From: n11, Label: Contradicts, To: n8}); err != nil {
		t.Fatal(err)
	}
	res := s.find(t, "tax line")
	want := []NodeRef{{ID: n11, Title: "rounding happens once per order"}}
	if len(res.Results) != 1 || res.Results[0].ID != n8 || !reflect.DeepEqual(res.Results[0].ContradictedBy, want) {
		t.Fatalf("results %+v", res.Results)
	}
	if got := s.find(t, "happens once").Results; len(got) != 1 || got[0].ContradictedBy[0].ID != n8 {
		t.Errorf("the link counts in both directions: %+v", got)
	}
	if _, err := s.kb.Retract(ctx, RetractRequest{Folder: s.web, Caller: claude, Node: n11}); err != nil {
		t.Fatal(err)
	}
	if got := s.find(t, "tax line").Results; len(got) != 1 || len(got[0].ContradictedBy) != 0 {
		t.Errorf("a retracted node still contradicts: %+v", got)
	}
}

// A result names its repository, labels, tags with # and the things it is
// about, and never what the index keeps for itself (requirement "Names and
// paths are found by their parts").
func TestResultFields(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	w := s.write(t, WriteRequest{
		Folder: s.web, Label: Decision, Title: "sessions expire after an hour", Body: "getUserById reads them",
		Tags: []string{"auth"}, Files: []string{"src/routes/session.ts"},
	})
	res := s.find(t, "routes expire")
	if len(res.Results) != 1 {
		t.Fatalf("results %+v", res.Results)
	}
	r := res.Results[0]
	thing := things(w)[0]
	want := Result{
		ID: w.Node.ID, Label: Decision, Tags: []string{"#auth"}, Repository: "shop-web",
		Title: "sessions expire after an hour", Body: "getUserById reads them",
		About: []NodeRef{{ID: thing.ID, Name: "src/routes/session.ts"}}, Missing: []string{}, ContradictedBy: []NodeRef{},
		key: r.key,
	}
	if !reflect.DeepEqual(r, want) {
		t.Errorf("result\n%+v, want\n%+v", r, want)
	}
	if res.Project != s.web {
		t.Errorf("project %q, want the folder %s of a repository in no project", res.Project, s.web)
	}
	if b := fmt.Sprintf("%+v", res); strings.Contains(b, "get User By Id") {
		t.Errorf("the answer holds the hidden column: %s", b)
	}
}
