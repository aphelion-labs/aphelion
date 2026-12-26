package mcp

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"unicode/utf8"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aphelion-labs/aphelion/internal/kb"
)

// searchIn is the input of search: the fields of the hub's search but the
// folder, each described as design.md, D3, "The fields", says.
type searchIn struct {
	Q          []string `json:"q" jsonschema:"What to look for, one entry for each wording. A few words that name it work best."`
	Label      []string `json:"label,omitempty" jsonschema:"Only these labels; without it, decisions and notes."`
	View       string   `json:"view,omitempty" jsonschema:"current (the default): what holds now. as_of: what held at the time in at. history: everything, also what was replaced or retracted."`
	At         string   `json:"at,omitempty" jsonschema:"The time for the view as_of, such as 2026-10-01T00:00:00Z."`
	Repository string   `json:"repository,omitempty" jsonschema:"Only what was written in this repository of the project, by the name that results show."`
	File       string   `json:"file,omitempty" jsonschema:"Only what is about this file. A relative path starts at the folder of your session."`
	Name       string   `json:"name,omitempty" jsonschema:"Only what is about this other name, such as Stripe. Not together with file."`
	Count      int      `json:"count,omitempty" jsonschema:"How many results. Without it, up to 10."`
	Start      int      `json:"start,omitempty" jsonschema:"Where to go on, as cut or next in the answer before said."`
}

// nodeIn names one node: by its id, or a thing by its file or its name.
type nodeIn struct {
	ID   string `json:"id,omitempty" jsonschema:"An id, such as dec-1, note-4 or thing-2. Give exactly one of id, file and name."`
	File string `json:"file,omitempty" jsonschema:"A thing by its file path, instead of an id."`
	Name string `json:"name,omitempty" jsonschema:"A thing by its other name, such as Stripe, instead of an id."`
}

// getIn is nodeIn with the place in a long body from which to read on.
type getIn struct {
	nodeIn
	BodyStart int `json:"body_start,omitempty" jsonschema:"Where to read on in a long text, as cut in the answer before said."`
}

// neighborsIn is nodeIn with the label of the links to keep, and the place
// in the list from which to go on, which the tool pages itself.
type neighborsIn struct {
	nodeIn
	Label string `json:"label,omitempty" jsonschema:"Only links with this label."`
	Start int    `json:"start,omitempty" jsonschema:"Where to go on, as cut or next in the answer before said."`
}

// tagged is the list of who added each tag of a node that get answers. No
// call answers it in parts, so cut names none; the node's tags hold them
// all.
var tagged = rest("tagged", "record of who added a tag to %[1]s was", "records of who added a tag to %[1]s were",
	"The tags of %[1]s are all in its tags.")

// set puts value into q as name, if it was given; the hub takes its default
// for every field that the agent left out (requirement "Knowledge answers
// are the hub's answers").
func set(q url.Values, name, value string) {
	if value != "" {
		q.Set(name, value)
	}
}

// query is the parameters of a call for the server's folder and node n.
func (s *server) query(n nodeIn) url.Values {
	q := url.Values{"folder": {s.folder}}
	set(q, "id", n.ID)
	set(q, "file", n.File)
	set(q, "name", n.Name)
	return q
}

// addReads adds the tools search, get and neighbors, each the hub's call of
// the same name for the server's folder.
func (s *server) addReads(srv *sdk.Server) {
	add(srv, &sdk.Tool{
		Name: "search", Annotations: readOnly,
		Description: "Search the project's knowledge base: the decisions and notes that agents wrote down for each other. " +
			"Use it before you decide something or change how something works, and when your user asks what was decided or why. " +
			"Put the same question in two or three wordings into one call. " +
			"The labels are fixed: decision (something that was decided), note (everything else) and thing (a file or another name that notes are about); " +
			"words with # are tags that agents made up, and a search finds them like other words. " +
			"You get what holds now, each with its text and with who wrote it and when; what no longer holds, or not yet, is listed under hidden. " +
			"An answer that starts with notice tells of a decision that changes on a date: take both into account and tell your user. " +
			"For one entry whose id you know, use get; for what is linked to it, use neighbors; for what others are doing right now, use sessions.",
	}, theKnowledge, func(p map[string]*jsonschema.Schema) {
		p["label"].Items.Enum = enum(kb.Decision, kb.Note, kb.Thing)
		p["view"].Enum = enum(kb.ViewCurrent, kb.ViewAsOf, kb.ViewHistory)
		p["count"].Minimum, p["start"].Minimum = atLeastOne, atLeastOne
	}, func(ctx context.Context, in searchIn) ([]byte, error) {
		q := url.Values{"folder": {s.folder}, "q": in.Q, "label": in.Label}
		set(q, "view", in.View)
		set(q, "at", in.At)
		set(q, "repository", in.Repository)
		set(q, "file", in.File)
		set(q, "name", in.Name)
		if in.Count > 0 {
			q.Set("count", strconv.Itoa(in.Count))
		}
		if in.Start > 0 {
			q.Set("start", strconv.Itoa(in.Start))
		}
		return s.search(ctx, q, in.Start)
	})

	add(srv, &sdk.Tool{
		Name: "get", Annotations: readOnly,
		Description: "Show one decision, note or thing of the project's knowledge base with all its details: its text, who wrote it and when, its tags, " +
			"and whether it was replaced or retracted. Use it when you have an id such as dec-1, or the file or name of a thing, and search did not show enough, " +
			"or to read on in a long text that was cut. A thing is a file or another name that notes are about. " +
			"To find something by words, use search; to see what is linked to it, use neighbors.",
	}, theKnowledge, func(p map[string]*jsonschema.Schema) {
		p["body_start"].Minimum = atLeastOne
	}, func(ctx context.Context, in getIn) ([]byte, error) {
		v, err := s.fetch(ctx, "/kb/node", s.query(in.nodeIn))
		if err != nil {
			return nil, err
		}
		gap, err := bodyFrom(v.get("node"), in.BodyStart)
		if err != nil {
			return nil, err
		}
		return fit(v, []list{tagged}, nil, gap)
	})

	add(srv, &sdk.Tool{
		Name: "neighbors", Annotations: readOnly,
		Description: "List what is linked to one decision, note or thing of the project's knowledge base: every link in both directions, " +
			"with its label and with the title and status of what is at the other end. Use it before you replace or retract something, " +
			"to see what depends on it, and with a file, to see every decision and note about that file. " +
			"A replaces link counts from its valid_from on, so until then the old one still holds; one with an expired_at is a plan that was dropped. " +
			"It shows titles only: for a text, use get with its id. To find something by words, use search.",
	}, theKnowledge, func(p map[string]*jsonschema.Schema) {
		p["label"].Enum = enum(kb.Replaces, kb.Contradicts, kb.About, kb.DependsOn, kb.RelatedTo)
		p["start"].Minimum = atLeastOne
	}, func(ctx context.Context, in neighborsIn) ([]byte, error) {
		q := s.query(in.nodeIn)
		set(q, "label", in.Label)
		v, err := s.fetch(ctx, "/kb/neighbors", q)
		if err != nil {
			return nil, err
		}
		v.get("links").from(in.Start)
		return fit(v, []list{paged("links", "link was", "links were", in.Start)}, nil, 0)
	})
}

// search asks the hub for the search q, whose results begin at the place
// start. When the answer is too large, it asks once more for as many
// results as fit, so that notice, next_start and next are the hub's own for
// what the answer holds; count limits the hidden nodes too (design.md, D4,
// "A search is asked again"; requirement "The statement about a coming
// replacement stays at the top").
func (s *server) search(ctx context.Context, q url.Values, start int) ([]byte, error) {
	v, err := s.fetch(ctx, "/kb/search", q)
	if err != nil {
		return nil, err
	}
	results, hidden := v.get("results"), v.get("hidden").get("results")
	asked, askedHidden := len(results.items), len(hidden.items)
	cut := func(n, h int) []string {
		var out []string
		if n < asked {
			out = append(out, paged("results", "result was", "results were", start).rest(nil, asked-n, n))
		}
		if h < askedHidden {
			s, them := leftOut(askedHidden-h, "hidden result was", "hidden results were")
			out = append(out, fmt.Sprintf("%s Search with the view %s to get %s as results.", s, kb.ViewHistory, them))
		}
		return out
	}
	n := asked
	for n > 1 && len(v.encode(cut(n, hidden.shown))) > maxAnswer {
		n--
		results.shown, hidden.shown = n, min(n, len(hidden.items))
	}
	for n < asked {
		q.Set("count", strconv.Itoa(n))
		if v, err = s.fetch(ctx, "/kb/search", q); err != nil {
			return nil, err
		}
		hidden = v.get("hidden").get("results")
		// What the answer holds can differ from the first answer's;
		// then it asks with one fewer.
		if n == 1 || len(v.encode(cut(n, len(hidden.items)))) <= maxAnswer {
			return fit(v, nil, cut(n, len(hidden.items)), 0)
		}
		n--
	}
	return fit(v, nil, nil, 0)
}

// bodyFrom leaves out of the body of node the bytes before start, a place
// counted from 1, and returns how many it left out (requirement "A long text
// comes in parts", scenario "Wrong place").
func bodyFrom(node *value, start int) (int, error) {
	if start == 0 {
		return 0, nil
	}
	body := node.get("body")
	if body == nil {
		// The hub leaves out a body that is empty.
		body = &value{kind: '"'}
	}
	switch from := start - 1; {
	case from >= len(body.text):
		return 0, told(fmt.Sprintf("body_start %d is past the end of the body of %s, which has %d bytes.", start, nodeID(node), len(body.text)))
	case !utf8.RuneStart(body.text[from]):
		return 0, told(fmt.Sprintf("body_start %d is inside a character of the body of %s. Use the body_start that cut named.", start, nodeID(node)))
	default:
		body.text = body.text[from:]
		body.keep = len(body.text)
		return from, nil
	}
}
