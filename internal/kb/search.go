package kb

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// defaultCount is how many results a search answers when the call asks for
// no number (owner decision 8, issue #3, 2026-12-25; draft ADR 0030;
// requirement "The caller decides how many results it gets"). There is no
// maximum.
const defaultCount = 10

// The views of a search (requirement "Search shows what is valid now by
// default").
const (
	ViewCurrent = "current"
	ViewAsOf    = "as_of"
	ViewHistory = "history"
)

// The reasons why a view hides a node, beside its status superseded or
// retracted (requirement "Hidden nodes are listed with the reason").
const (
	NotYetRecorded = "not yet recorded"
	NotYetValid    = "not yet valid"
	NoLongerValid  = "no longer valid"
)

// The filters of a search, as a suggestion names them. A node that only one
// of them leaves out is counted for the suggestions (design.md of change 3,
// D5, "How a query runs", step 4).
const (
	filterView       = "view"
	filterLabel      = "label"
	filterRepository = "repository"
	filterThing      = "thing"
)

// defaultLabels are the labels that a search returns unless the call names
// labels (requirement "Search returns decisions and notes unless asked for
// more").
var defaultLabels = []string{Decision, Note}

// ParsePlace reads a count or a start as a client sends it: a whole number
// of at least 1 (requirement "An answer says how to get the rest"). what
// names the parameter.
func ParsePlace(what, s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return 0, invalid("%s %q is not a whole number of at least 1.", what, s)
	}
	return n, nil
}

// checkedSearch is what checkSearch makes of a search request.
type checkedSearch struct {
	view   string
	at     string // the time the view looks at, as it is stored
	now    string // the time of the call, as it is stored
	labels []string
}

// checkSearch refuses invalid input before anything is read, and fills in
// the defaults: the current view at now and the labels decision and note.
func checkSearch(req SearchRequest, now string) (checkedSearch, error) {
	in := checkedSearch{view: req.View, at: now, now: now, labels: defaultLabels}
	if len(req.Q) == 0 {
		return in, invalid("q is missing: give the words to search for, one q for each phrasing.")
	}
	switch in.view {
	case "", ViewCurrent, ViewHistory:
		if in.view == "" {
			in.view = ViewCurrent
		}
		if req.At != "" {
			return in, invalid("at is only for the view %s.", ViewAsOf)
		}
	case ViewAsOf:
		if req.At == "" {
			return in, invalid("the view %s needs at, the time to look at, such as 2026-10-01T00:00:00Z.", ViewAsOf)
		}
		at, err := parseTime("at", req.At)
		if err != nil {
			return in, err
		}
		in.at = at
	default:
		return in, invalid("view %q is not one of %s, %s and %s.", req.View, ViewCurrent, ViewAsOf, ViewHistory)
	}
	if len(req.Labels) > 0 {
		in.labels = nil
		for _, l := range req.Labels {
			if !slices.Contains(nodeLabels, l) {
				return in, invalid("%q is not a label of a node. A node is a %s (ADR 0030); a tag's word is found by the search itself.",
					l, strings.Join(nodeLabels, ", a "))
			}
			if !slices.Contains(in.labels, l) {
				in.labels = append(in.labels, l)
			}
		}
	}
	switch {
	case req.Count < 0:
		return in, invalid("count %d is not a whole number of at least 1.", req.Count)
	case req.Start < 0:
		return in, invalid("start %d is not a whole number of at least 1.", req.Start)
	case req.File != "" && req.Name != "":
		return in, invalid("give at most one of file and name.")
	}
	return in, checkText("repository", req.Repository)
}

// Search finds the decisions and notes of the project that hold the words
// of one or more phrasings (design.md of change 3, D5; draft ADR 0030): each
// word in steps, the nodes with all the words first, the phrasings merged by
// the best place. It says how each word was found, what the view hid and
// what to try next. Reading stores nothing.
func (k *KB) Search(ctx context.Context, req SearchRequest) (SearchResult, error) {
	in, err := checkSearch(req, k.timestamp())
	if err != nil {
		return SearchResult{}, err
	}
	var res SearchResult
	err = k.readTx(ctx, func(tx *sql.Tx) error {
		sc, err := scopeOf(ctx, tx, req.Folder)
		if err != nil {
			return err
		}
		s := search{tx: tx, sc: sc, req: req, in: in, f: finder{tx: tx, project: sc.project}}
		res, err = s.run(ctx)
		return err
	})
	return res, err
}

// search is one search call in its transaction.
type search struct {
	tx  *sql.Tx
	sc  scope
	req SearchRequest
	in  checkedSearch
	f   finder

	phrasings []phrasing
	lists     []ranked
	facts     map[int64]fact
	about     map[int64]bool // the nodes about the things of File or Name; nil without that filter
	misses    map[int64][]string
}

// fact is what the view and the filters read of a node.
type fact struct {
	label, status                             string
	validFrom, validTo, recordedAt, expiredAt string
	repository                                string
}

func (s *search) run(ctx context.Context) (SearchResult, error) {
	res := SearchResult{
		Project: s.sc.project, Results: []Result{}, Words: []Phrasing{},
		Hidden: HiddenList{Results: []HiddenResult{}}, Next: []string{},
	}
	var err error
	if res.Things, err = s.thingFilter(ctx); err != nil {
		return SearchResult{}, err
	}
	for _, q := range s.req.Q {
		p, err := s.f.phrasing(ctx, q)
		if err != nil {
			return SearchResult{}, err
		}
		r, err := s.f.rank(ctx, p)
		if err != nil {
			return SearchResult{}, err
		}
		s.phrasings, s.lists = append(s.phrasings, p), append(s.lists, r)
	}
	if err := s.readFacts(ctx); err != nil {
		return SearchResult{}, err
	}
	keys, full, best := merge(s.lists, func(k int64) bool { return len(s.misses[k]) == 0 })
	res.Matches, res.WithAllWords = len(keys), len(full)
	from, to := page(len(keys), len(full), s.req.Start, s.req.Count)
	for _, k := range keys[from:to] {
		r, err := s.result(ctx, k, best[k], s.in.view == ViewHistory)
		if err != nil {
			return SearchResult{}, err
		}
		res.Results = append(res.Results, r)
	}
	if to < len(keys) {
		res.NextStart = to + 1
	}
	if err := s.hidden(ctx, &res); err != nil {
		return SearchResult{}, err
	}
	if res.Words, err = s.explain(ctx, res.Results); err != nil {
		return SearchResult{}, err
	}
	res.Next = s.next(res)
	var b notice
	for _, r := range res.Results {
		b.add(r.ID, r.Title, r.Replacement, r.Replaces)
	}
	for _, h := range res.Hidden.Results {
		b.add(h.ID, h.Title, h.Replacement, h.Replaces)
	}
	res.Notice = b.String()
	return res, nil
}

// hidden lists the nodes that only the view left out, in the order and
// number that the count rules give for results, from the first place.
func (s *search) hidden(ctx context.Context, res *SearchResult) error {
	keys, full, best := merge(s.lists, func(k int64) bool { return slices.Equal(s.misses[k], []string{filterView}) })
	res.Hidden.Matches = len(keys)
	_, to := page(len(keys), len(full), 1, s.req.Count)
	for _, k := range keys[:to] {
		r, err := s.result(ctx, k, best[k], true)
		if err != nil {
			return err
		}
		res.Hidden.Results = append(res.Hidden.Results, HiddenResult{Result: r, Reason: s.viewReason(s.facts[k])})
	}
	return nil
}

// thingFilter finds the things of File or Name: the thing with exactly that
// name, or, when there is none, every thing of the project whose name holds
// the text as search finds it whole or by its beginning (requirement "Search
// can be narrowed to one thing"). It sets the nodes about them and returns
// the things.
func (s *search) thingFilter(ctx context.Context) ([]NodeRef, error) {
	text := s.req.File + s.req.Name
	if text == "" {
		return nil, nil
	}
	var keys []int64
	if s.req.File != "" {
		ref, err := oneRef(ctx, s.tx, s.sc, s.req.File, "")
		if err != nil {
			return nil, err
		}
		key, err := findThing(ctx, s.tx, ref)
		if err != nil {
			return nil, err
		}
		if key != 0 {
			keys = []int64{key}
		}
	} else {
		if err := checkName("name", s.req.Name); err != nil {
			return nil, err
		}
		var err error
		keys, err = keyColumn(ctx, s.tx, `SELECT n.id FROM nodes n JOIN repositories r ON r.id = n.repository_id
			WHERE n.label = ? AND n.is_file = 0 AND n.title = ? AND r.project = ? ORDER BY n.id`, Thing, s.req.Name, s.sc.project)
		if err != nil {
			return nil, err
		}
	}
	if len(keys) == 0 {
		f := finder{tx: s.tx, project: s.sc.project, things: true}
		found, expr, _, err := f.step(ctx, text, false)
		if err != nil {
			return nil, err
		}
		if found != "" {
			if keys, err = f.keys(ctx, expr); err != nil {
				return nil, err
			}
		}
	}
	s.about = map[int64]bool{}
	var things []NodeRef
	for _, key := range keys {
		n, ok, err := nodeIn(ctx, s.tx, s.sc, key)
		if err != nil {
			return nil, err
		}
		if !ok || n.Label != Thing {
			continue
		}
		things = append(things, NodeRef{ID: n.ID, Name: n.Name})
		srcs, err := keyColumn(ctx, s.tx, "SELECT src FROM links WHERE label = ? AND dst = ?", About, key)
		if err != nil {
			return nil, err
		}
		for _, src := range srcs {
			s.about[src] = true
		}
	}
	return things, nil
}

// readFacts reads what the view and the filters need of every node that a
// phrasing found, and which of them leave it out.
func (s *search) readFacts(ctx context.Context) error {
	var keys []int64
	for _, l := range s.lists {
		keys = append(keys, l.keys...)
	}
	ids, err := json.Marshal(keys)
	if err != nil {
		return err
	}
	rows, err := s.tx.QueryContext(ctx, `SELECT n.id, n.label, n.status, n.valid_from, coalesce(n.valid_to, ''), n.recorded_at,
		coalesce(n.expired_at, ''), r.name FROM nodes n JOIN repositories r ON r.id = n.repository_id
		WHERE n.id IN (SELECT value FROM json_each(?))`, string(ids))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	s.facts, s.misses = map[int64]fact{}, map[int64][]string{}
	for rows.Next() {
		var k int64
		var f fact
		if err := rows.Scan(&k, &f.label, &f.status, &f.validFrom, &f.validTo, &f.recordedAt, &f.expiredAt, &f.repository); err != nil {
			return err
		}
		s.facts[k], s.misses[k] = f, s.missesOf(k, f)
	}
	return rows.Err()
}

// missesOf returns the filters that leave the node k out.
func (s *search) missesOf(k int64, f fact) []string {
	var out []string
	if s.viewReason(f) != "" {
		out = append(out, filterView)
	}
	if !slices.Contains(s.in.labels, f.label) {
		out = append(out, filterLabel)
	}
	if s.req.Repository != "" && f.repository != s.req.Repository {
		out = append(out, filterRepository)
	}
	if s.about != nil && !s.about[k] {
		out = append(out, filterThing)
	}
	return out
}

// viewReason returns why the view hides a node, or "" if it shows it
// (requirement "Search shows what is valid now by default"). As of T shows
// what was recorded and not yet expired at T and valid at T, an empty end
// counting as open; a superseded node counts as expired only from its
// valid_to on, when the node that replaces it starts (draft ADR 0045).
// Current is as of the time of the call; history shows everything. Times are
// stored so that text order is time order (D6).
func (s *search) viewReason(f fact) string {
	if s.in.view == ViewHistory {
		return ""
	}
	at := s.in.at
	coming := f.status == Superseded && f.validTo > at
	switch {
	case f.recordedAt > at:
		return NotYetRecorded
	case f.expiredAt != "" && f.expiredAt <= at && !coming:
		return f.status
	case f.validFrom > at:
		return NotYetValid
	case f.validTo != "" && f.validTo <= at:
		return NoLongerValid
	}
	return ""
}

// merge orders the nodes of several phrasings' lists that keep lets
// through: those that hold all the words of a phrasing first, each group by
// a node's best place in any list, then its next best, and so on, then by id
// (requirement "Several phrasings are merged by the best place"; D5: no
// constant, unlike reciprocal rank fusion). best is the list in which a node
// has its best place, one where it holds all the words on a tie, else the
// first.
func merge(lists []ranked, keep func(int64) bool) (keys []int64, full map[int64]bool, best map[int64]int) {
	places := map[int64][]int{}
	full, best = map[int64]bool{}, map[int64]int{}
	for i, l := range lists {
		place := 0
		for _, k := range l.keys {
			if !keep(k) {
				continue
			}
			p, seen := places[k]
			if !seen {
				keys = append(keys, k)
			}
			if b := best[k]; !seen || place < p[0] || (place == p[0] && l.full[k] && !lists[b].full[k]) {
				best[k] = i
			}
			places[k] = append(p, place)
			slices.Sort(places[k])
			if l.full[k] {
				full[k] = true
			}
			place++
		}
	}
	for k, p := range places {
		for len(p) < len(lists) {
			p = append(p, math.MaxInt)
		}
		places[k] = p
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if full[a] != full[b] {
			return full[a]
		}
		if c := slices.Compare(places[a], places[b]); c != 0 {
			return c < 0
		}
		return a < b
	})
	return keys, full, best
}

// page returns the places [from, to) of an answer of total nodes, of which
// the first full hold all the words of a phrasing: count from start, both
// counted from 1, or without a count defaultCount that end after the last
// node with all the words if there is one (requirement "The caller decides
// how many results it gets").
func page(total, full, start, count int) (from, to int) {
	from = min(max(start, 1)-1, total)
	n := count
	if n == 0 {
		n = defaultCount
	}
	to = total
	if n < total-from {
		to = from + n
	}
	if count == 0 && full > from && full < to {
		to = full
	}
	return from, to
}

// result is the node k as a search answers it, with the words it misses in
// the phrasing of the list best, and, if marks is set, how it was closed.
func (s *search) result(ctx context.Context, k int64, best int, marks bool) (Result, error) {
	n, _, err := nodeIn(ctx, s.tx, s.sc, k)
	if err != nil {
		return Result{}, err
	}
	r := Result{
		ID: n.ID, Label: n.Label, Tags: n.Tags, Repository: n.Repository,
		Title: n.Title, Name: n.Name, File: n.File, Body: n.Body,
		WrittenBy: WrittenBy{Agent: n.Provenance.Agent, Session: n.Provenance.Session, At: n.RecordedAt},
		Missing:   []string{}, key: k,
	}
	p, l := s.phrasings[best], s.lists[best]
	for i, w := range p.words {
		if w.looked() && !l.holds[i][k] {
			r.Missing = append(r.Missing, w.word)
		}
	}
	if r.About, err = aboutOf(ctx, s.tx, s.sc, k); err != nil {
		return Result{}, err
	}
	if r.ContradictedBy, err = contradictions(ctx, s.tx, s.sc, k); err != nil {
		return Result{}, err
	}
	if r.Replacement, err = replacementOf(ctx, s.tx, s.sc, n, s.in.now); err != nil {
		return Result{}, err
	}
	if r.Replaces, err = replacesOf(ctx, s.tx, s.sc, n, s.in.now); err != nil {
		return Result{}, err
	}
	if marks {
		if r.SupersededBy, err = supersededBy(ctx, s.tx, s.sc, n); err != nil {
			return Result{}, err
		}
		if n.Status == Retracted {
			r.RetractedAt = n.ExpiredAt
		}
	}
	return r, nil
}

// aboutOf returns the things of the project that the node key is about.
func aboutOf(ctx context.Context, tx *sql.Tx, sc scope, key int64) ([]NodeRef, error) {
	dsts, err := keyColumn(ctx, tx, "SELECT dst FROM links WHERE src = ? AND label = ? ORDER BY id", key, About)
	if err != nil {
		return nil, err
	}
	out := []NodeRef{}
	for _, d := range dsts {
		n, ok, err := nodeIn(ctx, tx, sc, d)
		if err != nil {
			return nil, err
		}
		if ok && n.Label == Thing {
			out = append(out, NodeRef{ID: n.ID, Name: n.Name})
		}
	}
	return out, nil
}

// contradictions returns the active nodes of the project that a contradicts
// link ties to the node key in either direction (requirement "A result shows
// what contradicts it"; ADR 0006).
func contradictions(ctx context.Context, tx *sql.Tx, sc scope, key int64) ([]NodeRef, error) {
	others, err := keyColumn(ctx, tx, `SELECT CASE WHEN src = ? THEN dst ELSE src END FROM links
		WHERE label = ? AND (src = ? OR dst = ?) ORDER BY id`, key, Contradicts, key, key)
	if err != nil {
		return nil, err
	}
	out := []NodeRef{}
	for _, o := range others {
		n, ok, err := nodeIn(ctx, tx, sc, o)
		if err != nil {
			return nil, err
		}
		if ok && n.Status == Active {
			out = append(out, NodeRef{ID: n.ID, Title: n.Title})
		}
	}
	return out, nil
}

// explain lists every word of each phrasing with the step that found it,
// and for every step but whole the words used instead, as far as the
// results hold them (requirement "The answer says how each word was
// found").
func (s *search) explain(ctx context.Context, results []Result) ([]Phrasing, error) {
	keys := make([]int64, len(results))
	for i, r := range results {
		keys[i] = r.key
	}
	ids, err := json.Marshal(keys)
	if err != nil {
		return nil, err
	}
	held := map[string]bool{}
	out := []Phrasing{}
	for _, p := range s.phrasings {
		ph := Phrasing{Q: p.q, Words: []WordFound{}}
		for _, w := range p.words {
			wf := WordFound{Word: w.word, Found: w.found}
			for _, a := range w.alts {
				if w.found == FoundWhole || len(keys) == 0 || slices.Contains(wf.As, a.word) {
					continue
				}
				ok, seen := held[a.expr]
				if !seen {
					err := s.tx.QueryRowContext(ctx, `SELECT count(*) > 0 FROM nodes_fts WHERE nodes_fts MATCH ?
						AND rowid IN (SELECT value FROM json_each(?))`, a.expr, string(ids)).Scan(&ok)
					if err != nil {
						return nil, err
					}
					held[a.expr] = ok
				}
				if ok {
					wf.As = append(wf.As, a.word)
				}
			}
			ph.Words = append(ph.Words, wf)
		}
		out = append(out, ph)
	}
	return out, nil
}

// next suggests in plain words what to try next (requirement "An answer
// says what to try next").
func (s *search) next(res SearchResult) []string {
	const otherWords = "Ask again in other words; one call can hold several phrasings."
	out := []string{}
	switch near := s.nearFull(); {
	case s.onlyCommon():
		out = append(out, "The query holds only common words, which a search leaves out. "+
			"Ask with the words that name what you look for; one call can hold several phrasings.")
	case !near && res.Matches > 0:
		out = append(out, "No note holds all the words, so these are only partial matches. "+otherWords)
	case !near:
		out = append(out, "No note holds all the words. "+otherWords)
	case res.Matches > 0 && res.WithAllWords == 0:
		// A node that the view or a filter left out holds all the words.
		out = append(out, "No result holds all the words, so these are only partial matches.")
	}
	for _, filter := range []string{filterLabel, filterRepository, filterThing} {
		if msg := s.leftOut(filter); msg != "" {
			out = append(out, msg)
		}
	}
	if res.Matches == 0 && res.Hidden.Matches > 0 {
		out = append(out, oneOrMany(res.Hidden.Matches,
			"1 node matches that the view %[2]s hides; it is listed in hidden. Search with the view %[3]s to get it as a result.",
			"%[1]d nodes match that the view %[2]s hides; they are listed in hidden. Search with the view %[3]s to get them as results.",
			s.in.view, ViewHistory))
	}
	if res.NextStart > 0 {
		out = append(out, oneOrMany(res.Matches-res.NextStart+1,
			"1 more node matches; ask again with start %[2]d to get it.",
			"%[1]d more nodes match; ask again with start %[2]d to get them.", res.NextStart))
	}
	return out
}

// oneOrMany is the sentence one for n = 1, else many, with n and args filled
// in.
func oneOrMany(n int, one, many string, args ...any) string {
	if n == 1 {
		many = one
	}
	return fmt.Sprintf(many, append([]any{n}, args...)...)
}

// onlyCommon reports whether every phrasing holds words, all of them common.
func (s *search) onlyCommon() bool {
	for _, p := range s.phrasings {
		if len(p.words) == 0 || slices.ContainsFunc(p.words, queryWord.looked) {
			return false
		}
	}
	return true
}

// nearFull reports whether a node that at most one filter leaves out holds
// all the words of a phrasing. A thing counts only if the call asks for
// things: the notes about it hold its name too, and one without a note, whose
// notes left the project with their repository, helps nobody.
func (s *search) nearFull() bool {
	for _, l := range s.lists {
		for k := range l.full {
			if len(s.misses[k]) <= 1 && (s.facts[k].label != Thing || slices.Contains(s.in.labels, Thing)) {
				return true
			}
		}
	}
	return false
}

// leftOut says how many matching nodes only the call's filter left out, and
// in which repositories, or "" if none. A label filter is counted against
// the default labels, which a search without it returns.
func (s *search) leftOut(filter string) string {
	var what string
	switch {
	case filter == filterLabel && len(s.req.Labels) > 0:
		what = "label " + strings.Join(s.in.labels, ", ")
	case filter == filterRepository && s.req.Repository != "":
		what = "repository " + s.req.Repository
	case filter == filterThing && s.req.File != "":
		what = "file " + s.req.File
	case filter == filterThing && s.req.Name != "":
		what = "name " + s.req.Name
	default:
		return ""
	}
	byRepo := map[string]int{}
	n := 0
	for k, f := range s.facts {
		if slices.Equal(s.misses[k], []string{filter}) && (filter != filterLabel || slices.Contains(defaultLabels, f.label)) {
			byRepo[f.repository]++
			n++
		}
	}
	if n == 0 {
		return ""
	}
	var repos []string
	for r, c := range byRepo {
		repos = append(repos, fmt.Sprintf("%s (%d)", r, c))
	}
	slices.Sort(repos)
	return oneOrMany(n, "The filter %[2]s left out 1 node that matches, in %[3]s; the search covers it without the filter.",
		"The filter %[2]s left out %[1]d nodes that match, in %[3]s; the search covers them without the filter.",
		what, strings.Join(repos, ", "))
}

// keyColumn returns the one column of the rows of the query q, as rows of
// nodes.
func keyColumn(ctx context.Context, tx *sql.Tx, q string, args ...any) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []int64
	for rows.Next() {
		var k int64
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}
