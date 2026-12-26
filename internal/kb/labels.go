package kb

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// The labels of nodes and links: aphelion's fixed list, the one place in the
// code that holds it (draft ADR 0030; design.md of change 3, D4; requirement
// "A label comes from a fixed list and a tag with # was made up by an
// agent"). A label is on the list only if aphelion does something with it; a
// word of an agent's own goes into the tags. A label is added by building
// what aphelion does with it, adding it here and amending ADR 0030; the
// database checks no label, so it needs no migration.
const (
	Decision = "decision" // something that was decided
	Note     = "note"     // everything else, and the default
	Thing    = "thing"    // what decisions and notes are about; only a name

	Replaces    = "replaces"    // closes the older node
	Contradicts = "contradicts" // shown with both nodes in every search
	About       = "about"       // ties a node to a thing
	DependsOn   = "depends on"  // named when the node it rests on is closed
	RelatedTo   = "related to"  // everything else, and the default
)

var (
	nodeLabels = []string{Decision, Note, Thing}
	linkLabels = []string{Replaces, Contradicts, About, DependsOn, RelatedTo}
	// idPrefix is the part of an id before the number, such as dec in dec-3
	// (design.md of change 3, D7).
	idPrefix = map[string]string{Decision: "dec", Note: "note", Thing: "thing"}
)

// The statuses of a node (ADR 0006): it is active until it is superseded or
// retracted.
const (
	Active     = "active"
	Superseded = "superseded"
	Retracted  = "retracted"
)

// The sources of what is stored (ADR 0006; requirement "Everything stored
// carries provenance"). A call from the source import may come without a
// session (requirement "The hub fills in what it knows itself").
var sources = []string{"agent", "hook", "import"}

const sourceImport = "import"

// checkNodeLabel refuses a label that is not on the list, with the list and
// where a word of one's own goes.
func checkNodeLabel(label string) error {
	if slices.Contains(nodeLabels, label) {
		return nil
	}
	return invalid("%q is not a label of a node. A node is a %s (ADR 0030); "+
		"put a word of your own into the tags, which are shown with #. Nothing was saved.",
		label, strings.Join(nodeLabels, ", a "))
}

// checkLinkLabel refuses a label that is not on the list, with the list.
func checkLinkLabel(label string) error {
	if slices.Contains(linkLabels, label) {
		return nil
	}
	return invalid("%q is not a label of a link. A link %s (ADR 0030). Nothing was saved.",
		label, strings.Join(linkLabels, ", "))
}

// formatID returns the id of the node key with label, such as dec-3. The
// number is the node's row, so an id is unique in the database.
func formatID(label string, key int64) string {
	return idPrefix[label] + "-" + strconv.FormatInt(key, 10)
}

// parseID returns the label and the row of an id such as dec-3. It refuses
// what is not an id at all; an id of a node that does not exist is the
// caller's to find.
func parseID(id string) (label string, key int64, err error) {
	prefix, num, ok := strings.Cut(id, "-")
	n, nerr := strconv.ParseInt(num, 10, 64)
	for l, p := range idPrefix {
		if ok && p == prefix && nerr == nil && n >= 1 && strconv.FormatInt(n, 10) == num {
			return l, n, nil
		}
	}
	return "", 0, invalid("%q is not the id of a node, such as dec-3, note-7 or thing-2. Nothing was saved.", id)
}

// normalTag returns tag as it is stored: in small letters, without a leading
// #, and with a hyphen for white space inside it, so that #Payments and
// payments are one tag and a shown tag ends at a space (requirement "Tags are
// free and record who added them").
func normalTag(tag string) (string, error) {
	if err := checkText("tag", tag); err != nil {
		return "", err
	}
	t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(tag), "#"))
	t = strings.Join(strings.Fields(strings.ToLower(t)), "-")
	if t == "" {
		return "", invalid("a tag is empty. Nothing was saved.")
	}
	return t, nil
}

// normalTags normalises tags and drops repeated ones, in their order.
func normalTags(tags []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, tag := range tags {
		t, err := normalTag(tag)
		if err != nil {
			return nil, err
		}
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	return out, nil
}

// showTag is how every tag is shown: with a leading #, while a label is shown
// without (draft ADR 0030).
func showTag(tag string) string { return "#" + tag }

// checkText refuses a folder, file path, name, tag or repository that is not
// valid UTF-8 or holds U+FFFD: JSON puts U+FFFD in place of each bad byte, so
// it could stand for another one (requirement "A name that could stand for
// another one is refused"; draft ADR 0029). what names the field.
func checkText(what, text string) error {
	if strings.ContainsRune(text, unicode.ReplacementChar) { // also finds bad bytes
		return invalid("the %s %q is not valid UTF-8 or holds U+FFFD, so it could stand for another one. Nothing was saved.",
			what, text)
	}
	return nil
}

// checkName refuses a name of a thing that is empty or could stand for
// another one; every other name is taken as it is (requirement "Every other
// name is taken as it is").
func checkName(what, name string) error {
	if strings.TrimSpace(name) == "" {
		return invalid("a %s is empty. Nothing was saved.", what)
	}
	return checkText(what, name)
}
