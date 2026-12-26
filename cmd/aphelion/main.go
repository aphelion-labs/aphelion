// Command aphelion is the aphelion binary.
//
//	aphelion --version   print the version
//	aphelion daemon      write this machine's session feed to stdout
//	aphelion tui         show the live list of this machine's sessions
//	aphelion project     put this repository into a project or take it out
//	aphelion hook <agent>  send one agent hook from stdin to the daemon
//	aphelion mcp         serve the agent tools over MCP on stdin and stdout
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
	"path/filepath"
	"syscall"
	"time"

	"github.com/aphelion-labs/aphelion/internal/adapter/claudecode"
	"github.com/aphelion-labs/aphelion/internal/daemon"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
	_ "github.com/aphelion-labs/aphelion/internal/notmux" // before lipgloss can run tmux
	"github.com/aphelion-labs/aphelion/internal/session"
	"github.com/aphelion-labs/aphelion/internal/tickets"
	"github.com/aphelion-labs/aphelion/internal/tui"
	"github.com/aphelion-labs/aphelion/internal/window"
)

// version is the release version, set at build time with
// -ldflags "-X main.version=<version>" (see the Makefile). Builds without
// that flag report "dev".
var version = "dev"

// usage is the help text: daemon (requirement "Daemon command writes the feed
// to stdout"), tui (owner decision 1, issue #9, 2026-12-25; requirement
// "One command opens the session list") and project (requirement "One
// command puts a repository into a project").
const usage = `usage: aphelion [--version] <command>

commands:
  daemon    write this machine's session feed to stdout as NDJSON until interrupted
  tui       show the live list of this machine's sessions until you press q
  project   put this repository into a project, or take it out again
  hook      send one agent hook from stdin to the daemon (agents run it)
  mcp       serve the agent tools over MCP on stdin and stdout (agents run it)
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
	case "tui":
		return runTUI(rest)
	case "project":
		return runProject(rest, stdout)
	case "hook":
		runHook(rest, os.Stdin)
		return nil
	case "mcp":
		return runMCP(context.Background(), rest)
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
	hubSocket string          // "" turns the hub off
	hubDB     string          // the hub's database file, opened only while the hub is on
	tickets   tickets.Options // zero means GitHub, gh's token, git and the system clock
	coalesce  time.Duration
	rescan    time.Duration
}

// defaultDaemonEnv is this machine: the Claude Code directory, /proc, the
// hook log directory, the host name and the clock, with the recorded owner
// decisions for the hook address, the hub's socket and database, and the
// snapshot timing. Without HOME it fails only when the Claude Code directory
// needs it: the database then has no place unless XDG_DATA_HOME is absolute,
// and only what needs the database is off (requirement "A database that
// cannot be used turns off only what needs it"; design.md of change 3, D7).
func defaultDaemonEnv() (daemonEnv, error) {
	dir, err := claudecode.DefaultDir()
	if err != nil {
		return daemonEnv{}, err
	}
	home, _ := os.UserHomeDir() // "" without HOME; hubdb says to set it
	host, err := os.Hostname()
	if err != nil {
		return daemonEnv{}, err
	}
	return daemonEnv{
		claudeDir: dir, proc: claudecode.ProcFS(), hookDir: claudecode.DefaultHookDir(),
		machine: host, now: time.Now,
		hookAddr: daemon.HookAddr, hubSocket: daemon.HubSocket(os.Getenv("XDG_RUNTIME_DIR")),
		hubDB:    hubdb.Path(os.Getenv("XDG_DATA_HOME"), home),
		coalesce: daemon.Coalesce, rescan: daemon.Rescan,
	}, nil
}

// inWindowFlag runs the list itself, in the first pane of the window. Only
// the window starts it, so the usage does not name it (design.md D2).
const inWindowFlag = "in-window"

// runTUI opens the window with the live list of the sessions that the hub
// of this machine serves, and shows it on the terminal until the user
// leaves (requirement "One command opens the session list"). With
// inWindowFlag it is the list in the window's first pane.
func runTUI(args []string) error {
	cmd := flag.NewFlagSet("tui", flag.ExitOnError)
	cmd.Usage = func() {
		_, _ = fmt.Fprint(cmd.Output(), "usage: aphelion tui\n\nShows the live list of this machine's sessions until you press q.\n")
	}
	inWindow := cmd.Bool(inWindowFlag, false, "")
	_ = cmd.Parse(args)
	if cmd.NArg() > 0 {
		cmd.Usage()
		return errors.New("tui takes no arguments")
	}
	sock := daemon.HubSocket(os.Getenv("XDG_RUNTIME_DIR"))
	if *inWindow {
		home, _ := os.UserHomeDir() // without one, folders are shown in full
		w := window.New(filepath.Dir(sock))
		// Read once, when the list starts: after an update replaced the
		// binary, Linux names it with " (deleted)" (design.md of change 10,
		// D7).
		self, err := os.Executable()
		if err != nil {
			return w.EndList(err)
		}
		return w.EndList(tui.Run(sock, home, w, claudecode.Starter{}, self))
	}
	// The window's sockets go in the hub's folder, so without it the window
	// does not start (requirement "Without a daemon the screen says how to
	// start one", scenario "No runtime folder").
	if sock == "" {
		return errors.New("the hub is off because XDG_RUNTIME_DIR is not set, and the window keeps its sockets in the hub's folder, so it does not start")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	return window.Open(filepath.Dir(sock), []string{self, "tui", "-" + inWindowFlag})
}

// runHook forwards one hook of the agent named in args from stdin to the
// daemon's hook socket. Whatever happens, it writes nothing and the command
// exits 0, so that the agent never reads a decision from it (requirements
// "The hook command forwards each hook" and "The hook command never decides",
// ADR 0014, draft ADR 0035).
func runHook(args []string, stdin io.Reader) {
	if len(args) == 1 {
		_ = daemon.SendHook(os.Getenv("XDG_RUNTIME_DIR"), args[0], stdin)
	}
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
	// The hook log directory is checked before anything is served
	// (requirement "Hook log directory is private to the user").
	hooks, err := claudecode.PrepareHookDir(env.hookDir)
	if err != nil {
		return err
	}
	defer func() { _ = hooks.Close() }()
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	src := claudecode.NewSource(os.DirFS(env.claudeDir), env.claudeDir, env.proc, hooks)
	return daemon.Run(ctx, daemon.Config{
		Sources: []session.Source{src}, Out: stdout, Machine: env.machine, Now: env.now,
		Logf: logClean, HookAddr: env.hookAddr, HubSocket: env.hubSocket, HubDB: env.hubDB, Tickets: env.tickets,
		Coalesce: env.coalesce, Rescan: env.rescan,
	})
}

// logClean logs a message in which names cannot control the terminal (ADR
// 0029).
func logClean(format string, args ...any) {
	log.Print(tui.Clean(fmt.Sprintf(format, args...)))
}
