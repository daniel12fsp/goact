package sysutil

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAcquireInstanceLockUsesRuntimeDir(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	lock, err := AcquireInstanceLock("my_bar_test_runtime")
	if err != nil {
		t.Fatalf("AcquireInstanceLock() error = %v", err)
	}

	if got, want := filepath.Dir(lock.Path()), runtimeDir; got != want {
		t.Fatalf("lock dir = %q, want %q", got, want)
	}

	if _, err := os.Stat(lock.Path()); err != nil {
		t.Fatalf("lock file should exist while locked: %v", err)
	}

	if err := lock.Release(); err != nil {
		t.Fatalf("Release() error = %v", err)
	}

	if _, err := os.Stat(lock.Path()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lock file should be removed on release, stat err = %v", err)
	}
}

func TestAcquireInstanceLockBlocksSecondAcquire(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	lockOne, err := AcquireInstanceLock("my_bar_test_single")
	if err != nil {
		t.Fatalf("first AcquireInstanceLock() error = %v", err)
	}

	lockTwo, err := AcquireInstanceLock("my_bar_test_single")
	if !errors.Is(err, ErrInstanceAlreadyRunning) {
		t.Fatalf("second AcquireInstanceLock() err = %v, want ErrInstanceAlreadyRunning", err)
	}
	if lockTwo != nil {
		t.Fatalf("second AcquireInstanceLock() lock = %#v, want nil", lockTwo)
	}

	if err := lockOne.Release(); err != nil {
		t.Fatalf("first Release() error = %v", err)
	}

	lockThree, err := AcquireInstanceLock("my_bar_test_single")
	if err != nil {
		t.Fatalf("third AcquireInstanceLock() error after release = %v", err)
	}
	if err := lockThree.Release(); err != nil {
		t.Fatalf("third Release() error = %v", err)
	}
}
