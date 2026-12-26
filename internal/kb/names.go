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

// fileRef tidies the file path p, which may be relative to the call's
// folder, and finds the repository of the file (design.md of change 3, D3;
// requirements "File paths are tidied" and "A file's repository is found
// like a folder's"). The links of the nearest folder of the path that exists
// are followed, and the first rule that fits gives the name:
//
//  1. That folder is in a repository of the project: the path from the
//     folder where the search for that repository stopped, so that every
//     worktree gives one name.
//  2. The path lies below the folder where the call's search stopped, or
//     below the folder of a repository of the project, the longest first:
//     the path from there.
//  3. Otherwise the full path, in the call's repository.
func fileRef(ctx context.Context, tx *sql.Tx, sc scope, p string) (thingRef, error) {
	if strings.TrimSpace(p) == "" {
		return thingRef{}, invalid("a file path is empty. Nothing was saved.")
	}
	if err := checkText("file path", p); err != nil {
		return thingRef{}, err
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(sc.folder, p)
	}
	file, stands, stop, err := project.RecogniseFile(p)
	if err != nil {
		return thingRef{}, invalid("the file path %q cannot be used: %v. Nothing was saved.", p, err)
	}
	repo, ok, err := repositoryOf(ctx, tx, sc, stands)
	if err != nil {
		return thingRef{}, err
	}
	if name := below(stop, file); ok && name != "" {
		return thingRef{repo: repo, file: true, name: name}, nil
	}
	tops, err := tops(ctx, tx, sc)
	if err != nil {
		return thingRef{}, err
	}
	best := ""
	for top, r := range tops {
		if below(top, file) != "" && len(top) > len(best) {
			best, repo = top, r
		}
	}
	if best != "" {
		return thingRef{repo: repo, file: true, name: below(best, file)}, nil
	}
	return thingRef{repo: sc.repo, file: true, name: file}, nil
}

// repositoryOf returns the row of the repository for which the folder stands
// stands, and whether it is a repository of the project of sc.
func repositoryOf(ctx context.Context, tx *sql.Tx, sc scope, stands string) (int64, bool, error) {
	if stands == sc.stands {
		return sc.repo, true, nil
	}
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM repositories WHERE folder = ? AND project = ?", stands, sc.project).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return id, err == nil, err
}

// tops returns the folders below which a file's name is counted from them
// (rule 2 of fileRef), each with its repository row: where the call's search
// stopped, and the folder of every repository of the project.
func tops(ctx context.Context, tx *sql.Tx, sc scope) (map[string]int64, error) {
	tops := map[string]int64{sc.stop: sc.repo}
	rows, err := tx.QueryContext(ctx, "SELECT folder, id FROM repositories WHERE project = ?", sc.project)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var folder string
		var id int64
		if err := rows.Scan(&folder, &id); err != nil {
			return nil, err
		}
		tops[folder] = id
	}
	return tops, rows.Err()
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

// thing returns the row of the thing ref, and first creates it with the
// provenance of st if there is none; created says which (requirement "Notes
// about the same thing meet"). A new thing is indexed at once.
func thing(ctx context.Context, tx *sql.Tx, st stamp, ref thingRef) (key int64, created bool, err error) {
	key, err = findThing(ctx, tx, ref)
	if err != nil || key != 0 {
		return key, false, err
	}
	key, err = insertNode(ctx, tx, st, ref.repo, Thing, ref.name, ref.file, "", st.at)
	if err != nil {
		return 0, false, err
	}
	return key, true, reindex(ctx, tx, key)
}
