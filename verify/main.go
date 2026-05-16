package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	args := os.Args[1:]
	for _, a := range args {
		if a == "-h" || a == "--help" {
			fmt.Println("usage: verify [step ...]\n\nRuns verification phases. If step names are provided, only those steps run.")
			os.Exit(0)
		}
		if strings.HasPrefix(a, "-") {
			fmt.Fprintf(os.Stderr, "[verify] error: unknown flag %s\n", a)
			os.Exit(1)
		}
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

	runID := time.Now().UTC().Format("20060102T150405Z0700")
	logRoot := filepath.Join(cfg.logDir, runID)
	if err := os.MkdirAll(logRoot, 0o750); err != nil {
		fmt.Fprintf(os.Stderr, "[verify] error: mkdir %s: %v\n", logRoot, err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	v := newVerifier(cfg, logRoot)
	v.onlySteps = args
	exitCode := v.run(ctx)
	os.Exit(exitCode)
}
