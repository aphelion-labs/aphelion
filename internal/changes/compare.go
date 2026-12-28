package changes

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// base is the commit the page compares with, and what the page and the list
// say about it.
type base struct {
	commit  string // the commit, or the empty tree for a branch with none
	first   string // the page's first line
	nothing string // what the list says when nothing changed since commit
}

// setHead is the command that records origin's default branch (OD 2).
const setHead = "git remote set-head origin --auto"

// compareWith finds the commit to compare with as design.md D 3 and OD 2 say:
// the last commit that HEAD shares with origin's default branch, as
// refs/remotes/origin/HEAD records it; otherwise HEAD, and the first line says
// why, also when the branch recorded there is gone, as after origin renamed
// it; for a branch without a commit, the empty tree, so that every file is
// new. It reads only what git records locally (changes requirement "Reading
// the changes contacts no remote"). HEAD and origin's branch are read once,
// and then named by their commits, which stay when a branch moves or goes
// while d reads (review of #154).
func compareWith(ctx context.Context, g *git) (base, error) {
	at, err := g.run(ctx, "rev-parse", "--verify", "-q", "HEAD^{commit}")
	if exitedWith(err, 1) {
		empty, err := g.run(ctx, "hash-object", "-t", "tree", "--stdin")
		return base{
			commit:  strings.TrimSpace(empty),
			first:   "This branch has no commit yet, so every file is new",
			nothing: "Nothing changed: this branch has no commit yet, and the folder has no file",
		}, err
	} else if err != nil {
		return base{}, err
	}
	at = strings.TrimSpace(at)
	head := func(why string) base {
		return base{
			commit:  at,
			first:   why + ", so the page shows what is not committed, since HEAD",
			nothing: "Nothing changed since HEAD. " + why,
		}
	}
	remotes, err := g.run(ctx, "remote")
	if err != nil {
		return base{}, err
	}
	if !slices.Contains(strings.Split(remotes, "\n"), "origin") {
		return head("This folder has no remote origin"), nil
	}
	ref, err := g.run(ctx, "symbolic-ref", "-q", "refs/remotes/origin/HEAD")
	var theirs string
	if err == nil {
		theirs, err = g.run(ctx, "rev-parse", "--verify", "-q", strings.TrimSuffix(ref, "\n")+"^{commit}")
	}
	if exitedWith(err, 1) {
		return head("The default branch of origin is not known here (" + setHead + " records it)"), nil
	} else if err != nil {
		return base{}, err
	}
	ref = strings.TrimSuffix(ref, "\n")
	def := strings.TrimPrefix(ref, "refs/remotes/") // origin/main
	shared, err := g.run(ctx, "merge-base", at, strings.TrimSpace(theirs))
	if exitedWith(err, 1) {
		return head("HEAD shares no commit with " + def), nil
	} else if err != nil {
		return base{}, err
	}
	shared = strings.TrimSpace(shared)
	short, err := g.run(ctx, "rev-parse", "--short", shared)
	if err != nil {
		return base{}, err
	}
	short = strings.TrimSpace(short)
	branch, err := g.run(ctx, "symbolic-ref", "-q", "--short", "HEAD")
	if err != nil && !exitedWith(err, 1) { // 1: HEAD is no branch
		return base{}, err
	}
	branch = strings.TrimSuffix(branch, "\n")
	if branch == strings.TrimPrefix(def, "origin/") {
		return base{
			commit:  shared,
			first:   fmt.Sprintf("What is not pushed to %s yet, committed or not: the changes since %s", def, short),
			nothing: fmt.Sprintf("Nothing changed since %s at %s", def, short),
		}, nil
	}
	if branch == "" {
		branch = "HEAD"
	}
	return base{
		commit:  shared,
		first:   fmt.Sprintf("The changes since %s left %s at %s, committed or not", branch, def, short),
		nothing: fmt.Sprintf("Nothing changed since %s left %s at %s", branch, def, short),
	}, nil
}
