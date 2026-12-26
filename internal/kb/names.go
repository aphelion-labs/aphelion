package kb

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"

	"github.com/aphelion-labs/aphelion/internal/project"
)

// thingRef is a thing that a call names: the repository row it belongs to,
// 0 for the call's repository before anything was stored from it, whether
// it is a file, and its name.
type thingRef struct {
	repo int64
	file bool
	name string
}

// nameRef is the thing of a name that is not a file: it is taken as it is,
// and belongs to the call's repository (requirements "Every other name is
// taken as it is" and "Things carry their repository"; draft ADR 0034).
func nameRef(sc scope, name string) (thingRef, error) {
	if err := checkName("name", name); err != nil {
		return thingRef{}, err
	}
	return thingRef{repo: sc.repo, name: name}, nil
}

// located is a file path of a call as the disk has it: the full path with
// the links of the nearest folder that exists followed, what that folder
// stands for, and where the search for that stopped.
type located struct{ file, stands, stop string }

// locate tidies the file paths of a call, which may be relative to its
// folder (requirements "File paths are tidied" and "A file's repository is
// found like a folder's"). It reads only the disk, as placeOf does.
func (p place) locate(ctx context.Context, files []string) ([]located, error) {
	out := make([]located, 0, len(files))
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if strings.TrimSpace(f) == "" {
			return nil, invalid("a file path is empty. Nothing was saved.")
		}
		if err := checkText("file path", f); err != nil {
			return nil, err
		}
		if !filepath.IsAbs(f) {
			f = filepath.Join(p.folder, f)
		}
		file, stands, stop, err := project.RecogniseFile(f)
		if err != nil {
			return nil, invalid("the file path %q cannot be used: %v. Nothing was saved.", f, err)
		}
		out = append(out, located{file, stands, stop})
	}
	return out, nil
}

// refsOf returns the things that the files and the names of a call stand for
// in the project of sc.
func refsOf(ctx context.Context, tx *sql.Tx, sc scope, files []located, names []string) ([]thingRef, error) {
	var refs []thingRef
	if len(files) > 0 {
		repos, err := repositories(ctx, tx, sc.project)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			refs = append(refs, fileRef(sc, repos, f))
		}
	}
	for _, n := range names {
		ref, err := nameRef(sc, n)
		if err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

// fileRef finds the repository of the file f among repos, those of the
// project of sc (design.md of change 3, D3; requirement "A file's repository
// is found like a folder's"). The first rule that fits gives the name:
//
//  1. Its nearest folder is in a repository of the project: the path from
//     the folder where the search for that repository stopped, so that every
//     worktree gives one name.
//  2. The path lies below the folder where the call's search stopped, or
//     below the folder of a repository of the project, the longest first:
//     the path from there.
//  3. Otherwise the full path, in the call's repository.
func fileRef(sc scope, repos map[string]int64, f located) thingRef {
	repo, ok := repos[f.stands]
	if f.stands == sc.stands {
		repo, ok = sc.repo, true
	}
	if name := below(f.stop, f.file); ok && name != "" {
		return thingRef{repo: repo, file: true, name: name}
	}
	best, repo := "", sc.repo
	if below(sc.stop, f.file) != "" {
		best = sc.stop
	}
	for top, r := range repos {
		if len(top) >= len(best) && below(top, f.file) != "" {
			best, repo = top, r
		}
	}
	if best != "" {
		return thingRef{repo: repo, file: true, name: below(best, f.file)}
	}
	return thingRef{repo: sc.repo, file: true, name: f.file}
}

// repositories returns the row of each repository of a project by its
// folder.
func repositories(ctx context.Context, tx *sql.Tx, project string) (map[string]int64, error) {
	rows, err := tx.QueryContext(ctx, "SELECT folder, id FROM repositories WHERE project = ?", project)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	repos := map[string]int64{}
	for rows.Next() {
		var folder string
		var id int64
		if err := rows.Scan(&folder, &id); err != nil {
			return nil, err
		}
		repos[folder] = id
	}
	return repos, rows.Err()
}

// below returns file as a path from the folder top, with / between its
// parts, or "" if it does not lie below top.
func below(top, file string) string {
	rel, err := filepath.Rel(top, file)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	return filepath.ToSlash(rel)
}

// findThing returns the row of the thing ref, or 0 if there is none. Several
// rows of repositories may be copies of one repository, joined with one name
// into one project; it looks in all of them and takes the oldest, so that
// nothing is merged when a copy joins (design.md of change 3, D3).
func findThing(ctx context.Context, tx *sql.Tx, ref thingRef) (int64, error) {
	if ref.repo == 0 {
		return 0, nil
	}
	var key int64
	err := tx.QueryRowContext(ctx, `SELECT n.id FROM nodes n WHERE n.label = ? AND n.is_file = ? AND n.title = ?
		AND n.repository_id IN (SELECT c.id FROM repositories r JOIN repositories c ON c.project = r.project AND c.name = r.name WHERE r.id = ?)
		ORDER BY n.id LIMIT 1`, Thing, ref.file, ref.name, ref.repo).Scan(&key)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return key, err
}

// thingsOf returns the row of each thing of refs, and first creates those
// that there are none of with the provenance of st; created holds these
// (requirement "Notes about the same thing meet"). New things are indexed at
// once, their words in one go, because a write can name very many.
func thingsOf(ctx context.Context, tx *sql.Tx, st stamp, refs []thingRef) (keys []int64, created map[int64]bool, err error) {
	created = map[int64]bool{}
	text := map[int64][]string{} // of the new things of each repository
	for _, ref := range refs {
		key, err := findThing(ctx, tx, ref)
		if err != nil {
			return nil, nil, err
		}
		if key == 0 {
			if key, err = insertNode(ctx, tx, st, ref.repo, Thing, ref.name, ref.file, "", st.at); err != nil {
				return nil, nil, err
			}
			hidden := hiddenText(ref.name, "", nil, nil)
			if err := addRow(ctx, tx, key, ref.name, "", "", hidden); err != nil {
				return nil, nil, err
			}
			created[key] = true
			text[ref.repo] = append(text[ref.repo], ref.name, hidden)
		}
		keys = append(keys, key)
	}
	for repo, t := range text {
		if err := addWords(ctx, tx, repo, t...); err != nil {
			return nil, nil, err
		}
	}
	return keys, created, nil
}
