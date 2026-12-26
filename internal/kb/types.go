package kb

// The requests and answers of the calls (design.md of change 3, D7). The
// answers name labels without # and tags with # (draft ADR 0030), times as
// UTC RFC 3339 text with "" for an open end, and never hold what the search
// index keeps for itself (D5).

// WriteRequest is a write: a decision or a note, its tags, the files and the
// other names it is about, and its links to nodes by id.
type WriteRequest struct {
	Folder string `json:"folder"`
	Caller
	Label     string   `json:"label"` // "" is a note
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	Tags      []string `json:"tags"`
	Files     []string `json:"files"` // file paths, tidied (draft ADR 0034)
	About     []string `json:"about"` // any other names, taken as they are
	Links     []LinkTo `json:"links"`
	ValidFrom string   `json:"valid_from"` // RFC 3339; "" is the time of the write
	Similar   int      `json:"similar"`    // how many similar nodes; 0 is the default
}

// LinkTo is a link of a write to a node, by its id. Label "" is related to.
type LinkTo struct {
	Label string `json:"label"`
	To    string `json:"to"`
}

// LinkRequest adds a link from the node From to the node To, or, for an
// about link, to the thing of a file path or a name.
type LinkRequest struct {
	Folder string `json:"folder"`
	Caller
	From  string `json:"from"`
	Label string `json:"label"` // "" is related to
	To    string `json:"to"`
	File  string `json:"file"`
	Name  string `json:"name"`
}

// TagRequest adds tags to a decision or a note.
type TagRequest struct {
	Folder string `json:"folder"`
	Caller
	Node string   `json:"node"`
	Tags []string `json:"tags"`
}

// SupersedeRequest closes the node Old, which the node New replaces.
type SupersedeRequest struct {
	Folder string `json:"folder"`
	Caller
	Old string `json:"old"`
	New string `json:"new"`
}

// RetractRequest closes a node that was wrong.
type RetractRequest struct {
	Folder string `json:"folder"`
	Caller
	Node string `json:"node"`
}

// NodeRequest names one node: by its id, or a thing by its file path or its
// name.
type NodeRequest struct {
	Folder string `json:"folder"`
	ID     string `json:"id"`
	File   string `json:"file"`
	Name   string `json:"name"`
}

// NeighborsRequest names a node as NodeRequest does, and Label, if not "",
// keeps only the links with that label.
type NeighborsRequest struct {
	NodeRequest
	Label string `json:"label"`
}

// Provenance is who stored a row, from where (requirement "Everything stored
// carries provenance"). Repository is the name that the repository has now.
type Provenance struct {
	Agent      string `json:"agent"`
	Session    string `json:"session"`
	Machine    string `json:"machine"`
	Repository string `json:"repository"`
	Branch     string `json:"branch"`
	Commit     string `json:"commit"`
	Source     string `json:"source"`
}

// Node is a node with every field. A thing has a Name and File instead of a
// Title, and no Body.
type Node struct {
	ID         string     `json:"id"`
	Label      string     `json:"label"`
	Title      string     `json:"title,omitempty"`
	Name       string     `json:"name,omitempty"`
	File       bool       `json:"file,omitempty"`
	Body       string     `json:"body,omitempty"`
	Tags       []string   `json:"tags"`
	Repository string     `json:"repository"`
	Status     string     `json:"status"`
	ValidFrom  string     `json:"valid_from"`
	ValidTo    string     `json:"valid_to"`
	RecordedAt string     `json:"recorded_at"`
	ExpiredAt  string     `json:"expired_at"`
	Provenance Provenance `json:"provenance"`

	key int64 // the row in nodes
}

// Summary is a node as another node's answer shows it.
type Summary struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Title      string `json:"title,omitempty"`
	Name       string `json:"name,omitempty"`
	File       bool   `json:"file,omitempty"`
	Repository string `json:"repository"`
	Status     string `json:"status"`
}

func (n Node) summary() Summary {
	return Summary{ID: n.ID, Label: n.Label, Title: n.Title, Name: n.Name, File: n.File, Repository: n.Repository, Status: n.Status}
}

// Link is a link with both time axes and its provenance.
type Link struct {
	From       string     `json:"from"`
	Label      string     `json:"label"`
	To         string     `json:"to"`
	ValidFrom  string     `json:"valid_from"`
	ValidTo    string     `json:"valid_to"`
	RecordedAt string     `json:"recorded_at"`
	ExpiredAt  string     `json:"expired_at"`
	Provenance Provenance `json:"provenance"`
}

// Edge is a link with the node at its other end. Created says that the call
// created that node, a thing.
type Edge struct {
	Link
	Other   Summary `json:"other"`
	Created bool    `json:"created,omitempty"`
}

// TagRecord is one tag of a node, shown with #, with who added it when.
type TagRecord struct {
	Tag        string     `json:"tag"`
	RecordedAt string     `json:"recorded_at"`
	Provenance Provenance `json:"provenance"`
}

// Retraction is the record of who retracted a node when.
type Retraction struct {
	RecordedAt string     `json:"recorded_at"`
	Provenance Provenance `json:"provenance"`
}

// SupersededBy names the node that replaced a node, at the old node's
// expired_at. When that node is no longer in the project, Node is nil and
// Note says so, without its id or title (requirement "A link that leads out
// of the project is not shown").
type SupersededBy struct {
	Node *Summary `json:"node,omitempty"`
	Note string   `json:"note,omitempty"`
	At   string   `json:"at"`
}

// Closed is a node that a call closed, how, and the active nodes of the
// project that depend on it (requirement "Closing a node names what depended
// on it"). Link is the replaces link of a supersede, Retraction the record of
// a retract.
type Closed struct {
	Node       Node        `json:"node"`
	Link       *Link       `json:"link,omitempty"`
	Retraction *Retraction `json:"retraction,omitempty"`
	Dependents []Summary   `json:"dependents"`
}

// WriteResult is the answer to a write: the node, its links each with
// whether the thing is new, the nodes its replaces links closed, and what
// looks like it.
type WriteResult struct {
	Node    Node     `json:"node"`
	Links   []Edge   `json:"links"`
	Closed  []Closed `json:"closed"`
	Similar Similar  `json:"similar"`
}

// LinkResult is the answer to link: the link, the node it closed if it is a
// replaces link, and the names like that of a new thing.
type LinkResult struct {
	Link    Edge    `json:"link"`
	Closed  *Closed `json:"closed,omitempty"`
	Similar Similar `json:"similar"`
}

// TagResult is the answer to tag: every tag of the node with who added it,
// and the tags like the new ones.
type TagResult struct {
	Node    string      `json:"node"`
	Tags    []TagRecord `json:"tags"`
	Similar Similar     `json:"similar"`
}

// GetResult is the answer to get: the node, who added each tag, and how it
// was closed if it was (requirement "Get returns one node with its
// history").
type GetResult struct {
	Node         Node          `json:"node"`
	Tagged       []TagRecord   `json:"tagged"`
	SupersededBy *SupersededBy `json:"superseded_by,omitempty"`
	Retraction   *Retraction   `json:"retraction,omitempty"`
}

// NeighborsResult is the answer to neighbors: the node and every link at it
// whose other node is in the project (requirement "Neighbors lists the links
// of a node").
type NeighborsResult struct {
	Node  Summary `json:"node"`
	Links []Edge  `json:"links"`
}
