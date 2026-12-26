package claudecode

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// Clocks for the recorded inputs: every file was last written at testWritten;
// testWithin is inside the retention window after it, testAfter outside.
const (
	testWritten = "2026-10-17T18:12:00Z"
	testWithin  = "2026-10-17T18:13:00Z"
	testAfter   = "2026-10-17T18:14:01Z"
)

// lastWritten is the transcript fact of a recorded session that exited.
func lastWritten(t *testing.T) session.Fact {
	t.Helper()
	return session.Fact{Text: "Last written (transcript)", At: at(t, testWritten)}
}

// recordedSource returns a Source over the recorded inputs, with every file
// of the Claude Code directory last written at testWritten, and that
// directory so a test can change it.
func recordedSource(t *testing.T, hooks *os.Root) (*Source, fstest.MapFS) {
	t.Helper()
	m := loadMapFS(t, testClaudeDir)
	for _, f := range m {
		f.ModTime = at(t, testWritten)
	}
	return NewSource(m, testDir, loadMapFS(t, "testdata/proc"), hooks), m
}

func snapshot(t *testing.T, s *Source, now string) map[string]session.Session {
	t.Helper()
	out := map[string]session.Session{}
	for _, sess := range s.mustSnapshot(t, now) {
		if _, dup := out[sess.ID]; dup {
			t.Errorf("session %s listed twice", sess.ID)
		}
		out[sess.ID] = sess
	}
	return out
}

func statuses(m map[string]session.Session) map[string]string {
	out := map[string]string{}
	for id, s := range m {
		out[id] = s.Status
	}
	return out
}

// Session ids of the recorded inputs (testdata/README.md).
const (
	idPerm         = "5b0f2c1e-8a4d-4c6b-9e21-3f7a1d2c4b55"
	idQuestion     = "7c3e9a40-1d2b-4f6e-8a5c-9b0d4e2f1a63"
	idInput        = "6f2a9d14-8e3b-4c71-a6d0-2b9e5f8c1a37"
	idWorker       = "2e8d4b17-6f3a-4c29-b1e0-5a7c9d3f8e42"
	idAudit        = "9a4f1c63-2b7e-4d85-a0c9-6e3b8f1d2c74"
	idIdle         = "3d6b8e21-9c4f-4a07-b5d2-1e8f7a3c6b90"
	idMisc         = "8b1e4f72-3a9c-4d26-9f05-7c2d1e6a4b83"
	idCrashed      = "1c7d3e95-4b2a-4f68-8d13-5e9a2c7f0b46"
	idReused       = "4e9b2a68-7d1c-4e53-b0f4-8a6c3d2e9f17"
	idUnregistered = "a5c8e2f1-6d4b-4093-8e7a-1f3b9d6c2e58"
)

// liveStatuses are the statuses of the live recorded sessions.
var liveStatuses = map[string]string{
	idPerm:     session.StatusWaitingPermission,
	idQuestion: session.StatusWaitingQuestion,
	idInput:    "waiting: input needed",
	idWorker:   session.StatusWorking,
	idAudit:    session.StatusIdleLong,
	idIdle:     session.StatusIdle,
	idMisc:     statusUnknown,
}

// TestSnapshotWithinRetention lists the live sessions with their statuses,
// and the crashed, reused-PID and unregistered sessions as exited.
func TestSnapshotWithinRetention(t *testing.T) {
	s, _ := recordedSource(t, testHooks(t))
	got := snapshot(t, s, testWithin)
	want := maps.Clone(liveStatuses)
	want[idCrashed], want[idReused], want[idUnregistered] = session.StatusExited, session.StatusExited, session.StatusExited
	if !maps.Equal(statuses(got), want) {
		t.Errorf("statuses\n got %v\nwant %v", statuses(got), want)
	}
	for id, sess := range got {
		checkFacts(t, sess.StatusFacts)
		if sess.Live != (sess.Status != session.StatusExited) {
			t.Errorf("%s: live %v with status %q", id, sess.Live, sess.Status)
		}
	}
	if f := got[idCrashed].StatusFacts; !slices.EqualFunc(f, []session.Fact{
		{Text: "Process 4410 is not live (registry)"}, lastWritten(t),
	}, session.Fact.Equal) {
		t.Errorf("crashed facts %v", f)
	}
	if f := got[idUnregistered].StatusFacts; !f[0].Equal(session.Fact{Text: "No entry for this session (registry)"}) {
		t.Errorf("unregistered facts %v", f)
	}
	permBash := session.Fact{Text: "Asked to use Bash (hook)", At: at(t, "2026-10-17T18:11:24.69Z")}
	if !slices.ContainsFunc(got[idPerm].StatusFacts, permBash.Equal) {
		t.Errorf("perm facts %v", got[idPerm].StatusFacts)
	}
	if w := got[idWorker]; w.Subagents != 2 || w.Activity.Action == "" || w.Kind != session.KindHeadless {
		t.Errorf("worker %+v", w)
	}
	if v := got[idAudit].Raw[rawNeedsInputAt]; v != at(t, "2026-10-17T18:12:45.03Z") {
		t.Errorf("audit raw %s = %v", rawNeedsInputAt, v)
	}
	if _, ok := got[idIdle].Raw[rawNeedsInputAt]; ok {
		t.Errorf("idle session has %s", rawNeedsInputAt)
	}
}

// TestSnapshotAfterRetention drops the exited sessions once the window has
// passed.
func TestSnapshotAfterRetention(t *testing.T) {
	s, _ := recordedSource(t, testHooks(t))
	if got := statuses(snapshot(t, s, testAfter)); !maps.Equal(got, liveStatuses) {
		t.Errorf("statuses\n got %v\nwant %v", got, liveStatuses)
	}
}

// TestSnapshotProcessExits is the scenario "Process exits": a live session's
// registry entry disappears, it is listed as exited with one ended event and
// no other event on every snapshot to the end of the window, and once the
// window passes it is dropped with no further event. An unregistered
// session is reported once as ended.
func TestSnapshotProcessExits(t *testing.T) {
	s, m := recordedSource(t, testHooks(t))
	d := feed.Differ{Machine: "test"}
	d.Next(s.mustSnapshot(t, testWithin), at(t, testWithin))

	delete(m, "sessions/4266.json")
	list := s.mustSnapshot(t, testWithin)
	evs := d.Next(list, at(t, testWithin))
	if len(evs) != 1 || evs[0].Type != feed.TypeEnded || evs[0].SessionID != idPerm || evs[0].Status != session.StatusExited {
		t.Fatalf("events %+v", evs)
	}
	if !slices.EqualFunc(evs[0].StatusFacts, []session.Fact{{Text: "Entry for process 4266 was removed (registry)"}, lastWritten(t)}, session.Fact.Equal) {
		t.Errorf("facts %v", evs[0].StatusFacts)
	}
	if evs[0].Name != "perm-demo" || evs[0].PID != 4266 {
		t.Errorf("exited session lost its registry identity: %+v", evs[0])
	}

	// The window ends exitedRetention after testWritten; that instant is
	// still inside it.
	for now := at(t, testWithin); !now.After(at(t, testWritten).Add(exitedRetention)); now = now.Add(time.Second) {
		list := s.mustSnapshot(t, now.Format(time.RFC3339))
		if evs := d.Next(list, now); len(evs) != 0 {
			t.Fatalf("at %s: events %+v", now, evs)
		}
		if !slices.ContainsFunc(list, func(s session.Session) bool { return s.ID == idPerm }) {
			t.Fatalf("at %s: no longer listed", now)
		}
	}

	list = s.mustSnapshot(t, testAfter)
	if evs := d.Next(list, at(t, testAfter)); len(evs) != 0 {
		t.Errorf("after the window: events %+v", evs)
	}
	if _, ok := s.seenLive[idPerm]; ok {
		t.Error("seenLive still holds the dropped session")
	}
}

// TestSnapshotReadErrorIsNoExit: whatever cannot be read for a moment, no
// session looks ended meanwhile or afterwards. A failed snapshot is skipped,
// as the daemon does.
func TestSnapshotReadErrorIsNoExit(t *testing.T) {
	for _, c := range []struct{ name, claude, proc string }{
		{name: "every open", claude: "*", proc: "*"},
		{name: "registry", claude: "sessions"},
		{name: "one entry", claude: "sessions/4266.json"},
		{name: "projects", claude: "projects"},
		{name: "one project", claude: "projects/-home-dev-work-perm-demo"},
		// Item 2 of issue #94: its exited session is not ended again.
		{name: "project of an exited session", claude: "projects/-home-dev-work-crashed"},
		{name: "process", proc: "4266/stat"},
	} {
		t.Run(c.name, func(t *testing.T) {
			err := errors.New("too many open files")
			claude := &failFS{FS: loadMapFS(t, testClaudeDir), err: err}
			for _, f := range claude.FS.(fstest.MapFS) {
				f.ModTime = at(t, testWritten)
			}
			proc := &failFS{FS: loadMapFS(t, "testdata/proc"), err: err}
			s := NewSource(claude, testDir, proc, testHooks(t))
			d := feed.Differ{Machine: "test"}
			d.Next(s.mustSnapshot(t, testWithin), at(t, testWithin))

			claude.broken, proc.broken = c.claude, c.proc
			if list, err := s.Snapshot(at(t, testWithin)); err == nil {
				if evs := d.Next(list, at(t, testWithin)); len(evs) != 0 {
					t.Errorf("while unreadable: %d events, first %s %s %q", len(evs), evs[0].Type, evs[0].Name, evs[0].StatusFacts)
				}
			}
			claude.broken, proc.broken = "", ""
			if evs := d.Next(s.mustSnapshot(t, testWithin), at(t, testWithin)); len(evs) != 0 {
				t.Errorf("readable again: %d events, first %s %s %q", len(evs), evs[0].Type, evs[0].Name, evs[0].StatusFacts)
			}
		})
	}
}

// unreadableProc makes the Source read /proc through a failFS, which fails
// what its broken names, and records what the Source logs.
func unreadableProc(t *testing.T, s *Source) (*failFS, *[]string) {
	t.Helper()
	proc := &failFS{FS: s.proc, err: errors.New("too many open files")}
	s.proc = proc
	var logged []string
	s.logf = func(format string, args ...any) { logged = append(logged, fmt.Sprintf(format, args...)) }
	return proc, &logged
}

// TestSnapshotUnreadableProcess is the scenarios "Unreadable process" and
// "Unreadable process does not stop the feed": a live session whose stat
// stays unreadable stays live and is logged, and another session's changes
// are still written.
func TestSnapshotUnreadableProcess(t *testing.T) {
	s, m := recordedSource(t, testHooks(t))
	proc, logged := unreadableProc(t, s)
	d := feed.Differ{Machine: "test"}
	d.Next(s.mustSnapshot(t, testWithin), at(t, testWithin))

	proc.broken = "4266/stat"
	for i, status := range []string{registryIdle, registryBusy, registryIdle} {
		setRegistry(t, m, "sessions/4301.json", map[string]any{"status": status})
		list := s.mustSnapshot(t, testWithin)
		evs := d.Next(list, at(t, testWithin))
		if len(evs) != 1 || evs[0].SessionID != idWorker || evs[0].Type != feed.TypeUpdated {
			t.Errorf("snapshot %d: events %+v", i, evs)
		}
		if i := slices.IndexFunc(list, func(s session.Session) bool { return s.ID == idPerm }); i < 0 || !list[i].Live {
			t.Errorf("snapshot %d: unreadable session not listed live", i)
		}
	}
	if len(*logged) == 0 || !strings.Contains((*logged)[0], "4266/stat") {
		t.Errorf("logged %q", *logged)
	}
}

// TestSnapshotUnreadableProcessNeverSeenLive is the scenario "Unreadable
// process never seen live": an entry whose stat cannot be read from the first
// snapshot is not listed, not even as exited, until it can be read.
func TestSnapshotUnreadableProcessNeverSeenLive(t *testing.T) {
	s, _ := recordedSource(t, testHooks(t))
	proc, _ := unreadableProc(t, s)
	proc.broken = "4266/stat"
	if got, ok := snapshot(t, s, testWithin)[idPerm]; ok {
		t.Errorf("listed while unreadable: %q %v", got.Status, got.StatusFacts)
	}
	proc.broken = ""
	if got := snapshot(t, s, testWithin)[idPerm]; !got.Live {
		t.Errorf("readable again: %q, want live", got.Status)
	}
}

// TestSnapshotSkipsForbiddenProject: a project folder of another user hides
// only its own sessions.
func TestSnapshotSkipsForbiddenProject(t *testing.T) {
	claude := &failFS{FS: loadMapFS(t, testClaudeDir), broken: "projects/-home-dev-work-crashed", err: fs.ErrPermission}
	s := NewSource(claude, testDir, loadMapFS(t, "testdata/proc"), testHooks(t))
	if got := statuses(snapshot(t, s, testAfter)); !maps.Equal(got, liveStatuses) {
		t.Errorf("statuses\n got %v\nwant %v", got, liveStatuses)
	}
}

// TestSnapshotSkipsBrokenProject is the scenario "Project folder with a
// lasting read error": the folder hides only its own sessions, the others'
// changes are written, and the error is logged.
func TestSnapshotSkipsBrokenProject(t *testing.T) {
	s, m := recordedSource(t, testHooks(t))
	const broken = "projects/-home-dev-work-crashed"
	s.claude = &failFS{FS: m, broken: broken, err: errors.New("input/output error")}
	var logged []string
	s.logf = func(format string, args ...any) { logged = append(logged, fmt.Sprintf(format, args...)) }
	d := feed.Differ{Machine: "test"}

	d.Next(s.mustSnapshot(t, testWithin), at(t, testWithin))
	want := maps.Clone(liveStatuses)
	want[idReused], want[idUnregistered] = session.StatusExited, session.StatusExited
	if got := statuses(snapshot(t, s, testWithin)); !maps.Equal(got, want) {
		t.Errorf("statuses\n got %v\nwant %v", got, want)
	}
	setRegistry(t, m, "sessions/4301.json", map[string]any{"status": registryIdle})
	if evs := d.Next(s.mustSnapshot(t, testWithin), at(t, testWithin)); len(evs) != 1 || evs[0].SessionID != idWorker {
		t.Errorf("events %+v", evs)
	}
	if len(logged) == 0 || !strings.Contains(logged[0], broken) {
		t.Errorf("logged %q", logged)
	}
}

// The scenario "Project folder unreadable for a moment": an exited session
// whose folder cannot be read stays listed as it was until the window passes.
func TestSnapshotUnreadableProjectKeepsExited(t *testing.T) {
	s, m := recordedSource(t, testHooks(t))
	before := snapshot(t, s, testWithin)[idCrashed]
	s.claude = &failFS{FS: m, broken: "projects/-home-dev-work-crashed", err: errors.New("input/output error")}
	s.logf = func(string, ...any) {}
	got, ok := snapshot(t, s, testWithin)[idCrashed]
	if !ok || got.Status != session.StatusExited || !slices.EqualFunc(got.StatusFacts, before.StatusFacts, session.Fact.Equal) {
		t.Errorf("while unreadable: listed %v, %q %q, want %q %q", ok, got.Status, got.StatusFacts, before.Status, before.StatusFacts)
	}
	if _, ok := snapshot(t, s, testAfter)[idCrashed]; ok {
		t.Error("still listed after the window")
	}
}

// TestSnapshotHalfWrittenRegistryEntry: Claude Code rewrites registry files in
// place, so an entry can be empty or cut for a moment. The session keeps its
// last good entry until the file is gone or its process is.
func TestSnapshotHalfWrittenRegistryEntry(t *testing.T) {
	s, m := recordedSource(t, testHooks(t))
	d := feed.Differ{Machine: "test"}
	next := func() []feed.Event {
		return d.Next(s.mustSnapshot(t, testWithin), at(t, testWithin))
	}
	next()

	f := m["sessions/4266.json"]
	whole := f.Data
	half := whole[:len(whole)/2]
	for _, data := range [][]byte{nil, half, half, whole} {
		f.Data = data
		if evs := next(); len(evs) != 0 {
			t.Errorf("entry %q: %s %q", data, evs[0].Type, evs[0].StatusFacts)
		}
	}

	f.Data = half
	delete(s.proc.(fstest.MapFS), "4266/stat")
	if evs := next(); len(evs) != 1 || evs[0].Type != feed.TypeEnded || evs[0].SessionID != idPerm {
		t.Errorf("process gone with a half-written entry: events %+v", evs)
	}
}

// TestSnapshotForgetsRemovedEntry: once the file is gone, a half-written file
// at the same path does not bring its last good entry back.
func TestSnapshotForgetsRemovedEntry(t *testing.T) {
	s, m := recordedSource(t, testHooks(t))
	snapshot(t, s, testWithin)
	f := m["sessions/4266.json"]
	delete(m, "sessions/4266.json")
	snapshot(t, s, testWithin)
	f.Data = f.Data[:len(f.Data)/2]
	m["sessions/4266.json"] = f
	if got := snapshot(t, s, testWithin)[idPerm].Status; got != session.StatusExited {
		t.Errorf("status %q, want exited", got)
	}
}

// setRegistry rewrites the fields kv of the registry entry at p.
func setRegistry(t *testing.T, m fstest.MapFS, p string, kv map[string]any) {
	t.Helper()
	e := map[string]any{}
	if err := json.Unmarshal(m[p].Data, &e); err != nil {
		t.Fatal(err)
	}
	maps.Copy(e, kv)
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	m[p].Data = b
}

// TestSnapshotClearedFactStaysCleared: a registry status that is not waiting
// clears an older permission or question fact for good, also once the registry
// says waiting for another reason; a newer hook opens a new fact.
func TestSnapshotClearedFactStaysCleared(t *testing.T) {
	for _, c := range []struct{ event, tool, want string }{
		{"PermissionRequest", "Bash", session.StatusWaitingPermission},
		{"PreToolUse", askUserQuestionTool, session.StatusWaitingQuestion},
	} {
		t.Run(c.want, func(t *testing.T) {
			s, m := recordedSource(t, openHooks(t, t.TempDir()))
			step := func(what, want string) {
				t.Helper()
				if got := snapshot(t, s, testWithin)[idWorker]; got.Status != want {
					t.Errorf("%s: %q, want %q (facts %q)", what, got.Status, want, got.StatusFacts)
				}
			}
			hook := func(hms string) {
				t.Helper()
				r := hook(t, hms, c.event, c.tool, "")
				r.SessionID = idWorker
				if err := appendHookRecord(s.hooks, r); err != nil {
					t.Fatal(err)
				}
			}
			registry := func(status, waitingFor, hms string) {
				t.Helper()
				setRegistry(t, m, "sessions/4301.json", map[string]any{
					"status": status, "waitingFor": waitingFor, "statusUpdatedAt": at(t, "2026-10-17T"+hms+"Z").UnixMilli(),
				})
			}

			hook("18:11:30")
			step("hook", c.want)
			registry("busy", "", "18:11:31")
			step("newer busy", session.StatusWorking)
			registry("waiting", "input needed", "18:11:40")
			step("waiting for another reason", "waiting: input needed")
			hook("18:11:50")
			step("new hook", c.want)
		})
	}
}

// TestSnapshotClockSteppedBack is the scenario "Clock stepped back": a
// question asked after the status that followed the step is open, though an
// earlier status carries a later time.
func TestSnapshotClockSteppedBack(t *testing.T) {
	s, m := recordedSource(t, openHooks(t, t.TempDir()))
	registry := func(status, hms string) {
		t.Helper()
		setRegistry(t, m, "sessions/4301.json", map[string]any{
			"status": status, "statusUpdatedAt": at(t, "2026-10-17T"+hms+"Z").UnixMilli(),
		})
		snapshot(t, s, testWithin)
	}
	registry(registryIdle, "15:00:00")
	registry(registryBusy, "14:05:00")
	r := hook(t, "14:06:00", hookPreToolUse, askUserQuestionTool, "")
	r.SessionID = idWorker
	if err := appendHookRecord(s.hooks, r); err != nil {
		t.Fatal(err)
	}
	if got := snapshot(t, s, testWithin)[idWorker]; got.Status != session.StatusWaitingQuestion {
		t.Errorf("status %q (facts %q), want %q", got.Status, got.StatusFacts, session.StatusWaitingQuestion)
	}
}

// TestSnapshotExitAfterRetention: a session that exits when its transcript was
// last written before the retention window, or never, is listed once as exited
// with its registry and transcript facts, and then dropped.
func TestSnapshotExitAfterRetention(t *testing.T) {
	const entry = "sessions/4266.json"
	written := lastWritten(t)
	removed := session.Fact{Text: "Entry for process 4266 was removed (registry)"}
	for _, c := range []struct {
		name         string
		noTranscript bool
		exit         func(s *Source, m fstest.MapFS)
		want         []session.Fact
	}{
		{
			name: "entry removed",
			exit: func(_ *Source, m fstest.MapFS) { delete(m, entry) },
			want: []session.Fact{removed, written},
		},
		{
			name: "process killed",
			exit: func(s *Source, _ fstest.MapFS) { delete(s.proc.(fstest.MapFS), "4266/stat") },
			want: []session.Fact{{Text: "Process 4266 is not live (registry)"}, written},
		},
		{
			name:         "no transcript",
			noTranscript: true,
			exit:         func(_ *Source, m fstest.MapFS) { delete(m, entry) },
			want:         []session.Fact{removed, {Text: "None found (transcript)"}},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, m := recordedSource(t, testHooks(t))
			if c.noTranscript {
				delete(m, permTranscript)
			}
			d := feed.Differ{Machine: "test"}
			d.Next(s.mustSnapshot(t, testAfter), at(t, testAfter))

			c.exit(s, m)
			evs := d.Next(s.mustSnapshot(t, testAfter), at(t, testAfter))
			if len(evs) != 1 || evs[0].Type != feed.TypeEnded || evs[0].SessionID != idPerm || evs[0].Status != session.StatusExited {
				t.Fatalf("events %+v", evs)
			}
			if !slices.EqualFunc(evs[0].StatusFacts, c.want, session.Fact.Equal) {
				t.Errorf("facts\n got %v\nwant %v", evs[0].StatusFacts, c.want)
			}
			if evs[0].Name != "perm-demo" || evs[0].PID != 4266 {
				t.Errorf("exited session lost its registry identity: %+v", evs[0])
			}

			list := s.mustSnapshot(t, testAfter)
			if evs := d.Next(list, at(t, testAfter)); len(evs) != 0 {
				t.Errorf("next snapshot: events %+v", evs)
			}
			if slices.ContainsFunc(list, func(s session.Session) bool { return s.ID == idPerm }) {
				t.Error("still listed after the ended event")
			}
		})
	}
}

// TestSnapshotEntryNamesAnotherSession is the scenario "Entry now names
// another session": Claude Code gives a live process a new session id, for
// example on /clear, and the old session ends saying so, inside the retention
// window and after it.
func TestSnapshotEntryNamesAnotherSession(t *testing.T) {
	const idNew = "0d5e7f39-2c8a-4b16-9e43-7a1f6c2d8b05"
	for _, now := range []string{testWithin, testAfter} {
		t.Run(now, func(t *testing.T) {
			s, m := recordedSource(t, testHooks(t))
			d := feed.Differ{Machine: "test"}
			d.Next(s.mustSnapshot(t, now), at(t, now))

			setRegistry(t, m, "sessions/4266.json", map[string]any{"sessionId": idNew})
			evs := d.Next(s.mustSnapshot(t, now), at(t, now))
			i := slices.IndexFunc(evs, func(ev feed.Event) bool { return ev.SessionID == idPerm })
			if i < 0 || evs[i].Type != feed.TypeEnded {
				t.Fatalf("events %+v", evs)
			}
			want := []session.Fact{{Text: "Entry for process 4266 now names another session (registry)"}, lastWritten(t)}
			if !slices.EqualFunc(evs[i].StatusFacts, want, session.Fact.Equal) {
				t.Errorf("facts\n got %v\nwant %v", evs[i].StatusFacts, want)
			}
		})
	}
}

// TestSnapshotUnusedFieldChangesType: a registry field that no rule uses can
// change its type without hiding the session.
func TestSnapshotUnusedFieldChangesType(t *testing.T) {
	s, m := recordedSource(t, testHooks(t))
	setRegistry(t, m, "sessions/4266.json", map[string]any{"tmux": map[string]any{"pane": "%5"}})
	got := snapshot(t, s, testWithin)[idPerm]
	// waitingFor comes after tmux in the file, so it shows the rest was read.
	fact := session.Fact{Text: "Waiting for permission prompt (registry)", At: at(t, "2026-10-17T18:11:24.7Z")}
	if !slices.ContainsFunc(got.StatusFacts, fact.Equal) || got.PID != 4266 || got.Name != "perm-demo" {
		t.Errorf("session %+v", got)
	}
}

func TestSnapshotUnregisteredEndedOnce(t *testing.T) {
	s, m := recordedSource(t, testHooks(t))
	d := feed.Differ{Machine: "test"}
	// The first snapshot is written before the unregistered transcript.
	const p = "projects/-home-dev-work-unregistered/a5c8e2f1-6d4b-4093-8e7a-1f3b9d6c2e58.jsonl"
	f := m[p]
	delete(m, p)
	d.Next(s.mustSnapshot(t, testWithin), at(t, testWithin))
	m[p] = f
	evs := d.Next(s.mustSnapshot(t, testWithin), at(t, testWithin))
	if len(evs) != 1 || evs[0].Type != feed.TypeEnded || evs[0].SessionID != idUnregistered {
		t.Fatalf("events %+v", evs)
	}
	if evs := d.Next(s.mustSnapshot(t, testWithin), at(t, testWithin)); len(evs) != 0 {
		t.Errorf("second snapshot: events %+v", evs)
	}
}

// TestSnapshotNoClockInRules is AC10: the same inputs under clocks hours
// apart give the same status and facts, and a busy session stays working.
func TestSnapshotNoClockInRules(t *testing.T) {
	s, _ := recordedSource(t, testHooks(t))
	early := snapshot(t, s, testWithin)
	late := snapshot(t, s, at(t, testWithin).Add(9*time.Hour).Format(time.RFC3339))
	for id := range liveStatuses {
		if early[id].Status != late[id].Status || !slices.EqualFunc(early[id].StatusFacts, late[id].StatusFacts, session.Fact.Equal) {
			t.Errorf("%s: %q %v became %q %v", id, early[id].Status, early[id].StatusFacts, late[id].Status, late[id].StatusFacts)
		}
	}
	if late[idWorker].Status != session.StatusWorking {
		t.Errorf("busy session reads %q hours later", late[idWorker].Status)
	}
}

// TestSnapshotReadsTranscriptsIncrementally keeps one parsed transcript per
// file between snapshots and applies an appended record.
func TestSnapshotReadsTranscriptsIncrementally(t *testing.T) {
	s, m := recordedSource(t, testHooks(t))
	snapshot(t, s, testWithin)
	before := s.transcripts[workerTranscript]
	if before == nil {
		t.Fatal("worker transcript not cached")
	}
	appendTo(m, workerTranscript, workerTail)
	got := snapshot(t, s, testWithin)
	if s.transcripts[workerTranscript] != before {
		t.Error("transcript re-created instead of updated")
	}
	if int(before.offset) != len(m[workerTranscript].Data) {
		t.Errorf("offset %d, file %d bytes", before.offset, len(m[workerTranscript].Data))
	}
	if got[idWorker].Activity.Running {
		t.Errorf("activity still running after its result: %+v", got[idWorker].Activity)
	}
}

func TestWatchPaths(t *testing.T) {
	hooks := testHooks(t)
	s, _ := recordedSource(t, hooks)
	base := []string{filepath.Join(testDir, "sessions"), filepath.Join(testDir, "projects"), hooks.Name()}
	if got := s.WatchPaths(); !slices.Equal(got, base) {
		t.Errorf("before a snapshot: %v", got)
	}
	snapshot(t, s, testWithin)
	got := s.WatchPaths()
	for _, want := range append(base,
		filepath.Join(testDir, "projects", "-home-dev-work-perm-demo"),
		filepath.Join(testDir, "projects", "-home-dev-work-unregistered"),
		filepath.Join(testDir, filepath.FromSlash(subagentDir(workerTranscript))),
	) {
		if !slices.Contains(got, want) {
			t.Errorf("WatchPaths %v lacks %s", got, want)
		}
	}
	for _, p := range got {
		if strings.HasSuffix(p, ".key") || !filepath.IsAbs(p) {
			t.Errorf("unexpected watch path %s", p)
		}
	}
}

// TestHookReceiverFeedsSnapshot posts a hook through the Source's handler
// and sees it in the next snapshot.
func TestHookReceiverFeedsSnapshot(t *testing.T) {
	s, _ := recordedSource(t, openHooks(t, t.TempDir()))
	var r session.HookReceiver = s
	if r.Agent() != "claude-code" {
		t.Errorf("agent %q", r.Agent())
	}
	if got := snapshot(t, s, testWithin)[idWorker].Status; got != session.StatusWorking {
		t.Fatalf("before the hook: %q", got)
	}
	w := postHook(t, r.HookHandler(), `{"session_id":"`+idWorker+`","hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"rm -rf build"}}`)
	if w.Code != http.StatusOK {
		t.Fatalf("answer %d", w.Code)
	}
	if got := snapshot(t, s, testWithin)[idWorker].Status; got != session.StatusWaitingPermission {
		t.Errorf("after the hook: %q", got)
	}
}

// TestSnapshotNeverTouchesKeys extends AC7 to the whole Source.
func TestSnapshotNeverTouchesKeys(t *testing.T) {
	m := loadMapFS(t, testClaudeDir)
	s := NewSource(&keyGuardFS{fail: t.Errorf, fs: m}, testDir, loadMapFS(t, "testdata/proc"), testHooks(t))
	if _, err := s.Snapshot(at(t, testWithin)); err != nil {
		t.Fatal(err)
	}
}

func (s *Source) mustSnapshot(t *testing.T, now string) []session.Session {
	t.Helper()
	list, err := s.Snapshot(at(t, now))
	if err != nil {
		t.Fatal(err)
	}
	return list
}
