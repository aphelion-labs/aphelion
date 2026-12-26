package project

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"path/filepath"
	"reflect"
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

func (s shop) join(t *testing.T, folder, project, as string) Joined {
	t.Helper()
	j, err := join(context.Background(), s.db, folder, project, as)
	if err != nil {
		t.Fatalf("join %s %s --as %q: %v", folder, project, as, err)
	}
	return j
}

func (s shop) leave(t *testing.T, folder string) Left {
	t.Helper()
	l, err := leave(context.Background(), s.db, folder)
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
	_, err := join(context.Background(), s.db, second, "shop", "")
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

// A project value with a "/" means the project of that folder; a folder the
// hub does not know is refused and nothing changes (scenario "Unknown
// folder").
func TestJoinByFolder(t *testing.T) {
	s := newShop(t)
	s.join(t, s.web, "shop", "")
	got := s.join(t, s.api, s.web, "")
	if got.Project != "shop" || got.Created || len(got.Repositories) != 2 {
		t.Errorf("join by folder: %+v, want shop with 2 repositories", got)
	}
	before := rows(t, s.db)
	other := mkdir(t, filepath.Join(s.root, "other"))
	for _, folder := range []string{filepath.Join(s.root, "shpo"), other} {
		_, err := join(context.Background(), s.db, other, folder, "")
		refused(t, err, http.StatusNotFound, folder, "Nothing was changed")
	}
	if after := rows(t, s.db); !reflect.DeepEqual(after, before) {
		t.Errorf("rows %q, want them unchanged %q", after, before)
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

// After leave a repository is alone in its project, also when others joined
// the project that is named by its folder. Those stay together, under the
// folder of one of them (requirements "A repository can leave its project"
// and "A repository is a project of its own until it joins one"; ADR 0029).
func TestLeaveIsAlone(t *testing.T) {
	// own makes each folder known to the hub as a project of its own.
	own := func(t *testing.T, s shop, folders ...string) {
		for _, f := range folders {
			s.join(t, f, "shop", "")
			s.leave(t, f)
		}
	}
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, s shop, app string)
		want  func(s shop, app string) (Left, []string)
	}{
		{
			name: "others joined it",
			setup: func(t *testing.T, s shop, app string) {
				own(t, s, s.web)
				s.join(t, s.api, s.web, "")
				s.join(t, app, s.web, "")
			},
			want: func(s shop, app string) (Left, []string) {
				return Left{Project: app, Left: true, Repositories: []Repository{{"app", app}, {"shop-api", s.api}}},
					[]string{app + " " + app + " app", s.api + " " + app + " shop-api", s.web + " " + s.web + " shop-web"}
			},
		},
		{
			name: "others joined it before it moved to another project",
			setup: func(t *testing.T, s shop, app string) {
				own(t, s, s.web)
				s.join(t, s.api, s.web, "")
				s.join(t, s.web, "shop", "")
				s.join(t, app, "shop", "")
			},
			want: func(s shop, app string) (Left, []string) {
				return Left{Project: "shop", Left: true, Repositories: []Repository{{"app", app}}},
					[]string{app + " shop app", s.api + " " + s.api + " shop-api", s.web + " " + s.web + " shop-web"}
			},
		},
		{
			// shop-web and app share the project named by shop-api's folder,
			// and shop-api is in the one named by shop-web's.
			name: "the projects are named by each other's folders",
			setup: func(t *testing.T, s shop, app string) {
				own(t, s, s.web, s.api)
				s.join(t, app, s.api, "")
				s.join(t, s.api, s.web, "")
				s.join(t, s.web, app, "")
			},
			want: func(s shop, app string) (Left, []string) {
				return Left{Project: app, Left: true, Repositories: []Repository{{"app", app}}},
					[]string{app + " " + app + " app", s.api + " " + s.api + " shop-api", s.web + " " + s.web + " shop-web"}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newShop(t)
			app := mkdir(t, filepath.Join(s.root, "app"))
			tc.setup(t, s, app)
			want, wantRows := tc.want(s, app)
			if got := s.leave(t, s.web); !reflect.DeepEqual(got, want) {
				t.Errorf("leave %+v, want %+v", got, want)
			}
			if got := rows(t, s.db); !reflect.DeepEqual(got, wantRows) {
				t.Errorf("rows %q, want %q", got, wantRows)
			}
			if again := s.leave(t, s.web); again.Left || len(again.Repositories) != 1 {
				t.Errorf("leave again %+v, want a project of its own", again)
			}
		})
	}
}

// Invalid input is refused with 400.
func TestInvalidInput(t *testing.T) {
	s := newShop(t)
	for _, tc := range []struct{ folder, project string }{
		{"", "shop"},
		{"shop-web", "shop"},
		{filepath.Join(s.root, "missing"), "shop"},
		{s.web, ""},
	} {
		_, err := join(context.Background(), s.db, tc.folder, tc.project, "")
		refused(t, err, http.StatusBadRequest)
	}
	_, err := leave(context.Background(), s.db, "shop-web")
	refused(t, err, http.StatusBadRequest)
}

// A project is still there after the daemon starts again (scenario "Data
// survives a restart").
func TestProjectSurvivesReopen(t *testing.T) {
	root := realPath(t, t.TempDir())
	path := filepath.Join(root, "data", "hub.db")
	web, api := mkdir(t, filepath.Join(root, "shop-web")), mkdir(t, filepath.Join(root, "shop-api"))
	d, db := openDB(t, path)
	if _, err := join(context.Background(), db, web, "shop", ""); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	d, db = openDB(t, path)
	defer func() { _ = d.Close() }()
	got, err := join(context.Background(), db, api, "shop", "")
	if err != nil {
		t.Fatal(err)
	}
	if want := []Repository{{"shop-api", api}, {"shop-web", web}}; got.Created || !reflect.DeepEqual(got.Repositories, want) {
		t.Errorf("join after a reopen %+v, want shop joined with %+v", got, want)
	}
}
