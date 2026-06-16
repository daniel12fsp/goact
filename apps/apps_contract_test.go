package apps_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestAppsUseSingleFrameworkBootPath(t *testing.T) {
	appsRoot := "."

	appDirs, err := findAppDirs(appsRoot)
	if err != nil {
		t.Fatalf("find app dirs: %v", err)
	}
	if len(appDirs) == 0 {
		t.Fatal("find app dirs: no apps found")
	}

	for _, appDir := range appDirs {
		t.Run(filepath.Base(appDir), func(t *testing.T) {
			mainPath := filepath.Join(appDir, "main.go")
			if err := validateMainBootPath(mainPath); err != nil {
				t.Fatalf("validate %s: %v", mainPath, err)
			}
		})
	}
}

func TestAppsDoNotUseAlternateFrameworkLaunchPaths(t *testing.T) {
	appsRoot := "."

	if err := validateNoAlternateFrameworkUsage(appsRoot); err != nil {
		t.Fatalf("validate apps framework usage: %v", err)
	}
}

func TestBootPathContractRejectsFrameworkLaunch(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root, "bad/main.go", `package main

import (
	app "example/apps/bad/app"
	"toolkit/framework"
)

func main() {
	framework.Launch(app.MustNew())
}
`)
	writeTestFile(t, root, "bad/app/app.go", `package app

type App struct{}
func MustNew() *App { return &App{} }
`)

	err := validateMainBootPath(filepath.Join(root, "bad", "main.go"))
	if err == nil || !strings.Contains(err.Error(), "framework.Main(app.New(...))") {
		t.Fatalf("validateMainBootPath error = %v, want framework.Main(app.New(...)) rejection", err)
	}

	err = validateNoAlternateFrameworkUsage(root)
	if err == nil || !strings.Contains(err.Error(), "framework.Launch") {
		t.Fatalf("validateNoAlternateFrameworkUsage error = %v, want framework.Launch rejection", err)
	}
}

func TestFrameworkImportContractRejectsAppPackageFrameworkImport(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root, "bad/main.go", `package main

import (
	app "example/apps/bad/app"
	"toolkit/framework"
)

func main() {
	framework.Main(app.New(app.DefaultConfig()))
}
`)
	writeTestFile(t, root, "bad/app/app.go", `package app

import "toolkit/framework"

func New(Config) (*App, error) { return &App{}, nil }
func DefaultConfig() Config { return Config{} }
type Config struct{}
type App struct{}
var _ = framework.Launch
`)

	err := validateNoAlternateFrameworkUsage(root)
	if err == nil || !strings.Contains(err.Error(), "import toolkit/framework") {
		t.Fatalf("validateNoAlternateFrameworkUsage error = %v, want framework import rejection", err)
	}
}

func TestFrameworkContractIgnoresTestFiles(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, root, "ok/main.go", `package main

import (
	app "example/apps/ok/app"
	"toolkit/framework"
)

func main() {
	framework.Main(app.New(app.DefaultConfig()))
}
`)
	writeTestFile(t, root, "ok/app/app.go", `package app

func New(Config) (*App, error) { return &App{}, nil }
func DefaultConfig() Config { return Config{} }
type Config struct{}
type App struct{}
`)
	writeTestFile(t, root, "ok/app/app_test.go", `package app

import "toolkit/framework"

func testOnly() { _ = framework.Launch }
`)

	if err := validateNoAlternateFrameworkUsage(root); err != nil {
		t.Fatalf("validateNoAlternateFrameworkUsage: %v", err)
	}
}

func findAppDirs(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	var dirs []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		mainPath := filepath.Join(root, entry.Name(), "main.go")
		if _, err := os.Stat(mainPath); err == nil {
			dirs = append(dirs, filepath.Join(root, entry.Name()))
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}
	sort.Strings(dirs)
	return dirs, nil
}

func validateMainBootPath(path string) error {
	file, err := parseGoFile(path)
	if err != nil {
		return err
	}

	imports := importAliases(file)
	frameworkNames := namesForImport(imports, "toolkit/framework")
	appNames := namesForImportSuffix(imports, "/app")
	if len(frameworkNames) == 0 {
		return contractError(path, "main.go must import toolkit/framework")
	}
	if len(appNames) == 0 {
		return contractError(path, "main.go must import its app package")
	}

	if !hasFrameworkMainAppNewCall(file, frameworkNames, appNames) {
		return contractError(path, "main.go must launch with framework.Main(app.New(...))")
	}
	return nil
}

func validateNoAlternateFrameworkUsage(root string) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		file, err := parseGoFile(path)
		if err != nil {
			return err
		}
		imports := importAliases(file)
		frameworkNames := namesForImport(imports, "toolkit/framework")
		coreNames := namesForImport(imports, "toolkit/core")

		if len(frameworkNames) > 0 && !isAppMain(path, root) {
			return contractError(path, "only apps/<name>/main.go may import toolkit/framework")
		}
		if bad := forbiddenSelectorRef(file, frameworkNames, "Launch", "LaunchWithOptions"); bad != "" {
			return contractError(path, bad)
		}
		if bad := forbiddenSelectorRef(file, coreNames, "Run"); bad != "" {
			return contractError(path, bad)
		}
		return nil
	})
}

func parseGoFile(path string) (*ast.File, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, contractError(path, err.Error())
	}
	return file, nil
}

func importAliases(file *ast.File) map[string][]string {
	aliases := make(map[string][]string)
	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, "\"")
		name := filepath.Base(path)
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if name == "." || name == "_" {
			continue
		}
		aliases[path] = append(aliases[path], name)
	}
	return aliases
}

func namesForImport(imports map[string][]string, importPath string) map[string]bool {
	return namesSet(imports[importPath])
}

func namesForImportSuffix(imports map[string][]string, suffix string) map[string]bool {
	var names []string
	for path, pathNames := range imports {
		if strings.HasSuffix(path, suffix) {
			names = append(names, pathNames...)
		}
	}
	return namesSet(names)
}

func namesSet(names []string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

func hasFrameworkMainAppNewCall(file *ast.File, frameworkNames, appNames map[string]bool) bool {
	found := false
	ast.Inspect(file, func(node ast.Node) bool {
		if found {
			return false
		}
		call, ok := node.(*ast.CallExpr)
		if !ok || !isSelector(call.Fun, frameworkNames, "Main") || len(call.Args) == 0 {
			return true
		}
		firstArgCall, ok := call.Args[0].(*ast.CallExpr)
		if !ok {
			return true
		}
		// Accept app.New(...) or bare New() in main package.
		if isSelector(firstArgCall.Fun, appNames, "New") {
			found = true
			return false
		}
		if ident, ok := firstArgCall.Fun.(*ast.Ident); ok && ident.Name == "New" {
			found = true
			return false
		}
		return true
	})
	return found
}

func forbiddenSelectorRef(file *ast.File, packageNames map[string]bool, selectors ...string) string {
	if len(packageNames) == 0 {
		return ""
	}
	selectorSet := namesSet(selectors)
	var found string
	ast.Inspect(file, func(node ast.Node) bool {
		if found != "" {
			return false
		}
		sel, ok := node.(*ast.SelectorExpr)
		if !ok || !selectorSet[sel.Sel.Name] {
			return true
		}
		ident, ok := sel.X.(*ast.Ident)
		if ok && packageNames[ident.Name] {
			found = ident.Name + "." + sel.Sel.Name + " is not allowed in apps production code"
		}
		return true
	})
	return found
}

func isSelector(expr ast.Expr, packageNames map[string]bool, selector string) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != selector {
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	return ok && packageNames[ident.Name]
}

func isAppMain(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	return len(parts) == 2 && parts[1] == "main.go"
}

type contractViolation string

func (e contractViolation) Error() string { return string(e) }

func contractError(path, msg string) error {
	return contractViolation(filepath.ToSlash(path) + ": " + msg)
}

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
