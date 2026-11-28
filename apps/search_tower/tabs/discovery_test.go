package tabs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func checkDiscoveryError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBackgroundDesktopDiscoveryNixSymlinksAndUpdates(t *testing.T) {
	root := t.TempDir()
	data := filepath.Join(root, "store/share")
	applications := filepath.Join(data, "applications")
	checkDiscoveryError(t, os.MkdirAll(applications, 0o700))
	profile := filepath.Join(root, "profile")
	checkDiscoveryError(t, os.Symlink(data, profile))
	desktop := filepath.Join(applications, "editor.desktop")
	checkDiscoveryError(t, os.WriteFile(desktop, []byte("[Desktop Entry]\nName=Editor\nExec=editor\n"), 0o600))
	t.Setenv("XDG_DATA_HOME", profile)
	t.Setenv("XDG_DATA_DIRS", filepath.Join(root, "missing"))
	entries, err := ScanDesktopEntries(context.Background())
	checkDiscoveryError(t, err)
	if len(entries) != 1 || entries[0].Name != "Editor" {
		t.Fatalf("desktop=%+v", entries)
	}
	checkDiscoveryError(t, os.Remove(desktop))
	entries, err = ScanDesktopEntries(context.Background())
	checkDiscoveryError(t, err)
	if len(entries) != 0 {
		t.Fatalf("removed desktop=%+v", entries)
	}
}

func TestBackgroundPathDiscoveryNixSymlinksAndUpdates(t *testing.T) {
	root := t.TempDir()
	first, second := filepath.Join(root, "first"), filepath.Join(root, "second")
	checkDiscoveryError(t, os.Mkdir(first, 0o700))
	checkDiscoveryError(t, os.Mkdir(second, 0o700))
	binary := filepath.Join(root, "editor")
	createExecutable(t, root, "editor")
	checkDiscoveryError(t, os.Symlink(binary, filepath.Join(first, "editor")))
	checkDiscoveryError(t, os.Symlink(binary, filepath.Join(second, "editor")))
	t.Setenv("PATH", first+":"+second)
	items, err := ScanPathEntries(context.Background())
	checkDiscoveryError(t, err)
	if len(items) != 1 || items[0].Exec != filepath.Join(first, "editor") {
		t.Fatalf("PATH=%+v", items)
	}
	t.Setenv("PATH", second+":"+first)
	items, err = ScanPathEntries(context.Background())
	checkDiscoveryError(t, err)
	if len(items) != 1 || items[0].Exec != filepath.Join(second, "editor") {
		t.Fatalf("reordered PATH=%+v", items)
	}
	checkDiscoveryError(t, os.Chmod(binary, 0o600))
	items, err = ScanPathEntries(context.Background())
	checkDiscoveryError(t, err)
	if len(items) != 0 {
		t.Fatalf("non-executable=%+v", items)
	}
}

func TestBackgroundDiscoveryCancellationAndErrors(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_DATA_HOME", root)
	t.Setenv("XDG_DATA_DIRS", filepath.Join(root, "missing"))
	t.Setenv("PATH", root)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ScanDesktopEntries(ctx); err == nil {
		t.Fatal("expected cancelled desktop scan")
	}
	if _, err := ScanPathEntries(ctx); err == nil {
		t.Fatal("expected cancelled PATH scan")
	}
	file := filepath.Join(root, "not-directory")
	checkDiscoveryError(t, os.WriteFile(file, nil, 0o600))
	t.Setenv("PATH", file)
	if _, err := ScanPathEntries(context.Background()); err == nil {
		t.Fatal("expected unreadable PATH root error")
	}
	t.Setenv("XDG_DATA_HOME", file)
	if _, err := ScanDesktopEntries(context.Background()); err == nil {
		t.Fatal("expected invalid desktop root error")
	}
}

func TestBackgroundDiscoverySortAndCancellation(t *testing.T) {
	root := t.TempDir()
	applications := filepath.Join(root, "applications")
	checkDiscoveryError(t, os.Mkdir(applications, 0o700))
	for _, name := range []string{"Zebra", "Alpha"} {
		checkDiscoveryError(t, os.WriteFile(filepath.Join(applications, name+".desktop"), []byte("[Desktop Entry]\nName="+name+"\n"), 0o600))
		createExecutable(t, root, name)
	}
	checkDiscoveryError(t, os.Symlink(filepath.Join(root, "missing"), filepath.Join(root, "broken")))
	t.Setenv("XDG_DATA_HOME", root)
	t.Setenv("XDG_DATA_DIRS", filepath.Join(root, "missing"))
	t.Setenv("PATH", root+":"+filepath.Join(root, "missing"))
	entries, err := ScanDesktopEntries(context.Background())
	checkDiscoveryError(t, err)
	if len(entries) != 2 || entries[0].Name != "Alpha" {
		t.Fatalf("desktop ordering=%+v", entries)
	}
	items, err := ScanPathEntries(context.Background())
	checkDiscoveryError(t, err)
	if len(items) != 2 || items[0].Label != "Alpha" {
		t.Fatalf("PATH ordering=%+v", items)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ScanDesktopEntries(ctx); err == nil {
		t.Fatal("expected cancellation during walk")
	}
	if _, err := ScanPathEntries(ctx); err == nil {
		t.Fatal("expected cancellation during directory scan")
	}
}

func TestBackgroundDesktopParseFailureRetainsError(t *testing.T) {
	root := t.TempDir()
	var entries []DesktopEntry
	checkDiscoveryError(t, appendScannedDesktop(&entries, filepath.Join(root, "removed.desktop")))
	if err := appendScannedDesktop(&entries, root); err == nil {
		t.Fatal("expected directory read failure")
	}
	path := filepath.Join(root, "bad.desktop")
	checkDiscoveryError(t, os.WriteFile(path, []byte(strings.Repeat("x", 128*1024)), 0o600))
	if err := appendScannedDesktop(&entries, path); err == nil {
		t.Fatal("expected scanner failure")
	}
	if err := appendScannedDesktop(&entries, filepath.Join(path, "impossible")); err == nil {
		t.Fatal("expected open failure")
	}
}

func TestPreloadedPathSourceDoesNotScan(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	source := NewPathTabSourceFromItems([]TabItem{{ID: "cached", Label: "cached", MatchStr: "cached", Exec: "/cached"}}, nil)
	if got := source.Filter("cached"); len(got) != 1 || got[0].Exec != "/cached" {
		t.Fatalf("cached items=%+v", got)
	}
}
