package main

import (
	"testing"
)

func TestParseFlagsDiagnostics(t *testing.T) {
	opts := parseFlags([]string{"--diagnostics"})
	if !opts.Diagnostics {
		t.Fatal("expected diagnostics enabled")
	}
}

func TestParseFlagsHeadless(t *testing.T) {
	opts := parseFlags([]string{"--headless"})
	if opts.Mode != "headless" {
		t.Fatalf("expected headless mode, got %s", opts.Mode)
	}
}

func TestParseFlagsSnapshot(t *testing.T) {
	opts := parseFlags([]string{"--snapshot"})
	if opts.Snapshot != "snapshot.png" {
		t.Fatalf("expected snapshot.png, got %s", opts.Snapshot)
	}
}

func TestParseFlagsWidth(t *testing.T) {
	opts := parseFlags([]string{"--width=800px"})
	if opts.Width != "800px" {
		t.Fatalf("expected 800px, got %s", opts.Width)
	}
}

func TestParseFlagsHeight(t *testing.T) {
	opts := parseFlags([]string{"--height=600px"})
	if opts.Height != "600px" {
		t.Fatalf("expected 600px, got %s", opts.Height)
	}
}

func TestParseFlagsCombined(t *testing.T) {
	opts := parseFlags([]string{"--diagnostics", "--headless", "--width=800px", "--height=600px"})
	if !opts.Diagnostics {
		t.Fatal("expected diagnostics")
	}
	if opts.Mode != "headless" {
		t.Fatal("expected headless")
	}
	if opts.Width != "800px" || opts.Height != "600px" {
		t.Fatal("expected width/height")
	}
}

func TestParseFlagsIgnoresNonFlagArgs(t *testing.T) {
	opts := parseFlags([]string{"left.txt", "right.txt", "--width=800px"})
	if opts.Width != "800px" {
		t.Fatalf("expected 800px, got %s", opts.Width)
	}
}
