package kb

import (
	"context"
	"database/sql"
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

// similarTo is what a call asks similar for: the node it wrote, whose
// similar nodes are listed (0 for none), the things it created, the tags it
// added to the node tagged, and how many of each list at most.
type similarTo struct {
	node   int64
	things []int64
	tagged int64
	tags   []string
	count  int
}

// similar finds what looks like want in the project of sc, with the search
// of design.md of change 3, D5. It reads and changes nothing else.
func similar(ctx context.Context, tx *sql.Tx, sc scope, want similarTo) (Similar, error) {
	out := Similar{Nodes: []SimilarNode{}, Names: []Summary{}, Tags: []TagCount{}}
	var err error
	if want.node != 0 {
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

// similarNodes runs the query of the new node's title, body, tags and names,
// any word counting, without the node itself, and returns the best active
// decisions and notes, ranked like search results, each with the words of
// the query it holds and the links between the two (requirement "A write
// reports similar nodes and never merges").
//
// Each word is looked up whole, as the first step of a search finds it, and
// not by the looser steps: they would read the words of the project for
// every word of the new node that no other node holds, which for a long note
// in a large project takes minutes, and they find wrong words, such as
// events for even. A word that no node holds matches nothing.
func similarNodes(ctx context.Context, tx *sql.Tx, sc scope, want similarTo) ([]SimilarNode, error) {
	var title, body string
	if err := tx.QueryRowContext(ctx, "SELECT title, body FROM nodes WHERE id = ?", want.node).Scan(&title, &body); err != nil {
		return nil, err
	}
	tags, err := column(ctx, tx, "SELECT tag FROM tags WHERE node_id = ? ORDER BY rowid", want.node)
	if err != nil {
		return nil, err
	}
	names, _, err := namesOf(ctx, tx, want.node)
	if err != nil {
		return nil, err
	}
	var words, exprs []string
	for _, w := range queryWords(strings.Join(slices.Concat([]string{title, body}, tags, names), "\n")) {
		if !isCommon(w) {
			words = append(words, w)
			exprs = append(exprs, "("+strings.Join(wholeForms(w), " OR ")+")")
		}
	}
	keys, err := bestActive(ctx, finder{tx: tx, project: sc.project, except: []int64{want.node}}, exprs, want.count)
	if err != nil || len(keys) == 0 {
		return []SimilarNode{}, err
	}
	shared := map[int64][]string{}
	for i, expr := range exprs {
		holders, err := keyColumn(ctx, tx, `SELECT rowid FROM nodes_fts WHERE nodes_fts MATCH ?
			AND rowid IN (SELECT value FROM json_each(?))`, expr, keyList(keys))
		if err != nil {
			return nil, err
		}
		for _, k := range holders {
			shared[k] = append(shared[k], words[i])
		}
	}
	out := []SimilarNode{}
	for _, k := range keys {
		n, _, err := nodeIn(ctx, tx, sc, k)
		if err != nil {
			return nil, err
		}
		sn := SimilarNode{Summary: n.summary(), Shared: append([]string{}, shared[k]...)}
		if sn.Links, err = column(ctx, tx, `SELECT label FROM links WHERE (src = ? AND dst = ?) OR (src = ? AND dst = ?)
			GROUP BY label ORDER BY min(id)`, want.node, k, k, want.node); err != nil {
			return nil, err
		}
		if sn.Links == nil {
			sn.Links = []string{}
		}
		out = append(out, sn)
	}
	return out, nil
}

// bestActive returns the first count active decisions and notes of the
// project in the order of finder.rank: those that match every one of exprs
// first, then those that match some, each group by bm25() and id. It asks
// SQLite for these only, so that a write does not read every node that
// shares a word with it.
func bestActive(ctx context.Context, f finder, exprs []string, count int) ([]int64, error) {
	if len(exprs) == 0 {
		return nil, nil
	}
	top := func(expr string, n int) ([]int64, error) {
		q, args := f.match("nodes_fts.rowid")
		return keyColumn(ctx, f.tx, q+" AND n.label IN (?, ?) AND n.status = ? ORDER BY bm25(nodes_fts), nodes_fts.rowid LIMIT ?",
			append(append([]any{expr}, args...), Decision, Note, Active, n)...)
	}
	keys, err := top(strings.Join(exprs, " AND "), count)
	if err != nil {
		return nil, err
	}
	partial, err := top(strings.Join(exprs, " OR "), count+len(keys))
	if err != nil {
		return nil, err
	}
	for _, k := range partial {
		if len(keys) < count && !slices.Contains(keys, k) {
			keys = append(keys, k)
		}
	}
	return keys, nil
}

// similarNames returns the things of the project, other than those the call
// created, that a search for the name of a new thing, or for the last part
// of a new file path, finds with all its words, best first (requirement "New
// things come with similar names").
func similarNames(ctx context.Context, tx *sql.Tx, sc scope, want similarTo) ([]Summary, error) {
	out := []Summary{}
	f := finder{tx: tx, project: sc.project, things: true, except: want.things}
	seen := map[int64]bool{}
	for _, key := range want.things {
		var name string
		var isFile bool
		if err := tx.QueryRowContext(ctx, "SELECT title, is_file FROM nodes WHERE id = ?", key).Scan(&name, &isFile); err != nil {
			return nil, err
		}
		if isFile {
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

// similarTags returns, for the tags of the call that no other node of the
// project has, the tags of the project that look alike, each with how many
// nodes have it, the most used first (requirement "New tags come with
// similar tags").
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
	var used []TagCount // the tags that other nodes have
	for rows.Next() {
		var t TagCount
		var others int
		if err := rows.Scan(&t.Tag, &t.Nodes, &others); err != nil {
			return nil, err
		}
		if others > 0 {
			used = append(used, t)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var fresh []string
	for _, t := range want.tags {
		if !slices.ContainsFunc(used, func(u TagCount) bool { return u.Tag == t }) {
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
