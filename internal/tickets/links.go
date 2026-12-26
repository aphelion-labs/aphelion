package tickets

import (
	"regexp"
	"slices"
	"strconv"
)

// closingKeyword matches GitHub's nine closing keywords as a whole word in
// any case, an optional colon, white space and #N, where N ends at a word
// boundary (requirement "The text of a pull request names issues by closing
// keywords"; design.md D4).
var closingKeyword = regexp.MustCompile(`(?i)\b(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?):?\s+#([0-9]+)\b`)

// branchIssue returns the issue that branch names by its leading number: the
// decimal digits of N, followed by "-" or the end of the name (requirement "A
// branch names an issue by its leading number"). A leading zero is not how N
// is written, and a number too large for an int names nothing.
func branchIssue(branch string) (int, bool) {
	end := 0
	for end < len(branch) && branch[end] >= '0' && branch[end] <= '9' {
		end++
	}
	if end == 0 || branch[0] == '0' || end < len(branch) && branch[end] != '-' {
		return 0, false
	}
	n, err := strconv.Atoi(branch[:end])
	if err != nil {
		return 0, false
	}
	return n, true
}

// textIssues returns the issues that the text-only form of a pull request's
// body names by closing keywords, each once (requirement "The text of a pull
// request names issues by closing keywords").
func textIssues(text string) []int {
	var ns []int
	for _, m := range closingKeyword.FindAllStringSubmatch(text, -1) {
		if n, err := strconv.Atoi(m[1]); err == nil && !slices.Contains(ns, n) {
			ns = append(ns, n)
		}
	}
	return ns
}

// linkedIssues returns, sorted and each once, the open issues of the
// pull request's repository that its head branch or, when it targets the
// default branch, its text names (requirements "Closing keywords count where
// GitHub counts them" and "Pull requests link the issues they name"). open
// holds the numbers of the repository's open issues; nothing else can be
// linked.
func linkedIssues(p ghPull, open map[int]bool) []int {
	var named []int
	if n, ok := branchIssue(p.Head.Ref); ok {
		named = append(named, n)
	}
	if p.Base.Repo != nil && p.Base.Ref == p.Base.Repo.DefaultBranch {
		named = append(named, textIssues(p.BodyText)...)
	}
	linked := []int{}
	for _, n := range named {
		if open[n] && !slices.Contains(linked, n) {
			linked = append(linked, n)
		}
	}
	slices.Sort(linked)
	return linked
}
