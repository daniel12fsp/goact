package internaltest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repoRootFind returns the module root directory by walking up from the test
// working directory until finding go.mod.
func repoRootFind() string {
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

// TestExportedTypesAndFuncsHaveDocComments checks that every exported type
// and function in non-test files has a doc comment.
//
// Test files (*_test.go) and doc.go are skipped. Constants and variables
// are not checked because they are conventionally documented via their
// type or package comment.
func TestExportedTypesAndFuncsHaveDocComments(t *testing.T) {
	t.Parallel()

	root := repoRootFind()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read repo root %s: %v", root, err)
	}

	// Skip adapter/apps/app-like dirs — they have minimal public API.
	skip := map[string]bool{
		"adapter": true, "apps": true, "testkit": true, "theme": true,
		"internaltest": true, "spec": true,
		"renderer": true, "dsl": true,
	}

	for _, e := range entries {
		if !e.IsDir() || skip[e.Name()] {
			continue
		}
		dir := e.Name()
		// Only check dirs that look like Go packages.
		pat := filepath.Join(root, dir, "*.go")
		matches, err := filepath.Glob(pat)
		if err != nil || len(matches) == 0 {
			continue
		}

		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			checkExports(t, root, matches)
		})
	}
}

func checkExports(t *testing.T, root string, files []string) {
	fset := token.NewFileSet()

	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") || filepath.Base(path) == "doc.go" {
			continue
		}

		f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			t.Errorf("parse %s: %v", rel(root, path), err)
			continue
		}

		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				// Only check type declarations.
				if d.Tok != token.TYPE {
					continue
				}
				if d.Doc != nil {
					continue // block-level doc is sufficient
				}
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || ts.Name == nil || !ts.Name.IsExported() {
						continue
					}
					if ts.Doc == nil {
						t.Errorf("%s: exported type %s has no doc comment",
							rel(root, path), ts.Name.Name)
					}
				}

			case *ast.FuncDecl:
				if d.Name == nil || !d.Name.IsExported() {
					continue
				}
				// Skip methods — they are documented via their type.
				if d.Recv != nil && len(d.Recv.List) > 0 {
					continue
				}
				// Example functions don't need doc comments.
				if strings.HasPrefix(d.Name.Name, "Example") {
					continue
				}
				if d.Doc == nil {
					t.Errorf("%s: exported func %s has no doc comment",
						rel(root, path), d.Name.Name)
				}
			}
		}
	}
}

func rel(root, abs string) string {
	r, err := filepath.Rel(root, abs)
	if err != nil {
		return abs
	}
	return r
}
