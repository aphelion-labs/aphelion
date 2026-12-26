package project

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/hubdb"
)

// openDB opens the hub's database at path and fails the test if it is off.
func openDB(t *testing.T, path string) (*hubdb.DB, *sql.DB) {
	t.Helper()
	d := hubdb.Open(path)
	db, err := d.SQL()
	if err != nil {
		t.Fatal(err)
	}
	return d, db
}

// shop is a folder with a frontend and a backend without git, and the
// hub's database.
type shop struct {
	root, web, api string
	db             *sql.DB
}

func newShop(t *testing.T) shop {
	t.Helper()
	root := realPath(t, t.TempDir())
	d, db := openDB(t, filepath.Join(root, "data", "hub.db"))
	t.Cleanup(func() { _ = d.Close() })
	return shop{
		root: root, db: db,
		web: mkdir(t, filepath.Join(root, "shop-web")),
		api: mkdir(t, filepath.Join(root, "shop-api")),
	}
}

// still is told that a repository moved and does nothing.
func still(context.Context, *sql.Tx, int64) error { return nil }

func (s shop) join(t *testing.T, folder, project, as string) Joined {
	t.Helper()
	j, err := join(context.Background(), s.db, folder, project, as, still)
	if err != nil {
		t.Fatalf("join %s %s --as %q: %v", folder, project, as, err)
	}
	return j
}

func (s shop) leave(t *testing.T, folder string) Left {
	t.Helper()
	l, err := leave(context.Background(), s.db, folder, still)
	if err != nil {
		t.Fatalf("leave %s: %v", folder, err)
	}
	return l
}

// rows returns every row of the table as "folder project name", sorted.
func rows(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rs, err := db.Query("SELECT folder, project, name FROM repositories ORDER BY folder")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rs.Close() }()
	var out []string
	for rs.Next() {
		var f, p, n string
		if err := rs.Scan(&f, &p, &n); err != nil {
			t.Fatal(err)
		}
		out = append(out, f+" "+p+" "+n)
	}
	if err := rs.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// refused checks that err is a refusal with status whose message holds
// each of want.
func refused(t *testing.T, err error, status int, want ...string) {
	t.Helper()
	var ref *refusal
	if !errors.As(err, &ref) || ref.status != status {
		t.Fatalf("error %v, want a refusal with status %d", err, status)
	}
	for _, w := range want {
		if !strings.Contains(ref.msg, w) {
			t.Errorf("message %q does not say %q", ref.msg, w)
		}
	}
}

// The first join creates the project, the second joins it, and each answer
// lists the repositories sorted by name (requirement "One command puts a
// repository into a project", scenario "Frontend and backend"; AC3).
func TestJoinCreatesThenJoins(t *testing.T) {
	s := newShop(t)
	got := s.join(t, s.web, "shop", "")
	want := Joined{Project: "shop", Created: true, Repositories: []Repository{{"shop-web", s.web}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("first join %+v, want %+v", got, want)
	}
	got = s.join(t, s.api, "shop", "")
	want = Joined{Project: "shop", Repositories: []Repository{{"shop-api", s.api}, {"shop-web", s.web}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("second join %+v, want %+v", got, want)
	}
}

// A subfolder joins its whole repository, and leaving in a worktree takes
// the repository out again (scenario "Subfolder and worktree").
func TestJoinSubfolderLeaveWorktree(t *testing.T) {
	hermetic(t)
	s := newShop(t)
	web := newRepo(t, filepath.Join(s.root, "web"))
	src := mkdir(t, filepath.Join(web, "src"))
	gitIn(t, web, "worktree", "add", "-q", filepath.Join(s.root, "web-fix"))

	got := s.join(t, src, "shop", "")
	if want := []Repository{{"web", web}}; !reflect.DeepEqual(got.Repositories, want) {
		t.Errorf("join in a subfolder: %+v, want %+v", got.Repositories, want)
	}
	if l := s.leave(t, filepath.Join(s.root, "web-fix")); !l.Left || l.Project != "shop" || len(l.Repositories) != 0 {
		t.Errorf("leave in a worktree: %+v, want shop left with no repositories", l)
	}
	if want := []string{web + " " + web + " web"}; !reflect.DeepEqual(rows(t, s.db), want) {
		t.Errorf("rows %q, want %q", rows(t, s.db), want)
	}
}

// Only the join that puts the first repository into a project creates it
// (requirement "One command puts a repository into a project").
func TestJoinAgain(t *testing.T) {
	s := newShop(t)
	s.join(t, s.web, "shop", "")
	if again := s.join(t, s.web, "shop", ""); again.Created {
		t.Errorf("joining again: %+v, want the project not created again", again)
	}
}

// A name that another repository holds in the project is refused with --as
// and both of its uses, and nothing changes (scenario "Name already taken").
func TestJoinNameTaken(t *testing.T) {
	s := newShop(t)
	first := mkdir(t, filepath.Join(s.root, "a", "app"))
	second := mkdir(t, filepath.Join(s.root, "b", "app"))
	s.join(t, first, "shop", "")
	before := rows(t, s.db)
	_, err := join(context.Background(), s.db, second, "shop", "", still)
	refused(t, err, http.StatusConflict, "shop", "app", first, "Nothing was changed", "--as <name>",
		"second clone", "moved", "--as app")
	if after := rows(t, s.db); !reflect.DeepEqual(after, before) {
		t.Errorf("rows %q, want them unchanged %q", after, before)
	}
}

// --as gives a different repository a new name, or makes a folder a copy
// of the repository with that name (scenario "Moved folder").
func TestJoinAs(t *testing.T) {
	s := newShop(t)
	first := mkdir(t, filepath.Join(s.root, "a", "app"))
	second := mkdir(t, filepath.Join(s.root, "b", "app"))
	moved := mkdir(t, filepath.Join(s.root, "moved", "api"))
	s.join(t, first, "shop", "")

	got := s.join(t, second, "shop", "app-2")
	if want := []Repository{{"app", first}, {"app-2", second}}; !reflect.DeepEqual(got.Repositories, want) {
		t.Errorf("--as app-2: %+v, want %+v", got.Repositories, want)
	}
	s.join(t, s.api, "shop", "")
	got = s.join(t, moved, "shop", "shop-api")
	want := []Repository{{"app", first}, {"app-2", second}, {"shop-api", moved}, {"shop-api", s.api}}
	if !reflect.DeepEqual(got.Repositories, want) {
		t.Errorf("--as shop-api: %+v, want %+v", got.Repositories, want)
	}
}

// A project is only a name. A value that could be taken for a folder is
// refused with the right form, so neither a link in a download nor a slip
// such as "join .." puts repositories together, and nobody can join the
// project of a repository that is alone, which has its folder's path as its
// name (requirement "A project is only a name").
func TestJoinRefusesPaths(t *testing.T) {
	s := newShop(t)
	s.join(t, s.web, "shop", "")
	s.leave(t, s.web)
	before := rows(t, s.db)
	for _, name := range []string{"", ".", "..", "/", s.web, "../shop-web", "./workspace", "shop/", "a/b"} {
		_, err := join(context.Background(), s.db, s.api, name, "", still)
		refused(t, err, http.StatusBadRequest, strconv.Quote(name), "aphelion project join shop", "Nothing was changed")
	}
	if after := rows(t, s.db); !reflect.DeepEqual(after, before) {
		t.Errorf("rows %q, want them unchanged %q", after, before)
	}
	for _, name := range []string{"...", ".shop", "shop-web", "my shop"} {
		if got := s.join(t, s.api, name, ""); got.Project != name {
			t.Errorf("join %q: %+v", name, got)
		}
	}
}

// Leaving makes the repository a project of its own again; leaving one
// that is a project of its own changes nothing (requirement "A repository
// can leave its project"; AC5).
func TestLeave(t *testing.T) {
	s := newShop(t)
	s.join(t, s.web, "shop", "")
	s.join(t, s.api, "shop", "backend")
	got := s.leave(t, s.api)
	want := Left{Project: "shop", Left: true, Repositories: []Repository{{"shop-web", s.web}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("leave %+v, want %+v", got, want)
	}
	wantRows := []string{s.api + " " + s.api + " shop-api", s.web + " shop shop-web"}
	if !reflect.DeepEqual(rows(t, s.db), wantRows) {
		t.Errorf("rows %q, want %q", rows(t, s.db), wantRows)
	}
	again := s.leave(t, s.api)
	if wantOwn := (Left{Project: s.api, Repositories: []Repository{{"shop-api", s.api}}}); !reflect.DeepEqual(again, wantOwn) {
		t.Errorf("leave again %+v, want %+v", again, wantOwn)
	}
	never := mkdir(t, filepath.Join(s.root, "notes"))
	if l := s.leave(t, never); l.Left || l.Project != never {
		t.Errorf("leave a folder that never joined: %+v, want a project of its own", l)
	}
	if !reflect.DeepEqual(rows(t, s.db), wantRows) {
		t.Errorf("rows %q after leaving again, want %q", rows(t, s.db), wantRows)
	}
}

// inTx runs f in a transaction of db, and commits it when keep is true.
func inTx(t *testing.T, db *sql.DB, keep bool, f func(tx *sql.Tx)) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	f(tx)
	if keep {
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
}

// wantOf checks the project and row id that Of gives for stands.
func wantOf(t *testing.T, db *sql.DB, stands, project string, id int64) {
	t.Helper()
	inTx(t, db, false, func(tx *sql.Tx) {
		p, got, err := Of(context.Background(), tx, stands)
		if err != nil || p != project || got != id {
			t.Errorf("Of(%s) = %q, %d, %v, want %q, %d", stands, p, got, err, project, id)
		}
	})
}

// A repository is a project of its own until it joins one, and reading adds
// no row. The first write adds the row with the values that leave gives it,
// later writes find the same row, and join and leave keep its id, so its
// notes come along (design.md of change 3, D3; requirement "Notes come along
// when their repository joins or leaves a project").
func TestOfAndAddRepository(t *testing.T) {
	hermetic(t)
	s := newShop(t)
	web := newRepo(t, filepath.Join(s.root, "web"))
	gitIn(t, web, "worktree", "add", "-q", filepath.Join(s.root, "web-fix"))
	ctx := context.Background()

	wantOf(t, s.db, web, web, 0)
	if got := rows(t, s.db); got != nil {
		t.Errorf("rows %q after reading, want none", got)
	}
	inTx(t, s.db, false, func(tx *sql.Tx) { // a write that fails adds nothing
		if _, err := AddRepository(ctx, tx, web); err != nil {
			t.Fatal(err)
		}
	})
	if got := rows(t, s.db); got != nil {
		t.Errorf("rows %q after a write that was undone, want none", got)
	}

	var id int64
	inTx(t, s.db, true, func(tx *sql.Tx) {
		var err error
		if id, err = AddRepository(ctx, tx, web); err != nil || id == 0 {
			t.Fatalf("AddRepository(%s) = %d, %v", web, id, err)
		}
		if again, err := AddRepository(ctx, tx, web); err != nil || again != id {
			t.Errorf("AddRepository(%s) again = %d, %v, want %d", web, again, err, id)
		}
	})
	if want := []string{web + " " + web + " web"}; !reflect.DeepEqual(rows(t, s.db), want) {
		t.Errorf("rows %q, want %q", rows(t, s.db), want)
	}
	wantOf(t, s.db, web, web, id)

	// A worktree stands for the main folder, and so finds its project.
	s.join(t, filepath.Join(s.root, "web-fix"), "shop", "")
	if stands := recognise(t, filepath.Join(s.root, "web-fix")); stands != web {
		t.Fatalf("worktree stands for %s, want %s", stands, web)
	}
	wantOf(t, s.db, web, "shop", id)
	s.leave(t, web)
	wantOf(t, s.db, web, web, id)
	s.join(t, web, "shop", "frontend")
	wantOf(t, s.db, web, "shop", id)
}

// Invalid input is refused with 400.
func TestInvalidInput(t *testing.T) {
	s := newShop(t)
	for _, tc := range []struct{ folder, project string }{
		{"", "shop"},
		{"shop-web", "shop"},
		{filepath.Join(s.root, "missing"), "shop"},
	} {
		_, err := join(context.Background(), s.db, tc.folder, tc.project, "", still)
		refused(t, err, http.StatusBadRequest)
	}
	_, err := leave(context.Background(), s.db, "shop-web", still)
	refused(t, err, http.StatusBadRequest)
}

// A project is still there after the daemon starts again (scenario "Data
// survives a restart").
func TestProjectSurvivesReopen(t *testing.T) {
	root := realPath(t, t.TempDir())
	path := filepath.Join(root, "data", "hub.db")
	web, api := mkdir(t, filepath.Join(root, "shop-web")), mkdir(t, filepath.Join(root, "shop-api"))
	d, db := openDB(t, path)
	if _, err := join(context.Background(), db, web, "shop", "", still); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	d, db = openDB(t, path)
	defer func() { _ = d.Close() }()
	got, err := join(context.Background(), db, api, "shop", "", still)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Repository{{"shop-api", api}, {"shop-web", web}}; got.Created || !reflect.DeepEqual(got.Repositories, want) {
		t.Errorf("join after a reopen %+v, want shop joined with %+v", got, want)
	}
}

// Join and leave tell in their transaction which row moved, and a failure
// there leaves the repository where it was (design.md of change 3, D5).
func TestMoved(t *testing.T) {
	s := newShop(t)
	s.join(t, s.api, "shop", "")
	row := func() (id int64, project string) {
		t.Helper()
		if err := s.db.QueryRow("SELECT id, project FROM repositories WHERE folder = ?", s.api).Scan(&id, &project); err != nil {
			t.Fatal(err)
		}
		return id, project
	}
	want, _ := row()
	fails := errors.New("the notes cannot follow")
	for name, call := range map[string]func(Moved) error{
		"join": func(m Moved) error {
			_, err := join(context.Background(), s.db, s.api, "store", "", m)
			return err
		},
		"leave": func(m Moved) error {
			_, err := leave(context.Background(), s.db, s.api, m)
			return err
		},
	} {
		err := call(func(ctx context.Context, tx *sql.Tx, id int64) error {
			var project string
			if err := tx.QueryRowContext(ctx, "SELECT project FROM repositories WHERE id = ?", id).Scan(&project); err != nil {
				return err
			}
			if id != want || project == "shop" {
				t.Errorf("%s tells row %d in the project %s, want row %d after it moved", name, id, project, want)
			}
			return fails
		})
		if !errors.Is(err, fails) {
			t.Errorf("%s: %v, want the failure of what follows", name, err)
		}
		if _, project := row(); project != "shop" {
			t.Errorf("%s that failed left the repository in %s", name, project)
		}
	}
}
