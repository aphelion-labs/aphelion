package kb

import (
	"net/http"
	"slices"
	"testing"
)

// The fixed lists are the owner's (decision 7, issue #3, 2026-12-25; draft
// ADR 0030); a change to them must change this test and the ADR.
func TestLabelLists(t *testing.T) {
	t.Parallel()
	if want := []string{"decision", "note", "thing"}; !slices.Equal(nodeLabels, want) {
		t.Errorf("node labels %q, want %q", nodeLabels, want)
	}
	if want := []string{"replaces", "contradicts", "about", "depends on", "related to"}; !slices.Equal(linkLabels, want) {
		t.Errorf("link labels %q, want %q", linkLabels, want)
	}
	for _, l := range nodeLabels {
		if idPrefix[l] == "" {
			t.Errorf("label %s has no id prefix", l)
		}
	}
}

func TestUnknownLabels(t *testing.T) {
	t.Parallel()
	refused(t, checkNodeLabel("incident"), http.StatusBadRequest,
		`"incident"`, "decision, a note, a thing", "tags", "ADR 0030")
	refused(t, checkLinkLabel("duplicates"), http.StatusBadRequest,
		`"duplicates"`, "replaces, contradicts, about, depends on, related to")
	// A tag that reads like a label is still a tag, so the label lists
	// are checked as they are.
	refused(t, checkNodeLabel("Decision"), http.StatusBadRequest)
}

func TestIDs(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		label string
		key   int64
		id    string
	}{{Decision, 3, "dec-3"}, {Note, 7, "note-7"}, {Thing, 2, "thing-2"}} {
		if got := formatID(c.label, c.key); got != c.id {
			t.Errorf("formatID(%s, %d) = %s, want %s", c.label, c.key, got, c.id)
		}
		label, key, err := parseID(c.id)
		if err != nil || label != c.label || key != c.key {
			t.Errorf("parseID(%s) = %s, %d, %v", c.id, label, key, err)
		}
	}
	for _, bad := range []string{"", "dec", "dec-", "dec-0", "dec-03", "dec-+3", "dec--3", "dec-3x", "decision-3", "DEC-3", "issue-7", "3"} {
		_, _, err := parseID(bad)
		refused(t, err, http.StatusBadRequest, "is not the id of a node")
	}
}

// Requirement "Tags are free and record who added them", scenario "Ways to
// write one tag", and white space inside a tag.
func TestNormalTag(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"Payments":         "payments",
		"#payments":        "payments",
		" payments ":       "payments",
		"# Payments":       "payments",
		"open question":    "open-question",
		"Open \t Question": "open-question",
		"decision":         "decision",
		"Café":             "café",
		"date-picker":      "date-picker",
	} {
		got, err := normalTag(in)
		if err != nil || got != want {
			t.Errorf("normalTag(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", " ", "#", " # ", "pay\uFFFDments", "pay\xffments"} {
		_, err := normalTag(bad)
		refused(t, err, http.StatusBadRequest)
	}
	tags, err := normalTags([]string{"Payments", "#payments", " payments ", "checkout"})
	if err != nil || !slices.Equal(tags, []string{"payments", "checkout"}) {
		t.Errorf("normalTags = %q, %v", tags, err)
	}
	if got := showTag("payments"); got != "#payments" {
		t.Errorf("showTag = %s", got)
	}
}

// Requirements "Every other name is taken as it is" and "A name that could
// stand for another one is refused".
func TestNames(t *testing.T) {
	t.Parallel()
	sc := scope{repo: 4}
	for _, name := range []string{"JIRA-123", "route: GET /users", "login flow", " Login Flow ", "#7", "./x"} {
		ref, err := nameRef(sc, name)
		if err != nil || ref.name != name || ref.file || ref.repo != 4 {
			t.Errorf("nameRef(%q) = %+v, %v", name, ref, err)
		}
	}
	for _, bad := range []string{"", " ", "\t\n", "JIRA-\uFFFD", "JIRA-\xff"} {
		_, err := nameRef(sc, bad)
		refused(t, err, http.StatusBadRequest, "Nothing was saved")
	}
}

func TestCallerIsChecked(t *testing.T) {
	t.Parallel()
	for _, ok := range []Caller{claude, {Agent: "importer", Source: "import"}, {Agent: "h", Session: "s", Source: "hook"}} {
		if err := ok.check(); err != nil {
			t.Errorf("%+v: %v", ok, err)
		}
	}
	for c, want := range map[Caller]string{
		{Session: "s", Source: "agent"}:                 "agent",
		{Agent: " ", Session: "s", Source: "agent"}:     "agent",
		{Agent: "a", Session: "s"}:                      "source",
		{Agent: "a", Session: "s", Source: "person"}:    "source",
		{Agent: "a", Source: "agent"}:                   "session",
		{Agent: "a", Source: "hook"}:                    "session",
		{Agent: "a", Session: "", Source: "Agent"}:      "source",
		{Agent: "a", Session: "s", Source: " agent "}:   "source",
		{Agent: "a", Session: "\t", Source: "agent"}:    "session",
		{Agent: "a\n", Session: "s", Source: "importx"}: "source",
	} {
		refused(t, c.check(), http.StatusBadRequest, want)
	}
}
