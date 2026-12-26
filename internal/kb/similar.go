package kb

import (
	"cmp"
	"context"
	"database/sql"
	"maps"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// defaultSimilar is how many similar nodes a write lists when the call asks
// for no number (owner decision 8, issue #3, 2026-12-25; draft ADR 0030;
// requirement "A write reports similar nodes and never merges").
const defaultSimilar = 5

// stemTokenizer is the tokenizer of nodes_fts (migration 0002; design.md of
// change 3, D5): it also removes English endings, so that tags that share a
// word apart from its ending look alike.
const stemTokenizer = "porter " + foldTokenizer

// Similar is what looks like the node, the new things and the new tags of a
// call, from the call's own project; nothing is merged (requirements "A write
// reports similar nodes and never merges", "New things come with similar
// names" and "New tags come with similar tags").
type Similar struct {
	Nodes []SimilarNode `json:"nodes"`
	Names []Summary     `json:"names"`
	Tags  []TagCount    `json:"tags"`
}

// SimilarNode is an active decision or note that shares words with what was
// written, with those words and the labels of the links between the two.
type SimilarNode struct {
	Summary
	Shared []string `json:"shared"`
	Links  []string `json:"links"`
}

// TagCount is a tag of the project, shown with #, and how many nodes have it.
type TagCount struct {
	Tag   string `json:"tag"`
	Nodes int    `json:"nodes"`
}

// similarTo is what a call asks similar for, before it stores anything.
type similarTo struct {
	text   []string   // the title and the body of the node to be written; nil for no similar nodes
	links  []nodeLink // the links that node will have to other nodes
	things []thingRef // the things that the call names
	tagged int64      // the node that gets the tags, if it exists already
	tags   []string
	count  int // how many of each list at most
}

// similar finds what looks like want in the project of sc, with the search
// of design.md of change 3, D5. It only reads.
//
// It runs before the call stores anything. So it holds up no write, compares
// a node only with what was there and never with itself, and grows in step
// with the size of the call.
func similar(ctx context.Context, tx *sql.Tx, sc scope, want similarTo) (Similar, error) {
	out := Similar{Nodes: []SimilarNode{}}
	var err error
	if want.text != nil {
		if out.Nodes, err = similarNodes(ctx, tx, sc, want); err != nil {
			return Similar{}, err
		}
	}
	if out.Names, err = similarNames(ctx, tx, sc, want); err != nil {
		return Similar{}, err
	}
	out.Tags, err = similarTags(ctx, tx, sc, want)
	return out, err
}

// sharing is a node that shares words with the one to be written: which
// words of it, and its bm25() for them.
type sharing struct {
	words []string
	bm25  float64
}

// similarNodes returns the best active decisions and notes that hold words
// of the new node's title, body, tags and names, ranked like search results,
// each with those words and the links between the two (requirement "A write
// reports similar nodes and never merges"). A node that the call replaces is
// closed and not among them.
//
// Each word is looked up whole, as the first step of a search finds it, and
// not by the looser steps: they would read the words of the project for
// every word of the new node that no other node holds, which for a long note
// in a large project takes minutes, and they find wrong words, such as
// events for even. A word that no node holds matches nothing.
//
// Each word has a query of its own. The bm25() of a node for several words is
// the sum of its bm25() for each (https://www.sqlite.org/fts5.html#the_bm25_function),
// so the order is that of one query for all, which would compare every node
// that it finds with every word.
func similarNodes(ctx context.Context, tx *sql.Tx, sc scope, want similarTo) ([]SimilarNode, error) {
	text := slices.Concat(want.text, want.tags)
	for _, ref := range want.things {
		text = append(text, ref.name)
	}
	q, args := finder{tx: tx, project: sc.project}.match("nodes_fts.rowid, bm25(nodes_fts)")
	find, err := tx.PrepareContext(ctx, q+" AND n.label IN (?, ?) AND n.status = ?")
	if err != nil {
		return nil, err
	}
	defer func() { _ = find.Close() }()
	args = append(args, Decision, Note, Active)
	found := map[int64]*sharing{}
	words := 0
	for _, w := range queryWords(strings.Join(text, "\n")) {
		if isCommon(w) {
			continue
		}
		words++
		if err := addSharing(ctx, find, found, w, args); err != nil {
			return nil, err
		}
	}
	labels := map[int64][]string{}
	for _, l := range want.links {
		if l.label == Replaces {
			delete(found, l.dst.key)
		} else if !slices.Contains(labels[l.dst.key], l.label) {
			labels[l.dst.key] = append(labels[l.dst.key], l.label)
		}
	}
	keys := slices.SortedFunc(maps.Keys(found), func(a, b int64) int {
		x, y := found[a], found[b]
		if full := len(x.words) == words; full != (len(y.words) == words) {
			if full {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(x.bm25, y.bm25), cmp.Compare(a, b))
	})
	out := []SimilarNode{}
	for _, k := range keys[:min(want.count, len(keys))] {
		n, _, err := nodeIn(ctx, tx, sc, k)
		if err != nil {
			return nil, err
		}
		out = append(out, SimilarNode{Summary: n.summary(), Shared: found[k].words, Links: append([]string{}, labels[k]...)})
	}
	return out, nil
}

// addSharing adds the word w to each node that find finds for it.
func addSharing(ctx context.Context, find *sql.Stmt, found map[int64]*sharing, w string, args []any) error {
	rows, err := find.QueryContext(ctx, append([]any{strings.Join(wholeForms(w), " OR ")}, args...)...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k int64
		var bm25 float64
		if err := rows.Scan(&k, &bm25); err != nil {
			return err
		}
		if found[k] == nil {
			found[k] = &sharing{}
		}
		found[k].words = append(found[k].words, w)
		found[k].bm25 += bm25
	}
	return rows.Err()
}

// similarNames returns the things of the project that a search for the name
// of a new thing, or for the last part of a new file path, finds with all its
// words, best first (requirement "New things come with similar names"). It
// looks for no more names than the answer can show, the first ones: every
// look reads the words of the project, and a call can name very many.
func similarNames(ctx context.Context, tx *sql.Tx, sc scope, want similarTo) ([]Summary, error) {
	out := []Summary{}
	f := finder{tx: tx, project: sc.project, things: true}
	seen := map[int64]bool{}
	looked := map[thingRef]bool{}
	for _, ref := range want.things {
		if len(looked) == want.count {
			break
		}
		key, err := findThing(ctx, tx, ref)
		if err != nil {
			return nil, err
		}
		if key != 0 || looked[ref] {
			continue
		}
		looked[ref] = true
		name := ref.name
		if ref.file {
			name = path.Base(name)
		}
		p, err := f.phrasing(ctx, name)
		if err != nil {
			return nil, err
		}
		r, err := f.rank(ctx, p)
		if err != nil {
			return nil, err
		}
		for _, k := range r.keys {
			if len(out) == want.count {
				return out, nil
			}
			if !r.full[k] || seen[k] {
				continue
			}
			seen[k] = true
			n, ok, err := nodeIn(ctx, tx, sc, k)
			if err != nil {
				return nil, err
			}
			if ok {
				out = append(out, n.summary())
			}
		}
	}
	return out, nil
}

// similarTags returns, for the new tags of the call that no other node of the
// project has, the tags of the project that look alike, each with how many
// nodes have it, the most used first (requirement "New tags come with
// similar tags"). As for names, it looks for no more tags than the answer can
// show.
func similarTags(ctx context.Context, tx *sql.Tx, sc scope, want similarTo) ([]TagCount, error) {
	out := []TagCount{}
	if len(want.tags) == 0 {
		return out, nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT g.tag, count(*), sum(g.node_id != ?) FROM tags g
		JOIN nodes n ON n.id = g.node_id JOIN repositories r ON r.id = n.repository_id
		WHERE r.project = ? GROUP BY g.tag ORDER BY 2 DESC, 1`, want.tagged, sc.project)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var used []TagCount        // the tags that other nodes have
	known := map[string]bool{} // these, and those that the node has already
	for rows.Next() {
		var t TagCount
		var others int
		if err := rows.Scan(&t.Tag, &t.Nodes, &others); err != nil {
			return nil, err
		}
		known[t.Tag] = true
		if others > 0 {
			used = append(used, t)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var fresh []string
	for _, t := range want.tags {
		if !known[t] && len(fresh) < want.count {
			fresh = append(fresh, t)
		}
	}
	if len(fresh) == 0 {
		return out, nil
	}
	texts := slices.Clone(fresh)
	for _, u := range used {
		texts = append(texts, u.Tag)
	}
	stems, err := stemsOf(ctx, tx, texts)
	if err != nil {
		return nil, err
	}
	for j, u := range used {
		if len(out) == want.count {
			break
		}
		for i, t := range fresh {
			if looksAlike(t, u.Tag, stems[i], stems[len(fresh)+j]) {
				out = append(out, TagCount{Tag: showTag(u.Tag), Nodes: u.Nodes})
				break
			}
		}
	}
	return out, nil
}

// looksAlike reports whether the tag b looks like the new tag a: they share
// a word apart from its ending (sa and sb are their words' stems), one is
// the beginning of the other, or they are one slip apart, with the rules of
// the search for short words and numbers (requirements "New tags come with
// similar tags", "Very short words are not guessed" and "A looser step never
// changes a number").
func looksAlike(a, b string, sa, sb []string) bool {
	if slices.ContainsFunc(sa, func(s string) bool { return slices.Contains(sb, s) }) {
		return true
	}
	short, long := []rune(a), []rune(b)
	if len(short) > len(long) {
		short, long = long, short
	}
	if len(short) >= minLooser && len(long) > len(short) && slices.Equal(long[:len(short)], short) &&
		(!unicode.IsDigit(short[len(short)-1]) || !unicode.IsDigit(long[len(short)])) {
		return true
	}
	return utf8.RuneCountInString(a) >= minSlip && oneSlip([]rune(a), []rune(b))
}

// stemsOf returns the words of each text without common words, as the
// tokenizer of nodes_fts folds them and removes their English endings, by way
// of a temporary FTS5 table, as fold does.
func stemsOf(ctx context.Context, tx *sql.Tx, texts []string) ([][]string, error) {
	for _, q := range []string{
		"CREATE VIRTUAL TABLE IF NOT EXISTS temp.stem USING fts5 (text, tokenize = '" + stemTokenizer + "')",
		"CREATE VIRTUAL TABLE IF NOT EXISTS temp.stem_tokens USING fts5vocab (temp, stem, instance)",
		"DELETE FROM temp.stem",
	} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return nil, err
		}
	}
	for i, text := range texts {
		var kept []string
		for _, w := range words(text) {
			if !isCommon(string(w)) {
				kept = append(kept, string(w))
			}
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO temp.stem (rowid, text) VALUES (?, ?)", i+1, strings.Join(kept, " ")); err != nil {
			return nil, err
		}
	}
	rows, err := tx.QueryContext(ctx, "SELECT doc, term FROM temp.stem_tokens")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([][]string, len(texts))
	for rows.Next() {
		var doc int
		var term string
		if err := rows.Scan(&doc, &term); err != nil {
			return nil, err
		}
		out[doc-1] = append(out[doc-1], term)
	}
	return out, rows.Err()
}
