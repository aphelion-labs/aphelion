package kb

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"unicode"
)

// The search index (design.md of change 3, D5; draft ADR 0030) is the FTS5
// table nodes_fts of migration 0002, one row for each node with the node's
// row as its rowid, and the table words. The calls that store something fill
// both, because SQL cannot build the hidden column.

// foldTokenizer folds the words of the table words: the tokenizer of
// nodes_fts without porter, so that a word keeps its ending, which a
// beginning or a slip is compared with (D5).
const foldTokenizer = "unicode61 remove_diacritics 2"

// noSpace are the scripts that are written without spaces between words:
// those that UAX #29, section 4, and UAX #14, class SA, name and that Go's
// unicode package has as tables (D5; draft ADR 0030).
var noSpace = []*unicode.RangeTable{
	unicode.Han, unicode.Hiragana, unicode.Katakana,
	unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar,
}

// pair is how many neighbouring characters of a script without spaces are
// indexed together: the smallest piece that still holds an order (design.md
// of change 3, "Numbers").
const pair = 2

// reindex writes the row of the node key in nodes_fts again, from what is
// stored now, and adds its words to the words of its repository. A write
// calls it for its node, link and tag when they add a name or a tag, and
// Moved when a name joins or leaves the node's project.
//
// The name of a thing of another repository is in the row, but its words are
// not added: the thing's own row did that in its repository, so that they
// count for as long as the two are in one project.
func reindex(ctx context.Context, tx *sql.Tx, key int64) error {
	var title, body string
	var repo int64
	if err := tx.QueryRowContext(ctx, "SELECT title, body, repository_id FROM nodes WHERE id = ?", key).
		Scan(&title, &body, &repo); err != nil {
		return err
	}
	tags, err := column(ctx, tx, "SELECT tag FROM tags WHERE node_id = ? ORDER BY rowid", key)
	if err != nil {
		return err
	}
	names, own, err := namesOf(ctx, tx, key)
	if err != nil {
		return err
	}
	tagText := strings.Join(tags, " ")
	if _, err := tx.ExecContext(ctx, "DELETE FROM nodes_fts WHERE rowid = ?", key); err != nil {
		return err
	}
	if err := addRow(ctx, tx, key, title, body, tagText, hiddenText(title, body, tags, names)); err != nil {
		return err
	}
	return addWords(ctx, tx, repo, title, body, tagText, hiddenText(title, body, tags, own))
}

// addRow adds the row of the node key to nodes_fts.
func addRow(ctx context.Context, tx *sql.Tx, key int64, title, body, tags, hidden string) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO nodes_fts (rowid, title, body, tags, hidden) VALUES (?, ?, ?, ?, ?)",
		key, title, body, tags, hidden)
	return err
}

// addWords adds the different words of texts, folded, to the words of the
// repository repo.
func addWords(ctx context.Context, tx *sql.Tx, repo int64, texts ...string) error {
	return fold(ctx, tx, strings.Join(texts, "\n"), func(table string) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO words (repository_id, word) SELECT ?, term FROM temp."+table+`_words WHERE true
			ON CONFLICT DO NOTHING`, repo)
		return err
	})
}

// namesOf returns the names of the things of its project that the node key is
// about, in the order they were added, and which of them belong to the node's
// own repository.
func namesOf(ctx context.Context, tx *sql.Tx, key int64) (names, own []string, err error) {
	rows, err := tx.QueryContext(ctx, `SELECT t.title, t.repository_id = s.repository_id
		FROM links l JOIN nodes s ON s.id = l.src JOIN repositories sr ON sr.id = s.repository_id
		JOIN nodes t ON t.id = l.dst JOIN repositories tr ON tr.id = t.repository_id
		WHERE l.src = ? AND l.label = ? AND t.label = ? AND tr.project = sr.project ORDER BY l.id`, key, About, Thing)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var name string
		var isOwn bool
		if err := rows.Scan(&name, &isOwn); err != nil {
			return nil, nil, err
		}
		names = append(names, name)
		if isOwn {
			own = append(own, name)
		}
	}
	return names, own, rows.Err()
}

// Moved indexes the nodes again whose about links lead from the repository
// repo to a thing of another one, or from another one to a thing of it. It
// runs in the transaction in which repo joined or left a project, so that a
// node is found by the names of its things exactly while they are in one
// project with it (requirement "A link that leads out of the project is not
// shown").
func Moved(ctx context.Context, tx *sql.Tx, repo int64) error {
	keys, err := keyColumn(ctx, tx, `SELECT DISTINCT l.src FROM links l JOIN nodes s ON s.id = l.src JOIN nodes t ON t.id = l.dst
		WHERE l.label = ? AND s.repository_id != t.repository_id AND (s.repository_id = ? OR t.repository_id = ?)`,
		About, repo, repo)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if err := reindex(ctx, tx, key); err != nil {
			return err
		}
	}
	return nil
}

// column returns the one column of the rows of the query q.
func column(ctx context.Context, tx *sql.Tx, q string, args ...any) ([]string, error) {
	rows, err := tx.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// tokens returns every word of text as SQLite's own tokenizer folds it,
// repeated ones too, in the order of the text: the search needs the last part
// of a name (D5).
func tokens(ctx context.Context, tx *sql.Tx, text string) (toks []string, err error) {
	err = fold(ctx, tx, text, func(table string) error {
		toks, err = column(ctx, tx, "SELECT term FROM temp."+table+"_tokens ORDER BY offset")
		return err
	})
	return toks, err
}

// foldSlots is how many slots the hash table of an FTS5 table has at first.
// It doubles when half of them are taken by different words, never shrinks,
// and is walked for every row (fts5_hash.c in SQLite 3.53; design.md of
// change 3, D11, and its table of numbers).
const foldSlots = 1024

// fold makes text the one row of a temporary table and calls read with its
// name: the words of text are then in temp.<table>_words, each once, and in
// temp.<table>_tokens, as SQLite's own tokenizer folds them. So a query and
// the notes are always treated alike and no Unicode library is added (D5).
//
// The table fold stays with the connection for the next text. A text that can
// hold more words than half of foldSlots, which takes two bytes for each, has
// a table of its own, which ends with the call: one large text would
// otherwise slow down every later one on the connection. Neither keeps its
// text, because only a table without can be emptied; DELETE leaves a mark for
// every word (https://www.sqlite.org/fts5.html#the_delete_all_command).
func fold(ctx context.Context, tx *sql.Tx, text string, read func(table string) error) error {
	exec := func(queries ...string) error {
		for _, q := range queries {
			if _, err := tx.ExecContext(ctx, q); err != nil {
				return err
			}
		}
		return nil
	}
	table, large := "fold", len(text) >= foldSlots
	if large {
		table = "fold_large"
	}
	if err := exec(
		"CREATE VIRTUAL TABLE IF NOT EXISTS temp."+table+" USING fts5 (text, content = '', tokenize = '"+foldTokenizer+"')",
		"CREATE VIRTUAL TABLE IF NOT EXISTS temp."+table+"_words USING fts5vocab (temp, "+table+", row)",
		"CREATE VIRTUAL TABLE IF NOT EXISTS temp."+table+"_tokens USING fts5vocab (temp, "+table+", instance)",
		"INSERT INTO temp."+table+" ("+table+") VALUES ('delete-all')",
	); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO temp."+table+" (text) VALUES (?)", text); err != nil {
		return err
	}
	if err := read(table); err != nil {
		return err
	}
	if large {
		return exec("DROP TABLE temp."+table+"_words", "DROP TABLE temp."+table+"_tokens", "DROP TABLE temp."+table)
	}
	return nil
}

// hiddenText is the hidden column of a node: what the tokenizer misses (D5).
// It holds the names of the things the node is about, the parts of the names
// in camel case, and in scripts without spaces every pair of neighbouring
// characters and the last character of each run, all from the title, the
// body, the tags and the names. No answer ever holds it.
func hiddenText(title, body string, tags, names []string) string {
	parts := slices.Clone(names)
	for _, text := range slices.Concat([]string{title, body}, tags, names) {
		for _, w := range words(text) {
			if c := camelParts(w); len(c) > 1 {
				parts = append(parts, strings.Join(c, " "))
			}
			parts = append(parts, scriptParts(w)...)
		}
	}
	return strings.Join(parts, "\n")
}

// words splits text at every character that is not a letter, a digit or a
// mark.
func words(text string) [][]rune {
	var out [][]rune
	for _, f := range strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	}) {
		out = append(out, []rune(f))
	}
	return out
}

// camelParts splits a word in camel case before each capital letter that
// follows a small letter or a digit, and before the last of several capital
// letters that a small letter follows: getUserById gives get User By Id, and
// HTTPServer HTTP Server.
func camelParts(w []rune) []string {
	var parts []string
	start := 0
	for i := 1; i < len(w); i++ {
		prev, cur := w[i-1], w[i]
		startsWord := unicode.IsUpper(cur) && (unicode.IsLower(prev) || unicode.IsDigit(prev) ||
			(unicode.IsUpper(prev) && i+1 < len(w) && unicode.IsLower(w[i+1])))
		if startsWord {
			parts = append(parts, string(w[start:i]))
			start = i
		}
	}
	return append(parts, string(w[start:]))
}

// scriptParts returns, for a word that holds characters of a script without
// spaces, each pair of neighbouring characters and the last character of
// each run of them, such as 检索 索结 结果 果 for 检索结果, and each part in
// another script as a word of its own: a change between such a script and
// another one separates words, so API is found in APIの設計 (D5).
func scriptParts(w []rune) []string {
	var out, others []string
	for _, s := range segments(w) {
		if s.run {
			out = append(out, strings.Join(append(pairsOf(s.text), string(s.text[len(s.text)-1])), " "))
		} else {
			others = append(others, string(s.text))
		}
	}
	if len(out) == 0 {
		return nil
	}
	return append(out, others...)
}

// segment is a piece of a word: a run of a script without spaces, or a
// piece in other scripts.
type segment struct {
	text []rune
	run  bool
}

// segments cuts w where it changes between a script without spaces and
// another one, in the order of w (D5).
func segments(w []rune) []segment {
	var out []segment
	start, inRun := 0, false
	for i, r := range w {
		run := isNoSpace(r) || (inRun && joinsRun(r))
		if i > 0 && run != inRun {
			out = append(out, segment{w[start:i], inRun})
			start = i
		}
		inRun = run
	}
	if len(w) > 0 {
		out = append(out, segment{w[start:], inRun})
	}
	return out
}

// pairsOf returns each pair of neighbouring characters of a run.
func pairsOf(run []rune) []string {
	var pairs []string
	for i := 0; i+pair <= len(run); i++ {
		pairs = append(pairs, string(run[i:i+pair]))
	}
	return pairs
}

func isNoSpace(r rune) bool { return unicode.In(r, noSpace...) }

// joinsRun reports whether r continues a run of a script without spaces
// although it belongs to no script of its own: a letter or a mark that
// scripts share, such as the long vowel mark ー of Japanese or a voicing
// mark.
func joinsRun(r rune) bool {
	return unicode.In(r, unicode.Common, unicode.Inherited) && (unicode.IsLetter(r) || unicode.IsMark(r))
}
