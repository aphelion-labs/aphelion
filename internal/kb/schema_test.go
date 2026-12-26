package kb

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// nodeRow is a row of nodes, with the columns that supersede and retract may
// change apart from the rest.
type nodeRow struct {
	rest                       []any
	status, validTo, expiredAt any
}

func (s *shop) nodeRows(t *testing.T) map[int64]nodeRow {
	t.Helper()
	rows, err := s.db.Query(`SELECT id, repository_id, label, title, is_file, body, valid_from, recorded_at,
		agent, session, machine, branch, commit_sha, source, status, valid_to, expired_at FROM nodes`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	out := map[int64]nodeRow{}
	for rows.Next() {
		var id int64
		var r nodeRow
		r.rest = make([]any, 13)
		ptrs := []any{&id}
		for i := range r.rest {
			ptrs = append(ptrs, &r.rest[i])
		}
		ptrs = append(ptrs, &r.status, &r.validTo, &r.expiredAt)
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		out[id] = r
	}
	return out
}

// Requirement "Nothing is deleted", scenario "Supersede and retract keep
// every row" (ADR 0006; AC3): supersede and retract change only the status,
// valid_to and expired_at of the node they close, and of the node that a
// replacement retracted before its start was to replace, and the expired_at of
// the replaces link between the two; every other row is still there,
// unchanged.
func TestNothingIsDeleted(t *testing.T) {
	t.Parallel()
	s := newShop(t, true)
	ctx := context.Background()
	dec1 := s.write(t, WriteRequest{
		Folder: s.web, Label: Decision, Title: "orders are paid up front",
		Tags: []string{"payments", "checkout"}, Files: []string{"src/pay.ts"},
	}).Node.ID
	n2 := s.write(t, WriteRequest{
		Folder: s.web, Title: "the provider retries webhooks", Tags: []string{"webhooks"},
		About: []string{"payment provider"}, Links: []LinkTo{{Label: DependsOn, To: dec1}},
	}).Node.ID
	n3 := s.note(t, s.web, "refunds take a week")
	s.link(t, LinkRequest{Folder: s.web, From: n3, Label: Contradicts, To: n2})
	if _, err := s.kb.Tag(ctx, TagRequest{Folder: s.web, Caller: codex, Node: n3, Tags: []string{"refunds"}}); err != nil {
		t.Fatal(err)
	}
	dec4 := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "orders are paid on delivery"}).Node.ID
	dec5 := s.write(t, WriteRequest{Folder: s.web, Label: Decision, Title: "refunds go to the card"}).Node.ID
	dec6 := s.write(t, WriteRequest{
		Folder: s.web, Label: Decision, Title: "refunds go to a voucher",
		ValidFrom: "2026-12-01T00:00:00Z", Links: []LinkTo{{Label: Replaces, To: dec5}},
	}).Node.ID

	before := s.dump(t)
	nodesBefore := s.nodeRows(t)
	s.clock.set(t, "2026-11-01T00:00:00Z")
	if _, err := s.kb.Supersede(ctx, SupersedeRequest{Folder: s.web, Caller: codex, Old: dec1, New: dec4}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{n3, dec6} {
		if _, err := s.kb.Retract(ctx, RetractRequest{Folder: s.web, Caller: codex, Node: n}); err != nil {
			t.Fatal(err)
		}
	}
	after := s.dump(t)
	nodesAfter := s.nodeRows(t)

	// Links, tags and words only grew: every row is still there as it was, but
	// for the link of the plan that was retracted, which expired.
	_, k5, _ := parseID(dec5)
	_, k6, _ := parseID(dec6)
	for i, row := range before["links"] {
		if strings.Contains(row, fmt.Sprintf(`%d,"replaces",%d,`, k6, k5)) {
			before["links"][i] = strings.Replace(row, `"2026-10-01T09:00:00Z",null,`, `"2026-10-01T09:00:00Z","2026-11-01T00:00:00Z",`, 1)
		}
	}
	for _, table := range []string{"repositories", "links", "tags", "words"} {
		for _, row := range before[table] {
			if !slices.Contains(after[table], row) {
				t.Errorf("%s lost or changed the row %s", table, row)
			}
		}
	}
	if added := len(after["links"]) - len(before["links"]); added != 1 {
		t.Errorf("%d links added, want the one replaces link", added)
	}
	if len(before["retractions"]) != 0 || len(after["retractions"]) != 2 {
		t.Errorf("retractions %v, then %v", before["retractions"], after["retractions"])
	}

	// Nodes: no row is lost or added, and only the closed ones change, in
	// those three columns.
	if len(nodesAfter) != len(nodesBefore) {
		t.Fatalf("%d nodes, then %d", len(nodesBefore), len(nodesAfter))
	}
	closed := map[int64]nodeRow{}
	for id, b := range nodesBefore {
		a := nodesAfter[id]
		if !reflect.DeepEqual(a.rest, b.rest) {
			t.Errorf("node %d changed: %v, then %v", id, b.rest, a.rest)
		}
		if !reflect.DeepEqual(a, b) {
			closed[id] = a
		}
	}
	_, k1, _ := parseID(dec1)
	_, k3, _ := parseID(n3)
	want := map[int64]nodeRow{
		k1: {rest: nodesBefore[k1].rest, status: Superseded, validTo: "2026-11-01T00:00:00Z", expiredAt: "2026-11-01T00:00:00Z"},
		k3: {rest: nodesBefore[k3].rest, status: Retracted, validTo: nil, expiredAt: "2026-11-01T00:00:00Z"},
		k5: {rest: nodesBefore[k5].rest, status: Active, validTo: nil, expiredAt: nil},
		k6: {rest: nodesBefore[k6].rest, status: Retracted, validTo: nil, expiredAt: "2026-11-01T00:00:00Z"},
	}
	if !reflect.DeepEqual(closed, want) {
		t.Errorf("changed nodes %v, want %v", closed, want)
	}
}
