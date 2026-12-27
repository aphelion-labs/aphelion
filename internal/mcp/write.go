package mcp

import (
	"context"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aphelion-labs/aphelion/internal/kb"
)

// The inputs of the tools that store something: the fields of the hub's
// calls but the folder and the caller, which the server gives (design.md,
// D3, "The fields", and D6), each described as "The fields" says.
type (
	writeIn struct {
		Label     string   `json:"label,omitempty" jsonschema:"Without it, note."`
		Title     string   `json:"title" jsonschema:"One line that says the point by itself."`
		Body      string   `json:"body,omitempty" jsonschema:"The details and the reasons."`
		Tags      []string `json:"tags,omitempty" jsonschema:"Words of your own, each with #, such as #payments. Prefer tags that the project has already."`
		Files     []string `json:"files,omitempty" jsonschema:"The files it is about. A relative path starts at the folder of your session."`
		About     []string `json:"about,omitempty" jsonschema:"Other names it is about, such as a service, an interface or a person."`
		Links     []linkTo `json:"links,omitempty" jsonschema:"Links from the new one to decisions and notes that exist."`
		ValidFrom string   `json:"valid_from,omitempty" jsonschema:"When it starts to hold, such as 2027-03-01T00:00:00Z, if not now. With a later time it is a plan, and what it replaces holds until then."`
		Similar   int      `json:"similar,omitempty" jsonschema:"How many similar entries to list. Without it, up to 5."`
	}
	// linkTo is kb.LinkTo with the descriptions of its fields.
	linkTo struct {
		Label string `json:"label" jsonschema:"replaces closes that one; contradicts: both cannot be right; depends on: the new one rests on it; related to: anything else."`
		To    string `json:"to" jsonschema:"Its id, such as dec-1."`
	}
	linkIn struct {
		From  string `json:"from" jsonschema:"The id of the decision or note that the link starts at, such as note-4."`
		Label string `json:"label,omitempty" jsonschema:"Without it, related to."`
		To    string `json:"to,omitempty" jsonschema:"The id at the other end. Give exactly one of to, file and name."`
		File  string `json:"file,omitempty" jsonschema:"With about: the file. A relative path starts at the folder of your session."`
		Name  string `json:"name,omitempty" jsonschema:"With about: another name, such as Stripe."`
	}
	tagIn struct {
		Node string   `json:"node" jsonschema:"The id of the decision or note, such as note-4."`
		Tags []string `json:"tags" jsonschema:"The tags, each with #, such as #payments."`
	}
	supersedeIn struct {
		Old string `json:"old" jsonschema:"The id of the older one, which is closed, such as dec-1."`
		New string `json:"new" jsonschema:"The id of the newer one, which takes its place, such as dec-7."`
	}
	retractIn struct {
		Node string `json:"node" jsonschema:"The id of the decision or note, such as note-4."`
	}
)

// addWrite adds the tool t, which sends the request that build makes of its
// input and the caller to the hub's path for the server's folder. Without a
// known session it is refused before anything is sent (requirement "Without
// a known session writes are refused").
func addWrite[In any](s *server, srv *sdk.Server, t *sdk.Tool, path string, edit func(map[string]*jsonschema.Schema),
	build func(In, kb.Caller) any,
) {
	add(srv, t, theKnowledge, edit, func(ctx context.Context, client string, in In) ([]byte, error) {
		c, err := s.callerOf(ctx, client)
		if err != nil {
			return nil, err
		}
		b, err := s.hub.post(ctx, path, build(in, c))
		if err != nil {
			return nil, err
		}
		v, err := parse(b)
		if err != nil {
			return nil, err
		}
		return fit(v, "")
	})
}

// addWrites adds the tools write, link, tag, supersede and retract, each the
// hub's call of the same name for the server's folder and the calling
// session (requirement "A write records the calling session").
func (s *server) addWrites(srv *sdk.Server) {
	addWrite(s, srv, &sdk.Tool{
		Name: "write",
		Description: "Write a new decision or note into the project's knowledge base, so that other sessions and later ones find it. " +
			"Use it when something was decided, or when you found out something that another session will need and cannot see in the project's files; " +
			"not for progress or a summary of your work. Search first. " +
			"The label is decision (something that was decided) or note (everything else); what it is about goes into files and about, " +
			"and words of your own go into tags, each written with #, such as #payments. " +
			"If it takes the place of an older one, give a links entry with the label replaces, which closes the older one in the same step. " +
			"The answer lists similar entries; if one of them says the same, use supersede to keep only the new one. " +
			"A text cannot be changed once it is written. To connect or tag something that exists already, use link or tag.",
	}, "/kb/write", func(p map[string]*jsonschema.Schema) {
		p["label"].Enum = enum(kb.Decision, kb.Note)
		p["links"].Items.Properties["label"].Enum = enum(kb.Replaces, kb.Contradicts, kb.DependsOn, kb.RelatedTo)
		p["similar"].Minimum = atLeastOne
	}, func(in writeIn, c kb.Caller) any {
		var links []kb.LinkTo
		for _, l := range in.Links {
			links = append(links, kb.LinkTo(l))
		}
		return kb.WriteRequest{
			Folder: s.folder, Caller: c, Label: in.Label, Title: in.Title, Body: in.Body, Tags: in.Tags,
			Files: in.Files, About: in.About, Links: links, ValidFrom: in.ValidFrom, Similar: in.Similar,
		}
	})

	addWrite(s, srv, &sdk.Tool{
		Name: "link",
		Description: "Connect a decision or note that is already in the project's knowledge base to another one, or to a file or name that it is about. " +
			"Use it when you notice a connection that is missing. " +
			"The labels are fixed: contradicts (both cannot be right; every search then shows it), " +
			"depends on (from rests on to, and is named when to is closed), about (from is about a file or a name) " +
			"and related to (any other connection; the default). A link changes neither of the two. " +
			"If one takes the place of the other, use supersede; if one is wrong, use retract. " +
			"For a new decision or note, give its links in write; for a word to find it by, use tag.",
	}, "/kb/link", func(p map[string]*jsonschema.Schema) {
		// Without replaces, which is supersede (requirement "Replacing is
		// said with one tool").
		p["label"].Enum = enum(kb.Contradicts, kb.DependsOn, kb.About, kb.RelatedTo)
	}, func(in linkIn, c kb.Caller) any {
		return kb.LinkRequest{Folder: s.folder, Caller: c, From: in.From, Label: in.Label, To: in.To, File: in.File, Name: in.Name}
	})

	addWrite(s, srv, &sdk.Tool{
		Name: "tag",
		Description: "Add tags to a decision or note that is already in the project's knowledge base. " +
			"A tag is a word of your own, written with #, such as #payments, by which others find it. " +
			"Use it when a word that someone would search for is missing. " +
			"Where a tag of the project fits, use that one: the answer lists those that look like yours. Tags cannot be removed. " +
			"The labels, such as decision, are fixed and are not tags. " +
			"For a new decision or note, give its tags in write; to say which file or name it is about, use link.",
	}, "/kb/tag", nil, func(in tagIn, c kb.Caller) any {
		return kb.TagRequest{Folder: s.folder, Caller: c, Node: in.Node, Tags: in.Tags}
	})

	addWrite(s, srv, &sdk.Tool{
		Name: "supersede",
		Description: "Replace an older decision or note with a newer one, when both are already in the project's knowledge base: " +
			"the older one is closed, stays on the record and names the newer one. " +
			"Use it when the newer one takes the place of the older one or says the same, whoever wrote them. " +
			"If the newer one is not written yet, use write with a replaces link, which does both. " +
			"If the older one was wrong and nothing takes its place, use retract. " +
			"If the newer one starts on a later date, the older one holds until then. " +
			"A closed one cannot replace another, and a plan that has not started cannot be replaced: retract the plan, then replace the one that holds. " +
			"The answer names what depends on the older one: check whether that still holds.",
	}, "/kb/supersede", nil, func(in supersedeIn, c kb.Caller) any {
		return kb.SupersedeRequest{Folder: s.folder, Caller: c, Old: in.Old, New: in.New}
	})

	addWrite(s, srv, &sdk.Tool{
		Name: "retract",
		Description: "Take back a decision or note of the project's knowledge base that was wrong, or a plan that has not started: " +
			"it is closed and stays on the record with who took it back. Use it only when nothing takes its place, whoever wrote it. " +
			"If a newer one does, use supersede, or write with a replaces link, so that readers are led to it. " +
			"Retracting a plan before it starts leaves what it was to replace in force; " +
			"retracting something that has started does not bring back what it replaced. " +
			"One that waits for its planned replacement can only be retracted after that plan. " +
			"The answer names what depends on it: check whether that still holds.",
	}, "/kb/retract", nil, func(in retractIn, c kb.Caller) any {
		return kb.RetractRequest{Folder: s.folder, Caller: c, Node: in.Node}
	})
}
