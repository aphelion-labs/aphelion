// Package adapter_test checks the adapter boundary of ADR 0013: only
// cmd/aphelion and an adapter itself may import internal/adapter/...
package adapter_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	module      = "github.com/aphelion-labs/aphelion"
	adapterRoot = module + "/internal/adapter/"
	command     = module + "/cmd/aphelion"
	// hub must import no adapter (requirement "Sessions are served as
	// unchanged feed events"); the test fails if it did not read it.
	hub = module + "/internal/hub"
	// tui must import no adapter either (requirement "The TUI reads only the
	// hub"); the test fails if it did not read it.
	tui = module + "/internal/tui"
	// kb must import no adapter either (design.md of change 3, D9); the test
	// fails if it did not read it.
	kb = module + "/internal/kb"
	// mcp must import no adapter either (requirement "The tools reach the
	// hub only"; design.md of change 7, D9); the test fails if it did not
	// read it.
	mcp = module + "/internal/mcp"
	// moduleDir is the module root relative to this package's directory,
	// where go test runs the test.
	moduleDir = "../.."
)

// TestOnlyCommandImportsAdapters fails if any package other than cmd/aphelion
// and the adapter itself imports an adapter package, in its code or its tests
// (ADR 0013, Confirmation). Checking every direct import covers transitive
// ones too, because any chain to an adapter has a direct importer.
//
// It reads the source files itself rather than running go list, so go test's
// result cache notices a new import and reruns the test.
func TestOnlyCommandImportsAdapters(t *testing.T) {
	checked := map[string]bool{}
	err := filepath.WalkDir(moduleDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			// The go command ignores these directories too.
			if p != moduleDir && (name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") {
			return nil
		}
		rel, err := filepath.Rel(moduleDir, filepath.Dir(p))
		if err != nil {
			return err
		}
		pkg := path.Join(module, filepath.ToSlash(rel))
		if pkg == command {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		checked[pkg] = true
		own, _ := adapterOf(pkg)
		for _, imp := range f.Imports {
			dep, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if a, ok := adapterOf(dep); ok && a != own {
				t.Errorf("%s imports adapter package %s; only %s and the adapter itself may (ADR 0013)", p, dep, command)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range []string{hub, tui, kb, mcp} {
		if !checked[pkg] {
			t.Errorf("did not read the Go files of %s", pkg)
		}
	}
}

// adapterOf returns the adapter that pkg belongs to, e.g. "claudecode" for
// .../internal/adapter/claudecode/sub, and whether pkg is in an adapter.
func adapterOf(pkg string) (string, bool) {
	rest, ok := strings.CutPrefix(pkg, adapterRoot)
	if !ok {
		return "", false
	}
	name, _, _ := strings.Cut(rest, "/")
	return name, true
}
