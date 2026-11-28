package searchtower

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"search_tower/tabs"
)

func checkIndexError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDefaultIndexPath(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	path, err := DefaultIndexPath()
	checkIndexError(t, err)
	if path != filepath.Join(os.Getenv("XDG_CACHE_HOME"), ".config/search_tower/index.sqlite3") {
		t.Fatalf("path=%q", path)
	}
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("HOME", t.TempDir())
	path, err = DefaultIndexPath()
	checkIndexError(t, err)
	if path != filepath.Join(os.Getenv("HOME"), ".cache/.config/search_tower/index.sqlite3") {
		t.Fatalf("fallback=%q", path)
	}
	t.Setenv("HOME", "")
	if _, err := DefaultIndexPath(); err == nil {
		t.Fatal("expected missing-home error")
	}
}

func testSnapshot() EntrySnapshot {
	return EntrySnapshot{Desktop: []tabs.DesktopEntry{{Name: "Editor", Exec: "editor", Icon: "editor", Keywords: []string{"code"}, Categories: []string{"Development"}}},
		Path: []tabs.TabItem{{ID: "editor", Label: "editor", MatchStr: "editor", Exec: "/bin/editor"}}}
}

func assertSnapshot(t *testing.T, repo SQLiteRepository, want EntrySnapshot) {
	t.Helper()
	got, hit, err := repo.Load(context.Background(), "env")
	checkIndexError(t, err)
	if !hit || !reflect.DeepEqual(got, want) {
		t.Fatalf("snapshot=%+v hit=%v want=%+v", got, hit, want)
	}
}

func TestSQLiteSnapshotRoundTripAndCompatibility(t *testing.T) {
	ctx := context.Background()
	repo := SQLiteRepository{Path: filepath.Join(t.TempDir(), "nested/index.sqlite3")}
	_, hit, err := repo.Load(ctx, "env")
	checkIndexError(t, err)
	if hit {
		t.Fatal("missing database hit")
	}
	if _, err := os.Stat(filepath.Dir(repo.Path)); !os.IsNotExist(err) {
		t.Fatal("cache read created directories")
	}
	checkIndexError(t, repo.Save(ctx, "env", testSnapshot()))
	assertSnapshot(t, repo, testSnapshot())
	_, hit, err = repo.Load(ctx, "other")
	checkIndexError(t, err)
	if hit {
		t.Fatal("incompatible environment hit")
	}
	db, err := repo.open("rw")
	checkIndexError(t, err)
	defer closeIndex(db)
	_, err = db.Exec("UPDATE snapshot SET version = 99")
	checkIndexError(t, err)
	_, hit, err = repo.Load(ctx, "env")
	checkIndexError(t, err)
	if hit {
		t.Fatal("incompatible schema hit")
	}
	_, err = db.Exec("UPDATE snapshot SET version = 1, payload = 'invalid'")
	checkIndexError(t, err)
	if _, _, err := repo.Load(ctx, "env"); err == nil {
		t.Fatal("expected malformed payload error")
	}
	checkIndexError(t, repo.Save(ctx, "env", EntrySnapshot{}))
	assertSnapshot(t, repo, EntrySnapshot{})
}

func TestSQLiteSnapshotRollbackAndLock(t *testing.T) {
	ctx := context.Background()
	repo := SQLiteRepository{Path: filepath.Join(t.TempDir(), "index.sqlite3")}
	checkIndexError(t, repo.Save(ctx, "env", testSnapshot()))
	db, err := repo.open("rw")
	checkIndexError(t, err)
	defer closeIndex(db)
	tx, err := db.BeginTx(ctx, nil)
	checkIndexError(t, err)
	defer func() { _ = tx.Rollback() }()
	_, err = tx.Exec("UPDATE snapshot SET payload = '{}' WHERE id=1")
	checkIndexError(t, err)
	assertSnapshot(t, repo, testSnapshot())
	if err := repo.Save(ctx, "env", EntrySnapshot{}); err == nil {
		t.Fatal("expected bounded lock failure")
	}
	checkIndexError(t, tx.Rollback())
	assertSnapshot(t, repo, testSnapshot())
}

func TestSQLiteSnapshotErrors(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "index.sqlite3")
	checkIndexError(t, os.WriteFile(path, []byte("not sqlite"), 0o600))
	repo := SQLiteRepository{Path: path}
	if _, _, err := repo.Load(ctx, "env"); err == nil {
		t.Fatal("expected corrupt database error")
	}
	if err := repo.Save(ctx, "env", testSnapshot()); err == nil {
		t.Fatal("expected corrupt database write error")
	}
	repo.Path = filepath.Join(path, "impossible/index.sqlite3")
	if err := repo.Save(ctx, "env", testSnapshot()); err == nil {
		t.Fatal("expected parent-file error")
	}
	repo.Path = filepath.Join(t.TempDir(), "cancelled.sqlite3")
	checkIndexError(t, repo.Save(ctx, "env", testSnapshot()))
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := repo.Load(cancelled, "env"); err == nil {
		t.Fatal("expected cancelled read")
	}
	if err := repo.Save(cancelled, "env", testSnapshot()); err == nil {
		t.Fatal("expected cancelled write")
	}
}
