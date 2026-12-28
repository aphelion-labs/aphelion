package changes

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// MinGit is the oldest git that d works with, and the oldest release that the
// tests of this package run with. It was the first whose `git config` knows
// --show-scope, which d used until it switched off every filter. The code
// works with 2.22.5 too; the release stays because a lower one would make
// nothing simpler (draft ADR 0060, "Oldest git"; design.md of change 80,
// OD 9; 2026-12-28).
const MinGit = "2.26.0"

// gitVersionRE finds the release in `git version`, as in "git version 2.53.0",
// "git version 2.39.3 (Apple Git-146)" or "git version 2.43.0.windows.1".
var gitVersionRE = regexp.MustCompile(`git version (\d+)\.(\d+)(?:\.(\d+))?`)

// gitError is a git that ran and ended with a status other than 0.
type gitError struct {
	code   int
	stderr string // what git said, as it said it
}

func (e *gitError) Error() string { return e.stderr }

// exitedWith says whether err is a git that ended with code.
func exitedWith(err error, code int) bool {
	var g *gitError
	return errors.As(err, &g) && g.code == code
}

// git runs every git command of d (draft ADR 0060, review point: no other
// code of d starts git). Each command is an argument list, never a shell
// (ADR 0023), ends when its context ends, with every program it started
// (output), and waits for no clock (ADR 0001; design.md D 1). Each carries
// the overrides of design.md D 2, so that git starts no program but git,
// neither one that the folder names nor one of the user's, which could run
// what the folder names (ADR 0029).
type git struct {
	dir     string   // the folder git runs in, given as -C
	filters []string // the filters that git's configuration defines, all switched off
}

// env is the environment of every git of d: the user's own, without the
// variables that point git at another repository than the folder's, such as
// the GIT_DIR that git sets for its hooks, and with
//   - GIT_OPTIONAL_LOCKS=0, so that git does not write the index (changes
//     requirement "Reading the changes writes nothing"; design.md D 1);
//   - GIT_NO_LAZY_FETCH=1, so that a partial clone fetches no missing object
//     (design.md D 2); a git before 2.45, or without its backport, ignores it;
//   - GIT_ALLOW_PROTOCOL with no protocol, so that such a git starts no
//     transport, so no remote helper, core.sshCommand or upload-pack. It wins
//     over every setting, where protocol.allow=never gives way to the
//     folder's protocol.<name>.allow (git(1), "GIT_ALLOW_PROTOCOL"; review of
//     #141; draft ADR 0060). The last value of a variable counts, so also
//     over the user's own.
func env() []string {
	return append(slices.DeleteFunc(os.Environ(), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		switch name {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE",
			"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES":
			return true
		}
		return false
	}), "GIT_OPTIONAL_LOCKS=0", "GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=")
}

// args are git's options of design.md D 2 that come before the command, for
// every command; then the command's own args.
func (g *git) args(args []string) []string {
	all := []string{
		"-C", g.dir,
		"--no-pager", // core.pager, pager.*
		// Always off (OD 8). Empty rather than false: a git older than
		// 2.36 reads false as the path of a hook and runs a program called
		// false; every git reads the empty value as off (tests with git
		// 2.26.0 to 2.98.0, 2026-12-28; draft ADR 0060).
		"-c", "core.fsmonitor=",
		// The fetch of a missing object that such a git still starts reads a
		// bundle first, over https without a look at GIT_ALLOW_PROTOCOL, or
		// from a file, whose refs run a hook; empty names no bundle
		// (bundle-uri.c of git 2.40 and later; tried with git 2.43.0,
		// 2026-12-28; draft ADR 0060).
		"-c", "fetch.bundleURI=",
		// git diff otherwise writes the index when a file's time changed but
		// not its content, also with GIT_OPTIONAL_LOCKS=0, and runs the hook
		// post-index-change (tried with git 2.53, 2026-12-28; draft ADR
		// 0060). Such a file then has an empty diff, which the page leaves out.
		"-c", "diff.autoRefreshIndex=false",
	}
	for _, f := range g.filters {
		// An empty process alone keeps git from starting clean and smudge
		// (apply_filter in git's convert.c; tried by leaving each out,
		// 2026-12-28); they are emptied too, so that nothing rests on that.
		all = append(all,
			"-c", "filter."+f+".clean=",
			"-c", "filter."+f+".smudge=",
			"-c", "filter."+f+".process=",
			"-c", "filter."+f+".required=false")
	}
	return append(all, args...)
}

// diffArgs come after `diff` on every diff of d (design.md D 2): no external
// diff or diff driver's command, no text conversion, git's own text without
// colours, each file as itself, and a submodule only as its commit, because
// git asks a submodule for its changes, or its diff, by running git in it,
// which would read the submodule's own configuration without the overrides
// (found while building this package, 2026-12-28; draft ADR 0060). The
// prefixes are git's own, whatever diff.noprefix, diff.mnemonicPrefix or
// diff.srcPrefix say, so that the line that begins each file's diff is known
// before git writes it (diffHeader; #153).
var diffArgs = []string{
	"--no-ext-diff", "--no-textconv", "--no-color", "--no-renames",
	"--ignore-submodules=dirty", "--submodule=short",
	"--src-prefix=a/", "--dst-prefix=b/",
}

// run runs git with args and returns what it printed. A git that ends with
// a status other than 0 is a *gitError; when ctx ends, the error is ctx's.
func (g *git) run(ctx context.Context, args ...string) (string, error) {
	return g.runWith(ctx, nil, args...)
}

// runWith is run with extra variables in git's environment. git's input is
// empty.
func (g *git) runWith(ctx context.Context, extra []string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", g.args(args)...)
	cmd.Env = append(env(), extra...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := output(ctx, cmd)
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return out, &gitError{code: exit.ExitCode(), stderr: strings.TrimSpace(stderr.String())}
	}
	return out, err
}

// diff runs git diff with diffArgs and args and returns what it printed; that
// the files differ, which --no-index tells with 1, is no error.
//
// A file that goes, or that is cut short, while git reads it ends git ("stat
// 'x'", "cannot hash x", SIGBUS). git then runs once more, as the next state
// of the folder is as good. When that ends too, because files changed again,
// moved is true and out what git printed until then; so nothing tries again
// and again while an agent writes. When the files that git was to read, which
// files returns from its output, are as they were before the second run, git
// fails for another reason, and that is the error (changes requirement "No
// page shows changes that are gone"; review of #154).
func (g *git) diff(ctx context.Context, files func(out string) []string, args ...string) (out string, moved bool, err error) {
	args = slices.Concat([]string{"diff"}, diffArgs, args)
	out, err = g.run(ctx, args...)
	if err == nil || exitedWith(err, 1) {
		return out, false, nil
	}
	before := g.stamps(files(out))
	out, err = g.run(ctx, args...)
	if err == nil || exitedWith(err, 1) {
		return out, false, nil
	}
	var ge *gitError
	if !errors.As(err, &ge) {
		return "", false, err
	}
	after := g.stamps(files(out))
	if still := before != nil && after != nil && maps.Equal(before, after); still && ge.code != bySignal {
		return "", false, err
	}
	return out, true, nil
}

// bySignal is the code of a git that a signal ended (os.ProcessState.ExitCode).
const bySignal = -1

// stamps are the time, size and mode of each file of names in the folder, or
// nil when one of them is not there.
func (g *git) stamps(names []string) map[string]string {
	all := map[string]string{}
	for _, name := range names {
		info, err := os.Lstat(filepath.Join(g.dir, name))
		if err != nil {
			return nil
		}
		all[name] = fmt.Sprint(info.ModTime(), info.Size(), info.Mode())
	}
	return all
}

// output runs cmd, a git of ctx, and returns what it printed. When ctx ends,
// the programs that git started end with it, also those that outlived git:
// they keep its output open, and output, and so quitting, would wait for
// them (changes requirement "A slow git leaves the window usable"; review of
// #141).
func output(ctx context.Context, cmd *exec.Cmd) (string, error) {
	var out bytes.Buffer
	cmd.Stdout = &out
	ownSession(cmd)
	if err := cmd.Start(); err != nil {
		return "", err
	}
	defer context.AfterFunc(ctx, func() { endSession(cmd) })()
	err := cmd.Wait()
	return out.String(), err
}

// checkVersion asks git for its version and says why it is not one d works
// with, or returns nil. `git version` reads no repository, so it runs in the
// list's own folder, without the overrides, which an old git might refuse
// before it could say its version.
func checkVersion(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "git", "version")
	cmd.Env = env()
	out, err := output(ctx, cmd)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, exec.ErrNotFound) {
		return &NoPage{Reason: NoGit, Text: "d needs git, which is not on PATH"}
	}
	first, _, _ := strings.Cut(out, "\n")
	if err != nil {
		return &NoPage{Reason: GitFailed, Text: fmt.Sprintf("git version failed: %v", err)}
	}
	found := gitVersionRE.FindString(first)
	if found == "" || !atLeast(found, MinGit) {
		return &NoPage{
			Reason: OldGit,
			Text:   fmt.Sprintf("d needs git %s or newer, and found %q", MinGit, strings.TrimSpace(first)),
		}
	}
	return nil
}

// atLeast says whether the release in found is need or newer; both read as
// gitVersionRE finds them, and a missing number counts as 0.
func atLeast(found, need string) bool {
	f, n := gitVersionRE.FindStringSubmatch(found), gitVersionRE.FindStringSubmatch("git version "+need)
	for i := 1; i < len(f); i++ {
		a, _ := strconv.Atoi(f[i]) // the pattern matched digits, or nothing for 0
		b, _ := strconv.Atoi(n[i])
		if a != b {
			return a > b
		}
	}
	return true
}
