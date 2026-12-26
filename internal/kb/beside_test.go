package kb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

// writing begins a write that goes on until end is called: a transaction on
// the one connection that writes, which has changed something already.
func (s *shop) writing(t *testing.T) (tx *sql.Tx, end func()) {
	t.Helper()
	tx, err := s.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("INSERT INTO repositories (folder, project, name) VALUES ('/busy', 'busy', 'busy')"); err != nil {
		t.Fatal(err)
	}
	end = func() { _ = tx.Commit() }
	t.Cleanup(end)
	return tx, end
}

// Requirement "Reading never waits for writing", scenarios "Search during a
// write" and "Write that is refused": while a write goes on, every reading
// call answers with what was written before, from the same project and from
// another one, and a write that is refused is refused at once. A call that
// waits for the write waits for ever, and the test does not end.
func TestReadingDuringAWrite(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	ctx := context.Background()
	res := s.write(t, WriteRequest{Folder: s.web, Title: "the invoice has a number", About: []string{"Stripe"}, Tags: []string{"billing"}})
	s.note(t, s.api, "the login route answers 401")
	s.writing(t)

	if got := s.find(t, "invoce number"); len(got.Results) != 1 || got.Results[0].ID != res.Node.ID {
		t.Errorf("search during a write: %q", titles(got.Results))
	}
	if got := s.search(t, SearchRequest{Folder: s.api, Q: []string{"login"}}); len(got.Results) != 1 {
		t.Errorf("search in another project: %q", titles(got.Results))
	}
	if got := s.get(t, s.web, res.Node.ID); got.Node.Title != "the invoice has a number" || len(got.Tagged) != 1 {
		t.Errorf("get during a write: %+v", got)
	}
	if got := s.neighbors(t, s.web, res.Node.ID, ""); len(got.Links) != 1 {
		t.Errorf("neighbors during a write: %+v", got)
	}
	for what, call := range map[string]func() error{
		"write": func() error {
			_, err := s.kb.Write(ctx, WriteRequest{Folder: s.web, Caller: claude, Title: "x", Links: []LinkTo{{To: "note-99"}}})
			return err
		},
		"tag": func() error {
			_, err := s.kb.Tag(ctx, TagRequest{Folder: s.web, Caller: claude, Node: "note-99", Tags: []string{"x"}})
			return err
		},
	} {
		refused(t, call(), http.StatusNotFound, "note-99")
		if t.Failed() {
			t.Fatal(what)
		}
	}
}

// Requirement "What is similar is looked for before anything is stored",
// scenario "Two writes at the same moment": what a write looks up for its
// answer is done before it waits for its turn to store, so it names what was
// there when it came and holds up no other write with it. The things and
// links it stores are right all the same.
func TestLookupsBeforeTheTurnToWrite(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	before := s.note(t, s.web, "refunds take five days")
	busy, end := s.writing(t)
	type answer struct {
		res WriteResult
		err error
	}
	answers := make(chan answer)
	go func() {
		res, err := s.kb.Write(context.Background(), WriteRequest{
			Folder: s.web, Caller: claude, Title: "refunds take a week", Files: []string{"src/refund.ts"}, Links: []LinkTo{{To: before}},
		})
		answers <- answer{res, err}
	}()
	// The write waits for its turn once it has asked for the connection.
	for s.db.Stats().WaitCount == 0 {
		time.Sleep(time.Millisecond)
	}
	var repo int64
	if err := busy.QueryRow("SELECT repository_id FROM nodes").Scan(&repo); err != nil {
		t.Fatal(err)
	}
	st := stamp{at: "2026-10-01T09:00:00Z", repo: repo, agent: "a", session: "s", source: "agent"}
	key, err := insertNode(context.Background(), busy, st, repo, Note, "refunds go through the provider", false, "", st.at)
	if err != nil {
		t.Fatal(err)
	}
	if err := reindex(context.Background(), busy, key); err != nil {
		t.Fatal(err)
	}
	if _, _, err := thingsOf(context.Background(), busy, st, []thingRef{{repo: repo, file: true, name: "src/refund.ts"}}); err != nil {
		t.Fatal(err)
	}
	end()
	got := <-answers
	if got.err != nil {
		t.Fatal(got.err)
	}
	if ids := similarIDs(got.res.Similar); !reflect.DeepEqual(ids, []string{before}) || !reflect.DeepEqual(got.res.Similar.Nodes[0].Links, []string{RelatedTo}) {
		t.Errorf("similar nodes %+v, want only %s, which was there when the write came", got.res.Similar.Nodes, before)
	}
	// The other write made the thing first, so this one meets it.
	if l := got.res.Links; len(l) != 2 || l[0].Created || l[0].Other.Name != "src/refund.ts" {
		t.Errorf("links %+v, want the thing that the other write made", l)
	}
}

// Requirement "What is similar is looked for before anything is stored",
// scenario "More new things than the answer lists", and the same for tags: as
// many new names are looked for as the answer can list, so the work does not
// grow with the square of a call.
func TestLooksForAsManyAsItLists(t *testing.T) {
	t.Parallel()
	for similar, want := range map[int]int{2: 0, 3: 1} {
		s := newShop(t, false)
		flow := things(s.write(t, WriteRequest{Folder: s.web, Title: "sign in", About: []string{"login flow", "known"}, Tags: []string{"payments", "known"}}))[0]
		res := s.write(t, WriteRequest{
			Folder: s.web, Title: "four names", Similar: similar,
			// One that exists and one named twice do not count.
			About: []string{"known", "zebra", "zebra", "quokka", "login-flow", "wombat"},
			Tags:  []string{"known", "zebra", "quokka", "payment", "wombat"},
		})
		created := 0
		for _, e := range res.Links {
			if e.Created {
				created++
			}
		}
		if created != 4 || len(res.Similar.Names) != want || len(res.Similar.Tags) != want {
			t.Errorf("with %d: %d things created, similar names %+v and tags %+v, want 4 created and %d of each",
				similar, created, res.Similar.Names, res.Similar.Tags, want)
		}
		if want == 1 && res.Similar.Names[0].ID != flow.ID {
			t.Errorf("similar names %+v, want %+v", res.Similar.Names, flow)
		}
	}
}

// leaving is the context of a caller that leaves once the work has asked for
// the context after times. It counts how often the work asks, which it does
// for every statement.
type leaving struct {
	context.Context
	leave context.CancelFunc
	after int64
	asked atomic.Int64
}

func leaveAfter(n int64) *leaving {
	ctx, cancel := context.WithCancel(context.Background())
	return &leaving{Context: ctx, leave: cancel, after: n}
}

func (l *leaving) Done() <-chan struct{} {
	if l.asked.Add(1) == l.after {
		l.leave()
	}
	return l.Context.Done()
}

// never is more often than any work asks.
const never = 1 << 40

// Requirement "A caller that leaves stops its work", scenario "Client leaves
// during a search": wherever the caller leaves, the search ends there.
func TestCallerLeavesASearch(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	for i := range 2 {
		s.write(t, WriteRequest{Folder: s.web, Title: fmt.Sprintf("the invoice number %d", i), About: []string{"Stripe"}})
	}
	req := SearchRequest{Folder: s.web, Name: "Stripe"}
	for i := range 10 {
		req.Q = append(req.Q, fmt.Sprintf("invoce unknown%d getUserById", i))
	}
	whole := leaveAfter(never)
	if _, err := s.kb.Search(whole, req); err != nil {
		t.Fatal(err)
	}
	all := whole.asked.Load()
	for _, part := range []int64{1, all / 10, all / 2, all * 9 / 10} {
		ctx := leaveAfter(part)
		_, err := s.kb.Search(ctx, req)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("a search whose caller left after %d of %d steps: %v", part, all, err)
		}
		// What is under way still ends, and what it began is undone.
		if more := ctx.asked.Load() - part; more > all/10 {
			t.Errorf("a search whose caller left after %d of %d steps did %d more", part, all, more)
		}
	}
}

// Requirement "A caller that leaves stops its work", scenario "Client leaves
// during a write": wherever the caller leaves, nothing is stored, or all of
// it.
func TestCallerLeavesAWrite(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	old := s.note(t, s.web, "the old invoice number")
	req := WriteRequest{Folder: s.web, Caller: claude, Tags: []string{"billing"}, About: []string{"Stripe"}, Links: []LinkTo{{Label: Replaces, To: old}}}
	for i := range 4 {
		req.Files = append(req.Files, fmt.Sprintf("src/invoice%d.ts", i))
	}
	req.Title = "a dry run in a folder of its own"
	dry := req
	dry.Folder, dry.Links = s.api, nil
	whole := leaveAfter(never)
	if _, err := s.kb.Write(whole, dry); err != nil {
		t.Fatal(err)
	}
	all := whole.asked.Load()
	before := s.dump(t)
	stopped := 0
	for i := range int64(10) {
		ctx := leaveAfter(1 + all*i/10)
		if _, err := s.kb.Write(ctx, req); err == nil {
			break // it was stored before the caller left
		} else if !errors.Is(err, context.Canceled) {
			t.Errorf("a write whose caller left after %d of %d steps: %v", ctx.after, all, err)
		}
		stopped++
		if after := s.dump(t); !reflect.DeepEqual(after, before) {
			t.Fatalf("a write whose caller left after %d of %d steps stored something", ctx.after, all)
		}
	}
	if stopped < 5 {
		t.Errorf("only %d of 10 writes were stopped", stopped)
	}
}

// The work of a write grows in step with its size (requirement "Reading never
// waits for writing"; draft ADR 0028): twice as many files, names, tags and
// words take at most twice as many statements, also when the project holds
// them all already.
func TestWorkGrowsInStepWithTheWrite(t *testing.T) {
	t.Parallel()
	steps := func(n int, twice bool) int64 {
		s := newShop(t, false)
		req := WriteRequest{Folder: s.web, Caller: claude, Title: "a large note"}
		for i := range n {
			req.Files = append(req.Files, fmt.Sprintf("src/%d/file%d.ts", i%7, i))
			req.About = append(req.About, fmt.Sprintf("JIRA-%d", i))
			req.Tags = append(req.Tags, fmt.Sprintf("tag%d", i))
			req.Body += fmt.Sprintf(" word%d", i)
		}
		if twice {
			s.write(t, req)
		}
		ctx := leaveAfter(never)
		if _, err := s.kb.Write(ctx, req); err != nil {
			t.Fatal(err)
		}
		return ctx.asked.Load()
	}
	for _, twice := range []bool{false, true} {
		if one, two := steps(8, twice), steps(16, twice); two > 2*one {
			t.Errorf("16 of each take %d steps, and 8 take %d (stored before: %v)", two, one, twice)
		}
	}
}

// What is read at the same time as writes is never half of one (requirement
// "Reading never waits for writing"): each note is about two names, and no
// search or neighbors shows one without the other. Run with -race.
func TestReadsAndWritesTogether(t *testing.T) {
	t.Parallel()
	s := newShop(t, false)
	ctx := context.Background()
	const writers, notes = 3, 4
	errs := make(chan error, writers+1)
	done := make(chan struct{})
	for w := range writers {
		go func() {
			var err error
			for i := range notes {
				if err == nil {
					name := fmt.Sprintf("pair %d-%d", w, i)
					_, err = s.kb.Write(ctx, WriteRequest{Folder: s.web, Caller: claude, Title: "a voucher", About: []string{name + " a", name + " b"}})
				}
			}
			errs <- err
		}()
	}
	go func() {
		for last := false; ; {
			select {
			case <-done:
				last = true // this search begins after every write
			default:
			}
			res, err := s.kb.Search(ctx, SearchRequest{Folder: s.web, Q: []string{"voucher"}, Count: writers * notes})
			if i := slices.IndexFunc(res.Results, func(r Result) bool { return len(r.About) != 2 }); err == nil && i >= 0 {
				err = fmt.Errorf("half a note: %+v", res.Results[i])
			}
			if err == nil && last && len(res.Results) != writers*notes {
				err = fmt.Errorf("%d notes in the end, want %d", len(res.Results), writers*notes)
			}
			if err != nil || last {
				errs <- err
				return
			}
		}
	}()
	for range writers {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	close(done)
	if err := <-errs; err != nil {
		t.Error(err)
	}
}
