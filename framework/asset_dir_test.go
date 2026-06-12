package framework

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveAssetDirUsesWorkingDirectoryWhenPresent(t *testing.T) {
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() {
		if err := os.Chdir(oldWD); err != nil {
			t.Fatalf("restore wd: %v", err)
		}
	}()

	cwd := t.TempDir()
	if err := os.Mkdir(filepath.Join(cwd, "assets"), 0o755); err != nil {
		t.Fatalf("mkdir cwd assets: %v", err)
	}
	exe := filepath.Join(t.TempDir(), "bar")
	if err := os.Chdir(cwd); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	got, err := resolveAssetDir("assets", exe)
	if err != nil {
		t.Fatalf("resolveAssetDir: %v", err)
	}
	want := filepath.Join(cwd, "assets")
	if got != want {
		t.Fatalf("asset dir = %q, want %q", got, want)
	}
}

func TestResolveAssetDirFallsBackToExecutableDirectory(t *testing.T) {
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() {
		if err := os.Chdir(oldWD); err != nil {
			t.Fatalf("restore wd: %v", err)
		}
	}()

	cwd := t.TempDir()
	exeDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(exeDir, "apps", "bar", "assets", "icons"), 0o755); err != nil {
		t.Fatalf("mkdir exe assets: %v", err)
	}
	if err := os.Chdir(cwd); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	got, err := resolveAssetDir("apps/bar/assets/icons", filepath.Join(exeDir, "bar"))
	if err != nil {
		t.Fatalf("resolveAssetDir: %v", err)
	}
	want := filepath.Join(exeDir, "apps", "bar", "assets", "icons")
	if got != want {
		t.Fatalf("asset dir = %q, want %q", got, want)
	}
}

func TestResolveAssetDirReportsMissingDirectory(t *testing.T) {
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() {
		if err := os.Chdir(oldWD); err != nil {
			t.Fatalf("restore wd: %v", err)
		}
	}()

	cwd := t.TempDir()
	exeDir := t.TempDir()
	if err := os.Chdir(cwd); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	_, err = resolveAssetDir("apps/bar/assets/icons", filepath.Join(exeDir, "bar"))
	if err == nil {
		t.Fatal("expected missing asset dir error")
	}
}
