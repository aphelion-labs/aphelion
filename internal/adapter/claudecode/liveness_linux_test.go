//go:build linux

package claudecode

import (
	"os"
	"testing"
	"testing/fstest"
)

// testProcDir is the fake /proc root that matches the recorded registry
// (testdata/README.md).
const testProcDir = "testdata/proc"

func TestProcessLive(t *testing.T) {
	proc := loadMapFS(t, testProcDir)
	// A command name with spaces and parentheses must not shift the fields.
	proc["77/stat"] = &fstest.MapFile{Data: []byte("77 (a (b) c) S 1 77 77 0 -1 4194304 1 0 0 0 0 0 0 0 20 0 1 0 555 1 1\n")}
	proc["78/stat"] = &fstest.MapFile{Data: []byte("78 no parenthesis\n")}
	proc["79/stat"] = &fstest.MapFile{Data: []byte("79 (short) S 1\n")}

	for _, c := range []struct {
		name      string
		pid       int
		procStart string
		want      bool
	}{
		{"live", 4266, "378200100", true},
		{"dead", 4410, "378100800", false},
		{"reused", 4420, "378100900", false},
		{"live without procStart", 4420, "", true},
		{"no pid", 0, "", false},
		{"comm with spaces", 77, "555", true},
		{"unparseable stat", 78, "555", false},
		{"short stat", 79, "555", false},
	} {
		if got, err := processLive(proc, c.pid, c.procStart); got != c.want || err != nil {
			t.Errorf("%s: processLive(%d, %q) = %v, %v, want %v", c.name, c.pid, c.procStart, got, err, c.want)
		}
	}
}

// TestProcessLiveRealProc reads the real /proc for this test process.
func TestProcessLiveRealProc(t *testing.T) {
	if live, err := processLive(ProcFS(), os.Getpid(), ""); !live {
		t.Errorf("this process is not live in /proc: %v", err)
	}
}

// TestRecordedRegistryLiveness checks the recorded entries against the fake
// /proc: every entry is live except the stale and the reused one.
func TestRecordedRegistryLiveness(t *testing.T) {
	proc := loadMapFS(t, testProcDir)
	for _, e := range firstRead(t, loadMapFS(t, testClaudeDir)) {
		want := e.PID != 4410 && e.PID != 4420
		if got, err := processLive(proc, e.PID, e.ProcStart); got != want || err != nil {
			t.Errorf("pid %d: live = %v, %v, want %v", e.PID, got, err, want)
		}
	}
}
