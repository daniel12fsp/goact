package main

import (
	"testing"

	app "toolkit/apps/notification/app"
	"toolkit/apps/notification/internal"
)

func TestResolveConfigDefault(t *testing.T) {
	cfg, code, msg := resolveConfig([]string{"notification-gui"}, "")
	if code != 0 || msg != "" {
		t.Fatalf("code/msg = %d/%q, want 0/empty", code, msg)
	}
	want := app.DefaultConfig()
	if cfg.SocketPath != want.SocketPath {
		t.Errorf("SocketPath = %q, want default %q", cfg.SocketPath, want.SocketPath)
	}
	if cfg.PollInterval != want.PollInterval {
		t.Errorf("PollInterval = %v, want %v", cfg.PollInterval, want.PollInterval)
	}
}

func TestResolveConfigEnvOverridesSocket(t *testing.T) {
	cfg, code, msg := resolveConfig([]string{"notification-gui"}, "/custom/daemon.sock")
	if code != 0 || msg != "" {
		t.Fatalf("code/msg = %d/%q, want 0/empty", code, msg)
	}
	if cfg.SocketPath != "/custom/daemon.sock" {
		t.Errorf("SocketPath = %q, want /custom/daemon.sock", cfg.SocketPath)
	}
}

func TestResolveConfigRejectsExtraArgs(t *testing.T) {
	cases := [][]string{
		{"notification-gui", "extra"},
		{},
		{"notification-gui", "--flag", "val"},
	}
	for _, args := range cases {
		cfg, code, msg := resolveConfig(args, "/sock")
		if code != 2 {
			t.Errorf("args=%v: code = %d, want 2", args, code)
		}
		if msg != "usage: notification-gui" {
			t.Errorf("args=%v: msg = %q, want usage", args, msg)
		}
		if cfg.SocketPath != "" {
			t.Errorf("args=%v: unexpected config returned %v", args, cfg)
		}
	}
}

func TestResolveConfigEmptyEnvFallsBackToDefaultSocket(t *testing.T) {
	cfg, _, _ := resolveConfig([]string{"notification-gui"}, "")
	if cfg.SocketPath != internal.DefaultSocketPath {
		t.Fatalf("SocketPath = %q, want %q", cfg.SocketPath, internal.DefaultSocketPath)
	}
}
