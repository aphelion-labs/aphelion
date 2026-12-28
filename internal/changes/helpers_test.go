//go:build unix

package changes

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// isolate keeps the tests from the user's own git configuration and from
// variables that point git at another repository, and gives git a name for
// commits. It returns the file that is the user's own git configuration for
// the test, empty at first.
func isolate(t *testing.T) (global string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	home := t.TempDir()
	// $HOME/.gitconfig, which a git older than 2.32 reads, as it knows no
	// GIT_CONFIG_GLOBAL.
	global = filepath.Join(home, ".gitconfig")
	write(t, global, "")
	for k, v := range map[string]string{
		"HOME": home, "XDG_CONFIG_HOME": filepath.Join(home, ".config"),
		"GIT_CONFIG_GLOBAL": global, "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "a", "GIT_AUTHOR_EMAIL": "a@example.com",
		"GIT_COMMITTER_NAME": "a", "GIT_COMMITTER_EMAIL": "a@example.com",
	} {
		t.Setenv(k, v)
	}
	for _, k := range []string{
		"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY",
		"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT", "GIT_CEILING_DIRECTORIES",
	} {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
	}
	out, err := exec.Command("git", "version").Output()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("with %s", strings.TrimSpace(string(out)))
	return global
}

// sh runs git in dir to set a test up, and returns what it printed.
func sh(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			t.Fatalf("git %q: %v: %s", args, err, exit.Stderr)
		}
		t.Fatalf("git %q: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

// write writes a file and the folders it is in.
func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// newRepo makes a repository on branch main without a commit, in a folder of
// its own, and returns that folder, its path without links.
func newRepo(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir = filepath.Join(dir, "r")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	sh(t, dir, "init", "-q")
	sh(t, dir, "symbolic-ref", "HEAD", "refs/heads/main")
	return dir
}

// commit writes each file of files, name then content, and commits all.
func commit(t *testing.T, dir string, files ...string) string {
	t.Helper()
	for i := 0; i+1 < len(files); i += 2 {
		write(t, filepath.Join(dir, files[i]), files[i+1])
	}
	sh(t, dir, "add", "-A")
	sh(t, dir, "commit", "-q", "--allow-empty", "-m", "c")
	return sh(t, dir, "rev-parse", "HEAD")
}

// recordOrigin adds the remote origin at url, records that its branch main is
// at commit, and, when def, that main is its default branch, as git clone
// does; no remote is asked.
func recordOrigin(t *testing.T, dir, url, commit string, def bool) {
	t.Helper()
	sh(t, dir, "remote", "add", "origin", url)
	sh(t, dir, "update-ref", "refs/remotes/origin/main", commit)
	if def {
		sh(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	}
}

// read reads the changes in dir and fails the test when there is no page.
func read(t *testing.T, dir string) *Page {
	t.Helper()
	p, err := Read(context.Background(), dir)
	if err != nil {
		t.Fatalf("Read(%q): %v", dir, err)
	}
	return p
}

// noPage reads the changes in dir and returns why there is no page, failing
// the test when there is one.
func noPage(t *testing.T, dir string) *NoPage {
	t.Helper()
	p, err := Read(context.Background(), dir)
	var n *NoPage
	if !errors.As(err, &n) {
		t.Fatalf("Read(%q) = %v, %v; want a *NoPage", dir, p, err)
	}
	return n
}

// text is the page's lines below the first, one string.
func (p *Page) text() string {
	var b strings.Builder
	for _, l := range p.Lines {
		b.WriteString(l.Text + "\n")
	}
	return b.String()
}

// files are the files that the page's lines stand for, each once.
func (p *Page) files() map[string]bool {
	files := map[string]bool{}
	for _, l := range p.Lines {
		files[l.File] = true
	}
	return files
}

// mustContain fails the test unless s holds each of want.
func mustContain(t *testing.T, what, s string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(s, w) {
			t.Errorf("%s does not hold %q:\n%s", what, w, s)
		}
	}
}

// server listens on a TCP port of this machine, closes each connection it
// gets at once, so that no git waits for it, and keeps where each came from.
type server struct {
	l       net.Listener
	mu      sync.Mutex
	from    []string      // the address of each connection, in order
	arrived chan struct{} // gets a value when a connection came
}

func listen(t *testing.T) *server {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &server{l: l, arrived: make(chan struct{}, 1)}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.from = append(s.from, c.RemoteAddr().String())
			s.mu.Unlock()
			_ = c.Close()
			select {
			case s.arrived <- struct{}{}:
			default:
			}
		}
	}()
	t.Cleanup(func() { _ = l.Close() })
	return s
}

// addr is the server's address, host:port.
func (s *server) addr() string { return s.l.Addr().String() }

// got returns how many connections the server got so far, and forgets them.
// It connects itself and counts the connections accepted before its own,
// which the kernel queues in order, so no clock is needed.
func (s *server) got(t *testing.T) int {
	t.Helper()
	me, err := net.Dial("tcp", s.addr())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = me.Close() }()
	for {
		s.mu.Lock()
		if i := slices.Index(s.from, me.LocalAddr().String()); i >= 0 {
			s.from = s.from[i+1:]
			s.mu.Unlock()
			return i
		}
		s.mu.Unlock()
		<-s.arrived
	}
}
