package hubdb

import (
	"os"
	"strings"
	"testing"
)

// The example message of docs/daemon.md is the message of a database that a
// newer aphelion wrote, for this schema (tasks.md of change 3, 5.4).
func TestDaemonDocMessage(t *testing.T) {
	data, err := os.ReadFile("../../docs/daemon.md")
	if err != nil {
		t.Fatal(err)
	}
	msg := newerOff("/home/ana/.local/share/aphelion/hub.db", len(migrations)+1, len(migrations)).Error()
	if !strings.Contains(string(data), "\n"+msg+"\n") {
		t.Errorf("docs/daemon.md does not show the message\n%s", msg)
	}
}
