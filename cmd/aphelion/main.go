// Command aphelion is the aphelion binary.
//
//	aphelion --version   print the version
//	aphelion daemon      write this machine's session feed to stdout
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aphelion-labs/aphelion/internal/adapter/claudecode"
	"github.com/aphelion-labs/aphelion/internal/daemon"
	"github.com/aphelion-labs/aphelion/internal/session"
)

// version is the release version, set at build time with
// -ldflags "-X main.version=<version>" (see the Makefile). Builds without
// that flag report "dev".
var version = "dev"

// usage is the help text; daemon is the one command (requirement "Daemon
// command writes the feed to stdout").
const usage = `usage: aphelion [--version] <command>

commands:
  daemon   write this machine's session feed to stdout as NDJSON until interrupted
`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "aphelion:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	top := flag.NewFlagSet("aphelion", flag.ExitOnError)
	top.Usage = func() { _, _ = fmt.Fprint(top.Output(), usage) }
	showVersion := top.Bool("version", false, "print the version and exit")
	_ = top.Parse(args)
	if *showVersion {
		_, err := fmt.Fprintln(stdout, "aphelion "+version)
		return err
	}
	if top.NArg() == 0 {
		top.Usage()
		return errors.New("no command given")
	}
	switch cmd, rest := top.Arg(0), top.Args()[1:]; cmd {
	case "daemon":
		env, err := defaultDaemonEnv()
		if err != nil {
			return err
		}
		return runDaemon(context.Background(), rest, stdout, env)
	default:
		top.Usage()
		return fmt.Errorf("unknown command %q", cmd)
	}
}

// daemonEnv is what the daemon reads, where it listens and how it tells
// time. Tests replace it.
type daemonEnv struct {
	claudeDir string // the Claude Code directory, read only
	proc      fs.FS  // /proc, for liveness
	hookDir   string // where hook records are kept
	machine   string
	now       func() time.Time
	hookAddr  string
	hubSocket string // "" turns the hub off
	coalesce  time.Duration
	rescan    time.Duration
}

// defaultDaemonEnv is this machine: the Claude Code directory, /proc, the
// hook log directory, the host name and the clock, with the recorded owner
// decisions for the hook address, the hub's socket and the snapshot timing.
func defaultDaemonEnv() (daemonEnv, error) {
	dir, err := claudecode.DefaultDir()
	if err != nil {
		return daemonEnv{}, err
	}
	host, err := os.Hostname()
	if err != nil {
		return daemonEnv{}, err
	}
	return daemonEnv{
		claudeDir: dir, proc: claudecode.ProcFS(), hookDir: claudecode.DefaultHookDir(),
		machine: host, now: time.Now,
		hookAddr: daemon.HookAddr, hubSocket: daemon.HubSocket(os.Getenv("XDG_RUNTIME_DIR")),
		coalesce: daemon.Coalesce, rescan: daemon.Rescan,
	}, nil
}

// runDaemon writes the session feed to stdout until SIGINT or SIGTERM
// (requirement "Daemon command writes the feed to stdout").
func runDaemon(ctx context.Context, args []string, stdout io.Writer, env daemonEnv) error {
	cmd := flag.NewFlagSet("daemon", flag.ExitOnError)
	cmd.Usage = func() {
		_, _ = fmt.Fprint(cmd.Output(), "usage: aphelion daemon\n\nWrites this machine's session feed to stdout as NDJSON until interrupted.\n")
	}
	_ = cmd.Parse(args)
	if cmd.NArg() > 0 {
		cmd.Usage()
		return errors.New("daemon takes no arguments")
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	src := claudecode.NewSource(os.DirFS(env.claudeDir), env.claudeDir, env.proc, env.hookDir)
	return daemon.Run(ctx, daemon.Config{
		Sources: []session.Source{src}, Out: stdout, Machine: env.machine, Now: env.now,
		Logf: log.Printf, HookAddr: env.hookAddr, HubSocket: env.hubSocket,
		Coalesce: env.coalesce, Rescan: env.rescan,
	})
}
