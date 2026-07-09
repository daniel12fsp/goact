package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPathModeTabCompletionUpdatesVisibleInputAndResults(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	projects := filepath.Join(home, "projects")
	if err := os.Mkdir(projects, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projects, "README.md"), []byte("readme"), 0644); err != nil {
		t.Fatal(err)
	}

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	app.switchToPathMode()
	app.Input.SetText("~/pro")

	app.handlePathCompletion()

	if got := app.Input.Text(); got != "~/projects/" {
		t.Fatalf("input after Tab completion = %q, want ~/projects/", got)
	}
	entry, ok := app.List.Selected()
	if !ok {
		t.Fatal("missing selected result after completion")
	}
	if entry.Label != "README.md" {
		t.Fatalf("selected result after completion = %q, want README.md", entry.Label)
	}
}

func TestPathModeArrowLeftNavigatesToParentDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	child := filepath.Join(home, "alpha", "beta")
	if err := os.MkdirAll(child, 0755); err != nil {
		t.Fatal(err)
	}

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	app.switchToPathMode()
	app.Input.SetText("~/alpha/beta/")

	app.navigateUp()

	if got := app.Input.Text(); got != "~/alpha" {
		t.Fatalf("input after ArrowLeft = %q, want ~/alpha", got)
	}
	entry, ok := app.List.Selected()
	if !ok {
		t.Fatal("missing selected result after navigating to parent")
	}
	if entry.Label != "beta/" {
		t.Fatalf("selected result after parent navigation = %q, want beta/", entry.Label)
	}
}

func TestPathModeEnterExecutesSelectedPathSavesHistoryAndCloses(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	picked := filepath.Join(home, "picked.txt")
	if err := os.WriteFile(picked, []byte("picked"), 0644); err != nil {
		t.Fatal(err)
	}

	app, err := New(Config{Modes: []Mode{&fakeInternalMode{}}})
	if err != nil {
		t.Fatal(err)
	}
	closed := false
	app.SetRequestClose(func() { closed = true })
	app.lockedCommand = Entry{ID: "cmd1", Label: "Runner", Meta: ":"}
	app.mode = modePath
	app.Input.SetText("~/")
	app.rebuildFiltered()
	app.List.SelectByLabel("picked.txt")
	selected, ok := app.List.Selected()
	if !ok || selected.Label != "picked.txt" {
		t.Fatalf("selected path = %q, want picked.txt", selected.Label)
	}

	app.executePathSelection()

	if !closed {
		t.Fatal("path execution did not request close")
	}
	paths := app.pathMode.history.Get("cmd1")
	if len(paths) == 0 || paths[0] != picked {
		t.Fatalf("history after execution = %v, want first path %q", paths, picked)
	}
}

func TestDefaultConfigRegistersDrunMode(t *testing.T) {
	cfg := DefaultConfig()
	if len(cfg.Modes) != 1 {
		t.Fatalf("default modes = %d, want 1", len(cfg.Modes))
	}
	if got := cfg.Modes[0].Name(); got != "drun" {
		t.Fatalf("default mode name = %q, want drun", got)
	}
}
