// Package toolkit_ui_test validates repo-wide import boundaries and
// architectural layering rules for the UI toolkit.
package toolkit_ui_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ──────────────────────────────────────────────
// Import boundary rules
// ──────────────────────────────────────────────

// forbiddenInPackage maps package directories to import prefixes that
// are forbidden in that package. This enforces architectural layering.
var forbiddenInPackage = map[string][]string{
	// core must never import adapters, renderers, platform, or apps
	"core": {"toolkit/adapter", "toolkit/renderer", "toolkit/platform", "toolkit/apps"},

	// command directories must import only their wiring dependencies.
	// They must NOT import renderer/x11 or adapter/x11 directly as
	// render/display logic; those are wired via interfaces. They MAY
	// import renderer/headless for snapshot helper functions.
	"apps/bar":    {},
	"apps/sample": {},

	// app subpackages must not import command packages or platform code
	"apps/bar/app":    {"toolkit/apps/bar/main", "toolkit/adapter", "toolkit/renderer"},
	"apps/sample/app": {"toolkit/apps/sample/main", "toolkit/adapter", "toolkit/renderer"},

	// component must not import adapters, renderers, or apps
	"component": {"toolkit/adapter", "toolkit/renderer", "toolkit/apps", "toolkit/platform"},

	// flex must not import adapters, renderers, or apps
	"flex": {"toolkit/adapter", "toolkit/renderer", "toolkit/apps", "toolkit/platform"},

	// render (core render contracts) must not import adapter, renderer, apps
	"render": {"toolkit/adapter", "toolkit/renderer", "toolkit/apps", "toolkit/platform"},

	// signal must not import adapters, renderers, or apps
	"signal": {"toolkit/adapter", "toolkit/renderer", "toolkit/apps", "toolkit/platform"},

	// styles must not import adapters, renderers, or apps
	"styles": {"toolkit/adapter", "toolkit/renderer", "toolkit/apps", "toolkit/platform"},

	// layout must not import adapters, renderers, or apps
	"layout": {"toolkit/adapter", "toolkit/renderer", "toolkit/apps", "toolkit/platform"},

	// font must not import adapters, renderers, or apps
	"font": {"toolkit/adapter", "toolkit/renderer", "toolkit/apps", "toolkit/platform"},

	// accessibility must not import renderer, adapter, or apps
	"accessibility": {"toolkit/renderer", "toolkit/adapter", "toolkit/apps", "toolkit/platform"},

	// plugin must not import renderer, adapter, or apps
	"plugin": {"toolkit/renderer", "toolkit/adapter/", "toolkit/apps", "toolkit/platform"},

	// input must not import renderer, adapter, or apps
	"input": {"toolkit/renderer", "toolkit/adapter", "toolkit/apps", "toolkit/platform"},

	// image must not import renderer, adapter, or apps
	"image": {"toolkit/renderer", "toolkit/adapter", "toolkit/apps", "toolkit/platform"},

	// theme must not import renderer, adapter, or apps
	"theme": {"toolkit/renderer", "toolkit/adapter", "toolkit/apps", "toolkit/platform"},

	// testkit must not import renderer or adapter packages (it provides fakes)
	"testkit": {"toolkit/adapter/", "toolkit/renderer/"},

	// headless/bar must not import command directories
	"headless/bar": {"toolkit/apps/bar/main", "toolkit/apps/sample", "toolkit/adapter/x11", "toolkit/renderer/x11"},

	// dsl must not import adapters, renderers, or apps
	"dsl": {"toolkit/adapter", "toolkit/renderer", "toolkit/apps", "toolkit/platform"},
}

// allowedCrossImports lists specific cross-package imports that are explicitly
// allowed even when they would otherwise be forbidden by the general rules.
// Format: "pkg:rawImport"
var allowedCrossImports = map[string]bool{
	// testkit uses headless adapter and renderer for snapshot operations
	"testkit:toolkit/adapter/headless":   true,
	"testkit:toolkit/renderer/headless": true,
}

// repoRootBoundary caches the project root for boundary tests.
var repoRootBoundary string

func init() {
	wd, _ := os.Getwd()
	repoRootBoundary = findProjectRoot(wd)
}

// TestImportBoundaries_NoForbiddenCrossPackageImports verifies that every
// source package follows the architectural import rules defined in
// forbiddenInPackage.
func TestImportBoundaries_NoForbiddenCrossPackageImports(t *testing.T) {
	t.Parallel()

	for pkg, forbidden := range forbiddenInPackage {
		pkgDir := filepath.Join(repoRootBoundary, pkg)
		info, err := os.Stat(pkgDir)
		if err != nil {
			// Package may not exist yet; skip.
			continue
		}
		if !info.IsDir() {
			continue
		}

		matches, err := filepath.Glob(filepath.Join(pkgDir, "*.go"))
		if err != nil || len(matches) == 0 {
			continue
		}

		fset := token.NewFileSet()
		for _, fpath := range matches {
			f, err := parser.ParseFile(fset, fpath, nil, parser.ImportsOnly)
			if err != nil {
				t.Errorf("parse %s: %v", fpath, err)
				continue
			}
			for _, imp := range f.Imports {
				raw := strings.Trim(imp.Path.Value, string('"'))
				for _, forbid := range forbidden {
					if strings.HasPrefix(raw, forbid) {
						// Check for explicit exceptions using "pkg:raw" format.
						key := pkg + ":" + raw
						if !allowedCrossImports[key] {
							t.Errorf("%s/%s imports forbidden package %q",
								pkg, filepath.Base(fpath), raw)
						}
					}
				}
			}
		}
	}
}

// TestImportBoundaries_CommandPackagesAreMainOnly verifies that apps/bar
// and apps/sample are command packages (package main).
func TestImportBoundaries_CommandPackagesAreMainOnly(t *testing.T) {
	t.Parallel()

	cmds := []string{"apps/bar", "apps/sample"}
	for _, cmd := range cmds {
		dir := filepath.Join(repoRootBoundary, cmd)
		matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(matches) == 0 {
			t.Errorf("no .go files in %s", cmd)
			continue
		}

		fset := token.NewFileSet()
		for _, fpath := range matches {
			if strings.HasSuffix(fpath, "_test.go") {
				continue // test files may use package main or package xxx_test
			}
			f, err := parser.ParseFile(fset, fpath, nil, parser.PackageClauseOnly)
			if err != nil {
				t.Errorf("parse %s: %v", fpath, err)
				continue
			}
			if f.Name.Name != "main" {
				t.Errorf("%s: package %q, want \"main\"",
					filepath.Base(fpath), f.Name.Name)
			}
		}
	}
}

// TestImportBoundaries_AdapterPackagesAreIsolated verifies that adapter
// packages do not import one another (terminal, mobile, web, x11).
func TestImportBoundaries_AdapterPackagesAreIsolated(t *testing.T) {
	t.Parallel()

	adapters := []string{"terminal", "mobile", "web", "x11", "headless"}
	for _, a := range adapters {
		dir := filepath.Join(repoRootBoundary, "adapter", a)
		matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(matches) == 0 {
			continue
		}

		fset := token.NewFileSet()
		for _, fpath := range matches {
			f, err := parser.ParseFile(fset, fpath, nil, parser.ImportsOnly)
			if err != nil {
				t.Errorf("parse %s: %v", fpath, err)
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
						// X11 adapter is allowed to import headless for PixelBuffer.
						if a == "x11" && other == "headless" {
							continue
						}
						t.Errorf("adapter/%s imports %q", a, raw)
					}
				}
			}
		}
	}
}

// TestImportBoundaries_RendererDoesNotImportOtherAdapter verifies that
// renderer packages do not import adapter packages beyond their own
// matching profile or the shared headless PixelBuffer.
func TestImportBoundaries_RendererDoesNotImportOtherAdapter(t *testing.T) {
	t.Parallel()

	renderers := []string{"headless", "terminal", "x11", "fake"}
	for _, r := range renderers {
		dir := filepath.Join(repoRootBoundary, "renderer", r)
		matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(matches) == 0 {
			continue
		}

		// Renderer/X is allowed to import adapter/X and adapter/headless.
		allowOwn := "toolkit/adapter/" + r

		fset := token.NewFileSet()
		for _, fpath := range matches {
			f, err := parser.ParseFile(fset, fpath, nil, parser.ImportsOnly)
			if err != nil {
				t.Errorf("parse %s: %v", fpath, err)
				continue
			}
			for _, imp := range f.Imports {
				raw := strings.Trim(imp.Path.Value, `"`)
				// Allow own adapter profile.
				if raw == allowOwn {
					continue
				}
				// Allow shared headless PixelBuffer.
				if raw == "toolkit/adapter/headless" {
					continue
				}
				for _, other := range renderers {
					if other == r {
						continue
					}
					otherPath := "toolkit/adapter/" + other
					if strings.HasPrefix(raw, otherPath) {
						t.Errorf("renderer/%s imports adapter %q", r, raw)
					}
				}
			}
		}
	}
}

// TestImportBoundaries_ReusableAppCodeOutsideCommandPackages verifies that
// reusable bar and sample app code lives outside command directories.
func TestImportBoundaries_ReusableAppCodeOutsideCommandPackages(t *testing.T) {
	t.Parallel()

	// Verify apps/bar/app and apps/sample/app exist and contain source files.
	reusable := []string{"apps/bar/app", "apps/sample/app"}
	for _, pkg := range reusable {
		dir := filepath.Join(repoRootBoundary, pkg)
		info, err := os.Stat(dir)
		if err != nil {
			t.Errorf("reusable package %s does not exist: %v", pkg, err)
			continue
		}
		if !info.IsDir() {
			t.Errorf("reusable package %s is not a directory", pkg)
			continue
		}

		hasSource := false
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
				continue
			}
			if !strings.HasSuffix(e.Name(), "_test.go") {
				hasSource = true
				break
			}
		}
		if !hasSource {
			t.Errorf("reusable package %s has no source .go files", pkg)
		}
	}
}
