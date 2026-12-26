package kb

import (
	"context"
	"database/sql"
	"errors"
)

// Link adds one link from the node From to the node To, or, for an about
// link, to the thing of File or Name, which it creates if there is none
// (requirement "Link adds a link between two nodes"). A replaces link closes
// To as Supersede does.
func (k *KB) Link(ctx context.Context, req LinkRequest) (LinkResult, error) {
	label := req.Label
	if label == "" {
		label = RelatedTo
	}
	if err := checkLinkLabel(label); err != nil {
		return LinkResult{}, err
	}
	if err := req.check(); err != nil {
		return LinkResult{}, err
	}
	targets := 0
	for _, t := range []string{req.To, req.File, req.Name} {
		if t != "" {
			targets++
		}
	}
	switch {
	case targets != 1:
		return LinkResult{}, invalid("give exactly one of to, file and name. Nothing was saved.")
	case req.To == "" && label != About:
		return LinkResult{}, invalid("only an %s link can lead to a file or a name; link to a node by its id. Nothing was saved.", About)
	}
	p, err := placeOf(req.Folder)
	if err != nil {
		return LinkResult{}, err
	}
	var files []located
	var names []string
	if req.File != "" {
		if files, err = p.locate(ctx, []string{req.File}); err != nil {
			return LinkResult{}, err
		}
	}
	if req.Name != "" {
		names = []string{req.Name}
	}
	var alike Similar
	err = k.readTx(ctx, func(tx *sql.Tx) error {
		sc, err := p.scope(ctx, tx)
		if err != nil {
			return err
		}
		refs, err := refsOf(ctx, tx, sc, files, names)
		if err != nil {
			return err
		}
		alike, err = similar(ctx, tx, sc, similarTo{things: refs, count: defaultSimilar})
		return err
	})
	if err != nil {
		return LinkResult{}, err
	}
	var res LinkResult
	err = k.store(ctx, p, req.Caller, func(tx *sql.Tx, sc scope, st stamp) error {
		from, err := nodeByID(ctx, tx, sc, req.From)
		if err != nil {
			return err
		}
		dst, created, err := linkTarget(ctx, tx, sc, st, req.To, files, names)
		if err != nil {
			return err
		}
		if dst.key == from.key {
			return invalid("%s cannot be linked to itself. Nothing was saved.", from.ID)
		}
		if label == Replaces {
			reopened, err := closeBy(ctx, tx, sc, st, &dst, &from)
			if err != nil {
				return err
			}
			c, err := closedNode(ctx, tx, sc, dst.key)
			if err != nil {
				return err
			}
			c.Reopened = reopened
			res.Closed, dst = &c, c.Node
		} else {
			if err := addLink(ctx, tx, st, &from, label, &dst); err != nil {
				return err
			}
			if label == About {
				if err := reindex(ctx, tx, from.key); err != nil {
					return err
				}
			}
		}
		if res.Link, err = edge(ctx, tx, &from, label, &dst); err != nil {
			return err
		}
		res.Link.Created = created
		return nil
	})
	res.Similar = alike
	return res, err
}

// linkTarget returns the node that a link call leads to: the node to, or the
// thing of its one file or name, and whether the call created that thing.
func linkTarget(ctx context.Context, tx *sql.Tx, sc scope, st stamp, to string, files []located, names []string) (Node, bool, error) {
	if to != "" {
		n, err := nodeByID(ctx, tx, sc, to)
		return n, false, err
	}
	refs, err := refsOf(ctx, tx, sc, files, names)
	if err != nil {
		return Node{}, false, err
	}
	keys, created, err := thingsOf(ctx, tx, st, refs)
	if err != nil {
		return Node{}, false, err
	}
	n, _, err := nodeIn(ctx, tx, sc, keys[0])
	return n, created[n.key], err
}

// addLink stores the link src label dst, and refuses it with 409 if it
// exists (requirement "Links have one of five labels").
func addLink(ctx context.Context, tx *sql.Tx, st stamp, src *Node, label string, dst *Node) error {
	exists, err := hasLink(ctx, tx, src.key, label, dst.key)
	if err != nil {
		return err
	}
	if exists {
		return conflict("the link %s %s %s exists already. Nothing was changed.", src.ID, label, dst.ID)
	}
	return insertLink(ctx, tx, st, src.key, label, dst.key)
}

// Tag adds tags to a decision or a note, each with the provenance of the
// call; a tag that the node has already changes nothing (requirement "Tags
// are free and record who added them").
func (k *KB) Tag(ctx context.Context, req TagRequest) (TagResult, error) {
	if err := req.check(); err != nil {
		return TagResult{}, err
	}
	tags, err := normalTags(req.Tags)
	if err != nil {
		return TagResult{}, err
	}
	if len(tags) == 0 {
		return TagResult{}, invalid("tags are missing: give at least one tag. Nothing was saved.")
	}
	p, err := placeOf(req.Folder)
	if err != nil {
		return TagResult{}, err
	}
	var alike Similar
	err = k.readTx(ctx, func(tx *sql.Tx) error {
		sc, err := p.scope(ctx, tx)
		if err != nil {
			return err
		}
		n, err := nodeByID(ctx, tx, sc, req.Node)
		if err != nil {
			return err
		}
		alike, err = similar(ctx, tx, sc, similarTo{tagged: n.key, tags: tags, count: defaultSimilar})
		return err
	})
	if err != nil {
		return TagResult{}, err
	}
	var res TagResult
	err = k.store(ctx, p, req.Caller, func(tx *sql.Tx, sc scope, st stamp) error {
		n, err := nodeByID(ctx, tx, sc, req.Node)
		if err != nil {
			return err
		}
		if n.Label == Thing {
			return invalid("%s is a thing, which has no tags: tag a note about it. Nothing was saved.", n.ID)
		}
		added := false
		for _, t := range tags {
			ok, err := insertTag(ctx, tx, st, n.key, t)
			if err != nil {
				return err
			}
			added = added || ok
		}
		if added {
			if err := reindex(ctx, tx, n.key); err != nil {
				return err
			}
		}
		res.Node = n.ID
		res.Tags, err = tagRecords(ctx, tx, n.key)
		return err
	})
	res.Similar = alike
	return res, err
}

// Supersede closes the node Old, which the node New replaces, and adds the
// link New replaces Old with the provenance of the call (requirements
// "Supersede closes the old node" and "Any agent may close a node, on the
// record").
func (k *KB) Supersede(ctx context.Context, req SupersedeRequest) (Closed, error) {
	if err := req.check(); err != nil {
		return Closed{}, err
	}
	p, err := placeOf(req.Folder)
	if err != nil {
		return Closed{}, err
	}
	var res Closed
	err = k.store(ctx, p, req.Caller, func(tx *sql.Tx, sc scope, st stamp) error {
		old, err := nodeByID(ctx, tx, sc, req.Old)
		if err != nil {
			return err
		}
		nw, err := nodeByID(ctx, tx, sc, req.New)
		if err != nil {
			return err
		}
		reopened, err := closeBy(ctx, tx, sc, st, &old, &nw)
		if err != nil {
			return err
		}
		res, err = closedNode(ctx, tx, sc, old.key)
		res.Reopened = reopened
		return err
	})
	return res, err
}

// closeBy closes the active decision or note old, which the active node nw
// replaces (requirement "Supersede closes the old node"; design.md of change
// 106, D1). Its expired_at becomes the time of the call (D6), and its
// valid_to the first that applies: its own valid_from if it starts after the
// call, so that a plan changed before it began never holds (D3); nw's
// valid_from if that is later than old's, so that old stays in force until nw
// starts (draft ADR 0045); else the time of the call, so that no interval
// ends before it starts. It adds the link nw replaces old, and returns the
// nodes that closing old reopened.
func closeBy(ctx context.Context, tx *sql.Tx, sc scope, st stamp, old, nw *Node) ([]Summary, error) {
	switch {
	case old.key == nw.key:
		return nil, invalid("%s cannot supersede itself. Nothing was saved.", old.ID)
	case old.Label == Thing || nw.Label == Thing:
		return nil, invalid("a thing is only a name and is never superseded or supersedes; supersede a decision or a note. Nothing was saved.")
	case old.Status != Active:
		return nil, supersededAgain(ctx, tx, sc, st, old)
	case nw.Status != Active:
		return nil, conflict("%s is %s, so it cannot replace another node. Nothing was changed.", nw.ID, nw.Status)
	}
	validTo := st.at
	switch {
	case old.ValidFrom > st.at:
		validTo = old.ValidFrom
	case nw.ValidFrom > old.ValidFrom:
		validTo = nw.ValidFrom
	}
	if _, err := tx.ExecContext(ctx, "UPDATE nodes SET status = ?, valid_to = ?, expired_at = ? WHERE id = ?",
		Superseded, validTo, st.at, old.key); err != nil {
		return nil, err
	}
	if err := insertLink(ctx, tx, st, nw.key, Replaces, old.key); err != nil {
		return nil, err
	}
	return reopen(ctx, tx, sc, st, old)
}

// Retract closes an active decision or note that was wrong, keeps it with
// its tags and links, and records who retracted it (requirement "Retract
// closes a node that was wrong").
func (k *KB) Retract(ctx context.Context, req RetractRequest) (Closed, error) {
	if err := req.check(); err != nil {
		return Closed{}, err
	}
	p, err := placeOf(req.Folder)
	if err != nil {
		return Closed{}, err
	}
	var res Closed
	err = k.store(ctx, p, req.Caller, func(tx *sql.Tx, sc scope, st stamp) error {
		n, err := nodeByID(ctx, tx, sc, req.Node)
		if err != nil {
			return err
		}
		switch {
		case n.Label == Thing:
			return invalid("%s is a thing, which is only a name and is never retracted; retract a decision or a note. Nothing was saved.", n.ID)
		case n.Status != Active:
			// A closed interval is never moved.
			return conflict("%s is %s already, so it cannot be retracted. Nothing was changed.", n.ID, n.Status)
		}
		if _, err := tx.ExecContext(ctx, "UPDATE nodes SET status = ?, expired_at = ? WHERE id = ?", Retracted, st.at, n.key); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO retractions (node_id, recorded_at, repository_id,
			agent, session, machine, branch, commit_sha, source) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			n.key, st.at, st.repo, st.agent, st.session, st.machine, st.branch, st.commit, st.source); err != nil {
			return err
		}
		reopened, err := reopen(ctx, tx, sc, st, &n)
		if err != nil {
			return err
		}
		res, err = closedNode(ctx, tx, sc, n.key)
		res.Reopened = reopened
		return err
	})
	return res, err
}

// closedNode is the answer about the node key that a call closed: the node,
// its replaces link or its retraction, and its dependents.
func closedNode(ctx context.Context, tx *sql.Tx, sc scope, key int64) (Closed, error) {
	n, _, err := nodeIn(ctx, tx, sc, key)
	if err != nil {
		return Closed{}, err
	}
	c := Closed{Node: n}
	if l, err := replacedBy(ctx, tx, key); err != nil {
		return Closed{}, err
	} else if l != nil {
		by, _, err := nodeIn(ctx, tx, sc, l.src)
		if err != nil {
			return Closed{}, err
		}
		l.From, l.To = by.ID, n.ID
		c.Link = &l.Link
	}
	if c.Retraction, err = retraction(ctx, tx, key); err != nil {
		return Closed{}, err
	}
	c.Dependents, err = dependents(ctx, tx, sc, key)
	return c, err
}

// replacedBy returns the latest replaces link to the node key, or nil: a node
// that was reopened can be replaced again (design.md of change 106, D4).
func replacedBy(ctx context.Context, tx *sql.Tx, key int64) (*linkRow, error) {
	l, err := scanLink(tx.QueryRowContext(ctx, "SELECT "+linkCols+linkFrom+"WHERE l.dst = ? AND l.label = ? ORDER BY l.id DESC LIMIT 1",
		key, Replaces))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}
