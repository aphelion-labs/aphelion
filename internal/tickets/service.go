package tickets

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/cli/go-gh/v2/pkg/auth"
)

// followInterval is the time from the end of one check to the next while a
// client follows (owner decision 3, issue #8, 2026-12-25; requirement "Checks
// repeat while a client follows").
const followInterval = 60 * time.Second

// Clock tells the time and runs timers. Tests replace it (design.md D6).
type Clock interface {
	Now() time.Time
	// AfterFunc calls f in its own goroutine after d.
	AfterFunc(d time.Duration, f func()) Timer
}

// Timer is a timer of a Clock.
type Timer interface {
	// Stop prevents the call if it has not happened yet, and reports whether
	// it did so.
	Stop() bool
}

type systemClock struct{}

func (systemClock) Now() time.Time                            { return time.Now() }
func (systemClock) AfterFunc(d time.Duration, f func()) Timer { return time.AfterFunc(d, f) }

// Options replace what a Service reaches outside the process. A zero field
// means the real one; tests replace them (design.md D6).
type Options struct {
	// BaseURL is the address of GitHub's REST API; "" means
	// https://api.github.com.
	BaseURL string
	// Transport carries every request, under the guard that refuses all but
	// GET; nil means http.DefaultTransport.
	Transport http.RoundTripper
	// Token returns gh's token for github.com, or "" when there is none. It
	// is called at each check; nil means go-gh's auth.TokenForHost.
	Token func() string
	// Origin returns the address of the git remote origin of a folder, ""
	// when it has none, and an error when that could not be found out; nil
	// means running git.
	Origin func(ctx context.Context, dir string) (string, error)
	// Clock tells the time and runs timers; nil means the system clock.
	Clock Clock
}

// Service holds what the checks learned, in memory only: each repository's
// entries, kept pages and ETags, the rate-limit pause and the timer of the
// followers (design.md D2, D3). It checks with GitHub only while a client
// fetches or follows, never runs two checks at once, and logs nothing. Create
// it with New; it is safe for concurrent use.
type Service struct {
	baseURL   string
	transport http.RoundTripper
	token     func() string
	origin    func(ctx context.Context, dir string) (string, error)
	clock     Clock

	known chan struct{} // closed by the first SetSessions

	mu          sync.Mutex
	sessions    []Session
	hasSessions bool
	folders     map[string]string     // folder → repository id, "" for none, as last looked up
	repos       map[string]*repoState // held repositories, by id
	pauseUntil  time.Time             // no request before this time (requirement "Checks pause on a rate limit")
	stopped     *Problem              // what ended the last check for every repository, or nil
	run         *run                  // the check in progress, or nil
	waiters     int                   // fetches that wait for run
	followers   map[*follower]bool
	again       bool  // start a check when run ends
	timer       Timer // the followers' next check, or nil
	timerGen    int   // counts timers, so that a stopped one that fires does nothing
	rejoining   bool  // a rejoin goroutine runs
	dirty       bool  // the session list changed since the rejoin last read it
}

// repoState is what the hub holds of one repository.
type repoState struct {
	checkedAt *time.Time
	problem   *Problem
	entries   []entry
	pages     map[string]*page // used only by the check in progress
}

// run is one check.
type run struct {
	done      chan struct{} // closed when the check has ended
	cancel    context.CancelFunc
	cancelled bool   // nobody wanted it any more
	answer    Answer // set before done is closed
}

// follower is one client that follows.
type follower struct {
	ch    chan Answer // holds at most the newest answer
	ready bool        // the check it started or joined has ended
	last  []byte      // the last answer it was sent, as JSON
}

// New returns a Service that knows no session yet: fetches and follows wait
// for the first SetSessions.
func New(opts Options) *Service {
	s := &Service{
		baseURL:   strings.TrimSuffix(cmp.Or(opts.BaseURL, defaultBaseURL), "/"),
		transport: opts.Transport,
		token:     opts.Token,
		origin:    opts.Origin,
		clock:     opts.Clock,
		known:     make(chan struct{}),
		folders:   map[string]string{},
		repos:     map[string]*repoState{},
		followers: map[*follower]bool{},
	}
	if s.token == nil {
		s.token = func() string {
			t, _ := auth.TokenForHost(githubHost)
			return t
		}
	}
	if s.origin == nil {
		s.origin = gitOrigin
	}
	if s.clock == nil {
		s.clock = systemClock{}
	}
	return s
}

// SetSessions replaces the session list with every session the hub serves.
// It sends nothing to GitHub by itself. While a client follows, it joins the
// held entries with the new list and sends followers the answer if it
// changed; it looks up only folders not seen before, and checks at once only
// when one of them is in a repository that is not held (design.md D2, "What
// starts and stops a check").
func (s *Service) SetSessions(sessions []Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions = slices.Clone(sessions)
	if !s.hasSessions {
		s.hasSessions = true
		close(s.known)
	}
	if len(s.followers) == 0 {
		return
	}
	s.dirty = true
	if !s.rejoining {
		s.rejoining = true
		go s.rejoin()
	}
}

// Fetch checks with GitHub, or joins the check in progress, and returns the
// answer once that check has ended; during a pause it answers at once
// (requirement "Clients can fetch the tickets"). It waits for the first
// SetSessions. When ctx ends first it returns ctx's error, and the check
// stops if no other client wants it.
func (s *Service) Fetch(ctx context.Context) (Answer, error) {
	if err := s.waitSessions(ctx); err != nil {
		return Answer{}, err
	}
	for {
		s.mu.Lock()
		r := s.run
		if r != nil && r.cancelled {
			// It stops without a result; wait for it and start anew.
			s.mu.Unlock()
			select {
			case <-r.done:
				continue
			case <-ctx.Done():
				return Answer{}, ctx.Err()
			}
		}
		if r == nil {
			if s.pausedLocked() {
				s.lookUpUnseenLocked(ctx)
				a := s.answerLocked()
				s.mu.Unlock()
				return a, ctx.Err()
			}
			r = s.startLocked()
		}
		s.waiters++
		s.mu.Unlock()

		var err error
		select {
		case <-r.done:
		case <-ctx.Done():
			err = ctx.Err()
		}

		s.mu.Lock()
		s.waiters--
		s.cancelUnwantedLocked()
		s.mu.Unlock()
		if err != nil {
			return Answer{}, err
		}
		return r.answer, nil
	}
}

// Follow follows the tickets until ctx ends. The returned channel receives
// the answer once the check that Follow starts or joins has ended, or at once
// during a pause, and again after every change of the answer. It holds only
// the newest answer, so a slow receiver skips the ones in between and delays
// nobody (requirements "Clients can follow the tickets" and "A slow client
// gets the newest tickets"). While anybody follows, a check starts
// followInterval after the last one ended. The channel is closed after ctx
// ends.
func (s *Service) Follow(ctx context.Context) <-chan Answer {
	f := &follower{ch: make(chan Answer, 1)}
	go func() {
		if s.waitSessions(ctx) != nil {
			close(f.ch)
			return
		}
		s.addFollower(ctx, f)
		<-ctx.Done()
		s.removeFollower(f)
	}()
	return f.ch
}

func (s *Service) waitSessions(ctx context.Context) error {
	select {
	case <-s.known:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Service) addFollower(ctx context.Context, f *follower) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.followers[f] = true
	switch {
	case s.run != nil && s.run.cancelled:
		s.again = true
	case s.run != nil:
		// It joins the check; finish makes it ready.
	case s.pausedLocked():
		if s.timer == nil {
			s.armLocked(s.pauseUntil)
		}
		s.lookUpUnseenLocked(ctx)
		f.ready = true
		s.publishLocked()
	default:
		s.startLocked()
	}
}

func (s *Service) removeFollower(f *follower) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.followers, f)
	close(f.ch)
	if len(s.followers) == 0 {
		s.stopTimerLocked()
		s.again = false
	}
	s.cancelUnwantedLocked()
}

// startLocked starts a check and returns it.
func (s *Service) startLocked() *run {
	s.stopTimerLocked()
	s.again = false
	s.stopped = nil
	ctx, cancel := context.WithCancel(context.Background())
	r := &run{done: make(chan struct{}), cancel: cancel}
	s.run = r
	go s.check(ctx, r, s.sessions)
	return r
}

// cancelUnwantedLocked stops the check in progress when nobody waits for it
// or follows (requirement "GitHub is asked only while a client looks").
func (s *Service) cancelUnwantedLocked() {
	if s.run != nil && !s.run.cancelled && s.waiters == 0 && len(s.followers) == 0 {
		s.run.cancelled = true
		s.run.cancel()
	}
}

// finish ends check r: it looks up the folders of sessions that appeared
// during the check, starts the next check or arms the timer, wakes the
// fetches and sends followers the answer. The timer is armed before anybody
// is woken, so that what a client sees has already happened.
func (s *Service) finish(ctx context.Context, r *run) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lookUpUnseenLocked(ctx)
	if s.again {
		// A follower came after ctx ended; a pause would answer it now.
		s.lookUpUnseenLocked(context.Background())
	}
	r.cancel()
	s.run = nil
	s.pruneLocked()
	r.answer = s.answerLocked()
	if len(s.followers) > 0 && (s.again || s.unheldLocked()) && !s.pausedLocked() {
		s.startLocked()
	} else {
		for f := range s.followers {
			f.ready = true
		}
		if len(s.followers) > 0 {
			s.armLocked(s.clock.Now().Add(followInterval))
		}
	}
	close(r.done)
	s.publishLocked()
}

// armLocked sets the followers' timer to start a check at at, or at the end
// of the pause if that is later (requirement "A pause still answers").
func (s *Service) armLocked(at time.Time) {
	s.stopTimerLocked()
	if s.pauseUntil.After(at) {
		at = s.pauseUntil
	}
	gen := s.timerGen
	s.timer = s.clock.AfterFunc(at.Sub(s.clock.Now()), func() { s.onTimer(gen) })
}

func (s *Service) stopTimerLocked() {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	s.timerGen++
}

func (s *Service) onTimer(gen int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if gen != s.timerGen {
		return
	}
	s.timer = nil
	switch {
	case len(s.followers) == 0, s.run != nil:
	case s.pausedLocked():
		s.armLocked(s.pauseUntil)
	default:
		s.startLocked()
	}
}

func (s *Service) pausedLocked() bool { return s.clock.Now().Before(s.pauseUntil) }

// rejoin looks up the folders of the session list that were not seen
// before, then checks at once if one of them is in a repository that is not
// held, or else sends followers the new join (design.md D2, "What starts and
// stops a check").
func (s *Service) rejoin() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for s.dirty {
		s.dirty = false
		s.lookUpUnseenLocked(context.Background())
	}
	s.rejoining = false
	if len(s.followers) == 0 {
		return
	}
	if s.unheldLocked() {
		if s.run != nil {
			return // finish checks again if this run does not cover it
		}
		if !s.pausedLocked() {
			s.startLocked()
			return
		}
	}
	s.pruneLocked()
	s.publishLocked()
}

// unheldLocked reports whether a session is in a repository that is not
// held.
func (s *Service) unheldLocked() bool {
	for id := range s.liveLocked() {
		if s.repos[id] == nil {
			return true
		}
	}
	return false
}

// lookUpUnseenLocked looks up the folders of the session list that were not
// looked up before, so that an answer built next leaves out no session. It
// runs only git, and releases the lock meanwhile; it ends when the list,
// which may have changed, holds no folder it has not tried, or with ctx.
func (s *Service) lookUpUnseenLocked(ctx context.Context) {
	tried := map[string]bool{}
	for ctx.Err() == nil {
		var unseen []string
		for _, ss := range s.sessions {
			if _, seen := s.folders[ss.CWD]; !seen && !tried[ss.CWD] {
				tried[ss.CWD] = true
				unseen = append(unseen, ss.CWD)
			}
		}
		if len(unseen) == 0 {
			return
		}
		s.mu.Unlock()
		found := s.lookup(ctx, unseen)
		s.mu.Lock()
		maps.Copy(s.folders, found)
	}
}

// lookup returns the repository id of each folder, "" for none. It leaves
// out a folder whose lookup failed, as when ctx ended: nothing was learned
// about it.
func (s *Service) lookup(ctx context.Context, dirs []string) map[string]string {
	found := make(map[string]string, len(dirs))
	for _, d := range dirs {
		if d == "" {
			found[d] = "" // git -C "" would read the daemon's own folder
			continue
		}
		if addr, err := s.origin(ctx, d); err == nil {
			found[d] = repoOf(addr)
		}
	}
	return found
}

// liveLocked returns the sessions of each repository, by id.
func (s *Service) liveLocked() map[string][]Session {
	live := map[string][]Session{}
	for _, ss := range s.sessions {
		if id := s.folders[ss.CWD]; id != "" {
			live[id] = append(live[id], ss)
		}
	}
	return live
}

// pruneLocked drops the folders of sessions that are gone, and the entries
// and pages of repositories in which no session is left (requirement "The
// repositories are those of the sessions"). It drops no repository while the
// folder of a session is not looked up, since that may be in any of them.
func (s *Service) pruneLocked() {
	cwds := map[string]bool{}
	for _, ss := range s.sessions {
		cwds[ss.CWD] = true
	}
	maps.DeleteFunc(s.folders, func(dir, _ string) bool { return !cwds[dir] })
	if len(s.folders) < len(cwds) {
		return
	}
	live := s.liveLocked()
	maps.DeleteFunc(s.repos, func(id string, _ *repoState) bool { return live[id] == nil })
}

// answerLocked joins the repositories that a session is in with the
// sessions. One that is not held was found since the last check began; it has
// no entries, and the problem that ended that check, such as a pause.
func (s *Service) answerLocked() Answer {
	live := s.liveLocked()
	repos := make(map[string]*repoState, len(live))
	for id := range live {
		repos[id] = cmp.Or(s.repos[id], &repoState{problem: s.stopped})
	}
	return join(slices.Sorted(maps.Keys(repos)), repos, live)
}

// publishLocked sends the answer to every ready follower that was not sent
// the same answer last, replacing one it has not read yet.
func (s *Service) publishLocked() {
	if len(s.followers) == 0 {
		return
	}
	a := s.answerLocked()
	line, err := json.Marshal(a)
	if err != nil {
		return // the answer's types always marshal
	}
	for f := range s.followers {
		if !f.ready || bytes.Equal(f.last, line) {
			continue
		}
		f.last = line
		select {
		case <-f.ch:
		default:
		}
		f.ch <- a
	}
}

// stateLocked returns the held state of repository id, adding it if new.
func (s *Service) stateLocked(id string) *repoState {
	st := s.repos[id]
	if st == nil {
		st = &repoState{pages: map[string]*page{}}
		s.repos[id] = st
	}
	return st
}
