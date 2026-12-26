package tickets

import (
	"cmp"
	"slices"
	"time"
)

// Reasons a repository carries a problem (design.md D3).
const (
	// ReasonUnreachable: GitHub gave no answer.
	ReasonUnreachable = "unreachable"
	// ReasonRateLimited: GitHub refused for a rate limit; RetryAt says until when.
	ReasonRateLimited = "rate_limited"
	// ReasonError: GitHub answered with another status, named in Text.
	ReasonError = "error"
	// ReasonNoCredential: gh has no token for github.com, so nothing was sent.
	ReasonNoCredential = "no_credential"
)

// Kinds of ticket (requirement "An answer holds the repositories and their
// tickets").
const (
	// KindIssue is an issue.
	KindIssue = "issue"
	// KindPull is a pull request.
	KindPull = "pull"
)

// Session is a session as the hub serves it, with the fields that the join
// reads and that a ticket carries (requirement "Sessions work the pull
// request of their branch"; ADR 0009). The hub passes its whole session list
// in this form.
type Session struct {
	SessionID string `json:"session_id"`
	Agent     string `json:"agent"`
	Machine   string `json:"machine"`
	CWD       string `json:"cwd"`
	Branch    string `json:"branch"`
}

// Answer is the answer to a fetch and each line of a follow (design.md D5).
// Lists are never nil, and both are sorted, by Repo and then Number, so the
// same state always marshals to the same bytes. An Answer shares memory with
// the Service and with other answers; read it, do not change it.
type Answer struct {
	Repos   []Repo   `json:"repos"`
	Tickets []Ticket `json:"tickets"`
}

// Repo is one repository of the sessions. CheckedAt is when its last complete
// check began, nil before the first; Problem says why the last check failed
// or was not possible, nil when it succeeded (requirement "Every answer says
// when it was checked").
type Repo struct {
	Repo      string     `json:"repo"`
	CheckedAt *time.Time `json:"checked_at"`
	Problem   *Problem   `json:"problem"`
}

// Problem says why a repository could not be checked. RetryAt is set for
// ReasonRateLimited only.
type Problem struct {
	Reason  string     `json:"reason"`
	Text    string     `json:"text"`
	RetryAt *time.Time `json:"retry_at"`
}

// Ticket is an open issue or pull request. Pull is nil for an issue, so the
// fields of a pull request are left out of an issue's JSON.
type Ticket struct {
	Repo      string    `json:"repo"`
	Kind      string    `json:"kind"`
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	State     string    `json:"state"`
	Labels    []string  `json:"labels"`
	URL       string    `json:"url"`
	UpdatedAt time.Time `json:"updated_at"`
	*Pull
	Sessions []Session `json:"sessions"`
}

// Pull holds the fields that only a pull request has. Issues are the numbers
// of the open issues it links (requirement "Pull requests link the issues
// they name").
type Pull struct {
	Draft      bool       `json:"draft"`
	HeadBranch string     `json:"head_branch"`
	Issues     []int      `json:"issues"`
	CheckRuns  []CheckRun `json:"check_runs"`
}

// CheckRun is a check run of a pull request's head commit, as GitHub reports
// it; Conclusion is nil while it runs (requirement "Pull requests carry their
// check runs").
type CheckRun struct {
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	Conclusion *string `json:"conclusion"`
}

// entry is a ticket as a check built it, without sessions. headBranch is the
// branch a session must be on to work a pull request: its head branch when
// that is in the same repository, else "" (requirement "Sessions work the
// pull request of their branch").
type entry struct {
	ticket     Ticket
	headBranch string
}

// join builds the answer from the held repositories, in the order of ids,
// and the sessions of each, by repository (design.md D4).
func join(ids []string, repos map[string]*repoState, sessions map[string][]Session) Answer {
	a := Answer{Repos: []Repo{}, Tickets: []Ticket{}}
	for _, id := range ids {
		st := repos[id]
		a.Repos = append(a.Repos, Repo{Repo: repoName(id), CheckedAt: st.checkedAt, Problem: st.problem})
		a.Tickets = append(a.Tickets, joinRepo(st.entries, sessions[id])...)
	}
	return a
}

// joinRepo adds to each entry of one repository the sessions that work it: a
// pull request those on its head branch; an issue those whose branch names
// it and those that work a pull request linked to it, each once.
func joinRepo(entries []entry, sessions []Session) []Ticket {
	working := map[int][]int{} // issue number → indexes of sessions that work it
	for i, s := range sessions {
		if n, ok := branchIssue(s.Branch); ok {
			working[n] = append(working[n], i)
		}
	}
	for _, e := range entries {
		if e.ticket.Pull == nil || e.headBranch == "" {
			continue
		}
		for i, s := range sessions {
			if s.Branch == e.headBranch {
				for _, n := range e.ticket.Issues {
					working[n] = append(working[n], i)
				}
			}
		}
	}
	ts := make([]Ticket, 0, len(entries))
	for _, e := range entries {
		t := e.ticket
		t.Sessions = []Session{}
		if t.Pull != nil {
			for _, s := range sessions {
				if e.headBranch != "" && s.Branch == e.headBranch {
					t.Sessions = append(t.Sessions, s)
				}
			}
		} else {
			idx := slices.Clone(working[t.Number])
			slices.Sort(idx)
			for _, i := range slices.Compact(idx) {
				t.Sessions = append(t.Sessions, sessions[i])
			}
		}
		slices.SortFunc(t.Sessions, func(a, b Session) int {
			return cmp.Or(cmp.Compare(a.Machine, b.Machine), cmp.Compare(a.SessionID, b.SessionID))
		})
		ts = append(ts, t)
	}
	return ts
}

// repoName names a repository with its host, so that the data does not claim
// that GitHub is the only one (ADR 0033).
func repoName(id string) string { return githubHost + "/" + id }
