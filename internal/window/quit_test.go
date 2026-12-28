package window

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

// The answer about unsaved files counts wherever Neovim prints it: on
// stdout, or on stderr as versions before 0.9.2 do (requirement "Quitting
// asks and closes everything"; docs/tmux-and-neovim.md). What a newer Neovim says on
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

// EndAgent, and AwaitAgent for the list, return once the agent's process has
// ended, also when tmux never hears of the end, as one built with utempter
// up to 3.5a can miss it, and Agents then says that it has ended
// (requirements "Quitting lets each agent end by itself" and "A started
// agent keeps a row"; docs/tmux-and-neovim.md). A fake tmux stands in: to it the
// agent runs for ever, and it notes each wait-for, which with the real one
// would never return.
func TestAgentsEndNeedsNoWordFromTmux(t *testing.T) {
	for name, wait := range map[string]func(Server, Agent) error{
		"EndAgent": func(s Server, a Agent) error { s.EndAgent(a); return nil },
		"AwaitAgent": func(s Server, a Agent) error {
			ended := make(chan error)
			go func() { ended <- s.AwaitAgent(a) }()
			if err := syscall.Kill(a.Pid, syscall.SIGTERM); err != nil {
				return err
			}
			return <-ended
		},
	} {
		t.Run(name, func(t *testing.T) {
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
			pane := fmt.Sprintf("%%1 %d 0 %s %s %s 1", agent.Process.Pid, inHex("s"), inHex("ses"), inHex("/src"))
			script := "#!/bin/sh\ncase \"$*\" in\n*display-message*) echo 0 ;;\n*list-panes*) echo '" + pane + "' ;;\n" +
				"*wait-for*) : >'" + waited + "'; exit 1 ;;\nesac\n"
			if err := os.WriteFile(filepath.Join(dir, "tmux"), []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)

			s := New(dir)
			before, err := s.Agents()
			if err != nil || len(before) != 1 || before[0].Dead {
				t.Fatalf("while it runs, Agents is %+v, %v", before, err)
			}
			if err := wait(s, before[0]); err != nil {
				t.Errorf("%s: %v", name, err)
			}
			if _, err := os.Stat(waited); err == nil {
				t.Errorf("%s waits for tmux to say that the agent has ended", name)
			}
			if after, err := s.Agents(); err != nil || len(after) != 1 || !after[0].Dead {
				t.Errorf("when %s returned, Agents is %+v, %v, want it ended", name, after, err)
			}
			var status syscall.WaitStatus
			if pid, err := syscall.Wait4(agent.Process.Pid, &status, syscall.WNOHANG, nil); err != nil || pid != agent.Process.Pid || status.Signal() != syscall.SIGTERM {
				t.Errorf("when %s returned, the agent %d had not ended from SIGTERM: %d, %v, %v", name, agent.Process.Pid, pid, status, err)
			}
		})
	}
}
