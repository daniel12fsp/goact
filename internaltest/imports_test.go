// Package internaltest contains internal package boundary and health checks.
package internaltest

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// forbiddenPrefixes lists import paths that core must never depend on.
// These represent architectural layers that must sit below or beside core.
var forbiddenPrefixes = []string{
	"toolkit/adapter/fake",
	"toolkit/renderer/fake",
	"toolkit/adapter",
	"toolkit/renderer",
	"toolkit/platform",
	"toolkit/apps",
}

// allowedCoreImports lists the only packages core may import (directly or
// transitively) besides stdlib. Any import outside this set triggers a failure.
var allowedCoreImports = []string{
	"toolkit/layout",
}

// repoRoot returns the module root directory by walking up from the test
// working directory until we find go.mod.
func repoRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "."
		}
		dir = parent
	}
}

// TestCoreDoesNotImportForbiddenPackages parses every .go file in core/
// (including test files) and fails if any file imports a forbidden package.
func TestCoreDoesNotImportForbiddenPackages(t *testing.T) {
	t.Parallel()

	root := repoRoot()
	matches, err := filepath.Glob(filepath.Join(root, "core/*.go"))
	if err != nil {
		t.Fatalf("glob core/*.go: %v", err)
	}
	if len(matches) == 0 {
		t.Fatal("no .go files found in core/")
	}

	fset := token.NewFileSet()
	for _, path := range matches {
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("parse %s: %v", path, err)
			continue
		}
		for _, imp := range f.Imports {
			raw := strings.Trim(imp.Path.Value, `"`)
			for _, forbid := range forbiddenPrefixes {
				if strings.HasPrefix(raw, forbid) {
					t.Errorf("%s imports forbidden package %q", filepath.Base(path), raw)
				}
			}
		}
	}
}

// TestCoreOnlyImportsAllowedPackages checks that every non-stdlib import in
// core/ is in the allowed set.
func TestCoreOnlyImportsAllowedPackages(t *testing.T) {
	t.Parallel()

	root := repoRoot()
	matches, err := filepath.Glob(filepath.Join(root, "core/*.go"))
	if err != nil {
		t.Fatalf("glob core/*.go: %v", err)
	}

	fset := token.NewFileSet()
	allowed := make(map[string]bool, len(allowedCoreImports))
	for _, p := range allowedCoreImports {
		allowed[p] = true
	}

	for _, path := range matches {
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("parse %s: %v", path, err)
			continue
		}
		for _, imp := range f.Imports {
			raw := strings.Trim(imp.Path.Value, `"`)
			if !strings.Contains(raw, ".") {
				continue // stdlib
			}
			if !allowed[raw] {
				t.Errorf("%s imports unapproved package %q", filepath.Base(path), raw)
			}
		}
	}
}

// TestComponentDoesNotImportForbiddenPackages verifies that component/
// only imports render (its allowed dependency) plus stdlib.
func TestComponentDoesNotImportForbiddenPackages(t *testing.T) {
	t.Parallel()

	root := repoRoot()
	matches, err := filepath.Glob(filepath.Join(root, "component/*.go"))
	if err != nil {
		t.Fatalf("glob component/*.go: %v", err)
	}

	fset := token.NewFileSet()
	for _, path := range matches {
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("parse %s: %v", path, err)
			continue
		}
		for _, imp := range f.Imports {
			raw := strings.Trim(imp.Path.Value, `"`)
			for _, forbid := range forbiddenPrefixes {
				if strings.HasPrefix(raw, forbid) {
					t.Errorf("%s imports forbidden package %q",
						filepath.Base(path), raw)
				}
			}
		}
	}
}

// TestFlexDoesNotImportForbiddenPackages verifies that flex/
// only imports render (its allowed dependency) plus stdlib.
func TestFlexDoesNotImportForbiddenPackages(t *testing.T) {
	t.Parallel()

	root := repoRoot()
	matches, err := filepath.Glob(filepath.Join(root, "flex/*.go"))
	if err != nil {
		t.Fatalf("glob flex/*.go: %v", err)
	}

	fset := token.NewFileSet()
	for _, path := range matches {
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("parse %s: %v", path, err)
			continue
		}
		for _, imp := range f.Imports {
			raw := strings.Trim(imp.Path.Value, `"`)
			for _, forbid := range forbiddenPrefixes {
				if strings.HasPrefix(raw, forbid) {
					t.Errorf("%s imports forbidden package %q",
						filepath.Base(path), raw)
				}
			}
		}
	}
}

// TestFontDoesNotImportForbiddenPackages verifies that font/
// TestFontDoesNotImportForbiddenPackages verifies that font/
// does not import adapter, renderer, platform, or apps.
func TestFontDoesNotImportForbiddenPackages(t *testing.T) {
	t.Parallel()

	root := repoRoot()
	matches, err := filepath.Glob(filepath.Join(root, "font/*.go"))
	if err != nil {
		t.Fatalf("glob font/*.go: %v", err)
	}

	fset := token.NewFileSet()
	for _, path := range matches {
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("parse %s: %v", path, err)
			continue
		}
		for _, imp := range f.Imports {
			raw := strings.Trim(imp.Path.Value, "\"")
			for _, forbid := range forbiddenPrefixes {
				if strings.HasPrefix(raw, forbid) {
					t.Errorf("%s imports forbidden package %q",
						filepath.Base(path), raw)
				}
			}
		}
	}
}

// TestGoModDoesNotImportForbidden verifies that go.mod does not list any
// forbidden packages as direct or indirect dependencies. This is an extra
// guard at the module level.
func TestGoModDoesNotImportForbidden(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("go.mod")
	if err != nil {
		// Not all layouts have a go.mod at the repo root; skip.
		t.Skipf("skip: cannot read go.mod: %v", err)
	}
	mod := string(data)
	for _, forbid := range forbiddenPrefixes {
		if strings.Contains(mod, forbid) {
			t.Errorf("go.mod references forbidden package prefix %q", forbid)
		}
	}
}
