package render

import (
	"path/filepath"
	"testing"
)

func TestBuildFontSearchDirs_IncludesSystemAndUserDirs(t *testing.T) {
	home := "/home/testuser"
	dirs := buildFontSearchDirs(home)

	if len(dirs) < 4 {
		t.Fatalf("expected at least 4 font dirs, got %d", len(dirs))
	}

	if dirs[0] != "/usr/share/fonts" {
		t.Fatalf("expected first dir to be /usr/share/fonts, got %q", dirs[0])
	}
	if dirs[1] != "/usr/local/share/fonts" {
		t.Fatalf("expected second dir to be /usr/local/share/fonts, got %q", dirs[1])
	}

	if dirs[2] != filepath.Join(home, ".fonts") {
		t.Fatalf("expected ~/.fonts, got %q", dirs[2])
	}
	if dirs[3] != filepath.Join(home, ".local/share/fonts") {
		t.Fatalf("expected ~/.local/share/fonts, got %q", dirs[3])
	}
}

func TestBuildFontSearchDirs_IndependentSlices(t *testing.T) {
	first := buildFontSearchDirs("/home/a")
	first[0] = "/tmp/override"

	second := buildFontSearchDirs("/home/b")
	if second[0] != "/usr/share/fonts" {
		t.Fatalf("expected independent slice with unchanged system dirs, got %q", second[0])
	}
}
