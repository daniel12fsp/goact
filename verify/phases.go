package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"ui_toolkit_root/verify/parsers"
)

type module struct {
	Rel string
	Abs string
}

func buildPhases(cfg config, onlySteps []string) ([]phase, error) {
	mods := buildModules(cfg.rootDir, []string{".", "./apps/bar", "./apps/demo", "./apps/search_tower", "./toolkit"})
	pkgs := []string{"./..."}

	phases := []phase{
		phaseFormatAndBoundary(cfg),
		phaseLint(mods, pkgs),
		phaseBuild(mods, pkgs),
		phaseCleanTestCache(mods),
		phaseUnitTestsRoot(cfg, pkgs),
		phaseUnitTestsOther(cfg, mods, pkgs),
		phaseIntegration(cfg),
	}
	return filterPhases(cfg, phases, onlySteps)
}

func buildModules(rootDir string, relDirs []string) []module {
	mods := make([]module, 0, len(relDirs))
	for _, rel := range relDirs {
		mods = append(mods, module{Rel: rel, Abs: filepath.Clean(filepath.Join(rootDir, rel))})
	}
	return mods
}

func phaseFormatAndBoundary(cfg config) phase {
	ph := phase{Name: "format+boundary", Parallel: true}
	ph.Tasks = append(ph.Tasks,
		task{
			Step:           "gofmt",
			Name:           "gofmt -s -l",
			Dir:            cfg.rootDir,
			Command:        []string{"gofmt", "-s", "-l", "."},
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

func phaseLint(mods []module, pkgs []string) phase {
	// golangci-lint uses a global cache lock and will fail with:
	// "parallel golangci-lint is running" when invoked concurrently.
	ph := phase{Name: "lint", Parallel: false}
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
	ph := phase{Name: "build", Parallel: true}
	for _, m := range mods {
		ph.Tasks = append(ph.Tasks, task{
			Step:    "build_" + slug(m.Rel),
			Name:    "go build (" + m.Rel + ")",
			Dir:     m.Abs,
			Command: append([]string{"go", "build"}, pkgs...),
			Parser:  parsers.GoBuild{},
			Enabled: true,
		})
	}
	return ph
}

func phaseCleanTestCache(mods []module) phase {
	ph := phase{Name: "clean-testcache", Parallel: true}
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
	ph := phase{Name: "unit-tests-root", Parallel: false}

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
	ph := phase{Name: "unit-tests-other", Parallel: true}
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
	ph := phase{Name: "integration", Parallel: false}
	ph.Tasks = append(ph.Tasks, task{
		Step:    "integration",
		Name:    "integration tests (xvfb)",
		Dir:     cfg.rootDir,
		Command: []string{"xvfb-run", "-a", "-s", "-screen 0 1920x1080x24", "go", "test", "-race", "-json", "-count=1", "-tags", "integration", "-timeout", cfg.integrationTimeout.String(), "./test/integration/..."},
		Parser:  parsers.GoTestJSON{Kind: "integration"},
		Enabled: cfg.runIntegration,
	})
	return ph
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
