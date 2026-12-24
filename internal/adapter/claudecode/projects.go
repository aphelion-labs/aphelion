package claudecode

import (
	"io/fs"
	"path"
	"strings"
)

// Transcript locations inside the Claude Code directory (requirements
// "Transcripts are read whole once, then by appended bytes" and "Subagent
// count comes from subagent transcripts").
const (
	// projectsDir holds one folder per project slug, each holding
	// <sessionId>.jsonl transcripts.
	projectsDir = "projects"
	// transcriptExt ends every transcript file name.
	transcriptExt = ".jsonl"
	// subagentsDir sits in <slug>/<sessionId>/ beside the transcript.
	subagentsDir = "subagents"
	// subagentGlob matches subagent transcripts, not their .meta.json files.
	subagentGlob = "agent-*" + transcriptExt
)

// slug is Claude Code's project folder name for a cwd: every character that
// is not an ASCII letter or digit becomes '-'.
func slug(cwd string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, cwd)
}

// findTranscript returns the path of session id's transcript inside the
// Claude Code directory: projects/<slug(cwd)>/<id>.jsonl, or else the first
// projects/*/<id>.jsonl, because the slug rule is internal and the cwd may be
// missing or have changed (requirement "Transcripts are read whole once, then
// by appended bytes", scenario "Slug mismatch"). It reports false when no
// transcript has been written yet.
func findTranscript(claude fs.FS, id, cwd string) (string, bool) {
	name := id + transcriptExt
	if cwd != "" {
		p := path.Join(projectsDir, slug(cwd), name)
		if _, err := fs.Stat(claude, p); err == nil {
			return p, true
		}
	}
	matches, err := fs.Glob(claude, path.Join(projectsDir, "*", name))
	if err != nil || len(matches) == 0 {
		return "", false
	}
	return matches[0], true
}

// subagentDir is the folder holding the subagent transcripts of the session
// whose transcript is at transcriptPath.
func subagentDir(transcriptPath string) string {
	return path.Join(strings.TrimSuffix(transcriptPath, transcriptExt), subagentsDir)
}

// countSubagents counts the subagent transcripts a session has written,
// finished ones included (owner decision 9, requirement "Subagent count comes
// from subagent transcripts").
func countSubagents(claude fs.FS, transcriptPath string) int {
	matches, err := fs.Glob(claude, path.Join(subagentDir(transcriptPath), subagentGlob))
	if err != nil {
		return 0
	}
	return len(matches)
}
