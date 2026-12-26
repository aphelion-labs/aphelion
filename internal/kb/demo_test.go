package kb

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
)

// demoCall is one call of the PoC 03 demo data
// (~/DEV/aphelion-poc/03-knowledge-graph/demo.sh), replayed through the API
// with the hub's clock at its time (design.md of change 3, D6). A decision
// and a note stay what they are, a file: ref is a file, an issue: or symbol:
// ref a name as PoC 03 named it, supersedes is replaces and links_to related
// to; the ticket, branch and commit of PoC 03 are left out (ADR 0033).
type demoCall struct {
	id             string // the id in PoC 03, such as dec-1; of the node retracted for a retraction
	at             string // the time of the call
	agent, session string
	retract        bool
	label          string
	title, body    string
	files, about   []string
	tags           []string
	links          []LinkTo // To is an id of PoC 03
}

var demoCalls = []demoCall{
	{
		id: "dec-1", at: "2026-09-16T10:12:00Z", agent: "claude", session: "s-0916-a", label: Decision,
		title: "advisory path claims with 30-min lease",
		body: "Before editing, an agent claims the paths it will touch. A claim is a lease that expires after 30 minutes " +
			"unless the daemon heartbeat renews it. Claims are advisory: the hub warns on overlap but never blocks.",
		files: []string{"internal/hub/claims.go"}, about: []string{"issue #7"}, tags: []string{"claims", "coordination"},
	},
	{
		id: "note-1", at: "2026-09-18T14:40:00Z", agent: "claude", session: "s-0918-b",
		title: "Claude Code transcript format is internal and may change; parse defensively",
		body: "The JSONL transcript under ~/.claude/projects is not a public API. Skip unknown record types and missing " +
			"fields instead of failing; keep fixtures from real sessions in testdata/.",
		files: []string{"internal/daemon/transcript.go"}, tags: []string{"transcripts"},
	},
	{
		id: "note-2", at: "2026-09-21T09:05:00Z", agent: "codex", session: "s-0921-c",
		title: "watcher debounces transcript writes for 200 ms",
		body: "Claude Code appends to the transcript in several small writes per turn; without a 200 ms debounce the " +
			"watcher parsed half-written JSON lines. File events are coalesced per path.",
		files: []string{"internal/daemon/watch.go", "internal/daemon/transcript.go"},
		links: []LinkTo{{Label: RelatedTo, To: "note-1"}}, tags: []string{"watcher"},
	},
	{
		id: "dec-2", at: "2026-09-23T16:30:00Z", agent: "claude", session: "s-0923-a", label: Decision,
		title: "knowledge base is a property graph in SQLite with hybrid search; no LLM extraction in v1",
		body: "Typed nodes and edges with provenance and bi-temporal validity in one SQLite file. Retrieval is FTS5 BM25 " +
			"plus vectors fused with RRF, then 1-2 hop expansion over typed edges. Agents author edges explicitly when " +
			"they write; no LLM entity extraction in v1 (cost, nondeterminism, review burden).",
		about: []string{"issue #9"}, files: []string{"internal/kb/schema.sql"}, tags: []string{"kb", "architecture"},
	},
	{
		id: "note-3", at: "2026-09-25T11:20:00Z", agent: "codex", session: "s-0925-a",
		title: "modernc.org/sqlite/vec bundles sqlite-vec without cgo; importing it disables RegisterPageCache",
		body: "sqlite-vec 0.1.9 is transpiled to Go, so vec0 works with CGO_ENABLED=0. The import registers the " +
			"extension with sqlite3_auto_extension, which initialises SQLite early; RegisterPageCache is then rejected.",
		files: []string{"internal/kb/vec.go"}, links: []LinkTo{{Label: DependsOn, To: "dec-2"}},
		tags: []string{"sqlite", "vectors"},
	},
	{
		id: "note-4", at: "2026-09-27T08:50:00Z", agent: "gemini", session: "s-0927-a",
		title: "Go 1.27 breaks the modernc sqlite build; pin Go 1.26",
		body:  "go build fails inside modernc.org/libc after the toolchain upgrade.", tags: []string{"toolchain"},
	},
	{
		id: "note-5", at: "2026-09-28T10:00:00Z", agent: "claude", session: "s-0928-a",
		title: "Go 1.27 builds modernc sqlite fine; the failure was a stale build cache",
		body:  "go clean -cache fixed it on megatron; no pin needed.",
		links: []LinkTo{{Label: Contradicts, To: "note-4"}}, tags: []string{"toolchain"},
	},
	// PoC 03 retracted without a session; the agent's session of the
	// minutes before stands in for it.
	{id: "note-4", at: "2026-09-28T10:05:00Z", agent: "claude", session: "s-0928-a", retract: true},
	{
		id: "note-6", at: "2026-09-30T17:45:00Z", agent: "codex", session: "s-0930-b",
		title: "claim lease expired mid-run; two agents edited claims.go at once",
		body: "codex held a claim on internal/hub/claims.go during a 40-minute go test ./... run. The lease expired, " +
			"claude claimed the same file, and both pushed conflicting edits. Leases cannot model long runs and " +
			"renewals depend on the daemon being alive.",
		files: []string{"internal/hub/claims.go"}, about: []string{"issue #7"},
		links: []LinkTo{{Label: Contradicts, To: "dec-1"}}, tags: []string{"claims", "incident"},
	},
	{
		id: "dec-3", at: "2026-10-02T15:10:00Z", agent: "claude", session: "s-1002-a", label: Decision,
		title: "drop path claims in v1; pre-push hook refuses push only when main changed the same files",
		body: "No claims in v1. Agents work in separate worktrees. .githooks/pre-push fetches origin/main and refuses " +
			"the push only if main changed any of the same files since the merge-base; the agent rebases and retries. " +
			"Coordination cost is paid only on real overlap.",
		files: []string{".githooks/pre-push"}, about: []string{"issue #7"},
		links: []LinkTo{{Label: Replaces, To: "dec-1"}, {Label: RelatedTo, To: "note-6"}},
		tags:  []string{"coordination", "git-hooks"},
	},
	{
		id: "dec-4", at: "2026-10-04T13:00:00Z", agent: "claude", session: "s-1004-a", label: Decision,
		title: "responder agent is fresh; no handoff doc; may read PR body and ADRs",
		body: "The agent that answers review comments starts from a clean context. It gets no handoff document from " +
			"the author agent; it may read the PR body, linked ADRs and the diff.",
		about: []string{"issue #11"}, tags: []string{"review", "agents"},
	},
	{
		id: "note-7", at: "2026-10-06T10:30:00Z", agent: "codex", session: "s-1006-b",
		title: tokenTitle,
		body: "Comments and pushes made with the workflow GITHUB_TOKEN do not start new workflow runs. The reviewer bot " +
			"authenticates as a GitHub App (actions/create-github-app-token) so its review events reach the " +
			"responder workflow.",
		files: []string{".github/workflows/review.yml"}, links: []LinkTo{{Label: RelatedTo, To: "dec-4"}},
		tags: []string{"ci", "github"},
	},
	{
		id: "note-8", at: "2026-10-08T19:15:00Z", agent: "gemini", session: "s-1008-a",
		title: "fsnotify misses events on NFS; fall back to polling",
		body: "On the NFS-mounted home of the build box inotify never fired for transcript changes, so sessions " +
			"looked idle. watch.go now detects network filesystems via statfs and falls back to 2 s polling.",
		files: []string{"internal/daemon/watch.go"}, about: []string{"issue #15"}, tags: []string{"bug", "watcher"},
	},
	{
		id: "note-9", at: "2026-10-10T12:00:00Z", agent: "claude", session: "s-1010-a",
		title: "pre-push hook compares against the merge-base, not the tip of main",
		body: "git diff --name-only $(git merge-base HEAD origin/main) origin/main lists what main changed since we " +
			"branched; intersect it with our own diff. Comparing with the tip alone flagged our own merged commits.",
		files: []string{".githooks/pre-push"}, links: []LinkTo{{Label: DependsOn, To: "dec-3"}},
		tags: []string{"git-hooks"},
	},
	{
		id: "note-10", at: "2026-10-12T09:40:00Z", agent: "codex", session: "s-1012-b",
		title: "transcript parser skips unknown record types and logs each type once",
		body:  "ParseLine returns (nil, nil) for an unknown type value; fixtures cover the record shapes seen in recent sessions.",
		about: []string{"daemon.ParseLine"}, files: []string{"internal/daemon/transcript.go"},
		links: []LinkTo{{Label: DependsOn, To: "note-1"}}, tags: []string{"transcripts"},
	},
}

// demoScene5 is the write of PoC 03 scene 5: a note that overlaps the
// fsnotify note, which the hub lists, and the agent then links the two.
var demoScene5 = demoCall{
	id: "note-11", at: "2026-10-14T16:20:00Z", agent: "codex", session: "s-1014-c",
	title: "inotify does fire on NFS for writes from the same host; polling only needed for remote writers",
	body: "Re-tested on the build box: events arrive for files written by processes on this machine even on the NFS " +
		"mount; they are missing only when another NFS client writes. Agents and the daemon share one host, so the " +
		"2 s polling fallback in watch.go costs CPU for nothing.",
	files: []string{"internal/daemon/watch.go"}, about: []string{"issue #15"}, tags: []string{"watcher"},
}

// The titles of the demo that the scenes name.
const (
	claimsTitle  = "advisory path claims with 30-min lease"
	prepushTitle = "drop path claims in v1; pre-push hook refuses push only when main changed the same files"
	incident     = "claim lease expired mid-run; two agents edited claims.go at once"
	tokenTitle   = "GITHUB_TOKEN-caused events do not trigger workflows; reviewer must post with an App token"
)

// demo is the PoC 03 demo data in a folder without git, so that nothing is
// stored as its branch or commit, and the id here of each id of PoC 03.
type demo struct {
	*shop
	folder string
	ids    map[string]string
	empty  int64 // the size of the database before it held anything
}

func newDemo(t *testing.T) *demo {
	t.Helper()
	s := newShop(t, false)
	d := &demo{shop: s, folder: mkdir(t, filepath.Join(s.root, "aphelion")), ids: map[string]string{}, empty: s.size(t)}
	for _, c := range demoCalls {
		d.call(t, c)
	}
	return d
}

// call makes the call c at its time and remembers the id of what it wrote.
func (d *demo) call(t *testing.T, c demoCall) WriteResult {
	t.Helper()
	d.clock.set(t, c.at)
	caller := Caller{Agent: c.agent, Session: c.session, Source: "agent"}
	if c.retract {
		if _, err := d.kb.Retract(context.Background(), RetractRequest{Folder: d.folder, Caller: caller, Node: d.ids[c.id]}); err != nil {
			t.Fatalf("retract %s: %v", c.id, err)
		}
		return WriteResult{}
	}
	var links []LinkTo
	for _, l := range c.links {
		links = append(links, LinkTo{Label: l.Label, To: d.ids[l.To]})
	}
	res := d.write(t, WriteRequest{
		Folder: d.folder, Caller: caller, Label: c.label, Title: c.title, Body: c.body,
		Tags: c.tags, Files: c.files, About: c.about, Links: links,
	})
	d.ids[c.id] = res.Node.ID
	return res
}

// The scenes of PoC 03 and the search experiment go on with one database,
// each with what the one before wrote: writing the demo data is most of their
// time.
func TestDemo(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	t.Run("scenes 1 to 4", d.scenes)
	t.Run("scene 5", d.scene5)
	t.Run("search experiment", d.experiment)
}

// PoC 03 demo scenes 1 to 4, in the form the spec gives them (AC3, AC8):
// requirements "Search shows what is valid now by default", "Hidden nodes
// are listed with the reason" and "Search can be narrowed to one thing".
func (d *demo) scenes(t *testing.T) {
	d.clock.set(t, "2026-10-14T16:00:00Z")
	search := func(req SearchRequest) SearchResult {
		req.Folder = d.folder
		return d.search(t, req)
	}
	find := func(rs []Result, title string) *Result {
		i := slices.IndexFunc(rs, func(r Result) bool { return r.Title == title })
		if i < 0 {
			return nil
		}
		return &rs[i]
	}

	t.Run("1 superseded decision hidden by default", func(t *testing.T) {
		res := search(SearchRequest{Q: []string{"lease expired"}})
		if find(res.Results, claimsTitle) != nil || find(res.Results, incident) == nil {
			t.Errorf("results %q, want the incident note without the superseded decision", titles(res.Results))
		}
		i := slices.IndexFunc(res.Hidden.Results, func(h HiddenResult) bool { return h.Title == claimsTitle })
		if i < 0 {
			t.Fatalf("hidden %q, want the superseded decision", titles(res.Hidden.Results))
		}
		h := res.Hidden.Results[i]
		if h.Reason != Superseded || h.SupersededBy == nil || h.SupersededBy.Node == nil || h.SupersededBy.Node.ID != d.ids["dec-3"] {
			t.Errorf("hidden for %q, superseded by %+v, want superseded by %s", h.Reason, h.SupersededBy, d.ids["dec-3"])
		}
	})

	t.Run("2 history marks it", func(t *testing.T) {
		res := search(SearchRequest{Q: []string{"lease expired"}, View: ViewHistory})
		r := find(res.Results, claimsTitle)
		if r == nil {
			t.Fatalf("results %q, want the superseded decision", titles(res.Results))
		}
		if b := r.SupersededBy; b == nil || b.Node == nil || b.Node.Title != prepushTitle || b.At[:len("2026-10-02")] != "2026-10-02" {
			t.Errorf("superseded by %+v, want %q on 2026-10-02", b, prepushTitle)
		}
	})

	t.Run("3 as of before the supersede", func(t *testing.T) {
		res := search(SearchRequest{Q: []string{"lease expired"}, View: ViewAsOf, At: "2026-10-01T00:00:00Z"})
		r := find(res.Results, claimsTitle)
		if r == nil || r.SupersededBy != nil || r.RetractedAt != "" {
			t.Errorf("results %q, want %q without a mark", titles(res.Results), claimsTitle)
		}
		if find(res.Results, prepushTitle) != nil {
			t.Errorf("results %q hold the decision recorded on 2026-10-02", titles(res.Results))
		}
	})

	t.Run("4 one file", func(t *testing.T) {
		res := search(SearchRequest{Q: []string{"missed events"}, File: "internal/daemon/watch.go", Count: 10})
		got := titles(res.Results)
		for _, want := range []string{"fsnotify misses events on NFS; fall back to polling", "watcher debounces transcript writes for 200 ms"} {
			if !slices.Contains(got, want) {
				t.Errorf("results %q, want %q", got, want)
			}
		}
		if slices.Contains(got, tokenTitle) {
			t.Errorf("results %q hold the note about GITHUB_TOKEN events", got)
		}
		if len(res.Things) != 1 || res.Things[0].Name != "internal/daemon/watch.go" {
			t.Errorf("things %+v, want internal/daemon/watch.go", res.Things)
		}
	})
}

// PoC 03 scene 5, requirement "A write reports similar nodes and never
// merges" (AC6): the note about inotify lists the fsnotify note first, and
// both stay as they are until the agent links them.
func (d *demo) scene5(t *testing.T) {
	before := d.dump(t)
	res := d.call(t, demoScene5)
	nodes := res.Similar.Nodes
	if len(nodes) == 0 || nodes[0].ID != d.ids["note-8"] {
		t.Fatalf("similar nodes %+v, want %s first", nodes, d.ids["note-8"])
	}
	for _, w := range []string{"inotify", "NFS", "polling", "watch.go"} {
		if !slices.Contains(nodes[0].Shared, w) {
			t.Errorf("shared words %q, want %q among them", nodes[0].Shared, w)
		}
	}
	if len(nodes) > defaultSimilar {
		t.Errorf("%d similar nodes, want at most %d", len(nodes), defaultSimilar)
	}
	kept(t, before, d.dump(t))
	if got := d.get(t, d.folder, d.ids["note-8"]); got.Node.Status != Active || got.Node.ExpiredAt != "" {
		t.Errorf("the fsnotify note became %+v", got.Node)
	}

	d.clock.set(t, "2026-10-14T16:22:00Z")
	codex := Caller{Agent: "codex", Session: "s-1014-c", Source: "agent"}
	d.link(t, LinkRequest{Folder: d.folder, Caller: codex, From: d.ids["note-11"], Label: Contradicts, To: d.ids["note-8"]})
	got := d.neighbors(t, d.folder, d.ids["note-8"], Contradicts)
	if len(got.Links) != 1 || got.Links[0].From != d.ids["note-11"] || got.Links[0].Provenance.Agent != "codex" {
		t.Errorf("neighbors of the fsnotify note %+v, want the contradiction by codex", got.Links)
	}
}
