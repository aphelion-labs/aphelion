//go:build linux

// The daemon runs over the recorded inputs, which need the fake /proc that
// only Linux liveness reads.

package main

import (
	"bytes"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/hubdb"
)

// hermeticGit keeps the user's and the system's git configuration out of
// the test, names the author of its commits, and unsets GIT_DIR and
// GIT_WORK_TREE.
func hermeticGit(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Ana")
	t.Setenv("GIT_COMMITTER_NAME", "Ana")
	t.Setenv("GIT_AUTHOR_EMAIL", "ana@example.com")
	t.Setenv("GIT_COMMITTER_EMAIL", "ana@example.com")
	for _, k := range []string{"GIT_DIR", "GIT_WORK_TREE"} {
		t.Setenv(k, "") // restored after the test
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
	}
}

// gitRepo makes a git repository with one commit at dir and returns its
// place with symbolic links resolved.
func gitRepo(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"commit", "-q", "--allow-empty", "-m", "start"}} {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "init.defaultBranch=main"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %q: %v\n%s", args, err, out)
		}
	}
	p, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// projectDaemon starts aphelion daemon with its hub under a new
// XDG_RUNTIME_DIR, which it sets for the commands, and its database under
// dataDir. It stops the daemon at the end of the test.
func projectDaemon(t *testing.T, dataDir string) *syncBuffer {
	t.Helper()
	var logs syncBuffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)
	claudeDir, hookDir := copyRecorded(t)
	_, done, _ := startHub(t, claudeDir, hookDir, runtimeDir, dataDir, recordedSessions)
	t.Cleanup(func() { interrupt(t, done) })
	return &logs
}

// runProjectIn runs aphelion project with args in folder and returns what
// it printed and its error.
func runProjectIn(t *testing.T, folder string, args ...string) (string, error) {
	t.Helper()
	t.Chdir(folder)
	var out bytes.Buffer
	err := run(append([]string{"project"}, args...), &out)
	return out.String(), err
}

func projectOK(t *testing.T, folder string, args ...string) string {
	t.Helper()
	out, err := runProjectIn(t, folder, args...)
	if err != nil {
		t.Fatalf("aphelion project %q in %s: %v", args, folder, err)
	}
	return out
}

// projectFails checks that aphelion project fails and that its error says
// each of want.
func projectFails(t *testing.T, folder string, args []string, want ...string) {
	t.Helper()
	out, err := runProjectIn(t, folder, args...)
	if err == nil {
		t.Fatalf("aphelion project %q in %s succeeded with %q, want an error", args, folder, out)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("aphelion project %q: error %q does not say %q", args, err, w)
		}
	}
}

// shared is the last line of a join when the project holds several
// repositories (design.md of change 3, D7).
const shared = "Agents in these folders now share their notes.\n"

// join and leave print the project as design.md of change 98, D2 shows, a
// join that leaves several repositories in the project also that they share
// their notes (design.md of change 3, D7), and both write no file in the
// repositories (requirements "One command puts a repository into a
// project", "A repository can leave its project" and "Only the hub knows
// which repositories form a project"; AC3, AC5).
func TestProjectJoinAndLeave(t *testing.T) {
	hermeticGit(t)
	code := t.TempDir()
	web := gitRepo(t, filepath.Join(code, "shop-web"))
	api := gitRepo(t, filepath.Join(code, "shop-api"))
	src := filepath.Join(api, "src")
	if err := os.Mkdir(src, 0o755); err != nil {
		t.Fatal(err)
	}
	webBefore, apiBefore := files(t, web), files(t, api)
	projectDaemon(t, t.TempDir())

	if got, want := projectOK(t, web, "join", "shop"),
		"Created project shop. It holds 1 repository:\n  shop-web   "+web+"\n"; got != want {
		t.Errorf("first join printed\n%s\nwant\n%s", got, want)
	}
	if got, want := projectOK(t, src, "join", "shop"),
		"Joined project shop. It now holds 2 repositories:\n  shop-api   "+api+"\n  shop-web   "+web+"\n"+shared; got != want {
		t.Errorf("second join printed\n%s\nwant\n%s", got, want)
	}
	if got, want := projectOK(t, api, "leave"),
		"Left project shop. It now holds 1 repository:\n  shop-web   "+web+"\n"; got != want {
		t.Errorf("leave printed\n%s\nwant\n%s", got, want)
	}
	if got, want := projectOK(t, api, "leave"),
		api+" is a project of its own already. Nothing was changed.\n"; got != want {
		t.Errorf("second leave printed %q, want %q", got, want)
	}
	if got, want := projectOK(t, api, "join", "--as", "backend", "shop"),
		"Joined project shop. It now holds 2 repositories:\n  backend    "+api+"\n  shop-web   "+web+"\n"+shared; got != want {
		t.Errorf("join with --as printed\n%s\nwant\n%s", got, want)
	}
	if !reflect.DeepEqual(files(t, web), webBefore) || !reflect.DeepEqual(files(t, api), apiBefore) {
		t.Error("a file in a repository or its git directory was added or changed")
	}
}

// A project is still there after the daemon stops and starts again
// (scenario "Data survives a restart").
func TestProjectSurvivesRestart(t *testing.T) {
	code := t.TempDir()
	web, api := filepath.Join(code, "shop-web"), filepath.Join(code, "shop-api")
	for _, dir := range []string{web, api} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	log.SetOutput(&syncBuffer{})
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	runtimeDir, dataDir := t.TempDir(), t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)
	claudeDir, hookDir := copyRecorded(t)
	_, done, _ := startHub(t, claudeDir, hookDir, runtimeDir, dataDir, recordedSessions)
	projectOK(t, web, "join", "shop")
	interrupt(t, done)
	_, done, _ = startHub(t, claudeDir, hookDir, runtimeDir, dataDir, recordedSessions)
	got := projectOK(t, api, "join", "shop")
	interrupt(t, done)
	if want := "Joined project shop. It now holds 2 repositories:\n"; !strings.HasPrefix(got, want) {
		t.Errorf("join after a restart printed\n%s\nwant it to start with\n%s", got, want)
	}
}

// Each refusal fails the command with the hub's error and changes nothing
// (scenarios "Name already taken" and "A folder instead of a name").
func TestProjectRefusals(t *testing.T) {
	code := t.TempDir()
	first, second := filepath.Join(code, "a", "app"), filepath.Join(code, "b", "app")
	for _, dir := range []string{first, second} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	projectDaemon(t, t.TempDir())
	projectOK(t, first, "join", "shop")
	projectFails(t, second, []string{"join", "shop"}, "already holds a repository named app", "--as <name>", "second clone", "moved", "--as app")
	// A download can bring a link to a repository of the user.
	if err := os.Symlink(first, filepath.Join(second, "workspace")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", ".", "..", "./workspace", first} {
		projectFails(t, second, []string{"join", name}, strconv.Quote(name)+" is not the name of a project", "aphelion project join shop", "Nothing was changed")
	}
	if got := projectOK(t, second, "leave"); !strings.Contains(got, "project of its own already") {
		t.Errorf("leave after the refusals printed %q, want that nothing joined", got)
	}
}

// A folder whose name is not valid UTF-8 is refused by the command, before
// JSON turns the bad byte into U+FFFD, the name of another folder here (ADR
// 0029).
func TestProjectRefusesBadNames(t *testing.T) {
	code := t.TempDir()
	bad, api := filepath.Join(code, "caf\xe9"), filepath.Join(code, "shop-api")
	for _, dir := range []string{bad, api} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(api, filepath.Join(code, "caf\uFFFD")); err != nil {
		t.Fatal(err)
	}
	projectDaemon(t, t.TempDir())
	projectOK(t, api, "join", "shop")
	want := `caf\xe9" is not valid UTF-8`
	projectFails(t, bad, []string{"join", "evil"}, want)
	projectFails(t, bad, []string{"leave"}, want)
	projectFails(t, api, []string{"join", "caf\xe9"}, want)
	if got := projectOK(t, api, "leave"); !strings.HasPrefix(got, "Left project shop.") {
		t.Errorf("leave in shop-api printed %q, want that it was still in shop", got)
	}
}

// evilName is a folder's name that would erase a line of the terminal and
// write its own.
const evilName = "x\x1b[2K\r\n\u202Eshop"

// harmless checks that text shows evilName without its control characters.
func harmless(t *testing.T, what, text string) {
	t.Helper()
	if strings.ContainsAny(text, "\x1b\r\u202E") || !strings.Contains(text, "x\uFFFD[2K\uFFFD\uFFFD\uFFFDshop") {
		t.Errorf("%s printed %q, want the name with U+FFFD for each control character", what, text)
	}
}

// Names cannot control the terminal, in what the command prints and in its
// errors (ADR 0029).
func TestProjectNamesCannotControlTheTerminal(t *testing.T) {
	code := t.TempDir()
	first, second := filepath.Join(code, "a", evilName), filepath.Join(code, "b", evilName)
	for _, dir := range []string{first, second} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	projectDaemon(t, t.TempDir())
	harmless(t, "join", projectOK(t, first, "join", evilName))
	_, err := runProjectIn(t, second, "join", evilName)
	if err == nil {
		t.Fatal("join with a taken name succeeded")
	}
	harmless(t, "a refusal", err.Error())
	projectOK(t, second, "join", evilName, "--as", "y")
	harmless(t, "leave", projectOK(t, first, "leave"))
	harmless(t, "leave again", projectOK(t, first, "leave"))
	harmless(t, "the last leave", projectOK(t, second, "leave"))
}

// Nor in the daemon's log (ADR 0029).
func TestDaemonLogCannotControlTheTerminal(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), evilName)
	path := hubdb.Path(dataDir, "")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("not a database, but long enough to be read as one"), 0o600); err != nil {
		t.Fatal(err)
	}
	harmless(t, "the log", projectDaemon(t, dataDir).String())
}

// Without a daemon the command fails and says that aphelion daemon has to
// run (scenario "No daemon").
func TestProjectNoDaemon(t *testing.T) {
	folder := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	projectFails(t, folder, []string{"join", "shop"}, "no aphelion daemon is running", "aphelion daemon has to run")
	projectFails(t, folder, []string{"leave"}, "no aphelion daemon is running", "aphelion daemon has to run")
	t.Setenv("XDG_RUNTIME_DIR", "")
	projectFails(t, folder, []string{"join", "shop"}, "XDG_RUNTIME_DIR is not set", "aphelion daemon has to run")
}

// While the database is one that a newer aphelion wrote, both commands fail
// with the message of the off state (scenario "Message on a call").
func TestProjectDatabaseOff(t *testing.T) {
	dataDir := t.TempDir()
	path := hubdb.Path(dataDir, "")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	newerDB(t, path)
	projectDaemon(t, dataDir)
	folder := t.TempDir()
	for _, args := range [][]string{{"join", "shop"}, {"leave"}} {
		projectFails(t, folder, args, "KNOWLEDGE AND PROJECTS ARE OFF. The database "+path+" was written by a newer aphelion",
			"Update aphelion, or move the file away", "Nothing was read or saved. Tell your user.")
	}
}

// Wrong arguments print the usage and fail.
func TestProjectUsage(t *testing.T) {
	folder := t.TempDir()
	for _, args := range [][]string{nil, {"rename"}, {"join"}, {"join", "shop", "extra"}, {"leave", "shop"}, {"leave", "--as", "x"}} {
		var err error
		got := stderrOf(t, func() { _, err = runProjectIn(t, folder, args...) })
		if err == nil {
			t.Errorf("aphelion project %q succeeded, want an error", args)
		}
		if got != projectUsage {
			t.Errorf("aphelion project %q printed %q, want the usage", args, got)
		}
	}
}
