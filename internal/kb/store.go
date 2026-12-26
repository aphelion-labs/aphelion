package kb

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

// nodeCols are the columns of a node and the name of its repository now,
// for scanNode, from nodes n joined with repositories r.
const nodeCols = `n.id, n.label, n.title, n.is_file, n.body, n.status, n.valid_from, coalesce(n.valid_to, ''),
	n.recorded_at, coalesce(n.expired_at, ''), n.agent, n.session, n.machine, r.name, n.branch, n.commit_sha, n.source`

// nodeFrom joins a node with its repository, for a condition on both.
const nodeFrom = " FROM nodes n JOIN repositories r ON r.id = n.repository_id "

func scanNode(row interface{ Scan(...any) error }) (Node, error) {
	var n Node
	var title string
	p := &n.Provenance
	err := row.Scan(&n.key, &n.Label, &title, &n.File, &n.Body, &n.Status, &n.ValidFrom, &n.ValidTo,
		&n.RecordedAt, &n.ExpiredAt, &p.Agent, &p.Session, &p.Machine, &p.Repository, &p.Branch, &p.Commit, &p.Source)
	if err != nil {
		return Node{}, err
	}
	n.ID = formatID(n.Label, n.key)
	n.Repository = p.Repository
	if n.Label == Thing {
		n.Name = title
	} else {
		n.Title = title
		n.File = false
	}
	return n, nil
}

// nodeIn returns the node key if it is in the project of sc, and ok false
// if there is none or it is in another project, which a caller must not be
// able to tell apart (requirement "A downloaded folder reaches only its own
// notes").
func nodeIn(ctx context.Context, tx *sql.Tx, sc scope, key int64) (n Node, ok bool, err error) {
	n, err = scanNode(tx.QueryRowContext(ctx, "SELECT "+nodeCols+nodeFrom+"WHERE n.id = ? AND r.project = ?", key, sc.project))
	if errors.Is(err, sql.ErrNoRows) {
		return Node{}, false, nil
	}
	if err != nil {
		return Node{}, false, err
	}
	n.Tags, err = tagsOf(ctx, tx, key)
	return n, err == nil, err
}

// summaries returns the summary of each node of keys.
func summaries(ctx context.Context, tx *sql.Tx, keys []int64) (map[int64]Summary, error) {
	ids, err := json.Marshal(keys)
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+nodeCols+nodeFrom+"WHERE n.id IN (SELECT value FROM json_each(?))", string(ids))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[int64]Summary{}
	for rows.Next() {
		n, err := scanNode(rows)
		if err != nil {
			return nil, err
		}
		out[n.key] = n.summary()
	}
	return out, rows.Err()
}

// nodeByID returns the node that id names in the project of sc, or 404 in
// the same words whether it does not exist or is in another project.
func nodeByID(ctx context.Context, tx *sql.Tx, sc scope, id string) (Node, error) {
	label, key, err := parseID(id)
	if err != nil {
		return Node{}, err
	}
	n, ok, err := nodeIn(ctx, tx, sc, key)
	if err != nil {
		return Node{}, err
	}
	if !ok || n.Label != label {
		return Node{}, notFound("there is no node %s. Nothing was saved.", id)
	}
	return n, nil
}

// tagsOf returns the tags of the node key, shown with #, in the order they
// were added.
func tagsOf(ctx context.Context, tx *sql.Tx, key int64) ([]string, error) {
	rows, err := tx.QueryContext(ctx, "SELECT tag FROM tags WHERE node_id = ? ORDER BY rowid", key)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	tags := []string{}
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		tags = append(tags, showTag(t))
	}
	return tags, rows.Err()
}

// tagRecords returns the tags of the node key with who added each, in the
// order they were added.
func tagRecords(ctx context.Context, tx *sql.Tx, key int64) ([]TagRecord, error) {
	rows, err := tx.QueryContext(ctx, `SELECT t.tag, t.recorded_at, t.agent, t.session, t.machine, r.name, t.branch, t.commit_sha, t.source
		FROM tags t JOIN repositories r ON r.id = t.repository_id WHERE t.node_id = ? ORDER BY t.rowid`, key)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	recs := []TagRecord{}
	for rows.Next() {
		var t TagRecord
		p := &t.Provenance
		if err := rows.Scan(&t.Tag, &t.RecordedAt, &p.Agent, &p.Session, &p.Machine, &p.Repository, &p.Branch, &p.Commit, &p.Source); err != nil {
			return nil, err
		}
		t.Tag = showTag(t.Tag)
		recs = append(recs, t)
	}
	return recs, rows.Err()
}

// retraction returns the retraction record of the node key, or nil.
func retraction(ctx context.Context, tx *sql.Tx, key int64) (*Retraction, error) {
	var x Retraction
	p := &x.Provenance
	err := tx.QueryRowContext(ctx, `SELECT x.recorded_at, x.agent, x.session, x.machine, r.name, x.branch, x.commit_sha, x.source
		FROM retractions x JOIN repositories r ON r.id = x.repository_id WHERE x.node_id = ?`, key).
		Scan(&x.RecordedAt, &p.Agent, &p.Session, &p.Machine, &p.Repository, &p.Branch, &p.Commit, &p.Source)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &x, nil
}

// linkRow is a stored link with the rows of its ends.
type linkRow struct {
	Link
	src, dst int64
}

// linkCols are the columns of a link and the name of the call's repository
// now, for scanLink, from links l joined with repositories r.
const linkCols = `l.src, l.label, l.dst, l.valid_from, coalesce(l.valid_to, ''), l.recorded_at, coalesce(l.expired_at, ''),
	l.agent, l.session, l.machine, r.name, l.branch, l.commit_sha, l.source`

const linkFrom = " FROM links l JOIN repositories r ON r.id = l.repository_id "

func scanLink(row interface{ Scan(...any) error }) (linkRow, error) {
	var l linkRow
	p := &l.Provenance
	err := row.Scan(&l.src, &l.Label, &l.dst, &l.ValidFrom, &l.ValidTo, &l.RecordedAt, &l.ExpiredAt,
		&p.Agent, &p.Session, &p.Machine, &p.Repository, &p.Branch, &p.Commit, &p.Source)
	return l, err
}

// edge returns the link from src with label to dst as an edge whose other
// end is other.
func edge(ctx context.Context, tx *sql.Tx, src *Node, label string, other *Node) (Edge, error) {
	l, err := scanLink(tx.QueryRowContext(ctx, "SELECT "+linkCols+linkFrom+"WHERE l.src = ? AND l.label = ? AND l.dst = ?",
		src.key, label, other.key))
	if err != nil {
		return Edge{}, err
	}
	l.From, l.To = src.ID, other.ID
	return Edge{Link: l.Link, Other: other.summary()}, nil
}

// linksAt returns every link that starts or ends at the node key, with label
// if it is not "", in the order they were made.
func linksAt(ctx context.Context, tx *sql.Tx, key int64, label string) ([]linkRow, error) {
	q := "SELECT " + linkCols + linkFrom + "WHERE (l.src = ? OR l.dst = ?)"
	args := []any{key, key}
	if label != "" {
		q += " AND l.label = ?"
		args = append(args, label)
	}
	rows, err := tx.QueryContext(ctx, q+" ORDER BY l.id", args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []linkRow
	for rows.Next() {
		l, err := scanLink(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// hasLink reports whether the link src label dst exists.
func hasLink(ctx context.Context, tx *sql.Tx, src int64, label string, dst int64) (bool, error) {
	var n int
	err := tx.QueryRowContext(ctx, "SELECT count(*) FROM links WHERE src = ? AND label = ? AND dst = ?", src, label, dst).Scan(&n)
	return n > 0, err
}

// dependents returns the active nodes of the project of sc that have a
// depends on link to the node key (requirement "Closing a node names what
// depended on it").
func dependents(ctx context.Context, tx *sql.Tx, sc scope, key int64) ([]Summary, error) {
	rows, err := tx.QueryContext(ctx, "SELECT "+nodeCols+nodeFrom+
		"JOIN links l ON l.src = n.id WHERE l.label = ? AND l.dst = ? AND n.status = ? AND r.project = ? ORDER BY n.id",
		DependsOn, key, Active, sc.project)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []Summary{}
	for rows.Next() {
		n, err := scanNode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n.summary())
	}
	return out, rows.Err()
}

// insertNode stores a node of repository repo with the provenance of st and
// returns its row. Its recorded_at is the call's time.
func insertNode(ctx context.Context, tx *sql.Tx, st stamp, repo int64, label, title string, isFile bool, body, validFrom string) (int64, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO nodes (repository_id, label, title, is_file, body, status, valid_from, recorded_at,
		agent, session, machine, branch, commit_sha, source) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		repo, label, title, isFile, body, Active, validFrom, st.at,
		st.agent, st.session, st.machine, st.branch, st.commit, st.source)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// insertLink stores the link src label dst with the provenance of st. It holds
// from validFrom on: the time of the call, but for a replaces link the
// valid_to of dst, when src takes over. Both ends are open (design.md of
// change 3, D6, and of change 106, D11).
func insertLink(ctx context.Context, tx *sql.Tx, st stamp, src int64, label string, dst int64, validFrom string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO links (src, label, dst, valid_from, recorded_at, repository_id,
		agent, session, machine, branch, commit_sha, source) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		src, label, dst, validFrom, st.at, st.repo, st.agent, st.session, st.machine, st.branch, st.commit, st.source)
	return err
}

// insertTag adds tag to the node key with the provenance of st, and reports
// whether the node did not have it yet; a tag that it has changes nothing.
func insertTag(ctx context.Context, tx *sql.Tx, st stamp, key int64, tag string) (bool, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO tags (node_id, tag, recorded_at, repository_id,
		agent, session, machine, branch, commit_sha, source) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (node_id, tag) DO NOTHING`,
		key, tag, st.at, st.repo, st.agent, st.session, st.machine, st.branch, st.commit, st.source)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
