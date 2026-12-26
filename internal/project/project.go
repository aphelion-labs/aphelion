package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
)

// Repository is one repository of a project: its name in the project and
// its main working folder.
type Repository struct {
	Name   string `json:"name"`
	Folder string `json:"folder"`
}

// Joined is the answer to POST /projects/join: the project, whether the
// call created it, and its repositories sorted by name.
type Joined struct {
	Project      string       `json:"project"`
	Created      bool         `json:"created"`
	Repositories []Repository `json:"repositories"`
}

// Left is the answer to POST /projects/leave. When the repository left a
// project, Left is true and Project is that project with the repositories it
// still holds. When it was a project of its own already, Left is false,
// nothing changed, and Project is that project of its own.
type Left struct {
	Project      string       `json:"project"`
	Left         bool         `json:"left"`
	Repositories []Repository `json:"repositories"`
}

// refusal is a call that changed nothing, with its status (design.md of
// change 98, D3).
type refusal struct {
	status int
	msg    string
}

func (r *refusal) Error() string { return r.msg }

func invalid(format string, args ...any) error {
	return &refusal{http.StatusBadRequest, fmt.Sprintf(format, args...)}
}

// repo recognises the repository of folder, the folder that a call names;
// a folder that cannot be used is invalid input.
func repo(folder string) (string, error) {
	if folder == "" {
		return "", invalid("folder is missing: give the absolute path of the folder")
	}
	r, _, err := Recognise(folder)
	if err != nil {
		return "", invalid("folder cannot be used: %v", err)
	}
	return r, nil
}

// Of returns the project of the repository for which the folder stands
// stands (Recognise), and the id of its row in repositories. A repository
// without a row is a project of its own, named by its folder as after leave,
// and has the id 0. Reading adds no row (design.md of change 3, D3).
func Of(ctx context.Context, tx *sql.Tx, stands string) (project string, id int64, err error) {
	err = tx.QueryRowContext(ctx, "SELECT project, id FROM repositories WHERE folder = ?", stands).Scan(&project, &id)
	if errors.Is(err, sql.ErrNoRows) {
		return stands, 0, nil
	}
	return project, id, err
}

// AddRepository returns the id of the row in repositories of the repository
// for which the folder stands stands, and first adds the row if there is
// none, with the values that leave gives it: the project is the folder's
// path and the name the folder's name. The first write from a repository
// calls it; join and leave keep the id (design.md of change 3, D3).
func AddRepository(ctx context.Context, tx *sql.Tx, stands string) (int64, error) {
	if _, err := tx.ExecContext(ctx, "INSERT INTO repositories (folder, project, name) VALUES (?, ?, ?) ON CONFLICT (folder) DO NOTHING",
		stands, stands, filepath.Base(stands)); err != nil {
		return 0, err
	}
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM repositories WHERE folder = ?", stands).Scan(&id)
	return id, err
}

// CheckName refuses a value that is not the name of a project, because it is
// empty or could be taken for a folder: a project is only a name, so that no
// link in a download decides which one is meant (requirement "A project is
// only a name"; ADR 0029).
func CheckName(project string) error {
	if project == "" || project == "." || project == ".." || strings.Contains(project, "/") {
		return fmt.Errorf("%q is not the name of a project. Nothing was changed. "+
			"Give a name without a /, for example: aphelion project join shop", project)
	}
	return nil
}

// join puts the repository of folder into project, under the name as, or
// the name of its folder when as is empty (requirements "One command puts a
// repository into a project" and "A repository's name is unique in its
// project").
func join(ctx context.Context, db *sql.DB, folder, project, as string, moved Moved) (Joined, error) {
	r, err := repo(folder)
	if err != nil {
		return Joined{}, err
	}
	if err := CheckName(project); err != nil {
		return Joined{}, invalid("%v", err)
	}
	name := as
	if name == "" {
		name = filepath.Base(r)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Joined{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var holder string
	err = tx.QueryRowContext(ctx, "SELECT folder FROM repositories WHERE project = ? AND name = ? AND folder != ?",
		project, name, r).Scan(&holder)
	switch {
	case err == nil && as == "":
		return Joined{}, taken(project, name, holder)
	case err != nil && !errors.Is(err, sql.ErrNoRows):
		return Joined{}, err
	}
	var held int // the repositories in the project before the call
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM repositories WHERE project = ?", project).Scan(&held); err != nil {
		return Joined{}, err
	}
	var id int64
	if err := tx.QueryRowContext(ctx, `INSERT INTO repositories (folder, project, name) VALUES (?, ?, ?)
		ON CONFLICT (folder) DO UPDATE SET project = excluded.project, name = excluded.name RETURNING id`, r, project, name).Scan(&id); err != nil {
		return Joined{}, err
	}
	if err := moved(ctx, tx, id); err != nil {
		return Joined{}, err
	}
	repos, err := list(ctx, tx, project)
	if err != nil {
		return Joined{}, err
	}
	return Joined{Project: project, Created: held == 0, Repositories: repos}, tx.Commit()
}

// leave makes the repository of folder a project of its own again: the
// project is named by its folder's full path and the repository by its
// folder's name (requirements "A repository can leave its project" and "A
// repository is a project of its own until it joins one"). It is alone there,
// because no name that join takes is a path (CheckName).
func leave(ctx context.Context, db *sql.DB, folder string, moved Moved) (Left, error) {
	r, err := repo(folder)
	if err != nil {
		return Left{}, err
	}
	own := Left{Project: r, Repositories: []Repository{{Name: filepath.Base(r), Folder: r}}}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Left{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var project string
	err = tx.QueryRowContext(ctx, "SELECT project FROM repositories WHERE folder = ?", r).Scan(&project)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && project == r) {
		return own, nil // a project of its own already; nothing to change
	}
	if err != nil {
		return Left{}, err
	}
	var id int64
	if err := tx.QueryRowContext(ctx, "UPDATE repositories SET project = ?, name = ? WHERE folder = ? RETURNING id",
		own.Project, own.Repositories[0].Name, r).Scan(&id); err != nil {
		return Left{}, err
	}
	if err := moved(ctx, tx, id); err != nil {
		return Left{}, err
	}
	repos, err := list(ctx, tx, project)
	if err != nil {
		return Left{}, err
	}
	return Left{Project: project, Left: true, Repositories: repos}, tx.Commit()
}

// list returns the repositories of project sorted by name, then folder.
func list(ctx context.Context, tx *sql.Tx, project string) ([]Repository, error) {
	rows, err := tx.QueryContext(ctx, "SELECT name, folder FROM repositories WHERE project = ? ORDER BY name, folder", project)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	repos := []Repository{}
	for rows.Next() {
		var r Repository
		if err := rows.Scan(&r.Name, &r.Folder); err != nil {
			return nil, err
		}
		repos = append(repos, r)
	}
	return repos, rows.Err()
}

// taken refuses a name that another repository holds in the project, and
// explains --as with both of its uses (requirement "A repository's name is
// unique in its project").
func taken(project, name, holder string) error {
	return &refusal{http.StatusConflict, fmt.Sprintf(
		"The project %s already holds a repository named %s, at %s. Nothing was changed. "+
			"If this is a different repository, join with a new name: --as <name>. "+
			"If it is another copy of %s, such as a second clone or a folder that was moved, join with its name: --as %s.",
		project, name, holder, name, name)}
}
