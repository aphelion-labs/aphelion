//go:build linux

// The daemon in this test tells that the stand-in lives by /proc, which only
// Linux liveness reads.

package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/adapter/claudecode"
	"github.com/aphelion-labs/aphelion/internal/daemon"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
)

// answeredHook closes the question of questionHook, as Claude Code sends it
// once the user has answered.
const answeredHook = `{"session_id":"` + permDemo + `","hook_event_name":"PostToolUse","tool_name":"AskUserQuestion"}`

// startDaemon runs aphelion daemon for e until the test ends: with the
// Claude Code folder below e's HOME, the real /proc and this machine's name,
// and the hub and the hook socket in e's XDG_RUNTIME_DIR, as
// defaultDaemonEnv has them for that environment.
func startDaemon(t *testing.T, e *windowEnv) {
	t.Helper()
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	claudeDir := filepath.Join(e.home, ".claude")
	hookDir := filepath.Join(e.base, "state", "aphelion", "hooks", "claude-code")
	for _, d := range []string{filepath.Join(claudeDir, "sessions"), hookDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	var out syncBuffer
	go func() {
		done <- runDaemon(ctx, nil, &out, daemonEnv{
			claudeDir: claudeDir, proc: claudecode.ProcFS(), hookDir: hookDir, machine: host, now: time.Now,
			hookAddr: "127.0.0.1:0", hubSocket: daemon.HubSocket(e.runtime), hubDB: hubdb.Path(filepath.Join(e.base, "data"), ""),
			coalesce: daemon.Coalesce, rescan: daemon.Rescan,
		})
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("the daemon: %v", err)
		}
	})
	waitUntil(t, "the hook socket", func() (bool, string) {
		_, err := os.Stat(daemon.HookSocket(e.runtime))
		return err == nil, out.String()
	})
}

// runsHook makes the stand-in run the hook command of its --settings, as
// Claude Code runs a command hook, with body on its standard input: the
// test types name in the agent, which has the focus, and the stand-in runs
// the script of that name.
func runsHook(t *testing.T, a fakeAgent, user tmuxServer, command, name, body string) {
	t.Helper()
	in := filepath.Join(a.records, name+".json")
	if err := os.WriteFile(in, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	script := command + " < '" + in + "'\n"
	if err := os.WriteFile(filepath.Join(a.records, name+".sh"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	typeKeys(user, "-l", name)
	typeKeys(user, "Enter")
}

// rowWaits waits until the row of name reads the wait status.
func rowWaits(t *testing.T, priv tmuxServer, name, status string) {
	t.Helper()
	waitUntil(t, name+" reads "+status, func() (bool, string) {
		out, _ := priv.try("capture-pane", "-p", "-t", listPane)
		for _, l := range strings.Split(out, "\n") {
			l, _ = strings.CutSuffix(strings.TrimRight(l, " "), onScreenMark)
			if f := strings.Fields(l); len(f) > 1 && slices.Contains(f, name) && f[len(f)-1] == status {
				return true, out
			}
		}
		return false, out
	})
}

// A question and a permission prompt of an agent started in the window read
// as waiting, with no hook of aphelion's in any settings file: the
// stand-in runs the hook command that its --settings gives, with the bodies
// Claude Code sends, and the daemon, which knows the stand-in's process from
// a registry entry as Claude Code writes it, reports them (requirement "The
// agents aphelion starts report to the daemon by themselves", scenarios "A
// question without install" and "A permission prompt without install";
// AC2; task 3.7).
func TestAgentWaitsWithoutInstall(t *testing.T) {
	t.Parallel()
	tmux := needWindowPrograms(t)
	e := newWindowEnv(t)
	a := withStandIn(t, e)
	startDaemon(t, e)
	project := e.folder(t, "project")
	user, priv := openWindow(t, e, tmux, termWidth, termHeight, noSessions)
	pid := startAgentIn(t, a, user, priv, project)
	args, _ := a.ran(t, pid)
	command := onlyAphelionHooks(t, args[1])

	entry := `{"pid":` + pid + `,"sessionId":"` + permDemo + `","cwd":"` + project + `","kind":"interactive","entrypoint":"cli",` +
		`"name":"hooked","status":"busy"}`
	e.write(t, filepath.Join("home", ".claude", "sessions", pid+".json"), entry, 0o600)
	rowWaits(t, priv, "hooked", "working")
	runsHook(t, a, user, command, "question", questionHook)
	rowWaits(t, priv, "hooked", "question")
	runsHook(t, a, user, command, "answered", answeredHook)
	runsHook(t, a, user, command, "permission", permissionHook)
	rowWaits(t, priv, "hooked", "permission")
}
