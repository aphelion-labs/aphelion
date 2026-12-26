package tickets

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
)

// ghLabel, ghIssue, ghRepo and ghPull hold the fields of GitHub's issue and
// pull request lists that the answer and the links use.
type ghLabel struct {
	Name string `json:"name"`
}

type ghIssue struct {
	Number      int       `json:"number"`
	Title       string    `json:"title"`
	State       string    `json:"state"`
	HTMLURL     string    `json:"html_url"`
	UpdatedAt   time.Time `json:"updated_at"`
	Labels      []ghLabel `json:"labels"`
	PullRequest *struct{} `json:"pull_request"` // set when the entry is a pull request
}

type ghRepo struct {
	FullName      string `json:"full_name"`
	DefaultBranch string `json:"default_branch"`
}

type ghPull struct {
	ghIssue
	Draft    bool   `json:"draft"`
	BodyText string `json:"body_text"`
	Head     struct {
		Ref  string  `json:"ref"`
		SHA  string  `json:"sha"`
		Repo *ghRepo `json:"repo"` // nil when the fork was deleted
	} `json:"head"`
	Base struct {
		Ref  string  `json:"ref"`
		Repo *ghRepo `json:"repo"`
	} `json:"base"`
}

func decodeList[T any](b []byte) ([]T, error) {
	var items []T
	err := json.Unmarshal(b, &items)
	return items, err
}

func decodeCheckRuns(b []byte) ([]CheckRun, error) {
	var v struct {
		CheckRuns []CheckRun `json:"check_runs"`
	}
	err := json.Unmarshal(b, &v)
	return v.CheckRuns, err
}

// check runs one check of the repositories of sessions (design.md D2) and
// ends it with finish.
func (s *Service) check(ctx context.Context, r *run, sessions []Session) {
	defer s.finish(ctx, r)

	var dirs []string
	for _, ss := range sessions {
		if !slices.Contains(dirs, ss.CWD) {
			dirs = append(dirs, ss.CWD)
		}
	}
	found := s.lookup(ctx, dirs)
	s.mu.Lock()
	maps.Copy(s.folders, found)
	var ids []string
	for _, d := range dirs {
		// A folder that found leaves out keeps its last known repository.
		if id := s.folders[d]; id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	s.mu.Unlock()
	slices.Sort(ids)
	if len(ids) == 0 || ctx.Err() != nil {
		return
	}

	token := s.token()
	if token == "" {
		s.stop(ids, &Problem{Reason: ReasonNoCredential, Text: "gh has no token for " + githubHost})
		return
	}
	client, err := api.NewHTTPClient(clientOptions(token, s.transport))
	if err != nil {
		s.stop(ids, &Problem{Reason: ReasonError, Text: err.Error()})
		return
	}

	for i, id := range ids {
		err := s.checkRepo(ctx, client, id)
		var status statusError
		var limit rateLimitError
		switch {
		case err == nil:
		case errors.As(err, &limit): // before ctx: the pause holds whoever waits
			s.mu.Lock()
			s.pauseUntil = limit.until
			s.mu.Unlock()
			s.stop(ids, &Problem{Reason: ReasonRateLimited, Text: limit.Error(), RetryAt: &limit.until})
			return
		case ctx.Err() != nil:
			return // nobody wants the check any more
		case errors.As(err, &status):
			s.setProblem(ids[i:i+1], &Problem{Reason: ReasonError, Text: status.text})
		default:
			s.stop(ids[i:], &Problem{Reason: ReasonUnreachable, Text: err.Error()})
			return
		}
	}
}

// setProblem sets p on each repository of ids and keeps their entries and
// checked_at (requirement "A failed check still answers").
func (s *Service) setProblem(ids []string, p *Problem) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range ids {
		s.stateLocked(id).problem = p
	}
}

// stop sets p, which ends the whole check, on each repository of ids, and
// keeps it for the repositories that are found before the next check.
func (s *Service) stop(ids []string, p *Problem) {
	s.setProblem(ids, p)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = p
}

// checkRepo reads repository id and, only once its last page is read, swaps
// in its entries, sets checked_at to when its first request was sent and
// drops the pages it did not use (design.md D2, step 6).
func (s *Service) checkRepo(ctx context.Context, client *http.Client, id string) error {
	s.mu.Lock()
	pages := s.stateLocked(id).pages
	s.mu.Unlock()
	began := s.clock.Now().UTC()
	rd := &reader{client: client, clock: s.clock, pages: pages, used: map[string]bool{}}
	entries, err := s.readRepo(ctx, rd, id)
	if err != nil {
		return err
	}
	maps.DeleteFunc(pages, func(addr string, _ *page) bool { return !rd.used[addr] })
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.stateLocked(id)
	st.pages = pages
	st.entries = entries
	st.checkedAt = &began
	st.problem = nil
	return nil
}

// readRepo reads the open issues, the open pull requests and the check runs
// of each pull request's head commit, one request at a time, and builds the
// repository's entries from them (design.md D2, step 5).
func (s *Service) readRepo(ctx context.Context, rd *reader, id string) ([]entry, error) {
	owner, name, _ := strings.Cut(id, "/")
	base := s.baseURL + "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(name)
	pp := "per_page=" + strconv.Itoa(perPage)
	issues, err := readAll(ctx, rd, base+"/issues?state=open&"+pp, "", decodeList[ghIssue])
	if err != nil {
		return nil, err
	}
	pulls, err := readAll(ctx, rd, base+"/pulls?state=open&"+pp, textAccept, decodeList[ghPull])
	if err != nil {
		return nil, err
	}
	runs := make([][]CheckRun, len(pulls))
	for i, p := range pulls {
		addr := base + "/commits/" + url.PathEscape(p.Head.SHA) + "/check-runs?" + pp
		if runs[i], err = readAll(ctx, rd, addr, "", decodeCheckRuns); err != nil {
			return nil, err
		}
	}
	return buildEntries(id, issues, pulls, runs), nil
}

// buildEntries builds the entries of repository id, each number once and
// sorted by number. Issue-list entries that are pull requests are skipped;
// the pull request list has them with their head branch.
func buildEntries(id string, issues []ghIssue, pulls []ghPull, runs [][]CheckRun) []entry {
	var es []entry
	open := map[int]bool{}
	seen := map[int]bool{}
	for _, is := range issues {
		if is.PullRequest != nil || seen[is.Number] {
			continue
		}
		seen[is.Number] = true
		open[is.Number] = true
		es = append(es, entry{ticket: ticketOf(id, KindIssue, is)})
	}
	for i, p := range pulls {
		if seen[p.Number] {
			continue
		}
		seen[p.Number] = true
		t := ticketOf(id, KindPull, p.ghIssue)
		t.Pull = &Pull{Draft: p.Draft, HeadBranch: p.Head.Ref, Issues: linkedIssues(p, open), CheckRuns: runs[i]}
		e := entry{ticket: t}
		if p.Head.Repo != nil && p.Base.Repo != nil && strings.EqualFold(p.Head.Repo.FullName, p.Base.Repo.FullName) {
			e.headBranch = p.Head.Ref
		}
		es = append(es, e)
	}
	slices.SortFunc(es, func(a, b entry) int { return cmp.Compare(a.ticket.Number, b.ticket.Number) })
	return es
}

func ticketOf(id, kind string, is ghIssue) Ticket {
	labels := make([]string, 0, len(is.Labels))
	for _, l := range is.Labels {
		labels = append(labels, l.Name)
	}
	return Ticket{
		Repo: repoName(id), Kind: kind, Number: is.Number, Title: is.Title, State: is.State,
		Labels: labels, URL: is.HTMLURL, UpdatedAt: is.UpdatedAt.UTC(),
	}
}
