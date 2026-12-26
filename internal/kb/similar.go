package kb

import (
	"context"
	"database/sql"
)

// defaultSimilar is how many similar nodes a write lists when the call asks
// for no number (owner decision 8, issue #3, 2026-12-25; draft ADR 0030;
// requirement "A write reports similar nodes and never merges").
const defaultSimilar = 5

// Similar is what looks like the node, the new things and the new tags of a
// call, from the call's own project; nothing is merged (requirements "A write
// reports similar nodes and never merges", "New things come with similar
// names" and "New tags come with similar tags").
type Similar struct {
	Nodes []SimilarNode `json:"nodes"`
	Names []Summary     `json:"names"`
	Tags  []TagCount    `json:"tags"`
}

// SimilarNode is an active decision or note that shares words with what was
// written, with those words and the labels of the links between the two.
type SimilarNode struct {
	Summary
	Shared []string `json:"shared"`
	Links  []string `json:"links"`
}

// TagCount is a tag of the project, shown with #, and how many nodes have it.
type TagCount struct {
	Tag   string `json:"tag"`
	Nodes int    `json:"nodes"`
}

// similarTo is what a call asks similar for: the node it wrote (0 for none),
// the things and the tags it created, and how many similar nodes at most.
type similarTo struct {
	node   int64
	things []int64
	tags   []string
	count  int
}

// similar finds what looks like want in the project of sc. The search of
// design.md of change 3, D5 fills it in task 4.6; until then every list is
// empty.
func similar(_ context.Context, _ *sql.Tx, _ scope, _ similarTo) (Similar, error) {
	return Similar{Nodes: []SimilarNode{}, Names: []Summary{}, Tags: []TagCount{}}, nil
}
