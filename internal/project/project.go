package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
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
	r, err := Recognise(folder)
	if err != nil {
		return "", invalid("folder cannot be used: %v", err)
	}
	return r, nil
}

// join puts the repository of folder into project, under the name as, or
// the name of its folder when as is empty (requirements "One command puts a
// repository into a project" and "A repository's name is unique in its
// project"). A project that holds a "/" is a folder and means the project of
// that folder.
func join(ctx context.Context, db *sql.DB, folder, project, as string) (Joined, error) {
	r, err := repo(folder)
	if err != nil {
		return Joined{}, err
	}
	if project == "" {
		return Joined{}, invalid("project is missing: give the name of a project, or the folder of a repository in it")
	}
	target := ""
	if strings.Contains(project, "/") {
		if target, err = Recognise(project); err != nil {
			return Joined{}, unknown(project)
		}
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
	if target != "" {
		var p string
		err := tx.QueryRowContext(ctx, "SELECT project FROM repositories WHERE folder = ?", target).Scan(&p)
		if errors.Is(err, sql.ErrNoRows) {
			return Joined{}, unknown(project)
		}
		if err != nil {
			return Joined{}, err
		}
		project = p
	}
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
	if _, err := tx.ExecContext(ctx, `INSERT INTO repositories (folder, project, name) VALUES (?, ?, ?)
		ON CONFLICT (folder) DO UPDATE SET project = excluded.project, name = excluded.name`, r, project, name); err != nil {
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
// repository is a project of its own until it joins one"). Others that
// joined the project of that name keep each other's company (ADR 0029).
func leave(ctx context.Context, db *sql.DB, folder string) (Left, error) {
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
	if errors.Is(err, sql.ErrNoRows) {
		return own, nil // a project of its own already; nothing to change
	}
	if err != nil {
		return Left{}, err
	}
	stay, err := list(ctx, tx, project)
	if err != nil {
		return Left{}, err
	}
	stay = slices.DeleteFunc(stay, func(s Repository) bool { return s.Folder == r })
	if project == r && len(stay) == 0 {
		return own, nil // alone already; nothing to change
	}
	if _, err := tx.ExecContext(ctx, "UPDATE repositories SET project = ?, name = ? WHERE folder = ?",
		own.Project, own.Repositories[0].Name, r); err != nil {
		return Left{}, err
	}
	if err := vacate(ctx, tx, r); err != nil {
		return Left{}, err
	}
	if len(stay) > 0 { // vacate may have renamed their project
		if err := tx.QueryRowContext(ctx, "SELECT project FROM repositories WHERE folder = ?", stay[0].Folder).Scan(&project); err != nil {
			return Left{}, err
		}
	}
	return Left{Project: project, Left: true, Repositories: stay}, tx.Commit()
}

// vacate leaves the project that is named by folder to the repository of
// that folder. The others in it stay together, and their project takes the
// folder of one of them as its name, which is vacated first. That ends,
// because the repository that leaves has its own project already, so no
// folder comes up twice.
func vacate(ctx context.Context, tx *sql.Tx, folder string) error {
	var next string
	err := tx.QueryRowContext(ctx, "SELECT folder FROM repositories WHERE project = ? AND folder != ? ORDER BY folder", folder, folder).Scan(&next)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := vacate(ctx, tx, next); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE repositories SET project = ? WHERE project = ? AND folder != ?", next, folder, folder)
	return err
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

// unknown refuses a project value that names a folder the hub does not know
// (requirement "One command puts a repository into a project", scenario
// "Unknown folder").
func unknown(folder string) error {
	return &refusal{http.StatusNotFound, fmt.Sprintf(
		"The hub knows no repository at %s, so it cannot tell which project you mean. Nothing was changed. "+
			"Check the folder, or give the name of the project.", folder)}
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
