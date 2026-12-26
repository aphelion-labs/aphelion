package kb

import (
	"context"
	"database/sql"
)

// goneNote says that the node that replaced a node, or that will, is no
// longer in the project, without its id or title (requirement "A link that
// leads out of the project is not shown").
const goneNote = "the node that replaces it is no longer in the project"

// Get returns one node of the project, whatever its status, with every
// field, who added each tag, the node that superseded it and its retraction
// (requirement "Get returns one node with its history"), and a replacement
// that has not started at either end, with the statement about it
// (requirements "A node in force shows the replacement that has not started"
// and "A coming replacement comes with a statement at the top"). Reading
// stores nothing.
func (k *KB) Get(ctx context.Context, req NodeRequest) (GetResult, error) {
	now := k.timestamp()
	var res GetResult
	err := k.readTx(ctx, func(tx *sql.Tx) error {
		sc, n, err := target(ctx, tx, req)
		if err != nil {
			return err
		}
		res.Node = n
		if res.Tagged, err = tagRecords(ctx, tx, n.key); err != nil {
			return err
		}
		if res.SupersededBy, err = supersededBy(ctx, tx, sc, n); err != nil {
			return err
		}
		if res.Retraction, err = retraction(ctx, tx, n.key); err != nil {
			return err
		}
		if res.Replacement, err = replacementOf(ctx, tx, sc, n, now); err != nil {
			return err
		}
		if res.Replaces, err = replacesOf(ctx, tx, sc, n, now); err != nil {
			return err
		}
		var b notice
		b.add(n.ID, n.Title, res.Replacement, res.Replaces)
		res.Notice = b.String()
		return nil
	})
	return res, err
}

// supersededBy names the node of the project that superseded n, at n's
// expired_at, or says that it is no longer in the project; nil if n is not
// superseded.
func supersededBy(ctx context.Context, tx *sql.Tx, sc scope, n Node) (*SupersededBy, error) {
	if n.Status != Superseded {
		return nil, nil
	}
	l, err := replacedBy(ctx, tx, n.key)
	if err != nil {
		return nil, err
	}
	by := &SupersededBy{At: n.ExpiredAt, Note: goneNote}
	if l != nil {
		other, ok, err := nodeIn(ctx, tx, sc, l.src)
		if err != nil {
			return nil, err
		}
		if ok {
			s := other.summary()
			by.Node, by.Note = &s, ""
		}
	}
	return by, nil
}

// Neighbors returns every link that starts or ends at one node of the
// project, with label if it is not "", each with the node at its other end;
// a link whose other end is no longer in the project is left out
// (requirement "Neighbors lists the links of a node").
func (k *KB) Neighbors(ctx context.Context, req NeighborsRequest) (NeighborsResult, error) {
	if req.Label != "" {
		if err := checkLinkLabel(req.Label); err != nil {
			return NeighborsResult{}, err
		}
	}
	var res NeighborsResult
	err := k.readTx(ctx, func(tx *sql.Tx) error {
		sc, n, err := target(ctx, tx, req.NodeRequest)
		if err != nil {
			return err
		}
		links, err := linksAt(ctx, tx, n.key, req.Label)
		if err != nil {
			return err
		}
		res = NeighborsResult{Node: n.summary(), Links: []Edge{}}
		for _, l := range links {
			otherKey := l.dst
			if otherKey == n.key {
				otherKey = l.src
			}
			other, ok, err := nodeIn(ctx, tx, sc, otherKey)
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			l.From, l.To = other.ID, n.ID
			if l.src == n.key {
				l.From, l.To = n.ID, other.ID
			}
			res.Links = append(res.Links, Edge{Link: l.Link, Other: other.summary()})
		}
		return nil
	})
	return res, err
}

// target returns the scope of a reading call and the node it names: by its
// id, or a thing by its file path or its name, found as a write finds it but
// never created. A node that does not exist or is in another project is 404.
func target(ctx context.Context, tx *sql.Tx, req NodeRequest) (scope, Node, error) {
	sc, err := scopeOf(ctx, tx, req.Folder)
	if err != nil {
		return scope{}, Node{}, err
	}
	given := 0
	for _, s := range []string{req.ID, req.File, req.Name} {
		if s != "" {
			given++
		}
	}
	if given != 1 {
		return scope{}, Node{}, invalid("give exactly one of id, file and name.")
	}
	if req.ID != "" {
		n, err := nodeByID(ctx, tx, sc, req.ID)
		return sc, n, err
	}
	ref, err := oneRef(ctx, tx, sc, req.File, req.Name)
	if err != nil {
		return scope{}, Node{}, err
	}
	key, err := findThing(ctx, tx, ref)
	if err != nil {
		return scope{}, Node{}, err
	}
	n, ok, err := nodeIn(ctx, tx, sc, key)
	if err != nil {
		return scope{}, Node{}, err
	}
	if !ok {
		return scope{}, Node{}, notFound("there is no thing %q in this project.", ref.name)
	}
	return sc, n, nil
}

// oneRef is the thing that a reading call names by file or, if that is "",
// by name.
func oneRef(ctx context.Context, tx *sql.Tx, sc scope, file, name string) (thingRef, error) {
	if file == "" {
		return nameRef(sc, name)
	}
	f, err := sc.locate(ctx, []string{file})
	if err != nil {
		return thingRef{}, err
	}
	refs, err := refsOf(ctx, tx, sc, f, nil)
	if err != nil {
		return thingRef{}, err
	}
	return refs[0], nil
}
