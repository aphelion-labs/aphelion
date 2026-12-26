package claudecode

import (
	"io/fs"
	"log"
	"maps"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// exitedRetention is how long a session with no live registry entry stays
// listed as exited after its transcript was last written; it also bounds the
// discovery of sessions that never registered (owner decision 2, requirement
// "Exited sessions stay listed for a retention window").
const exitedRetention = 2 * time.Minute

// Locating the Claude Code directory, as PoC 01 did (requirement "Claude Code
// sessions are discovered from the registry", which names ~/.claude).
const (
	// configDirEnv is Claude Code's variable for a non-default directory.
	configDirEnv = "CLAUDE_CONFIG_DIR"
	// defaultDirName is the Claude Code directory under the home directory.
	defaultDirName = ".claude"
)

// rawNeedsInputAt is the raw key of the last agent_needs_input Notification,
// which maps to no state (owner decision 8, requirement "Agent needs input
// maps to no state").
const rawNeedsInputAt = "hook_agent_needs_input_at"

// DefaultDir is the Claude Code directory: $CLAUDE_CONFIG_DIR, or else
// ~/.claude.
func DefaultDir() (string, error) {
	if d := os.Getenv(configDirEnv); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, defaultDirName), nil
}

// Source lists the Claude Code sessions of this machine. It implements
// session.Source and session.HookReceiver.
type Source struct {
	claude fs.FS    // the Claude Code directory, read only
	dir    string   // the same directory on disk, for raw paths and WatchPaths
	proc   fs.FS    // /proc, for liveness
	hooks  *os.Root // aphelion's hook log directory, opened by PrepareHookDir

	logf func(format string, args ...any) // read errors that skip only some sessions

	mu          sync.Mutex
	registry    []registryEntry          // as of the last snapshot
	transcripts map[string]*transcript   // by path in claude, kept between snapshots
	seenLive    map[string]registryEntry // last live entry of each listed session, by id
	wasLive     map[string]bool          // ids of the sessions live at the last snapshot
	watch       []string
}

var (
	_ session.Source       = (*Source)(nil)
	_ session.HookReceiver = (*Source)(nil)
)

// NewSource returns a Source that reads the Claude Code directory through
// claude, which is dir on disk (normally os.DirFS(DefaultDir())), checks
// liveness through proc (normally ProcFS()) and keeps hook logs in hooks
// (normally from PrepareHookDir(DefaultHookDir())). It never writes under dir.
func NewSource(claude fs.FS, dir string, proc fs.FS, hooks *os.Root) *Source {
	return &Source{
		claude: claude, dir: dir, proc: proc, hooks: hooks, logf: log.Printf,
		transcripts: map[string]*transcript{}, seenLive: map[string]registryEntry{},
	}
}

// Agent names this adapter (ADR 0009, ADR 0014).
func (s *Source) Agent() string { return agentName }

// HookHandler receives Claude Code http hooks into the hook log (ADR 0014).
func (s *Source) HookHandler() http.Handler { return hookHandler{hooks: s.hooks} }

// WatchPaths returns the directories whose changes call for a new snapshot,
// as of the last snapshot: the registry, the projects folder and each project
// folder, the subagent folders of live sessions, and the hook log directory.
// Some may not exist yet.
func (s *Source) WatchPaths() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.watch == nil {
		return s.baseWatch()
	}
	return append([]string(nil), s.watch...)
}

// baseWatch lists the directories watched whatever the sessions are.
func (s *Source) baseWatch() []string {
	return []string{s.osPath(sessionsDir), s.osPath(projectsDir), s.hooks.Name()}
}

// Snapshot lists every session with a live registry entry, and as exited every
// session whose transcript was written within the retention window or that was
// live at the last snapshot. Only the retention check compares times with now;
// the status rules take no clock (requirement "No state depends on elapsed
// time"). It fails if the registry or the projects cannot be read, because
// the sessions behind them would look ended; a process or a project folder
// that cannot be read is logged and changes only its own sessions
// (requirement "Read errors do not end a session"). It also fails if the hook
// log directory is no longer private (requirement "Hook logs go only through
// the folder that was checked").
func (s *Source) Snapshot(now time.Time) ([]session.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := checkHookRoot(s.hooks); err != nil {
		return nil, err
	}
	hooks := s.hooks.FS()
	used := map[string]bool{}   // transcript paths read in this snapshot
	listed := map[string]bool{} // session ids listed in this snapshot
	notLive := map[string]registryEntry{}
	unknown := map[string]bool{} // ids whose process cannot be read, not live before
	watch := s.baseWatch()
	var out []session.Session

	// Live sessions: the registry decides liveness.
	registry, err := readRegistry(s.claude, s.registry)
	if err != nil {
		return nil, err
	}
	s.registry = registry
	for _, e := range registry {
		if listed[e.SessionID] {
			continue
		}
		live, err := processLive(s.proc, e.PID, e.ProcStart)
		if err != nil {
			// The entry keeps the liveness it had at the last snapshot, and
			// one not live then is not listed (requirement "Read errors do
			// not end a session").
			s.logf("claude-code: %v", err)
			if live = s.wasLive[e.SessionID]; !live {
				unknown[e.SessionID] = true
				continue
			}
		}
		if !live {
			notLive[e.SessionID] = e
			continue
		}
		listed[e.SessionID] = true
		e.ClearedAt = clearedAt(s.seenLive[e.SessionID], e)
		s.seenLive[e.SessionID] = e
		var t *transcript
		if p, ok := findTranscript(s.claude, e.SessionID, e.CWD); ok {
			if t = s.transcript(p); t != nil {
				used[p] = true
				watch = append(watch, s.osPath(subagentDir(p)))
			}
		}
		out = append(out, s.live(e, t, hooks))
	}
	live := maps.Clone(listed)

	// Transcripts written within the retention window with no live entry:
	// sessions that exited, or that never registered.
	projects, err := readDir(s.claude, projectsDir)
	if err != nil {
		return nil, err
	}
	for _, d := range projects {
		if !d.IsDir() {
			continue
		}
		dir := path.Join(projectsDir, d.Name())
		watch = append(watch, s.osPath(dir))
		// A folder that cannot be read hides only its own sessions, except
		// those it listed at the last snapshot: they stay listed by their
		// transcripts as last read until the window passes, so that one that
		// ended is not reported as ended again once the folder can be read
		// (requirement "An unreadable project folder keeps its sessions").
		files, err := readDir(s.claude, dir)
		if err != nil {
			s.logf("claude-code: %v", err)
			for _, p := range slices.Sorted(maps.Keys(s.transcripts)) {
				id, ok := strings.CutSuffix(path.Base(p), transcriptExt)
				if path.Dir(p) != dir || !ok || listed[id] || unknown[id] {
					continue
				}
				t := s.transcript(p)
				if now.Sub(t.modTime) > exitedRetention {
					continue
				}
				used[p], listed[id] = true, true
				out = append(out, s.exited(id, t, notLive))
			}
		}
		for _, f := range files {
			id, ok := strings.CutSuffix(f.Name(), transcriptExt)
			if !ok || listed[id] || unknown[id] {
				continue
			}
			p := path.Join(dir, f.Name())
			st, err := fs.Stat(s.claude, p)
			if err != nil || now.Sub(st.ModTime()) > exitedRetention {
				continue
			}
			t := s.transcript(p)
			if t == nil {
				continue
			}
			used[p], listed[id] = true, true
			out = append(out, s.exited(id, t, notLive))
		}
	}

	// A session that was live until now, with a transcript last written before
	// the window or never, is listed once, so that its end is reported with its
	// facts (requirement "Every status carries its facts").
	for id, e := range s.seenLive {
		if listed[id] {
			continue
		}
		if s.wasLive[id] {
			var t *transcript
			if p, ok := findTranscript(s.claude, id, e.CWD); ok {
				t = s.transcript(p)
			}
			out = append(out, s.exited(id, t, notLive))
		}
		delete(s.seenLive, id)
	}

	for p := range s.transcripts {
		if !used[p] {
			delete(s.transcripts, p)
		}
	}
	s.wasLive, s.watch = live, watch
	return out, nil
}

// live is a session with a live registry entry e and transcript t, which is
// nil until the transcript is written.
func (s *Source) live(e registryEntry, t *transcript, hooks fs.FS) session.Session {
	sess := identity(s.dir, &e, t)
	sess.Live = true
	h := hookFactsOf(readHookLog(hooks, e.SessionID), msTime(e.ClearedAt))
	if !h.needsInputAt.IsZero() {
		sess.Raw[rawNeedsInputAt] = h.needsInputAt.UTC()
	}
	var question *toolCall
	if t != nil {
		if q, ok := t.pendingQuestion(); ok {
			question = &q
		}
	}
	sess.Status, sess.StatusFacts = statusOf(e, question, h)
	s.addTranscriptFields(&sess, t)
	return sess
}

// exited is session id with no live registry entry. Its registry entry is
// the one still on disk without a live process, else the one last seen live
// in this run, whose process's entry may now name another session, else
// none. t is nil if it has no transcript.
func (s *Source) exited(id string, t *transcript, notLive map[string]registryEntry) session.Session {
	var e *registryEntry
	present, renamed := false, false
	if v, ok := notLive[id]; ok {
		e, present = &v, true
	} else if v, ok := s.seenLive[id]; ok {
		e = &v
		renamed = slices.ContainsFunc(s.registry, func(r registryEntry) bool {
			return r.PID == v.PID && r.ProcStart == v.ProcStart && r.SessionID != id
		})
	}
	var written time.Time
	if t != nil {
		written = t.modTime
	}
	sess := identity(s.dir, e, t)
	sess.Status, sess.StatusFacts = exitedStatus(e, present, renamed, written)
	s.addTranscriptFields(&sess, t)
	return sess
}

// addTranscriptFields sets the activity and subagent count of a session.
func (s *Source) addTranscriptFields(sess *session.Session, t *transcript) {
	sess.Activity = activityOf(t)
	if t != nil {
		sess.Subagents = countSubagents(s.claude, t.path)
	}
}

// transcript returns the cached transcript at p brought up to date, reading
// only what was appended since the last snapshot. It is nil if p cannot be
// read the first time; a cached transcript that fails to update keeps what
// it had.
func (s *Source) transcript(p string) *transcript {
	t, cached := s.transcripts[p]
	if !cached {
		t = newTranscript(p)
	}
	if err := t.update(s.claude); err != nil && !cached {
		return nil
	}
	s.transcripts[p] = t
	return t
}

// osPath is the on-disk path of p, a path inside the Claude Code directory.
func (s *Source) osPath(p string) string {
	return filepath.Join(s.dir, filepath.FromSlash(p))
}
