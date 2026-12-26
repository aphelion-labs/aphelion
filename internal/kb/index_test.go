package kb

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestCamelParts(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"getUserById":    "get User By Id",
		"DatePicker":     "Date Picker",
		"HTTPServer":     "HTTP Server",
		"parseHTTP":      "parse HTTP",
		"v2Sessions":     "v2 Sessions",
		"order_total":    "order_total",
		"lowercase":      "lowercase",
		"API":            "API",
		"productService": "product Service",
	} {
		if got := strings.Join(camelParts([]rune(in)), " "); got != want {
			t.Errorf("camelParts(%s) = %q, want %q", in, got, want)
		}
	}
}

// Each script of design.md of change 3, D5, and a mix of two scripts.
func TestScriptParts(t *testing.T) {
	t.Parallel()
	for in, want := range map[string][]string{
		"检索结果":    {"检索 索结 结果 果"},          // Han
		"头":       {"头"},                   // one character
		"ひらがな":    {"ひら らが がな な"},          // Hiragana
		"カタカナ":    {"カタ タカ カナ ナ"},          // Katakana
		"サーバー":    {"サー ーバ バー ー"},          // the long vowel mark joins the run
		"ภาษาไทย": {"ภา าษ ษา าไ ไท ทย ย"}, // Thai
		"ພາສາ":    {"ພາ າສ ສາ າ"},          // Lao
		"ខ្មែរ":   {"ខ្ ្ម មែ ែរ រ"},       // Khmer
		"မြန်":    {"မြ ြန န် ်"},          // Myanmar
		"APIの設計":  {"の設 設計 計", "API"},      // a change of script separates words
		"v2の設計":   {"の設 設計 計", "v2"},       // digits too
		"payment": nil,                     // a script with spaces
	} {
		if got := scriptParts([]rune(in)); !slices.Equal(got, want) {
			t.Errorf("scriptParts(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestHiddenText(t *testing.T) {
	t.Parallel()
	got := hiddenText("getUserById caches profiles", "see 检索结果", []string{"date-picker"},
		[]string{"src/components/DatePicker.tsx", "login flow"})
	for _, want := range []string{"src/components/DatePicker.tsx", "login flow", "get User By Id", "Date Picker", "检索 索结 结果 果"} {
		if !strings.Contains(got, want) {
			t.Errorf("hidden %q does not hold %q", got, want)
		}
	}
	if got := hiddenText("payment webhook", "plain text", nil, nil); got != "" {
		t.Errorf("hidden of plain text = %q, want nothing", got)
	}
}

// inTx runs f in a transaction of the shop's database and rolls it back.
func (s *shop) inTx(t *testing.T, f func(tx *sql.Tx)) {
	t.Helper()
	tx, err := s.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	f(tx)
}

// Words are folded by SQLite's own tokenizer, with their endings, in the
// order of the text (D5).
func TestTokens(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	s.inTx(t, func(tx *sql.Tx) {
		for in, want := range map[string][]string{
			"Connection connections CONNECT": {"connection", "connections", "connect"},
			"Café cafe naïve":                {"cafe", "cafe", "naive"},
			"src/login.ts order_total":       {"src", "login", "ts", "order", "total"},
			`"*()`:                           nil,
		} {
			got, err := tokens(context.Background(), tx, in)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, want) {
				t.Errorf("tokens(%q) = %q, want %q", in, got, want)
			}
		}
	})
}

// A large text leaves nothing behind that slows down the texts after it on
// the same connection, whether its call ends well or not (foldSlots).
func TestLargeTextLeavesNoTable(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	ctx := context.Background()
	var large strings.Builder
	for i := range foldSlots {
		fmt.Fprintf(&large, "w%d ", i)
	}
	for _, ends := range []string{"commit", "rollback"} {
		tx, err := s.db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		toks, err := tokens(ctx, tx, large.String())
		if err != nil || len(toks) != foldSlots || toks[7] != "w7" {
			t.Fatalf("%d words, %v; want %d in their order", len(toks), err, foldSlots)
		}
		if toks, err = tokens(ctx, tx, "a small text"); err != nil || !slices.Equal(toks, []string{"a", "small", "text"}) {
			t.Fatalf("%q, %v after a large text", toks, err)
		}
		if ends == "commit" {
			err = tx.Commit()
		} else {
			err = tx.Rollback()
		}
		if err != nil {
			t.Fatal(err)
		}
		if n := s.count(t, "temp.sqlite_schema WHERE name LIKE 'fold_large%'"); n != 0 {
			t.Errorf("%d tables of the large text after a %s", n, ends)
		}
	}
	// A call that is stopped in the middle undoes them.
	tx, err := s.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	stopped := errors.New("the caller left")
	if err := fold(ctx, tx, large.String(), func(string) error { return stopped }); !errors.Is(err, stopped) {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if n := s.count(t, "temp.sqlite_schema WHERE name LIKE 'fold_large%'"); n != 0 {
		t.Errorf("%d tables of the large text after a call that was stopped", n)
	}
}

// match returns the ids that the FTS5 query q finds in the index.
func (s *shop) match(t *testing.T, q string) []string {
	t.Helper()
	rows, err := s.db.Query("SELECT n.id, n.label FROM nodes_fts JOIN nodes n ON n.id = nodes_fts.rowid WHERE nodes_fts MATCH ? ORDER BY n.id", q)
	if err != nil {
		t.Fatalf("match %s: %v", q, err)
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var key int64
		var label string
		if err := rows.Scan(&key, &label); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, formatID(label, key))
	}
	return ids
}

// The index finds names by their parts and text without spaces by its
// pairs, and the words of a repository keep their endings; no answer holds
// the hidden column (task 3.2).
func TestIndex(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "")
	camel := s.write(t, WriteRequest{Folder: s.api, Title: "getUserById caches profiles", Body: "for a minute"}).Node.ID
	snake := s.note(t, s.api, "order_total is a number of cents")
	path := s.write(t, WriteRequest{Folder: s.web, Title: "the picker needs a locale", Files: []string{"src/components/DatePicker.tsx"}}).Node.ID
	ja := s.note(t, s.web, "検索結果は更新日時の新しい順に並べる")
	zh := s.note(t, s.web, "头像上传")
	mix := s.note(t, s.web, "APIの設計")
	thai := s.note(t, s.web, "ภาษาไทย")
	connection := s.note(t, s.api, "the connection drops")

	for q, want := range map[string][]string{
		`"get user"`:              {camel},
		`"user by id"`:            {camel},
		`"order total"`:           {snake},
		`picker`:                  {path},
		`"components datepicker"`: {path},
		`"date picker"`:           {path},
		`"検索 索結 結果"`:              {ja},
		`"並べ べる"`:                 {ja},
		`像*`:                      {zh},
		`api`:                     {mix},
		`"の設 設計"`:                 {mix},
		`"ภา าษ"`:                 {thai},
		`connect`:                 {connection},
	} {
		got := s.match(t, q)
		got = slices.DeleteFunc(got, func(id string) bool { return strings.HasPrefix(id, "thing-") })
		if !slices.Equal(got, want) {
			t.Errorf("match %s = %q, want %q", q, got, want)
		}
	}

	var words []string
	rows, err := s.db.Query("SELECT word FROM words")
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var w string
		if err := rows.Scan(&w); err != nil {
			t.Fatal(err)
		}
		words = append(words, w)
	}
	_ = rows.Close()
	for _, w := range []string{"connection", "getuserbyid", "user", "datepicker", "picker", "検索", "api"} {
		if !slices.Contains(words, w) {
			t.Errorf("words lack %q", w)
		}
	}
	if slices.Contains(words, "connect") {
		t.Error("words hold connect, a word without its ending")
	}

	for _, id := range []string{camel, path, ja} {
		b, err := json.Marshal(s.get(t, s.web, id))
		if err != nil {
			t.Fatal(err)
		}
		for _, hidden := range []string{"get User By Id", "Date Picker", "検索 索結", "hidden"} {
			if strings.Contains(string(b), hidden) {
				t.Errorf("get %s answers %q of the hidden column: %s", id, hidden, b)
			}
		}
	}
}
