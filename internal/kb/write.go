package kb

import (
	"context"
	"database/sql"
	"strings"
)

// Write stores a decision or a note with its tags, an about link to the
// thing of each file and name, and its links to other nodes, in one
// transaction: if any part fails, nothing is stored (requirements "A write
// is all or nothing" and "Notes about the same thing meet"). A replaces link
// closes the node it leads to, as Supersede does. Nothing else is changed,
// merged or deleted (ADR 0006). What is similar is looked up before the
// transaction, among what was there when the call came.
func (k *KB) Write(ctx context.Context, req WriteRequest) (WriteResult, error) {
	in, err := checkWrite(req)
	if err != nil {
		return WriteResult{}, err
	}
	p, err := placeOf(req.Folder)
	if err != nil {
		return WriteResult{}, err
	}
	files, err := p.locate(ctx, req.Files)
	if err != nil {
		return WriteResult{}, err
	}
	var alike Similar
	err = k.readTx(ctx, func(tx *sql.Tx) error {
		sc, err := p.scope(ctx, tx)
		if err != nil {
			return err
		}
		want := similarTo{text: []string{req.Title, req.Body}, tags: in.tags, count: in.similar}
		if want.links, err = linkedNodes(ctx, tx, sc, in.links); err != nil {
			return err
		}
		if want.things, err = refsOf(ctx, tx, sc, files, req.About); err != nil {
			return err
		}
		alike, err = similar(ctx, tx, sc, want)
		return err
	})
	if err != nil {
		return WriteResult{}, err
	}
	var res WriteResult
	err = k.store(ctx, p, req.Caller, func(tx *sql.Tx, sc scope, st stamp) error {
		links, err := linkedNodes(ctx, tx, sc, in.links)
		if err != nil {
			return err
		}
		refs, err := refsOf(ctx, tx, sc, files, req.About)
		if err != nil {
			return err
		}
		validFrom := in.validFrom
		if validFrom == "" {
			validFrom = st.at
		}
		key, err := insertNode(ctx, tx, st, st.repo, in.label, req.Title, false, req.Body, validFrom)
		if err != nil {
			return err
		}
		for _, t := range in.tags {
			if _, err := insertTag(ctx, tx, st, key, t); err != nil {
				return err
			}
		}
		w := writer{tx: tx, sc: sc, st: st, src: key, done: map[linkTo]bool{}}
		if err := w.about(ctx, refs); err != nil {
			return err
		}
		if err := w.links(ctx, links); err != nil {
			return err
		}
		if err := reindex(ctx, tx, key); err != nil {
			return err
		}
		res, err = w.result(ctx)
		return err
	})
	res.Similar = alike
	return res, err
}

// checkedWrite is what checkWrite makes of a write request.
type checkedWrite struct {
	label     string
	tags      []string
	links     []LinkTo
	validFrom string // "" for the time of the write
	similar   int
}

// checkWrite refuses invalid input before anything is read or stored, and
// fills in the defaults: the label note, the link label related to, and
// defaultSimilar similar nodes.
func checkWrite(req WriteRequest) (checkedWrite, error) {
	in := checkedWrite{label: req.Label, similar: req.Similar}
	if in.label == "" {
		in.label = Note
	}
	if err := checkNodeLabel(in.label); err != nil {
		return in, err
	}
	if in.label == Thing {
		return in, invalid("a thing is only a name and is not written: write a note about it, " +
			"with the thing in files or about. Nothing was saved.")
	}
	if strings.TrimSpace(req.Title) == "" {
		return in, invalid("title is missing: give the node a title. Nothing was saved.")
	}
	if err := req.check(); err != nil {
		return in, err
	}
	if req.ValidFrom != "" {
		v, err := parseTime("valid_from", req.ValidFrom)
		if err != nil {
			return in, err
		}
		in.validFrom = v
	}
	switch {
	case in.similar < 0:
		return in, invalid("similar must be a whole number of at least 1. Nothing was saved.")
	case in.similar == 0:
		in.similar = defaultSimilar
	}
	tags, err := normalTags(req.Tags)
	if err != nil {
		return in, err
	}
	in.tags = tags
	for _, l := range req.Links {
		if l.Label == "" {
			l.Label = RelatedTo
		}
		if err := checkLinkLabel(l.Label); err != nil {
			return in, err
		}
		in.links = append(in.links, l)
	}
	return in, nil
}

// nodeLink is a link that a write asks for, to a node of the project.
type nodeLink struct {
	label string
	dst   Node
}

// linkedNodes finds the nodes that links lead to. A write does so before it
// stores anything, so that an id which a node of the same write is about to
// get names no node (requirement "A write is all or nothing").
func linkedNodes(ctx context.Context, tx *sql.Tx, sc scope, links []LinkTo) ([]nodeLink, error) {
	var out []nodeLink
	for _, l := range links {
		dst, err := nodeByID(ctx, tx, sc, l.To)
		if err != nil {
			return nil, err
		}
		out = append(out, nodeLink{l.Label, dst})
	}
	return out, nil
}

// linkTo is a link of the node being written, to the row dst.
type linkTo struct {
	label string
	dst   int64
}

// writer adds the links of one write from its node src.
type writer struct {
	tx      *sql.Tx
	sc      scope
	st      stamp
	src     int64
	done    map[linkTo]bool // the links made, so that one named twice is made once
	order   []linkTo
	created map[int64]bool // the things this write created
	closed  []int64        // the nodes its replaces links closed
}

// about adds an about link to each thing.
func (w *writer) about(ctx context.Context, refs []thingRef) error {
	keys, created, err := thingsOf(ctx, w.tx, w.st, refs)
	if err != nil {
		return err
	}
	w.created = created
	for _, key := range keys {
		if err := w.link(ctx, About, key); err != nil {
			return err
		}
	}
	return nil
}

// links adds the links to nodes. A replaces link closes the node it leads
// to.
func (w *writer) links(ctx context.Context, links []nodeLink) error {
	for _, l := range links {
		dst := l.dst
		if l.label != Replaces {
			if err := w.link(ctx, l.label, dst.key); err != nil {
				return err
			}
			continue
		}
		if w.done[linkTo{Replaces, dst.key}] {
			continue
		}
		src, _, err := nodeIn(ctx, w.tx, w.sc, w.src)
		if err != nil {
			return err
		}
		if err := closeBy(ctx, w.tx, w.sc, w.st, &dst, &src); err != nil {
			return err
		}
		w.done[linkTo{Replaces, dst.key}] = true
		w.order = append(w.order, linkTo{Replaces, dst.key})
		w.closed = append(w.closed, dst.key)
	}
	return nil
}

// link adds the link from the node being written with label to dst, unless
// this write made it already.
func (w *writer) link(ctx context.Context, label string, dst int64) error {
	l := linkTo{label, dst}
	if w.done[l] {
		return nil
	}
	if err := insertLink(ctx, w.tx, w.st, w.src, label, dst, w.st.at); err != nil {
		return err
	}
	w.done[l] = true
	w.order = append(w.order, l)
	return nil
}

// result is the answer to the write. The nodes at the other ends of its links
// are read in one go; the links carry the time and the stamp of the call, as
// the node does, and a replaces link holds from the valid_to of the node that
// it closed.
func (w *writer) result(ctx context.Context) (WriteResult, error) {
	n, _, err := nodeIn(ctx, w.tx, w.sc, w.src)
	if err != nil {
		return WriteResult{}, err
	}
	keys := make([]int64, len(w.order))
	for i, l := range w.order {
		keys[i] = l.dst
	}
	others, err := summaries(ctx, w.tx, keys)
	if err != nil {
		return WriteResult{}, err
	}
	res := WriteResult{Node: n, Links: []Edge{}, Closed: []Closed{}}
	closedAt := map[int64]string{}
	for _, key := range w.closed {
		c, err := closedNode(ctx, w.tx, w.sc, key)
		if err != nil {
			return WriteResult{}, err
		}
		res.Closed = append(res.Closed, c)
		closedAt[key] = c.Node.ValidTo
	}
	for _, l := range w.order {
		other := others[l.dst]
		link := Link{From: n.ID, Label: l.label, To: other.ID, ValidFrom: w.st.at, RecordedAt: w.st.at, Provenance: n.Provenance}
		if l.label == Replaces {
			link.ValidFrom = closedAt[l.dst]
		}
		res.Links = append(res.Links, Edge{Link: link, Other: other, Created: w.created[l.dst]})
	}
	return res, nil
}
