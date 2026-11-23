package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ui_toolkit_root/verify/parsers"
)

type module struct {
	Rel string
	Abs string
}

func buildPhases(cfg config, onlySteps []string) ([]phase, error) {
	mods := discoverModules(cfg.rootDir)
	pkgs := []string{"./..."}

	phases := []phase{
		phaseFormatAndBoundary(cfg),
		phaseDiscoveryAudit(cfg, mods),
		phaseLint(mods, pkgs),
		phaseBuild(mods, pkgs),
		phaseCleanTestCache(mods),
		phaseUnitTestsRoot(cfg, pkgs),
		phaseUnitTestsOther(cfg, mods, pkgs),
		phaseIntegration(cfg),
		phaseWayland(cfg),
	}

	if err := validateTestFlags(phases); err != nil {
		return nil, err
	}

	phases, err := filterPhases(cfg, phases, onlySteps)
	if err != nil {
		return nil, err
	}
	for pi := range phases {
		for ti := range phases[pi].Tasks {
			t := &phases[pi].Tasks[ti]
			if t.Step != "gofmt" || !t.Enabled {
				continue
			}
			files, err := discoverFormatFiles(os.DirFS(t.Dir))
			if err != nil {
				return nil, fmt.Errorf("verify/phases: gofmt source discovery in %q: %w", t.Dir, err)
			}
			t.Command = append(t.Command, files...)
		}
	}
	return phases, nil
}

// validateTestFlags ensures every go test task has -race and -timeout flags.
func validateTestFlags(phases []phase) error {
	for _, ph := range phases {
		for _, t := range ph.Tasks {
			if !t.Enabled {
				continue
			}
			if !isTestCommand(t.Command) {
				continue
			}
			if !containsFlag(t.Command, "-race") {
				return fmt.Errorf("verify/phases: %s: go test command is missing -race flag", t.Step)
			}
			if !containsFlag(t.Command, "-timeout") {
				return fmt.Errorf("verify/phases: %s: go test command is missing -timeout flag", t.Step)
			}
		}
	}
	return nil
}

// isTestCommand returns true if the command argv contains "go" followed by "test"
// (possibly non-adjacent). Handles wrapped commands (wrappers before "go test").
func isTestCommand(argv []string) bool {
	foundGo := false
	for _, a := range argv {
		if a == "go" {
			foundGo = true
			continue
		}
		if foundGo && a == "test" {
			return true
		}
	}
	return false
}

func containsFlag(argv []string, flag string) bool {
	for _, a := range argv {
		if a == flag {
			return true
		}
		// Catch combined form like -timeout=1m
		if strings.HasPrefix(a, flag+"=") {
			return true
		}
	}
	return false
}

func buildModules(rootDir string, relDirs []string) []module {
	mods := make([]module, 0, len(relDirs))
	for _, rel := range relDirs {
		mods = append(mods, module{Rel: rel, Abs: filepath.Clean(filepath.Join(rootDir, rel))})
	}
	return mods
}

// discoverModules auto-detects project module directories from the filesystem.
// It always includes "." (root) and "toolkit", scans "apps/*" for Go-containing
// subdirectories, and reads VERIFY_EXTRA_MODULES (space-separated rel paths).
func discoverModules(rootDir string) []module {
	mods := []module{{Rel: ".", Abs: rootDir}}

	// Auto-discover apps/* subdirectories that contain Go files.
	appsDir := filepath.Join(rootDir, "apps")
	if entries, err := os.ReadDir(appsDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || e.Name() == "testdata" {
				continue
			}
			abs := filepath.Join(appsDir, e.Name())
			if hasGoFiles(abs) {
				mods = append(mods, module{
					Rel: filepath.Join("apps", e.Name()),
					Abs: abs,
				})
			}
		}
	}

	// Always include toolkit (its Go files are in subdirectories).
	toolkitDir := filepath.Join(rootDir, "toolkit")
	mods = append(mods, module{Rel: "toolkit", Abs: toolkitDir})

	// Manual overrides via env var (space-separated relative paths).
	if extra := os.Getenv("VERIFY_EXTRA_MODULES"); extra != "" {
		for _, rel := range strings.Fields(extra) {
			abs := filepath.Join(rootDir, rel)
			mods = append(mods, module{Rel: rel, Abs: filepath.Clean(abs)})
		}
	}

	return mods
}

// hasGoFiles returns true if dir contains at least one .go file at its top level.
func hasGoFiles(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
			return true
		}
	}
	return false
}

func phaseFormatAndBoundary(cfg config) phase {
	ph := phase{Name: "format+boundary", Parallel: true, DependsOn: nil}
	ph.Tasks = append(ph.Tasks,
		task{
			Step:           "gofmt",
			Name:           "gofmt -s -l",
			Dir:            cfg.rootDir,
			Command:        []string{"gofmt", "-s", "-l"},
			Parser:         parsers.Gofmt{},
			FailOnFindings: cfg.enforceGofmt,
			Enabled:        true,
		},
		task{
			Step:           "boundary",
			Name:           "boundary check",
			Dir:            cfg.rootDir,
			Command:        []string{"go", "list", "-f", "{{ .ImportPath }}: {{ .Imports }}", "./toolkit/..."},
			Parser:         parsers.Boundary{},
			FailOnFindings: true,
			Enabled:        true,
		},
	)
	return ph
}

func phaseDiscoveryAudit(cfg config, mods []module) phase {
	// Collect non-root module abs dirs for coverage cross-check.
	var nonRootDirs []string
	for _, m := range mods {
		if m.Rel != "." {
			nonRootDirs = append(nonRootDirs, m.Abs)
		}
	}

	ph := phase{Name: "discovery-audit", DependsOn: nil}
	ph.Tasks = append(ph.Tasks, task{
		Step:           "discovery_audit",
		Name:           "module coverage audit",
		Dir:            cfg.rootDir,
		Command:        []string{"go", "list", "-f", "{{.Dir}}", "./..."},
		Parser:         parsers.ModuleCoverageAudit{Modules: nonRootDirs},
		FailOnFindings: false, // informational — root ./... still covers these packages
		Enabled:        true,
	})
	return ph
}

func phaseLint(mods []module, pkgs []string) phase {
	// golangci-lint uses a global cache lock and will fail with:
	// "parallel golangci-lint is running" when invoked concurrently.
	ph := phase{Name: "lint", Parallel: false, DependsOn: nil}
	for _, m := range mods {
		ph.Tasks = append(ph.Tasks, task{
			Step:           "lint_" + slug(m.Rel),
			Name:           "golangci-lint (" + m.Rel + ")",
			Dir:            m.Abs,
			Command:        append([]string{"golangci-lint", "run", "--timeout", "3m", "--out-format", "json"}, pkgs...),
			Parser:         parsers.GolangCILint{},
			StdoutFilter:   parsers.LintStdoutJSONLFilter(),
			FailOnFindings: true,
			Enabled:        true,
		})
	}
	return ph
}

func phaseBuild(mods []module, pkgs []string) phase {
	ph := phase{Name: "build", Parallel: true, DependsOn: nil}
	for _, m := range mods {
		for _, backend := range []string{"x11", "wayland"} {
			step := "build_" + slug(m.Rel)
			command := []string{"go", "build"}
			if backend == "wayland" {
				step += "_wayland"
				command = append(command, "-tags", "wayland")
			}
			ph.Tasks = append(ph.Tasks, task{
				Step: step, Name: "go build " + backend + " (" + m.Rel + ")",
				Dir: m.Abs, Command: append(command, pkgs...),
				Parser: parsers.GoBuild{}, Enabled: true,
			})
		}
		ph.Tasks = append(ph.Tasks, appBinaryTasks(m)...)
	}
	return ph
}

// appBinaryTasks refreshes runnable artifacts for apps with a cmd entry point.
func appBinaryTasks(m module) []task {
	if !strings.HasPrefix(filepath.ToSlash(m.Rel), "apps/") || !hasGoFiles(filepath.Join(m.Abs, "cmd")) {
		return nil
	}
	name := filepath.Base(m.Rel)
	outputDir := filepath.Join(filepath.Dir(filepath.Dir(m.Abs)), "build")
	tasks := make([]task, 0, 2)
	for _, backend := range []string{"x11", "wayland"} {
		binary := name
		command := []string{"go", "build"}
		if backend == "wayland" {
			binary += "-wayland"
			command = append(command, "-tags", "wayland")
		}
		tasks = append(tasks, task{
			Step: "binary_" + slug(m.Rel) + "_" + backend,
			Name: "build binary " + binary, Dir: m.Abs,
			Command: append(command, "-o", filepath.Join(outputDir, binary), "./cmd"),
			Parser:  parsers.GoBuild{}, Enabled: true,
		})
	}
	return tasks
}

func phaseCleanTestCache(mods []module) phase {
	ph := phase{Name: "clean-testcache", Parallel: true, DependsOn: nil}
	for _, m := range mods {
		ph.Tasks = append(ph.Tasks, task{
			Step:    "clean_" + slug(m.Rel),
			Name:    "go clean -testcache (" + m.Rel + ")",
			Dir:     m.Abs,
			Command: []string{"go", "clean", "-testcache"},
			Enabled: true,
		})
	}
	return ph
}

func phaseUnitTestsRoot(cfg config, pkgs []string) phase {
	ph := phase{Name: "unit-tests-root", Parallel: false, DependsOn: []string{"build", "clean-testcache"}}

	// Keep workspace-root coverage semantics focused on the shared toolkit apputil package.
	// Other modules are tested in their own phases.
	coverPkgArg := "./..."

	ph.Tasks = append(ph.Tasks,
		task{
			Step:    "test_root",
			Name:    fmt.Sprintf("go test (root, cover>=%.1f%%)", cfg.coverageThreshold),
			Dir:     cfg.rootDir,
			Command: append([]string{"go", "test", "-race", "-json", "-cover", "-coverprofile", cfg.coverageProfile, "-coverpkg", coverPkgArg, "-count=1", "-timeout", cfg.unitTimeout.String()}, pkgs...),
			Parser:  parsers.GoTestJSON{Kind: "test"},
			Enabled: true,
		},
		task{
			Step:           "coverage_root",
			Name:           fmt.Sprintf("coverage gate (>=%.1f%%)", cfg.coverageThreshold),
			Dir:            cfg.rootDir,
			Command:        []string{"go", "tool", "cover", "-func=" + cfg.coverageProfile},
			Parser:         parsers.CoverageGate{Profile: cfg.coverageProfile, Threshold: cfg.coverageThreshold},
			FailOnFindings: true,
			Enabled:        !cfg.skipCoverageGate,
		},
	)
	return ph
}

func phaseUnitTestsOther(cfg config, mods []module, pkgs []string) phase {
	ph := phase{Name: "unit-tests-other", Parallel: true, DependsOn: []string{"build", "clean-testcache"}}
	for _, m := range mods {
		if m.Rel == "." {
			continue
		}
		ph.Tasks = append(ph.Tasks, task{
			Step:    "test_" + slug(m.Rel),
			Name:    "go test (" + m.Rel + ")",
			Dir:     m.Abs,
			Command: append([]string{"go", "test", "-race", "-json", "-count=1", "-timeout", cfg.unitTimeout.String()}, pkgs...),
			Parser:  parsers.GoTestJSON{Kind: "test"},
			Enabled: true,
		})
	}
	return ph
}

func phaseIntegration(cfg config) phase {
	ph := phase{Name: "integration", Parallel: false, DependsOn: []string{"build", "clean-testcache"}}
	timeoutVal := fmtDuration(cfg.integrationTimeout)
	cmd := []string{"go", "test", "-race", "-json", "-count=1", "-tags", "integration", "-timeout", timeoutVal, "./test/integration/..."}
	ph.Tasks = append(ph.Tasks, task{
		Step:    "integration",
		Name:    "integration tests",
		Dir:     cfg.rootDir,
		Command: cmd,
		Parser:  parsers.GoTestJSON{Kind: "integration"},

		// Don't skip the verifier's task timeout.
		// go test -timeout does NOT cover:
		//   - time spent before "go test" starts (e.g. Xvfb startup)
		//   - hangs during build/compile before the test binary runs
		// Without a task timeout, verify can hang forever with no more output than a progress dot.
		SkipTaskTimeout: false,
		Enabled:         cfg.runIntegration,
	})
	return ph
}

func phaseWayland(cfg config) phase {
	return phase{
		Name:      "integration-wayland",
		DependsOn: []string{"build", "clean-testcache"},
		Tasks: []task{{
			Step:    "integration_wayland",
			Name:    "isolated native Wayland integration tests",
			Dir:     cfg.rootDir,
			Command: []string{"python3", "test/wayland/run.py", "--json"},
			Parser:  parsers.GoTestJSON{Kind: "integration"},
			// The harness bounds startup and compilation/testing, and owns separate
			// process groups. Let it finish cleanup rather than preempting it.
			SkipTaskTimeout: true,
			Enabled:         cfg.runIntegration && cfg.runWayland,
		}},
	}
}

func filterPhases(cfg config, phases []phase, onlySteps []string) ([]phase, error) {
	if len(onlySteps) == 0 {
		return phases, nil
	}

	allow := normalizeAllowList(onlySteps)
	registered := collectRegistered(phases)

	unknown := make([]string, 0)
	for s := range allow {
		if _, ok := registered[s]; !ok {
			unknown = append(unknown, s)
		}
	}
	if len(unknown) > 0 && cfg.failOnUnregisteredStep {
		return nil, fmt.Errorf("verify/phases: unknown step(s): %s", strings.Join(unknown, ", "))
	}

	disableUnlisted(phases, allow)
	return phases, nil
}

func normalizeAllowList(onlySteps []string) map[string]struct{} {
	allow := make(map[string]struct{}, len(onlySteps))
	for _, s := range onlySteps {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		allow[s] = struct{}{}
	}
	return allow
}

func collectRegistered(phases []phase) map[string]struct{} {
	registered := make(map[string]struct{})
	for _, ph := range phases {
		for _, t := range ph.Tasks {
			registered[t.Step] = struct{}{}
		}
	}
	return registered
}

func disableUnlisted(phases []phase, allow map[string]struct{}) {
	for pi := range phases {
		for ti := range phases[pi].Tasks {
			if _, ok := allow[phases[pi].Tasks[ti].Step]; !ok {
				phases[pi].Tasks[ti].Enabled = false
			}
		}
	}
}

func slug(s string) string {
	s = filepath.ToSlash(s)
	s = strings.TrimPrefix(s, filepath.ToSlash("."))
	s = strings.Trim(s, "/")
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, ".", "root")
	s = strings.ReplaceAll(s, "-", "_")
	s = strings.ReplaceAll(s, " ", "_")
	if s == "" {
		return "root"
	}
	return s
}
