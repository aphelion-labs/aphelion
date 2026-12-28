//go:build unix

package changes

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The programs that the gits of d start, whatever their names: changes
// requirement "d starts no program but git" (second review of #141).

// readOnlyGit is Read of dir, and fails the test when d started anything but
// git for it.
func readOnlyGit(t *testing.T, dir string) (*Page, error) {
	t.Helper()
	var p *Page
	var err error
	if started := startedBy(t, func() { p, err = Read(t.Context(), dir) }); started != nil {
		t.Errorf("d started besides git: %q", started)
	}
	return p, err
}

// startedBy runs do and returns the names of the programs besides git that
// the gits of do started, each once: as git tells of each program it starts
// (GIT_TRACE2_EVENT, from git 2.22 on), and, where strace is there and may
// trace, as the kernel saw every execve of git and of all that it started.
func startedBy(t *testing.T, do func()) []string {
	t.Helper()
	dir, path := t.TempDir(), os.Getenv("PATH")
	events := filepath.Join(dir, "events")
	t.Setenv("GIT_TRACE2_EVENT", events)
	straced := straceGit(t, dir)
	do()
	t.Setenv("GIT_TRACE2_EVENT", "")
	t.Setenv("PATH", path)

	started := toldByGit(t, events)
	if straced {
		started = append(started, seenByKernel(t, dir)...)
	}
	slices.Sort(started)
	return slices.Compact(started)
}

// toldByGit are the programs besides git in events, git's own trace.
func toldByGit(t *testing.T, events string) []string {
	t.Helper()
	b, err := os.ReadFile(events)
	if err != nil {
		t.Fatalf("git wrote no trace: %v", err)
	}
	var started []string
	for line := range strings.Lines(string(b)) {
		var e struct {
			Event string   `json:"event"`
			Argv  []string `json:"argv"`
		}
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("git's trace %q: %v", line, err)
		}
		if e.Event != "child_start" || len(e.Argv) == 0 {
			continue
		}
		// A command for the shell is one string; git's own helpers for
		// remotes are started as git with their name.
		name := filepath.Base(strings.Fields(e.Argv[0] + " ")[0])
		if len(e.Argv) > 1 && name == "git" && strings.HasPrefix(e.Argv[1], "remote-") {
			name = "git-" + e.Argv[1]
		}
		if name != "git" {
			started = append(started, name)
		}
	}
	return started
}

// straceGit puts a git first on PATH that runs the real one under strace,
// which writes into files in dir, and says whether it could.
func straceGit(t *testing.T, dir string) bool {
	t.Helper()
	strace, err := exec.LookPath("strace")
	if err != nil {
		return false
	}
	if out, err := exec.Command(strace, "-f", "-qq", "-o", os.DevNull, "true").CombinedOutput(); err != nil {
		t.Logf("strace may not trace here: %v: %s", err, out)
		return false
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "bin")
	write(t, filepath.Join(bin, "git"), "#!/bin/sh\nexec '"+strace+"' -f -qq -e trace=execve -e signal=none -o '"+
		dir+"'/strace.$$ '"+git+"' \"$@\"\n")
	if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	return true
}

// strace writes "1234 execve("/usr/bin/git", ["git", ...], ...) = 0", in two
// lines when another process came between.
var (
	execveRE  = regexp.MustCompile(`^(\d+) +execve\("((?:[^"\\]|\\.)*)".*?(= 0|<unfinished \.\.\.>)$`)
	resumedRE = regexp.MustCompile(`^(\d+) +<\.\.\. execve resumed>.*= 0$`)
)

// seenByKernel are the programs besides git in the files that straceGit's git
// wrote into dir.
func seenByKernel(t *testing.T, dir string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "strace.*"))
	if err != nil || files == nil {
		t.Fatalf("strace wrote nothing (%v)", err)
	}
	var started []string
	add := func(path string) {
		if name := filepath.Base(path); name != "git" {
			started = append(started, name)
		}
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		waits := map[string]string{} // by process, the program whose start has not returned
		for line := range strings.SplitSeq(string(b), "\n") {
			if m := execveRE.FindStringSubmatch(line); m != nil {
				if m[3] == "= 0" {
					add(m[2])
				} else {
					waits[m[1]] = m[2]
				}
			} else if m := resumedRE.FindStringSubmatch(line); m != nil {
				add(waits[m[1]])
			}
		}
	}
	return started
}
