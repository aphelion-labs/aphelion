package kb

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// A replacement that starts later leaves the old node in force until then
// (draft ADR 0045; design.md of change 106, D2 to D6). The old node is
// superseded from the call on, and its valid_to is the start of the new one;
// these functions read what follows from those stored times at the time of a
// call.

// comingGoneNote says that the node that replaces a node in force is no
// longer in the project, without its id or title (requirement "A link that
// leads out of the project is not shown").
const comingGoneNote = "the node that replaces it is no longer in the project"

// midnight is the end of a stored time that is midnight UTC, which a
// statement leaves out and shows the date alone (D6).
const midnight = "T00:00:00Z"

// inForce reports whether n is in force with a replacement that has not
// started at now: superseded, with valid_from ≤ now < valid_to (D5).
func inForce(n Node, now string) bool {
	return n.Status == Superseded && n.ValidFrom <= now && now < n.ValidTo
}

// shownTime is a stored time as a statement shows it: its date when it is
// midnight UTC, else the stored time (D6).
func shownTime(at string) string {
	if date, ok := strings.CutSuffix(at, midnight); ok {
		return date
	}
	return at
}

// replacementOf returns the replacement of n that has not started at now,
// from n's latest replaces link, or nil if n is not in force that way.
func replacementOf(ctx context.Context, tx *sql.Tx, sc scope, n Node, now string) (*Replacement, error) {
	if !inForce(n, now) {
		return nil, nil
	}
	r := &Replacement{Note: comingGoneNote, From: n.ValidTo}
	l, err := replacedBy(ctx, tx, n.key)
	if err != nil || l == nil {
		return r, err
	}
	by, ok, err := nodeIn(ctx, tx, sc, l.src)
	if err != nil {
		return nil, err
	}
	if ok {
		s := by.summary()
		r.Node, r.Note = &s, ""
	}
	return r, nil
}

// replacesOf returns the nodes of the project that m replaces and that are
// in force at now because m has not started, each with m's start, in the
// order of the links (D5).
func replacesOf(ctx context.Context, tx *sql.Tx, sc scope, m Node, now string) ([]Replacement, error) {
	keys, err := keyColumn(ctx, tx, `SELECT n.id FROM links l JOIN nodes n ON n.id = l.dst
		WHERE l.src = ? AND l.label = ? AND n.status = ? AND n.valid_from <= ? AND n.valid_to > ?
		AND l.id = (SELECT max(id) FROM links WHERE dst = n.id AND label = ?) ORDER BY l.id`,
		m.key, Replaces, Superseded, now, now, Replaces)
	if err != nil {
		return nil, err
	}
	var out []Replacement
	for _, k := range keys {
		n, ok, err := nodeIn(ctx, tx, sc, k)
		if err != nil {
			return nil, err
		}
		if ok {
			s := n.summary()
			out = append(out, Replacement{Node: &s, From: n.ValidTo})
		}
	}
	return out, nil
}

// notice is the statement at the top of an answer that holds a replacement
// that has not started: one line for each pair of the node in force and the
// node that replaces it, in the order in which the first of the two appears
// in the answer, each pair once (requirement "A coming replacement comes with
// a statement at the top"). It is built with the answer and never stored.
// Each title is quoted with %q, so that no title can end its line or seem to
// (D6).
type notice struct {
	seen  map[[2]string]bool
	lines []string
}

// add adds the pairs of the node id titled title: itself and its
// replacement, then itself and each node that it replaces.
func (b *notice) add(id, title string, replacement *Replacement, replaces []Replacement) {
	if replacement != nil {
		b.line(id, title, replacement.Node, replacement.From)
	}
	for _, r := range replaces {
		b.line(r.Node.ID, r.Node.Title, &Summary{ID: id, Title: title}, r.From)
	}
}

// line adds the statement for the node oldID in force until from, when nw
// replaces it; nw is nil when it is no longer in the project.
func (b *notice) line(oldID, oldTitle string, nw *Summary, from string) {
	pair := [2]string{oldID, ""}
	if nw != nil {
		pair[1] = nw.ID
	}
	if b.seen[pair] {
		return
	}
	if b.seen == nil {
		b.seen = map[[2]string]bool{}
	}
	b.seen[pair] = true
	if nw == nil {
		b.lines = append(b.lines, fmt.Sprintf("%[1]s %[2]q is replaced on %[3]s by a node that is no longer in this project. "+
			"Until then %[1]s holds. If what you make is still used on or after %[3]s, tell your user about the change.",
			oldID, oldTitle, shownTime(from)))
		return
	}
	b.lines = append(b.lines, fmt.Sprintf("%[1]s %[2]q is replaced by %[3]s %[4]q on %[5]s. "+
		"Until then %[1]s holds, so do not build %[3]s early. If what you make is still used on or after %[5]s, "+
		"make it right for %[3]s as well, and tell your user about the change.",
		oldID, oldTitle, nw.ID, nw.Title, shownTime(from)))
}

func (b *notice) String() string { return strings.Join(b.lines, "\n") }

// supersededAgain is the refusal to supersede old, which is not active. When
// old is in force because the node that replaces it has not started, it
// names that node and its start: a node has one planned replacement at a
// time, which is changed by superseding or retracting that node (D4).
func supersededAgain(ctx context.Context, tx *sql.Tx, sc scope, st stamp, old *Node) error {
	r, err := replacementOf(ctx, tx, sc, *old, st.at)
	switch {
	case err != nil:
		return err
	case r == nil:
		return conflict("%s is %s already, so it cannot be superseded. Nothing was changed.", old.ID, old.Status)
	case r.Node == nil:
		return conflict("%s is superseded already by a node that is no longer in this project, which starts on %s; "+
			"until then %s holds, and it has one planned replacement at a time. Nothing was changed.", old.ID, shownTime(r.From), old.ID)
	}
	return conflict("%s is superseded already by %s, which starts on %s; until then %s holds, and it has one planned replacement at a time. "+
		"Supersede or retract %s instead. Nothing was changed.", old.ID, r.Node.ID, shownTime(r.From), old.ID, r.Node.ID)
}

// reopen makes active again, with an empty valid_to and expired_at, each
// node that m was to replace when a call closes m before its valid_from:
// each node whose latest replaces link comes from m and that is still
// superseded. The replaces link stays. It returns those of the project.
// Closing m from its start on changes no other node (requirement "A
// replacement that ends before it starts leaves the old node in force").
func reopen(ctx context.Context, tx *sql.Tx, sc scope, st stamp, m *Node) ([]Summary, error) {
	if st.at >= m.ValidFrom {
		return nil, nil
	}
	keys, err := keyColumn(ctx, tx, `SELECT n.id FROM links l JOIN nodes n ON n.id = l.dst
		WHERE l.src = ? AND l.label = ? AND n.status = ?
		AND l.id = (SELECT max(id) FROM links WHERE dst = n.id AND label = ?) ORDER BY l.id`,
		m.key, Replaces, Superseded, Replaces)
	if err != nil {
		return nil, err
	}
	var out []Summary
	for _, k := range keys {
		if _, err := tx.ExecContext(ctx, "UPDATE nodes SET status = ?, valid_to = NULL, expired_at = NULL WHERE id = ?", Active, k); err != nil {
			return nil, err
		}
		n, ok, err := nodeIn(ctx, tx, sc, k)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, n.summary())
		}
	}
	return out, nil
}
