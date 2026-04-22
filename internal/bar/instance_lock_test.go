package bar

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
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

func TestAcquireInstanceLockRemovesStaleLockFromDeadPID(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	name := "my_bar_test_stale"
	lockPath := filepath.Join(runtimeDir, name+".lock")
	deadPID := nonExistentPID(t)

	if err := os.WriteFile(lockPath, []byte(strconv.Itoa(deadPID)+"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	lock, err := AcquireInstanceLock(name)
	if err != nil {
		t.Fatalf("AcquireInstanceLock() error = %v", err)
	}

	if lock.Path() != lockPath {
		t.Fatalf("lock path = %q, want %q", lock.Path(), lockPath)
	}

	content, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	if gotPID, err := strconv.Atoi(strings.TrimSpace(string(content))); err != nil || gotPID != os.Getpid() {
		t.Fatalf("lock pid = %q (%v), want %d", string(content), err, os.Getpid())
	}

	if err := lock.Release(); err != nil {
		t.Fatalf("Release() error = %v", err)
	}
}

func TestAcquireInstanceLockDoesNotRemoveActiveLockOnDeadPIDContent(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	name := "my_bar_test_active"
	lockOne, err := AcquireInstanceLock(name)
	if err != nil {
		t.Fatalf("first AcquireInstanceLock() error = %v", err)
	}

	deadPID := nonExistentPID(t)
	if err := os.WriteFile(lockOne.Path(), []byte(strconv.Itoa(deadPID)+"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	lockTwo, err := AcquireInstanceLock(name)
	if !errors.Is(err, ErrInstanceAlreadyRunning) {
		t.Fatalf("second AcquireInstanceLock() err = %v, want ErrInstanceAlreadyRunning", err)
	}
	if lockTwo != nil {
		t.Fatalf("second AcquireInstanceLock() lock = %#v, want nil", lockTwo)
	}

	if _, statErr := os.Stat(lockOne.Path()); statErr != nil {
		t.Fatalf("lock file should still exist while actively locked: %v", statErr)
	}

	if err := lockOne.Release(); err != nil {
		t.Fatalf("Release() error = %v", err)
	}
}

func nonExistentPID(t *testing.T) int {
	t.Helper()

	for pid := 1 << 30; pid > (1 << 29); pid-- {
		err := unix.Kill(pid, 0)
		if errors.Is(err, unix.ESRCH) {
			return pid
		}
	}

	t.Fatal("failed to find non-existent pid")
	return 0
}
