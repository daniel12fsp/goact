package main

import (
	"strings"
	"testing"

	"toolkit/core"
)

func TestParseDifftoolArgsDirectDiffWithFlags(t *testing.T) {
	cfg, err := parseDifftoolArgs([]string{
		"--diagnostics",
		"--headless",
		"--snapshot",
		"--width=800px",
		"--height", "600px",
		"--fps=30",
		"left.txt",
		"right.txt",
	})
	if err != nil {
		t.Fatalf("parseDifftoolArgs: %v", err)
	}
	if cfg.leftPath != "left.txt" || cfg.rightPath != "right.txt" {
		t.Fatalf("paths = (%q,%q), want direct diff paths", cfg.leftPath, cfg.rightPath)
	}
	if cfg.rootPath != "." {
		t.Fatalf("rootPath = %q, want default", cfg.rootPath)
	}
	if !cfg.opts.Diagnostics {
		t.Fatal("Diagnostics = false, want true")
	}
	if cfg.opts.Mode != string(core.ModeHeadless) {
		t.Fatalf("Mode = %q, want %q", cfg.opts.Mode, core.ModeHeadless)
	}
	if cfg.opts.Snapshot != "snapshot.png" {
		t.Fatalf("Snapshot = %q, want snapshot.png", cfg.opts.Snapshot)
	}
	if cfg.opts.Width != "800px" || cfg.opts.Height != "600px" || cfg.opts.FPS != 30 {
		t.Fatalf("opts = %+v, want width/height/fps", cfg.opts)
	}
}

func TestParseDifftoolArgsPickerRoot(t *testing.T) {
	cfg, err := parseDifftoolArgs([]string{"/tmp/root"})
	if err != nil {
		t.Fatalf("parseDifftoolArgs: %v", err)
	}
	if cfg.rootPath != "/tmp/root" {
		t.Fatalf("rootPath = %q, want /tmp/root", cfg.rootPath)
	}
	if cfg.leftPath != "" || cfg.rightPath != "" {
		t.Fatalf("direct diff paths set unexpectedly: (%q,%q)", cfg.leftPath, cfg.rightPath)
	}
}

func TestParseDifftoolArgsRejectsExtraPositional(t *testing.T) {
	_, err := parseDifftoolArgs([]string{"left.txt", "right.txt", "replace"})
	if err == nil {
		t.Fatal("expected extra positional error")
	}
	if !strings.Contains(err.Error(), "extra_positionals") || !strings.Contains(err.Error(), "replace") {
		t.Fatalf("error = %v, want extra_positionals with replace", err)
	}
}

func TestParseDifftoolArgsRejectsFlagValueForBool(t *testing.T) {
	_, err := parseDifftoolArgs([]string{"--headless=true"})
	if err == nil {
		t.Fatal("expected bool flag value error")
	}
	if !strings.Contains(err.Error(), "hasValue") {
		t.Fatalf("error = %v, want hasValue", err)
	}
}
