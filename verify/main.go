package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type cliOptions struct {
	onlySteps []string
	listSteps bool
}

func main() {
	opts, exitCode, err := parseCLIArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "[verify] error: %v\n", err)
		os.Exit(1)
	}
	if exitCode >= 0 {
		os.Exit(exitCode)
	}

	rootDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "[verify] error: getwd: %v\n", err)
		os.Exit(1)
	}

	cfg, err := loadConfig(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[verify] error: %v\n", err)
		os.Exit(1)
	}

	if opts.listSteps {
		if err := printAvailableSteps(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "[verify] error: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	runID := time.Now().UTC().Format("20060102T150405Z0700")
	logRoot := filepath.Join(cfg.logDir, runID)
	if err := os.MkdirAll(logRoot, 0o750); err != nil {
		fmt.Fprintf(os.Stderr, "[verify] error: mkdir %s: %v\n", logRoot, err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	v := newVerifier(cfg, logRoot)
	v.onlySteps = opts.onlySteps
	exitCode = v.run(ctx)
	os.Exit(exitCode)
}

func parseCLIArgs(args []string) (cliOptions, int, error) {
	var opts cliOptions
	for _, a := range args {
		switch a {
		case "-h", "--help":
			printUsage()
			return cliOptions{}, 0, nil
		case "--list-steps":
			opts.listSteps = true
		default:
			if strings.HasPrefix(a, "-") {
				return cliOptions{}, -1, fmt.Errorf("unknown flag %s", a)
			}
			opts.onlySteps = append(opts.onlySteps, a)
		}
	}
	return opts, -1, nil
}

func printUsage() {
	fmt.Println("usage: verify [--list-steps] [step ...]\n\nRuns verification phases. If step names are provided, only those steps run.")
}

func printAvailableSteps(cfg config) error {
	phases, err := buildPhases(cfg, nil)
	if err != nil {
		return fmt.Errorf("verify/main: build phases: %w", err)
	}

	all := make(map[string]struct{})
	for _, ph := range phases {
		for _, t := range ph.Tasks {
			all[t.Step] = struct{}{}
		}
	}

	steps := make([]string, 0, len(all))
	for step := range all {
		steps = append(steps, step)
	}
	sort.Strings(steps)

	fmt.Println("available steps:")
	for _, step := range steps {
		fmt.Println(step)
	}
	return nil
}
