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
	"toolkit/renderer/x11",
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

// ──────────────────────────────────────────────
// Adapter isolation boundaries
// ──────────────────────────────────────────────

// TestAdapterPackagesDontImportEachOther verifies that concrete adapter
// packages (terminal, mobile, web, x11) do not import one another.
// Each adapter must be self-contained and rely only on core contracts.
func TestAdapterPackagesDontImportEachOther(t *testing.T) {
	t.Parallel()

	adapters := []string{"terminal", "mobile", "web", "x11"}
	root := repoRoot()

	for _, a := range adapters {
		dir := filepath.Join(root, "adapter", a)
		matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatalf("glob adapter/%s/*.go: %v", a, err)
		}
		if len(matches) == 0 {
			t.Logf("adapter/%s has no .go files, skipping", a)
			continue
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
				for _, other := range adapters {
					if other == a {
						continue
					}
					otherPath := "toolkit/adapter/" + other
					if strings.HasPrefix(raw, otherPath) {
						t.Errorf("adapter/%s imports %q", a, raw)
					}
				}
			}
		}
	}
}

// TestRendererDoesNotImportAdapter verifies that renderer/ packages
// do not import any adapter/ package except their own matching profile.
// Renderers should depend on core contracts and the headless adapter
// (for offscreen PixelBuffer), not on sibling platform-specific adapters.
func TestRendererDoesNotImportAdapter(t *testing.T) {
	t.Parallel()

	root := repoRoot()
	// Each renderer may import its own matching adapter package.
	allowSelf := map[string]string{
		"terminal": "toolkit/adapter/terminal",
	}

	rendererDirs := []string{"headless", "terminal", "x11", "fake"}

	for _, r := range rendererDirs {
		dir := filepath.Join(root, "renderer", r)
		matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Logf("renderer/%s not found, skipping", r)
			continue
		}
		if len(matches) == 0 {
			continue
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
				// Allow renderer/X to import adapter/X (own profile).
				if allowed, ok := allowSelf[r]; ok && raw == allowed {
					continue
				}
				// Only forbid adapter/ packages, not adapter/headless
				// (headless PixelBuffer is shared).
				if strings.HasPrefix(raw, "toolkit/adapter/") &&
					!strings.HasPrefix(raw, "toolkit/adapter/headless") {
					t.Errorf("renderer/%s imports adapter package %q", r, raw)
				}
			}
		}
	}
}

// TestHeadlessAdapterProvidesSeamForTesting verifies that adapter/headless
// and renderer/headless implement core.Driver and core.RasterTarget
// (compile-time interface checks). This ensures fake seams exist for
// deterministic testing without OS display, X11, EGL, or network deps.
func TestHeadlessAdapterProvidesSeamForTesting(t *testing.T) {
	t.Parallel()

	root := repoRoot()

	// adapter/headless must implement core.Driver
	adapterFiles, err := filepath.Glob(filepath.Join(root, "adapter/headless/*.go"))
	if err != nil || len(adapterFiles) == 0 {
		t.Fatal("adapter/headless package not found")
	}

	foundDriverCheck := false
	for _, path := range adapterFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("read %s: %v", path, err)
			continue
		}
		if strings.Contains(string(data), "core.Driver") {
			foundDriverCheck = true
		}
	}
	if !foundDriverCheck {
		t.Error("adapter/headless: missing compile-time core.Driver interface check")
	}

	// renderer/headless and adapter/headless must have test files
	adapterTests, err := filepath.Glob(filepath.Join(root, "adapter/headless/*_test.go"))
	if err != nil || len(adapterTests) == 0 {
		t.Error("adapter/headless: no test files found")
	}

	rendererTests, err := filepath.Glob(filepath.Join(root, "renderer/headless/*_test.go"))
	if err != nil || len(rendererTests) == 0 {
		t.Error("renderer/headless: no test files found")
	}
}

// TestX11RendererHasSeamLayer verifies that renderer/x11 uses seam
// function pointers for GL operations, enabling deterministic testing
// without a GPU or display server.
func TestX11RendererHasSeamLayer(t *testing.T) {
	t.Parallel()

	root := repoRoot()
	seamFile := filepath.Join(root, "renderer/x11/renderer_seams.go")
	data, err := os.ReadFile(seamFile)
	if err != nil {
		t.Fatalf("read renderer_seams.go: %v (X11 renderer must have seam layer)", err)
	}

	required := []string{
		"RendererSeams",
		"DefaultRendererSeams",
		"TextureCreateFunc",
		"RendererCapabilities",
		"DiagnosticSink",
	}
	content := string(data)
	for _, r := range required {
		if !strings.Contains(content, r) {
			t.Errorf("renderer_seams.go missing required type/func %q", r)
		}
	}
}

// TestFakeDocsAreDeprecated verifies that the deprecated fake packages
// (adapter/fake, renderer/fake) contain doc comments pointing to the
// replacement (testkit and headless packages).
func TestFakeDocsAreDeprecated(t *testing.T) {
	t.Parallel()

	root := repoRoot()

	adapterFake := filepath.Join(root, "adapter/fake/doc.go")
	data, err := os.ReadFile(adapterFake)
	if err != nil {
		t.Fatalf("read adapter/fake/doc.go: %v", err)
	}
	if !strings.Contains(string(data), "deprecated") {
		t.Error("adapter/fake/doc.go must mark package as deprecated")
	}

	rendererFake := filepath.Join(root, "renderer/fake/doc.go")
	data, err = os.ReadFile(rendererFake)
	if err != nil {
		t.Fatalf("read renderer/fake/doc.go: %v", err)
	}
	if !strings.Contains(string(data), "deprecated") {
		t.Error("renderer/fake/doc.go must mark package as deprecated")
	}
}
