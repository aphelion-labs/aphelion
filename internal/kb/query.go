package kb

import (
	"context"
	"database/sql"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// How a query is looked up, word by word (design.md of change 3, D5; draft
// ADR 0030; owner decision 10, issue #3, 2026-12-25). Each word takes the
// first step that finds it in a node of the project: whole, beginning, slip,
// parts. Whatever a looser step finds is looked up as whole words, so a
// phrasing ends in FTS5 expressions over nodes_fts.

// commonWords are left out of a query, so that they do not count as words a
// node lacks: the 65 words of PoC 03 (owner decision 9, issue #3,
// 2026-12-25; draft ADR 0030; D5, "Common words"; requirement "Common
// English words are left out of the query").
var commonWords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`a an and are as at be but by can do does for from has have how if in into is
		it its may no not of on only or so than that the their then there these this to was we were what when where
		which while who why will with without you your our any all also use used using via vs per`) {
		m[w] = true
	}
	return m
}()

// The shortest words that a looser step may change (D5, "One slip and short
// words"; requirement "Very short words are not guessed"). A word of one
// character is looked up whole only, because every word begins with some
// letter. A word of two characters gets no slip, because one slip is half of
// it and what is left does not say which word was meant.
const (
	minLooser = 2
	minSlip   = 3
)

// The steps by which a word of a query was found, as an answer names them
// (requirement "The answer says how each word was found"). Common words are
// left out, and a word in no node is none.
const (
	FoundWhole     = "whole"
	FoundBeginning = "beginning"
	FoundSlip      = "slip"
	FoundParts     = "parts"
	FoundNone      = "none"
	FoundCommon    = "common"
)

// alt is a word that a step found for a word of the query, and the
// expression that finds it.
type alt struct {
	word, expr string
}

// queryWord is a word of a phrasing and how it was found. A node holds it
// when the word is complete, which only a found part can spoil, and the node
// matches every one of terms: one term for each found part, else one.
type queryWord struct {
	word     string
	found    string
	terms    []string
	alts     []alt // what was used; for parts, that of each part
	complete bool
}

// looked reports whether the word takes part in the query: it is no common
// word.
func (w queryWord) looked() bool { return w.found != FoundCommon }

// phrasing is one phrasing of a query, looked up word by word.
type phrasing struct {
	q     string
	words []queryWord
}

// finder looks words up in the nodes of one project, and in things only if
// things is set, leaving out the nodes except: what a call wrote is not
// similar to itself. Every query runs in the call's transaction.
type finder struct {
	tx      *sql.Tx
	project string
	things  bool
	except  []int64
}

// checks reports whether a word of the table words has to be found in a
// node: the table holds the words of every node of the project, also of
// those that the finder leaves out.
func (f finder) checks() bool { return f.things || len(f.except) > 0 }

// phrasing splits q at white space, trims the punctuation of each word,
// drops repeated words and common ones, and looks up every other word (D5,
// "How a query runs", step 1).
func (f finder) phrasing(ctx context.Context, q string) (phrasing, error) {
	p := phrasing{q: q}
	for _, w := range queryWords(q) {
		if isCommon(w) {
			p.words = append(p.words, queryWord{word: w, found: FoundCommon})
			continue
		}
		qw, err := f.word(ctx, w)
		if err != nil {
			return phrasing{}, err
		}
		p.words = append(p.words, qw)
	}
	return p, nil
}

// queryWords splits q at white space, trims the punctuation of each word and
// drops repeated words, whatever their capital letters.
func queryWords(q string) []string {
	var out []string
	seen := map[string]bool{}
	for _, raw := range strings.Fields(q) {
		w := strings.TrimFunc(raw, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
		})
		if w != "" && !seen[strings.ToLower(w)] {
			seen[strings.ToLower(w)] = true
			out = append(out, w)
		}
	}
	return out
}

// isCommon reports whether w is a common word; for this an ending with an
// apostrophe is cut off, as in what's and doesn't (D5).
func isCommon(w string) bool {
	low := strings.ToLower(w)
	forms := []string{low}
	for _, nt := range []string{"n't", "n’t"} {
		if s, ok := strings.CutSuffix(low, nt); ok {
			forms = append(forms, s)
		}
	}
	if i := strings.LastIndexAny(low, "'’"); i > 0 {
		forms = append(forms, low[:i])
	}
	return slices.ContainsFunc(forms, func(s string) bool { return commonWords[s] })
}

// word looks up one word of a query: the first of whole, beginning and slip
// that finds it, else its parts, each looked up by those steps and taking
// its place as words of the query.
func (f finder) word(ctx context.Context, w string) (queryWord, error) {
	found, expr, alts, err := f.step(ctx, w, true)
	if err != nil || found != "" {
		return queryWord{word: w, found: found, terms: []string{expr}, alts: alts, complete: true}, err
	}
	qw := queryWord{word: w, found: FoundNone}
	parts := partsOf(w)
	if len(parts) < 2 || allNumbers(parts) {
		return qw, nil
	}
	complete := true
	for _, p := range parts {
		found, expr, alts, err := f.step(ctx, p, true)
		if err != nil {
			return queryWord{}, err
		}
		if found == "" {
			complete = false
			continue
		}
		qw.terms = append(qw.terms, expr)
		qw.alts = append(qw.alts, alts...)
	}
	if len(qw.terms) > 0 {
		qw.found, qw.complete = FoundParts, complete
	}
	return qw, nil
}

// step returns the first of the steps whole, beginning and, if slip is set,
// slip that finds w in the project, the expression that stands for w, and
// the words it used; found is "" when none does. A looser step leaves a word
// of a script without spaces alone, which its pairs find whole.
func (f finder) step(ctx context.Context, w string, slip bool) (found, expr string, alts []alt, err error) {
	toks, err := tokens(ctx, f.tx, w)
	if err != nil || len(toks) == 0 {
		return "", "", nil, err
	}
	expr = strings.Join(wholeForms(w), " OR ")
	if ok, err := f.exists(ctx, expr); err != nil || ok {
		return orEmpty(ok, FoundWhole), expr, []alt{{w, expr}}, err
	}
	if slices.ContainsFunc([]rune(w), isNoSpace) {
		return "", "", nil, nil
	}
	if alts, err = f.beginnings(ctx, toks); err != nil || len(alts) > 0 {
		return orEmpty(len(alts) > 0, FoundBeginning), joinAlts(alts), alts, err
	}
	if !slip || len(toks) > 1 {
		return "", "", nil, nil
	}
	alts, err = f.slips(ctx, toks[0])
	return orEmpty(len(alts) > 0, FoundSlip), joinAlts(alts), alts, err
}

func orEmpty(ok bool, s string) string {
	if ok {
		return s
	}
	return ""
}

func joinAlts(alts []alt) string {
	exprs := make([]string, len(alts))
	for i, a := range alts {
		exprs[i] = a.expr
	}
	return strings.Join(exprs, " OR ")
}

// wholeForms are the FTS5 phrases that find w whole: w itself, its parts in
// camel case next to each other, and, for a run of a script without spaces,
// its pairs of characters next to each other, or one character as the
// beginning of a pair (D5).
func wholeForms(w string) []string {
	forms := []string{phrase(w)}
	var camel []string
	for _, piece := range words(w) {
		camel = append(camel, camelParts(piece)...)
	}
	if len(camel) > len(words(w)) {
		forms = append(forms, phrase(strings.Join(camel, " ")))
	}
	if r := []rune(w); isRun(r) {
		if len(r) >= pair {
			forms = append(forms, phrase(strings.Join(pairsOf(r), " ")))
		} else {
			forms = append(forms, phrase(w)+"*")
		}
	}
	return forms
}

// isRun reports whether w is one run of a script without spaces.
func isRun(w []rune) bool {
	s := segments(w)
	return len(s) == 1 && s[0].run
}

// phrase quotes s as an FTS5 phrase, so that every character of a query is
// text and never FTS5 syntax (requirement "No query can break the search").
// FTS5 ends an expression at a NUL, also inside quotes (fts5ExprGetToken in
// fts5_expr.c). To the tokenizer a NUL only separates words, as a space does.
func phrase(s string) string { return `"` + phraseEscapes.Replace(s) + `"` }

var phraseEscapes = strings.NewReplacer(`"`, `""`, "\x00", " ")

// beginnings returns the words of the project that begin with the last of
// toks, each as a phrase after the others: in a name of several parts only
// the last part may be unfinished. A last part of one character is not
// guessed, and a number gets no digit added (requirements "Very short words
// are not guessed" and "A looser step never changes a number").
func (f finder) beginnings(ctx context.Context, toks []string) ([]alt, error) {
	last, head := toks[len(toks)-1], toks[:len(toks)-1]
	if utf8.RuneCountInString(last) < minLooser {
		return nil, nil
	}
	cands, err := column(ctx, f.tx, `SELECT DISTINCT word FROM words WHERE word > ? AND word < ?
		AND repository_id IN (SELECT id FROM repositories WHERE project = ?) ORDER BY word`,
		last, last+string(utf8.MaxRune), f.project)
	if err != nil {
		return nil, err
	}
	lastDigit := endsInDigit(last)
	var alts []alt
	for _, c := range cands {
		if next, _ := utf8.DecodeRuneInString(c[len(last):]); lastDigit && unicode.IsDigit(next) {
			continue
		}
		a := alt{c, phrase(strings.Join(append(slices.Clone(head), c), " "))}
		// A word of the table is in a node of the project; with other
		// parts before it, or in some nodes only, the node has to be found.
		if len(head) > 0 || f.checks() {
			ok, err := f.exists(ctx, a.expr)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
		}
		alts = append(alts, a)
	}
	return alts, nil
}

func endsInDigit(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return unicode.IsDigit(r)
}

// slips returns the words of the project that are one slip away from w
// (D5). A word of the project also counts without its plural, -ing or -ed
// ending, and w without a plural s, so that a slip in one form of a word
// finds the others. w loses no more than that: greed without -ed would be a
// slip away from are, and boring without -ing from bot. A form is left out
// where the project holds the word that is meant as it stands, because that
// one, looked up whole, finds its forms too.
func (f finder) slips(ctx context.Context, w string) ([]alt, error) {
	n := utf8.RuneCountInString(w)
	if n < minSlip {
		return nil, nil
	}
	rw := []rune(w)
	single, plural := pluralS.cut(w)
	cands, err := column(ctx, f.tx, `SELECT DISTINCT word FROM words WHERE length(word) BETWEEN ? AND ?
		AND repository_id IN (SELECT id FROM repositories WHERE project = ?) ORDER BY word`,
		n-1-len(pluralS.end), n+1+longestEnding, f.project)
	if err != nil {
		return nil, err
	}
	held := func(c string) bool {
		_, ok := slices.BinarySearch(cands, c)
		return ok
	}
	var alts []alt
	for _, c := range cands {
		if oneSlip(rw, []rune(c)) ||
			(plural && oneSlip([]rune(single), []rune(c)) && !held(c+pluralS.end)) ||
			slices.ContainsFunc(withoutEnding(c), func(b string) bool { return oneSlip(rw, []rune(b)) && !held(b) }) {
			a := alt{c, phrase(c)}
			if f.checks() {
				ok, err := f.exists(ctx, a.expr)
				if err != nil {
					return nil, err
				}
				if !ok {
					continue
				}
			}
			alts = append(alts, a)
		}
	}
	return alts, nil
}

// ending is a way in which English writes the plural, -ing or -ed form of a
// word, and what the word has instead of it: queries is a form of query, and
// migrated of migrate. In doubled ones the letter before may be a second one
// that the word does not have, as in stopped.
type ending struct {
	end, instead string
	doubled      bool
}

// pluralS is the one ending that a typed word may lose too.
var pluralS = ending{end: "s"}

// endings are those that a word of a note may lose (D5; draft ADR 0030;
// requirement "Each word is looked up in steps").
var endings = []ending{
	pluralS, {end: "ies", instead: "y"},
	{end: "ses", instead: "s"}, {end: "xes", instead: "x"}, {end: "zes", instead: "z"}, {end: "hes", instead: "h"},
	{end: "ied", instead: "y"}, {end: "ed", instead: "e"}, {end: "ed", doubled: true},
	{end: "ing", instead: "e"}, {end: "ing", doubled: true},
}

// longestEnding is how many characters longer than the word its longest form
// in endings is: a doubled letter and -ing.
const longestEnding = 1 + len("ing")

// cut returns the word of which w is the form with e, if w ends like it and
// at least minSlip characters are left. The s of glass is no ending.
func (e ending) cut(w string) (string, bool) {
	b, ok := strings.CutSuffix(w, e.end)
	if !ok || (e == pluralS && strings.HasSuffix(b, e.end)) {
		return "", false
	}
	b += e.instead
	return b, utf8.RuneCountInString(b) >= minSlip
}

// withoutEnding returns every word of which w may be a plural, -ing or -ed
// form.
func withoutEnding(w string) []string {
	var out []string
	for _, e := range endings {
		b, ok := e.cut(w)
		if !ok {
			continue
		}
		out = append(out, b)
		last, size := utf8.DecodeLastRuneInString(b)
		short := b[:len(b)-size]
		if before, _ := utf8.DecodeLastRuneInString(short); e.doubled && before == last && utf8.RuneCountInString(short) >= minSlip {
			out = append(out, short)
		}
	}
	return out
}

// oneSlip reports whether b is one insertion, omission, substitution or swap
// of neighbours away from a (Damerau 1964; D5), none of which touches a
// digit (requirement "A looser step never changes a number").
func oneSlip(a, b []rune) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 || slices.Equal(a, b) {
		return false
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	ra, rb := a[i:], b[i:]
	if len(ra) < len(rb) { // b has one character more
		return slices.Equal(ra, rb[1:]) && !unicode.IsDigit(rb[0])
	}
	if slices.Equal(ra[1:], rb[1:]) { // one character is another
		return !unicode.IsDigit(ra[0]) && !unicode.IsDigit(rb[0])
	}
	return len(ra) > 1 && ra[0] == rb[1] && ra[1] == rb[0] && slices.Equal(ra[2:], rb[2:]) &&
		!unicode.IsDigit(ra[0]) && !unicode.IsDigit(ra[1])
}

// partsOf returns the parts of a name, each once and without common words:
// the pieces between punctuation, split in camel case, and in a script
// without spaces its pairs of characters (requirements "Names and paths are
// found by their parts" and "Text without spaces between words is found").
func partsOf(w string) []string {
	var parts []string
	add := func(p string) {
		if !isCommon(p) && !slices.ContainsFunc(parts, func(q string) bool { return strings.EqualFold(p, q) }) {
			parts = append(parts, p)
		}
	}
	for _, piece := range words(w) {
		for _, s := range segments(piece) {
			switch {
			case !s.run:
				for _, c := range camelParts(s.text) {
					add(c)
				}
			case len(s.text) < pair:
				add(string(s.text))
			default:
				for _, p := range pairsOf(s.text) {
					add(p)
				}
			}
		}
	}
	return parts
}

// allNumbers reports whether every part is a number, as in 1.2 or
// 2026-12-25, which is not taken apart (requirement "A looser step never
// changes a number").
func allNumbers(parts []string) bool {
	for _, p := range parts {
		if strings.ContainsFunc(p, func(r rune) bool { return !unicode.IsDigit(r) }) {
			return false
		}
	}
	return true
}

// match is the start of every query of nodes_fts that keeps to the nodes
// of the project, in things only to things, and leaves out except.
func (f finder) match(cols string) (string, []any) {
	q := "SELECT " + cols + ` FROM nodes_fts JOIN nodes n ON n.id = nodes_fts.rowid
		JOIN repositories r ON r.id = n.repository_id WHERE nodes_fts MATCH ? AND r.project = ?`
	args := []any{f.project}
	if f.things {
		q += " AND n.label = ?"
		args = append(args, Thing)
	}
	if len(f.except) > 0 {
		q += " AND n.id NOT IN (SELECT value FROM json_each(?))"
		args = append(args, keyList(f.except))
	}
	return q, args
}

// keyList is keys as a JSON array, for json_each.
func keyList(keys []int64) string {
	s := make([]string, len(keys))
	for i, k := range keys {
		s[i] = strconv.FormatInt(k, 10)
	}
	return "[" + strings.Join(s, ",") + "]"
}

// exists reports whether a node of the project matches expr.
func (f finder) exists(ctx context.Context, expr string) (bool, error) {
	q, args := f.match("1")
	var one int
	err := f.tx.QueryRowContext(ctx, q+" LIMIT 1", append([]any{expr}, args...)...).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

// keys returns the nodes of the project that match expr, ordered by bm25()
// with the same weight for every column, then by id (requirement "Word
// order, age and use do not count").
func (f finder) keys(ctx context.Context, expr string) ([]int64, error) {
	q, args := f.match("nodes_fts.rowid")
	return keyColumn(ctx, f.tx, q+" ORDER BY bm25(nodes_fts), nodes_fts.rowid", append([]any{expr}, args...)...)
}

// ranked is what one phrasing finds in the project: the nodes that match
// any of its words, those that hold all of them first, both groups ordered
// as keys orders them; and for each word the nodes that hold it, nil for a
// common word.
type ranked struct {
	keys  []int64
	full  map[int64]bool
	holds []map[int64]bool
}

// rank runs a phrasing in the project: all its words joined with OR give
// every node that matches, and a node that holds each word holds all of
// them (D5, "How a query runs", step 3). bm25() weighs the same phrases for
// both, so one order serves both groups.
func (f finder) rank(ctx context.Context, p phrasing) (ranked, error) {
	r := ranked{full: map[int64]bool{}, holds: make([]map[int64]bool, len(p.words))}
	var some []string
	all := true
	for i, w := range p.words {
		if !w.looked() {
			continue
		}
		r.holds[i] = map[int64]bool{}
		all = all && w.complete
		for _, t := range w.terms {
			some = append(some, "("+t+")")
		}
		if !w.complete {
			continue
		}
		keys, err := f.keys(ctx, "("+strings.Join(w.terms, ") AND (")+")")
		if err != nil {
			return ranked{}, err
		}
		for _, k := range keys {
			r.holds[i][k] = true
		}
	}
	if len(some) == 0 {
		return r, nil
	}
	keys, err := f.keys(ctx, strings.Join(some, " OR "))
	if err != nil {
		return ranked{}, err
	}
	var partial []int64
	for _, k := range keys {
		if all && holdsAll(r.holds, k) {
			r.full[k] = true
			r.keys = append(r.keys, k)
		} else {
			partial = append(partial, k)
		}
	}
	r.keys = append(r.keys, partial...)
	return r, nil
}

func holdsAll(holds []map[int64]bool, k int64) bool {
	for _, h := range holds {
		if h != nil && !h[k] {
			return false
		}
	}
	return true
}
