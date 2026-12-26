package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"syscall"
	"unicode/utf8"

	"github.com/aphelion-labs/aphelion/internal/daemon"
	"github.com/aphelion-labs/aphelion/internal/project"
	"github.com/aphelion-labs/aphelion/internal/tui"
)

// projectUsage is the help text of aphelion project (requirements "One
// command puts a repository into a project", "A repository's name is unique
// in its project" and "A repository can leave its project").
const projectUsage = `usage: aphelion project join <project> [--as <name>]
       aphelion project leave

Run it in a repository, or in any folder. aphelion daemon has to run.

  join <project>   put this repository into the project with that name, and
                   create the project if there is none
  --as <name>      the repository's name in the project: a new name for a
                   different repository whose name is taken, or the name of one
                   in the project for another copy of it, such as a second
                   clone or a folder that was moved
  leave            make this repository a project of its own again
`

// runProject puts the repository of the working folder into a project, or
// takes it out again, through the hub, and prints the project.
func runProject(args []string, stdout io.Writer) error {
	cmd := flag.NewFlagSet("project", flag.ExitOnError)
	cmd.Usage = func() { _, _ = fmt.Fprint(cmd.Output(), projectUsage) }
	as := cmd.String("as", "", "the repository's name in the project")
	_ = cmd.Parse(args)
	if cmd.NArg() == 0 {
		cmd.Usage()
		return errors.New("project needs join or leave")
	}
	folder, err := os.Getwd()
	if err != nil {
		return err
	}
	sock := daemon.HubSocket(os.Getenv("XDG_RUNTIME_DIR"))
	switch sub := cmd.Arg(0); sub {
	case "join":
		// The project may stand before or after --as.
		_ = cmd.Parse(cmd.Args()[1:])
		if cmd.NArg() == 0 {
			cmd.Usage()
			return errors.New("join needs a project")
		}
		name := cmd.Arg(0)
		_ = cmd.Parse(cmd.Args()[1:])
		if cmd.NArg() > 0 {
			cmd.Usage()
			return errors.New("join takes one project")
		}
		if err := project.CheckName(name); err != nil {
			return err
		}
		var j project.Joined
		if err := callHub(sock, "/projects/join", project.Request{Folder: folder, Project: name, As: *as}, &j); err != nil {
			return err
		}
		verb, holds := "Joined", "It now holds"
		if j.Created {
			verb, holds = "Created", "It holds"
		}
		if _, err := fmt.Fprintf(stdout, "%s project %s. %s %s:\n", verb, tui.Clean(j.Project), holds, repositories(len(j.Repositories))); err != nil {
			return err
		}
		if err := printRepositories(stdout, j.Repositories); err != nil || len(j.Repositories) <= 1 {
			return err
		}
		// Only a project of several repositories shares anything new: the
		// knowledge base is the project's (design.md of change 3, D7).
		_, err = fmt.Fprintln(stdout, "Agents in these folders now share their notes.")
		return err
	case "leave":
		_ = cmd.Parse(cmd.Args()[1:])
		if cmd.NArg() > 0 || *as != "" {
			cmd.Usage()
			return errors.New("leave takes no arguments")
		}
		var l project.Left
		if err := callHub(sock, "/projects/leave", project.Request{Folder: folder}, &l); err != nil {
			return err
		}
		switch {
		case !l.Left:
			_, err = fmt.Fprintf(stdout, "%s is a project of its own already. Nothing was changed.\n", tui.Clean(l.Project))
		case len(l.Repositories) == 0:
			_, err = fmt.Fprintf(stdout, "Left project %s. It holds no repository now.\n", tui.Clean(l.Project))
		default:
			if _, err = fmt.Fprintf(stdout, "Left project %s. It now holds %s:\n", tui.Clean(l.Project), repositories(len(l.Repositories))); err == nil {
				err = printRepositories(stdout, l.Repositories)
			}
		}
		return err
	default:
		cmd.Usage()
		return fmt.Errorf("unknown project command %q", sub)
	}
}

func repositories(n int) string {
	if n == 1 {
		return "1 repository"
	}
	return fmt.Sprintf("%d repositories", n)
}

// printRepositories prints one line per repository, its name and folder,
// with the folders aligned as in the example of design.md of change 98, D2.
// Names are cleaned, so they cannot control the terminal (ADR 0029).
func printRepositories(w io.Writer, repos []project.Repository) error {
	width := 0
	for _, r := range repos {
		width = max(width, utf8.RuneCountInString(r.Name))
	}
	for _, r := range repos {
		if _, err := fmt.Fprintf(w, "  %-*s   %s\n", width, tui.Clean(r.Name), tui.Clean(r.Folder)); err != nil {
			return err
		}
	}
	return nil
}

// callHub posts req as JSON to path on the hub's socket sock and decodes
// the answer into ans. An error the hub answers is returned with its names
// cleaned.
func callHub(sock, path string, req project.Request, ans any) error {
	if err := req.Check(); err != nil {
		return err
	}
	if sock == "" {
		return errors.New("XDG_RUNTIME_DIR is not set, so there is no hub: aphelion daemon has to run with it set")
	}
	b, err := json.Marshal(req)
	if err != nil {
		return err
	}
	tr := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", sock)
	}}
	defer tr.CloseIdleConnections()
	// The host name is ignored; the client dials the socket.
	resp, err := (&http.Client{Transport: tr}).Post("http://hub"+path, "application/json", bytes.NewReader(b))
	if errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("no aphelion daemon is running: aphelion daemon has to run (%w)", err)
	}
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&e); err != nil || e.Error == "" {
			return fmt.Errorf("the hub answered %s", resp.Status)
		}
		return errors.New(tui.Clean(e.Error))
	}
	return json.NewDecoder(resp.Body).Decode(ans)
}
