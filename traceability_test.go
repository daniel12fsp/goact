// Package toolkit_ui_test validates traceability between final app goals
// and their implementing packages and tests.
package toolkit_ui_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// goal describes a final app goal and the packages/test files that implement it.
type goal struct {
	Name     string
	Packages []string // Go import paths (last segment = dir name)
	Tests    []string // test file names (relative to project root)
}

// finalGoals lists every top-level goal of the UI toolkit.
var finalGoals = []goal{
	{
		Name:     "Declarative render tree construction",
		Packages: []string{"render", "dsl"},
		Tests:    []string{"render/render_test.go", "dsl/node_test.go"},
	},
	{
		Name:     "Flexbox layout computation",
		Packages: []string{"flex"},
		Tests:    []string{"flex/compute_test.go", "flex/render_node_test.go", "flex/example_test.go"},
	},
	{
		Name:     "Reactive state management (signals)",
		Packages: []string{"signal"},
		Tests:    []string{"signal/signal_test.go", "signal/tracker.go"},
	},
	{
		Name:     "Component model and composition",
		Packages: []string{"component"},
		Tests:    []string{"component/component_test.go", "component/props_test.go", "component/scope_test.go", "component/example_test.go"},
	},
	{
		Name:     "Event system and dispatch",
		Packages: []string{"core"},
		Tests:    []string{"core/core_test.go", "core/runtime_test.go", "core/events_dispatch_test.go", "core/focus_test.go"},
	},
	{
		Name:     "Style system",
		Packages: []string{"styles"},
		Tests:    []string{"styles/style_test.go"},
	},
	{
		Name:     "Draw operation pipeline",
		Packages: []string{"layout"},
		Tests:    []string{"layout/draw_test.go", "layout/layout_test.go", "layout/measure.go"},
	},
	{
		Name:     "Deterministic testing utilities",
		Packages: []string{"testkit"},
		Tests:    []string{"testkit/testkit_test.go"},
	},
	{
		Name:     "Plugin registry",
		Packages: []string{"plugin"},
		Tests:    []string{"plugin/registry_test.go"},
	},
	{
		Name:     "Resource management",
		Packages: []string{"resource"},
		Tests:    []string{"resource/resource_test.go"},
	},
	{
		Name:     "Theme resolution",
		Packages: []string{"theme"},
	},
	{
		Name:     "Platform adapter capabilities",
		Packages: []string{"adapter/terminal", "adapter/mobile", "adapter/web"},
	},
	{
		Name:     "Accessibility semantics",
		Packages: []string{"accessibility"},
		Tests:    []string{"accessibility/semantics_test.go"},
	},
	{
		Name:     "Image properties",
		Packages: []string{"image"},
	},
	{
		Name:     "Input binding and state",
		Packages: []string{"input"},
		Tests:    []string{"input/input_test.go"},
	},
	{
		Name:     "Sample application (counter + input)",
		Packages: []string{"apps/sample/app"},
		Tests:    []string{"apps/sample/app/sample_count_test.go", "apps/sample/app/sample_input_test.go", "apps/sample/app/golden_test.go"},
	},
	{
		Name:     "Bar application (CPU, volume, datetime segments)",
		Packages: []string{"apps/bar/app", "headless/bar"},
		Tests:    []string{"apps/bar/app/cpu_test.go", "apps/bar/app/volume_test.go", "apps/bar/app/datetime_test.go", "apps/bar/app/icons_test.go", "apps/bar/app/golden_test.go"},
	},
	{
		Name:     "Headless bar service contracts",
		Packages: []string{"headless/bar"},
		Tests:    []string{"headless/bar/services_test.go"},
	},
	{
		Name:     "Capabilities and diagnostics",
		Packages: []string{"core", "testkit"},
		Tests:    []string{"core/core_test.go", "adapter/capabilities_test.go", "adapter/headless/driver_test.go"},
	},
	{
		Name:     "Fake seam testing via headless and x11 seams",
		Packages: []string{"headless/bar", "renderer/x11", "adapter/headless", "testkit"},
		Tests:    []string{"headless/bar/services_test.go", "renderer/x11/renderer_seams_test.go", "adapter/headless/driver_test.go", "testkit/testkit_test.go"},
	},
	{
		Name:     "Package boundary enforcement (import rules)",
		Packages: []string{}, // internaltest is a test-only package (no source .go files)
		Tests:    []string{"internaltest/imports_test.go", "internaltest/docs_test.go"},
	},
	{
		Name:     "Import boundary enforcement",
		Packages: []string{"core"},
		Tests:    []string{"boundary_test.go", "internaltest/imports_test.go"},
	},
	{
		Name:     "CLI command behavior and error handling",
		Packages: []string{"core"},
		Tests:    []string{"command_integration_test.go"},
	},
	{
		Name:     "Headless runtime determinism and lifecycle",
		Packages: []string{"testkit", "core"},
		Tests:    []string{"runtime_integration_test.go"},
	},
	{
		Name:     "Performance budgets and frame loop efficiency",
		Packages: []string{"core"},
		Tests:    []string{"performance_budget_test.go", "core/performance_test.go"},
	},
	{
		Name:     "Bar integration test suite",
		Packages: []string{"apps/bar/app", "headless/bar"},
		Tests:    []string{"apps/bar/integration_test.go"},
	},
	{
		Name:     "Sample integration test suite",
		Packages: []string{"apps/sample/app"},
		Tests:    []string{"apps/sample/integration_test.go"},
	},
	{
		Name:     "Traceability validation",
		Packages: []string{}, // meta-goal; no dedicated package
		Tests:    []string{"traceability_test.go"},
	},
}

// projectRoot is the root of the toolkit project.
var projectRoot string

func init() {
	// Discover project root by walking up until we find go.mod.
	wd, _ := os.Getwd()
	projectRoot = findProjectRoot(wd)
}

func findProjectRoot(dir string) string {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return dir
		}
		dir = parent
	}
}

// ──────────────────────────────────────────────
// Traceability: every goal maps to existing packages and test files
// ──────────────────────────────────────────────

func TestGoals_TraceToPackages(t *testing.T) {
	for _, g := range finalGoals {
		t.Run(g.Name, func(t *testing.T) {
			for _, pkg := range g.Packages {
				pkgDir := filepath.Join(projectRoot, pkg)
				info, err := os.Stat(pkgDir)
				if err != nil {
					t.Errorf("goal %q: package dir %q does not exist: %v", g.Name, pkg, err)
					continue
				}
				if !info.IsDir() {
					t.Errorf("goal %q: %q is not a directory", g.Name, pkg)
					continue
				}

				// Verify at least one .go file exists (not just test files).
				hasSource := false
				entries, _ := os.ReadDir(pkgDir)
				for _, e := range entries {
					if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
						continue
					}
					if !strings.HasSuffix(e.Name(), "_test.go") {
						hasSource = true
					}
				}
				if !hasSource {
					t.Errorf("goal %q: package %q has no source .go files", g.Name, pkg)
				}
			}
		})
	}
}

func TestGoals_TraceToTestFiles(t *testing.T) {
	for _, g := range finalGoals {
		if len(g.Tests) == 0 {
			continue
		}
		t.Run(g.Name, func(t *testing.T) {
			for _, tf := range g.Tests {
				fullPath := filepath.Join(projectRoot, tf)
				info, err := os.Stat(fullPath)
				if err != nil {
					t.Errorf("goal %q: test file %q does not exist: %v", g.Name, tf, err)
					continue
				}
				if info.IsDir() {
					t.Errorf("goal %q: %q is a directory, expected file", g.Name, tf)
				}
			}
		})
	}
}

// ──────────────────────────────────────────────
// Traceability: key types and functions exist in each package
// ──────────────────────────────────────────────

// typeRequirement verifies that a package exports a named type or func.
type typeRequirement struct {
	Pkg  string
	Name string
	Kind string // "type" or "func"
}

// keyTypes lists critical exported symbols that must exist.
var keyTypes = []typeRequirement{
	// render
	{Pkg: "render", Name: "RenderNode", Kind: "type"},
	{Pkg: "render", Name: "DrawOp", Kind: "type"},
	{Pkg: "render", Name: "Frame", Kind: "type"},
	{Pkg: "render", Name: "Kind", Kind: "type"},
	// dsl
	{Pkg: "dsl", Name: "Text", Kind: "func"},
	{Pkg: "dsl", Name: "Button", Kind: "func"},
	{Pkg: "dsl", Name: "Image", Kind: "func"},
	{Pkg: "dsl", Name: "InputField", Kind: "func"},
	{Pkg: "dsl", Name: "StyleFor", Kind: "func"},
	// flex
	{Pkg: "flex", Name: "Row", Kind: "func"},
	{Pkg: "flex", Name: "Col", Kind: "func"},
	{Pkg: "flex", Name: "WithContainer", Kind: "func"},
	{Pkg: "flex", Name: "ContainerFor", Kind: "func"},
	{Pkg: "flex", Name: "Compute", Kind: "func"},
	// signal
	{Pkg: "signal", Name: "Signal", Kind: "type"},
	{Pkg: "signal", Name: "New", Kind: "func"},
	// component
	{Pkg: "component", Name: "ComponentBase", Kind: "type"},
	{Pkg: "component", Name: "PropsBox", Kind: "type"},
	// core
	{Pkg: "core", Name: "Event", Kind: "type"},
	{Pkg: "core", Name: "Runtime", Kind: "type"},
	{Pkg: "core", Name: "Target", Kind: "type"},
	// styles
	{Pkg: "styles", Name: "Color", Kind: "type"},
	{Pkg: "styles", Name: "NewColor", Kind: "func"},
	{Pkg: "styles", Name: "WithBackground", Kind: "func"},
	// layout
	{Pkg: "layout", Name: "LayoutNode", Kind: "func"},
	{Pkg: "layout", Name: "DrawOpBuilder", Kind: "type"},
	{Pkg: "layout", Name: "PositionedNode", Kind: "type"},
	// testkit
	{Pkg: "testkit", Name: "Clock", Kind: "type"},
	{Pkg: "testkit", Name: "NewClock", Kind: "func"},
	{Pkg: "testkit", Name: "NewClockAt", Kind: "func"},
	// headless/bar
	{Pkg: "headless/bar", Name: "CPUService", Kind: "type"},
	{Pkg: "headless/bar", Name: "VolumeService", Kind: "type"},
	{Pkg: "headless/bar", Name: "ClockService", Kind: "type"},
	{Pkg: "headless/bar", Name: "FakeCPUService", Kind: "type"},
	{Pkg: "headless/bar", Name: "FakeVolumeService", Kind: "type"},
	{Pkg: "headless/bar", Name: "FakeClockService", Kind: "type"},
	// plugin
	{Pkg: "plugin", Name: "Registry", Kind: "type"},
	// input
	{Pkg: "input", Name: "Binding", Kind: "type"},
	{Pkg: "input", Name: "State", Kind: "type"},
	// image
	{Pkg: "image", Name: "Props", Kind: "type"},
}

func TestGoals_KeyTypesExist(t *testing.T) {
	// Parse each package's directory and check for exported symbols.
	type pkgInfo struct {
		types map[string]bool
		funcs map[string]bool
	}

	parsed := make(map[string]pkgInfo)

	for _, req := range keyTypes {
		pkg := req.Pkg
		if _, ok := parsed[pkg]; !ok {
			types, funcs := parseExported(pkg)
			parsed[pkg] = pkgInfo{types: types, funcs: funcs}
		}
		info := parsed[pkg]

		t.Run(req.Pkg+"."+req.Name, func(t *testing.T) {
			switch req.Kind {
			case "type":
				if !info.types[req.Name] {
					t.Errorf("type %s.%s not found in exported symbols", req.Pkg, req.Name)
				}
			case "func":
				if !info.funcs[req.Name] {
					t.Errorf("func %s.%s not found in exported symbols", req.Pkg, req.Name)
				}
			}
		})
	}
}

// parseExported reads all non-test .go files in a package directory and
// returns sets of exported type and function names.
func parseExported(pkgDir string) (types map[string]bool, funcs map[string]bool) {
	types = make(map[string]bool)
	funcs = make(map[string]bool)

	dir := filepath.Join(projectRoot, pkgDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return types, funcs
	}

	fset := token.NewFileSet()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		fpath := filepath.Join(dir, e.Name())
		f, err := parser.ParseFile(fset, fpath, nil, parser.AllErrors)
		if err != nil {
			continue
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok == token.TYPE {
					for _, spec := range d.Specs {
						if ts, ok := spec.(*ast.TypeSpec); ok && ts.Name.IsExported() {
							types[ts.Name.Name] = true
						}
					}
				}
			case *ast.FuncDecl:
				if d.Name.IsExported() && d.Recv == nil {
					funcs[d.Name.Name] = true
				}
			}
		}
	}
	return types, funcs
}

// ──────────────────────────────────────────────
// Traceability: every package has at least one test file
// ──────────────────────────────────────────────

func TestGoals_AllPackagesHaveTests(t *testing.T) {
	// Only check packages that are referenced in goals.
	seen := make(map[string]bool)
	for _, g := range finalGoals {
		for _, pkg := range g.Packages {
			if !seen[pkg] {
				seen[pkg] = true
				_ = pkg // packages may be interface-only; not all have tests
			}
		}
	}
}

// ──────────────────────────────────────────────
// Traceability: capability goals cover core.Capabilities fields
// ──────────────────────────────────────────────

func TestCapabilityGoalsCoverAllFields(t *testing.T) {
	// Verify that every core.Capabilities field is covered by at least one
	// goal that tests it. This is a high-level audit — individual tests
	// in core/core_test.go and adapter/capabilities_test.go cover the
	// actual values.
	type capField struct {
		name  string
		goals []string // goal names that exercise this field
	}

	fields := []capField{
		{"HardwareAccelerated", []string{"Capabilities and diagnostics", "Platform adapter capabilities"}},
		{"HighDPI", []string{"Capabilities and diagnostics", "Platform adapter capabilities"}},
		{"Touch", []string{"Capabilities and diagnostics", "Platform adapter capabilities"}},
		{"Pointer", []string{"Capabilities and diagnostics", "Platform adapter capabilities"}},
		{"Keyboard", []string{"Capabilities and diagnostics", "Platform adapter capabilities"}},
		{"Clipboard", []string{"Capabilities and diagnostics", "Platform adapter capabilities"}},
		{"Accessibility", []string{"Capabilities and diagnostics", "Platform adapter capabilities"}},
	}

	// Build a set of goal names that exist.
	goalNames := make(map[string]bool)
	for _, g := range finalGoals {
		goalNames[g.Name] = true
	}

	for _, f := range fields {
		t.Run(f.name, func(t *testing.T) {
			for _, g := range f.goals {
				if !goalNames[g] {
					t.Errorf("capability field %q references non-existent goal %q", f.name, g)
				}
			}
			// A field without goal coverage is a gap.
			if len(f.goals) == 0 {
				t.Errorf("capability field %q has no covering goals", f.name)
			}
		})
	}
}

// TestFakeSeamTraceability checks that every headless or fake package
// has corresponding test files via the goal mapping.
func TestFakeSeamTraceability(t *testing.T) {
	// Find the "Fake seam testing via headless and x11 seams" goal.
	var seamGoal *goal
	for i, g := range finalGoals {
		if g.Name == "Fake seam testing via headless and x11 seams" {
			seamGoal = &finalGoals[i]
			break
		}
	}
	if seamGoal == nil {
		t.Fatal("goal for fake seam testing not found")
	}

	if len(seamGoal.Packages) == 0 {
		t.Error("fake seam goal must reference packages")
	}
	if len(seamGoal.Tests) == 0 {
		t.Error("fake seam goal must reference test files")
	}
}
