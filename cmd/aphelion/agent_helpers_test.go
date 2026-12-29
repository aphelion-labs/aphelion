package main

// Helpers for the tests of agents that the window starts (issue #10). No
// test starts a real agent: PATH holds only a folder of the test's own with
// a stand-in named claude and links to the programs the window needs, never
// the developer's PATH (tasks.md of change 10).

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// agentPane is the agent's pane beside the list, below the code.
const agentPane = "aphelion:0.2"

// programsLinked are the programs that the window's tests run besides the
// stand-in: tmux and Neovim, sh and env for tuiInShell, cat for the panes
// before their program starts, and touch, so that a name that a shell ran
// could create a file.
var programsLinked = []string{"tmux", "nvim", "sh", "env", "cat", "touch"}

// fakeAgent is the stand-in for the agent of the tests: it records its
// arguments, each ended by a NUL byte, and then its working folder, in
// files named after its process id in its folder of records, runs the
// script start.sh of that folder in its own shell when there is one, for
// example to set a trap, prints a question, and reads lines: it records
// each, runs the script of the
// folder of records named like the line when there is one, as an agent runs
// a hook, and ends on the line "end".
type fakeAgent struct {
	records string
}

// withStandIn makes the PATH of e's programs a folder that holds only the
// stand-in and links to programsLinked, and returns the stand-in.
func withStandIn(t *testing.T, e *windowEnv) fakeAgent {
	t.Helper()
	path := filepath.Join(e.base, "path")
	s := fakeAgent{records: filepath.Join(e.base, "records")}
	for _, d := range []string{path, s.records} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range programsLinked {
		found, err := exec.LookPath(p)
		if err != nil {
			t.Fatalf("this test needs %s on PATH: %v", p, err)
		}
		if err := os.Symlink(found, filepath.Join(path, p)); err != nil {
			t.Fatal(err)
		}
	}
	rec := `"` + s.records + `/$$`
	script := "#!/bin/sh\n" +
		"printf '%s\\0' \"$@\" > " + rec + `.args"` + "\n" +
		"pwd -P > " + rec + `.cwd"` + "\n" +
		`if [ -f "` + s.records + `/start.sh" ]; then . "` + s.records + `/start.sh"; fi` + "\n" +
		"echo 'Allow edit of main.go? [y/n]'\n" +
		"while IFS= read -r line; do\n" +
		"  printf '%s\\n' \"$line\" >> " + rec + `.read"` + "\n" +
		`  if [ -f "` + s.records + `/$line.sh" ]; then sh "` + s.records + `/$line.sh"; fi` + "\n" +
		`  if [ "$line" = end ]; then exit 0; fi` + "\n" +
		"done\n"
	e.write(t, filepath.Join("path", "claude"), script, 0o700)
	e.path = path
	return s
}

// started returns the process ids of the stand-ins that have started, each
// once it has recorded its working folder.
func (s fakeAgent) started(t *testing.T) []string {
	t.Helper()
	cwds, err := filepath.Glob(filepath.Join(s.records, "*.cwd"))
	if err != nil {
		t.Fatal(err)
	}
	var pids []string
	for _, c := range cwds {
		if b, err := os.ReadFile(c); err == nil && strings.HasSuffix(string(b), "\n") {
			pids = append(pids, strings.TrimSuffix(filepath.Base(c), ".cwd"))
		}
	}
	return pids
}

// ran is what the stand-in of process pid recorded: its arguments and its
// working folder.
func (s fakeAgent) ran(t *testing.T, pid string) (args []string, cwd string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(s.records, pid+".args"))
	if err != nil {
		t.Fatal(err)
	}
	if len(b) > 0 {
		args = strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00")
	}
	c, err := os.ReadFile(filepath.Join(s.records, pid+".cwd"))
	if err != nil {
		t.Fatal(err)
	}
	return args, strings.TrimSuffix(string(c), "\n")
}

// read are the lines that the stand-in of process pid has read.
func (s fakeAgent) read(t *testing.T, pid string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(s.records, pid+".read"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

// startAgentIn goes to the list with alt-w, presses a there, replaces the
// folder of the question with folder unless it is "", presses enter, and
// waits until a new stand-in has started in the pane below the code, which
// has the focus. It returns the stand-in's process id.
func startAgentIn(t *testing.T, s fakeAgent, user, priv tmuxServer, folder string) string {
	t.Helper()
	before := len(s.started(t))
	typeKeys(user, "M-w")
	focusIs(t, priv, "0")
	typeKeys(user, "a")
	folderQuestion(t, priv)
	if folder != "" {
		typeKeys(user, "C-u")
		if rest, ok := strings.CutSuffix(folder, ";"); ok {
			folder = rest + `\;` // a last ; would end the test's own send-keys
		}
		typeKeys(user, "-l", folder)
	}
	typeKeys(user, "Enter")
	return agentStarted(t, s, priv, before)
}

// folderQuestion waits until the list asks for a folder.
func folderQuestion(t *testing.T, priv tmuxServer) {
	t.Helper()
	waitUntil(t, "the folder question", func() (bool, string) { return showsWrapped(priv, "Start an agent in") })
}

// agentStarted waits until the stand-in has started once more than before,
// in the agent's pane beside the list, which has the focus, and returns its
// process id.
func agentStarted(t *testing.T, s fakeAgent, priv tmuxServer, before int) string {
	t.Helper()
	waitUntil(t, "a stand-in starts", func() (bool, string) {
		n := len(s.started(t))
		return n == before+1, strconv.Itoa(n) + " started"
	})
	pid := priv.format(agentPane, "#{pane_pid}")
	if !strings.Contains(" "+strings.Join(s.started(t), " ")+" ", " "+pid+" ") {
		t.Fatalf("the pane below the code runs process %s, which is no stand-in that started", pid)
	}
	focusIs(t, priv, "2")
	return pid
}

// noFileNamed fails t when a file named name is below dir or in the folder
// in which the test runs, which is the working folder of the window's tmux
// server.
func noFileNamed(t *testing.T, dir, name string) {
	t.Helper()
	for _, d := range []string{dir, "."} {
		err := filepath.WalkDir(d, func(p string, de fs.DirEntry, err error) error {
			if err == nil && de.Name() == name {
				t.Errorf("file %s appeared", p)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
