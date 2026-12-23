package claudecode

import (
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/aphelion-labs/aphelion/internal/session"
)

// targetExcerptRunes caps activity.target, ellipsis included, for every tool
// input that is not a file path (owner decision 6, requirement "Activity
// reports the latest action").
const targetExcerptRunes = 60

// excerptEllipsis ends a target that was cut, within the cap (owner decision
// 6, requirement "Activity reports the latest action").
const excerptEllipsis = "…"

// targetKeys lists tool input fields from most to least informative (PoC 01).
var targetKeys = []string{
	"file_path", "notebook_path", "command", "pattern", "path", "url",
	"query", "description", "prompt", "skill", "subject", "task_id", "name",
}

// pathKeys are the targetKeys that hold a file path, which is never cut.
var pathKeys = []string{"file_path", "notebook_path", "path"}

// activityOf is the session's latest action (requirement "Activity reports
// the latest action"): the newest tool call with no result, running; else the
// newest tool call, finished. It is zero when the transcript has no tool call.
func activityOf(t *transcript) session.Activity {
	if t == nil {
		return session.Activity{}
	}
	c, running := t.last, false
	if open := t.openToolCalls(); len(open) > 0 {
		c, running = open[len(open)-1], true
	}
	if c.Name == "" {
		return session.Activity{}
	}
	return session.Activity{Action: c.Name, Target: c.Target, At: c.At, Running: running}
}

// toolTarget picks the most informative input field of a tool call: a path,
// relative to cwd when inside it, or else an excerpt of a command, a pattern
// or another string field. A tool with none of targetKeys gets its first
// non-empty string field in key order.
func toolTarget(input map[string]any, cwd string) string {
	str := func(k string) string {
		s, _ := input[k].(string)
		return strings.TrimSpace(s)
	}
	for _, k := range targetKeys {
		v := str(k)
		if v == "" {
			continue
		}
		if slices.Contains(pathKeys, k) {
			return relPath(v, cwd)
		}
		return excerpt(v, targetExcerptRunes)
	}
	keys := make([]string, 0, len(input))
	for k := range input {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if v := str(k); v != "" {
			return excerpt(v, targetExcerptRunes)
		}
	}
	return ""
}

// relPath writes p relative to cwd when p is inside cwd, else unchanged.
func relPath(p, cwd string) string {
	if cwd == "" {
		return p
	}
	if r, err := filepath.Rel(cwd, p); err == nil && filepath.IsLocal(r) {
		return r
	}
	return p
}

// excerpt joins whitespace runs into single spaces and cuts s to at most n
// runes, the last of them an ellipsis when cut.
func excerpt(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-utf8.RuneCountInString(excerptEllipsis)]) + excerptEllipsis
}
