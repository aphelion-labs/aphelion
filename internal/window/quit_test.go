package window

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

// The answer about unsaved files counts wherever Neovim prints it: on
// stdout, or on stderr as versions before 0.9.2 do (requirement "Quitting
// asks and closes everything"; draft ADR 0025). What a newer Neovim says on
// stderr beside its answer is not part of it. A fake nvim stands in.
func TestUnsavedReadsBothOutputs(t *testing.T) {
	for name, script := range map[string]string{
		"stdout":             `echo '["hub.go"]'`,
		"stderr":             `echo '["hub.go"]' >&2`,
		"stdout and warning": `echo 'a warning' >&2; echo '["hub.go"]'`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "nvim"), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)
			got, err := New(dir).Unsaved(t.Context(), "nvim.sock")
			if err != nil || !slices.Equal(got, []string{"hub.go"}) {
				t.Errorf("Unsaved is %q, %v, want hub.go", got, err)
			}
		})
	}
}

// EndAgent returns once the agent's process has ended, also when tmux never
// hears of the end, as one built with utempter up to 3.5a can miss it
// (requirement "Quitting lets each agent end by itself"; draft ADR 0025). A
// fake tmux stands in: to it the agent runs for ever, and it notes each
// wait-for, which with the real one would never return.
func TestEndAgentNeedsNoWordFromTmux(t *testing.T) {
	agent := exec.Command("sleep", "infinity")
	if err := agent.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = agent.Process.Kill() })
	if errors.Is(agent.Process.WithHandle(func(uintptr) {}), os.ErrNoHandle) {
		t.Skip("skipped: this system gives no handle to wait on a process")
	}
	dir := t.TempDir()
	waited := filepath.Join(dir, "waited")
	script := "#!/bin/sh\ncase \"$*\" in\n*display-message*) echo 0 ;;\n*wait-for*) : >'" + waited + "'; exit 1 ;;\nesac\n"
	if err := os.WriteFile(filepath.Join(dir, "tmux"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)

	New(dir).EndAgent(Agent{Pane: "%1", Pid: agent.Process.Pid})
	if _, err := os.Stat(waited); err == nil {
		t.Error("EndAgent waits for tmux to say that the agent has ended")
	}
	var status syscall.WaitStatus
	if pid, err := syscall.Wait4(agent.Process.Pid, &status, syscall.WNOHANG, nil); err != nil || pid != agent.Process.Pid || status.Signal() != syscall.SIGTERM {
		t.Errorf("when EndAgent returned, the agent %d had not ended from SIGTERM: %d, %v, %v", agent.Process.Pid, pid, status, err)
	}
}
