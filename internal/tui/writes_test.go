package tui

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The list runs against a hub, follows a change, opens the help and quits,
// with HOME, the XDG folders, TMPDIR and the working folder each an empty
// folder; afterwards they hold nothing new except the hub's own socket
// (requirement "The TUI writes only to the terminal", scenario "Nothing
// written", AC9). HOME holds no agent file, and the sessions are shown all
// the same (requirement "The TUI reads only the hub", scenario "Agent files
// absent").
func TestWritesNothing(t *testing.T) {
	runtime := shortDir(t)
	dirs := map[string]string{"XDG_RUNTIME_DIR": runtime, "working folder": t.TempDir()}
	vars := []string{"HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME", "TMPDIR"}
	for _, v := range vars {
		dirs[v] = t.TempDir()
	}
	for _, v := range vars {
		t.Setenv(v, dirs[v])
	}
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	t.Chdir(dirs["working folder"])

	sock := sockIn(os.Getenv("XDG_RUNTIME_DIR"))
	evs := drawn()
	h := serve(t, sock, evs...)
	tm, shot := run(t, sock, smallW, smallH)
	shot.waitText(t, "6 sessions")
	h.publish(t, evs[1:]...)
	shot.waitText(t, "5 sessions")
	tm.Type("?")
	shot.waitText(t, "Marks")
	quit(t, tm)

	for name, dir := range dirs {
		var got []string
		err := filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
			if err != nil || p == dir {
				return err
			}
			rel, err := filepath.Rel(dir, p)
			got = append(got, rel)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		var want []string
		if name == "XDG_RUNTIME_DIR" {
			want = []string{"aphelion", filepath.Join("aphelion", "hub.sock")}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s holds %q, want %q", name, got, want)
		}
	}
}
