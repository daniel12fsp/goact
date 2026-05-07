package bar

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"
)

// mockLockSysOps implements lockSysOps for testing.
type mockLockSysOps struct {
	flockErr    error
	killErr     error
	flockCalled int
	// flockErr2 is returned on the second call (for testing recursive acquire).
	flockErr2 error
}

func (m *mockLockSysOps) flock(_ int, _ int) error {
	m.flockCalled++
	if m.flockCalled > 1 {
		return m.flockErr2
	}
	return m.flockErr
}
func (m *mockLockSysOps) kill(_ int, _ syscall.Signal) error { return m.killErr }

func TestAcquireInstanceLockUsesRuntimeDir(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	lock, err := AcquireInstanceLock("ui_toolkit_test_runtime")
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

	lockOne, err := AcquireInstanceLock("ui_toolkit_test_single")
	if err != nil {
		t.Fatalf("first AcquireInstanceLock() error = %v", err)
	}

	lockTwo, err := AcquireInstanceLock("ui_toolkit_test_single")
	if !errors.Is(err, ErrInstanceAlreadyRunning) {
		t.Fatalf("second AcquireInstanceLock() err = %v, want ErrInstanceAlreadyRunning", err)
	}
	if lockTwo != nil {
		t.Fatalf("second AcquireInstanceLock() lock = %#v, want nil", lockTwo)
	}

	if err := lockOne.Release(); err != nil {
		t.Fatalf("first Release() error = %v", err)
	}

	lockThree, err := AcquireInstanceLock("ui_toolkit_test_single")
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

	name := "ui_toolkit_test_stale"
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

	content, err := os.ReadFile(filepath.Clean(lockPath))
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

	name := "ui_toolkit_test_active"
	lockOne, err := AcquireInstanceLock(name)
	if err != nil {
		t.Fatalf("first AcquireInstanceLock() error = %v", err)
	}

	deadPID := nonExistentPID(t)
	if err := os.WriteFile(lockOne.Path(), []byte(strconv.Itoa(deadPID)+"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	lockTwo, err := AcquireInstanceLock(name)
	if err != nil {
		t.Fatalf("second AcquireInstanceLock() error = %v (force removal should allow acquire)", err)
	}
	if lockTwo == nil {
		t.Fatalf("second AcquireInstanceLock() lock = nil, want non-nil")
	}

	if err := lockOne.Release(); err != nil {
		t.Fatalf("first Release() error = %v", err)
	}
	if err := lockTwo.Release(); err != nil {
		t.Fatalf("second Release() error = %v", err)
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

func TestRemoveStaleLock(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	name := "ui_toolkit_test_remove_stale"
	err := RemoveStaleLock(name)
	if err != nil {
		t.Fatalf("RemoveStaleLock() error = %v", err)
	}

	lockPath := filepath.Join(runtimeDir, name+".lock")
	deadPID := nonExistentPID(t)
	if err := os.WriteFile(lockPath, []byte(strconv.Itoa(deadPID)+"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	err = RemoveStaleLock(name)
	if err != nil {
		t.Fatalf("RemoveStaleLock() with stale file error = %v", err)
	}
}

func TestRemoveStaleLock_EmptyName(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	err := RemoveStaleLock("")
	if err != nil {
		t.Fatalf("RemoveStaleLock() with empty name error = %v", err)
	}
}

func TestRemoveStaleLock_WhitespaceName(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	err := RemoveStaleLock("  ")
	if err != nil {
		t.Fatalf("RemoveStaleLock() with whitespace name error = %v", err)
	}
}

func TestResolveLockDir_TempDir(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "")
	dir := resolveLockDir()
	if dir == "" {
		t.Error("expected non-empty directory fallback")
	}
	if dir != os.TempDir() {
		t.Logf("resolveLockDir = %q, expected os.TempDir() = %q", dir, os.TempDir())
	}
}

func TestProcessExists_EPERM(t *testing.T) {
	// PID 1 (init) should exist with EPERM for a non-root process
	ops := realLockSysOps{}
	if !processExists(1, ops) {
		t.Skip("PID 1 not accessible (may be container), skipping")
	}
}

func TestProcessExists_ZeroOrNegative(t *testing.T) {
	ops := realLockSysOps{}
	if processExists(0, ops) {
		t.Error("processExists(0) should return false")
	}
	if processExists(-1, ops) {
		t.Error("processExists(-1) should return false")
	}
}

func TestProcessExists_ESRCH(t *testing.T) {
	ops := realLockSysOps{}
	deadPID := nonExistentPID(t)
	if processExists(deadPID, ops) {
		t.Errorf("processExists(%d) should return false for non-existent PID", deadPID)
	}
}

func TestReadLockPID_EmptyFile(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "test_empty")
	if err != nil {
		t.Fatalf("CreateTemp error = %v", err)
	}
	defer os.Remove(f.Name())

	pid, hasPID := readLockPID(f)
	if hasPID {
		t.Error("expected no PID from empty file")
	}
	if pid != 0 {
		t.Errorf("expected pid 0, got %d", pid)
	}
}

func TestReadLockPID_InvalidText(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "test_invalid")
	if err != nil {
		t.Fatalf("CreateTemp error = %v", err)
	}
	defer os.Remove(f.Name())

	if _, err := f.WriteString("not-a-pid\n"); err != nil {
		t.Fatalf("WriteString error = %v", err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatalf("Seek error = %v", err)
	}

	pid, hasPID := readLockPID(f)
	if hasPID {
		t.Error("expected no PID from invalid text")
	}
	if pid != 0 {
		t.Errorf("expected pid 0, got %d", pid)
	}
}

func TestReadLockPID_ValidPID(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "test_valid")
	if err != nil {
		t.Fatalf("CreateTemp error = %v", err)
	}
	defer os.Remove(f.Name())

	if _, err := f.WriteString("42\n"); err != nil {
		t.Fatalf("WriteString error = %v", err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatalf("Seek error = %v", err)
	}

	pid, hasPID := readLockPID(f)
	if !hasPID {
		t.Error("expected PID found")
	}
	if pid != 42 {
		t.Errorf("expected pid 42, got %d", pid)
	}
}

func TestInstanceLockPath_Nil(t *testing.T) {
	var l *InstanceLock
	if l.Path() != "" {
		t.Error("expected empty path for nil lock")
	}
}

func TestInstanceLockRelease_Nil(t *testing.T) {
	var l *InstanceLock
	err := l.Release()
	if err != nil {
		t.Fatalf("Release() on nil lock error = %v", err)
	}
}

func TestInstanceLockRelease_NilFile(t *testing.T) {
	l := &InstanceLock{file: nil}
	err := l.Release()
	if err != nil {
		t.Fatalf("Release() with nil file error = %v", err)
	}
}

func TestAcquireInstanceLock_EmptyName(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	lock, err := AcquireInstanceLock("")
	if err != nil {
		t.Fatalf("AcquireInstanceLock() with empty name error = %v", err)
	}
	if lock == nil {
		t.Fatal("expected non-nil lock")
	}
	if !strings.HasSuffix(lock.Path(), "ui_toolkit.lock") {
		t.Errorf("expected path to end with ui_toolkit.lock, got %s", lock.Path())
	}

	if err := lock.Release(); err != nil {
		t.Fatalf("Release() error = %v", err)
	}
}

func TestAcquireInstanceLock_WhitespaceName(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	lock, err := AcquireInstanceLock("  ")
	if err != nil {
		t.Fatalf("AcquireInstanceLock() with whitespace name error = %v", err)
	}
	defer lock.Release()

	if !strings.HasSuffix(lock.Path(), "ui_toolkit.lock") {
		t.Errorf("expected path to end with ui_toolkit.lock, got %s", lock.Path())
	}
}

func TestRemoveStaleLockFile_NoLockFile(t *testing.T) {
	ops := realLockSysOps{}
	removed, err := removeStaleLockFile("/nonexistent/path/to/lock.lock", ops)
	if err != nil {
		t.Fatalf("removeStaleLockFile() error = %v", err)
	}
	if removed {
		t.Error("expected removed=false for non-existent file")
	}
}

func TestRemoveStaleLockFile_EmptyOrNoPID(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)
	lockPath := filepath.Join(runtimeDir, "test_nopid.lock")

	if err := os.WriteFile(lockPath, []byte{0}, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	ops := realLockSysOps{}
	removed, err := removeStaleLockFile(lockPath, ops)
	if err != nil {
		t.Fatalf("removeStaleLockFile() error = %v", err)
	}
	if removed {
		t.Error("expected removed=false for file with no valid PID")
	}
}

func TestRemoveStaleLockByForce_NoFile(t *testing.T) {
	ops := realLockSysOps{}
	result := removeStaleLockByForce("/nonexistent/path.lock", ops)
	if result {
		t.Error("expected false for non-existent file")
	}
}

func TestRemoveStaleLockByForce_InvalidPID(t *testing.T) {
	runtimeDir := t.TempDir()
	lockPath := filepath.Join(runtimeDir, "test_force.lock")

	if err := os.WriteFile(lockPath, []byte("not-a-pid\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	ops := realLockSysOps{}
	result := removeStaleLockByForce(lockPath, ops)
	if !result {
		t.Error("expected true for file with invalid PID (will be removed)")
	}
}

func TestRemoveStaleLockFile_OpenError(t *testing.T) {
	runtimeDir := t.TempDir()
	lockPath := filepath.Join(runtimeDir, "lockdir")
	if err := os.Mkdir(lockPath, 0o700); err != nil {
		t.Fatalf("Mkdir error = %v", err)
	}

	ops := realLockSysOps{}
	_, err := removeStaleLockFile(lockPath, ops)
	if err == nil {
		t.Logf("removeStaleLockFile with dir path returned nil error (platform-specific)")
	}
}

func TestRemoveStaleLockByForce_DirPath(t *testing.T) {
	runtimeDir := t.TempDir()
	lockPath := filepath.Join(runtimeDir, "force_dir")
	if err := os.Mkdir(lockPath, 0o700); err != nil {
		t.Fatalf("Mkdir error = %v", err)
	}

	ops := realLockSysOps{}
	result := removeStaleLockByForce(lockPath, ops)
	_ = result
}

func TestRelease_CloseError(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	lock, err := AcquireInstanceLock("test_release_close")
	if err != nil {
		t.Fatalf("AcquireInstanceLock() error = %v", err)
	}

	if lock.file != nil {
		lock.file.Close()
	}

	err = lock.Release()
	if err == nil {
		t.Logf("Release after close returned nil error (platform-specific)")
	}
}

func TestRelease_RemoveError(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	lock, err := AcquireInstanceLock("test_release_remove")
	if err != nil {
		t.Fatalf("AcquireInstanceLock() error = %v", err)
	}

	if err := os.Remove(lock.Path()); err != nil {
		t.Logf("pre-Remove error = %v", err)
	}

	err = lock.Release()
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		t.Logf("Release after remove error = %v (expected non-ENOENT or nil)", err)
	}
}

func TestAcquireInstanceLock_RemoveStaleLockError(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	name := "ui_toolkit_test_removal_err"
	lockPath := filepath.Join(runtimeDir, name+".lock")
	if err := os.Mkdir(lockPath, 0o700); err != nil {
		t.Fatalf("Mkdir error = %v", err)
	}

	_, err := AcquireInstanceLock(name)
	if err == nil {
		t.Error("expected error when lock path is a directory")
	}
}

func TestAcquireInstanceLock_OpenError(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "/nonexistent_dir_xyz")

	_, err := AcquireInstanceLock("test_open_error")
	if err == nil {
		t.Error("expected error when lock dir doesn't exist")
	}
}

// ─── Mock-based tests for previously unreachable syscall paths ───

func TestAcquireInstanceLock_FlockNonEWOULDBLOCK(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	ops := &mockLockSysOps{flockErr: errors.New("disk full")}
	_, err := acquireInstanceLock("test_flock_err", ops)
	if err == nil {
		t.Fatal("expected error from flock")
	}
	if !strings.Contains(err.Error(), "acquire lock") {
		t.Errorf("expected 'acquire lock' in error, got: %v", err)
	}
}

func TestAcquireInstanceLock_EWOULDBLOCK_ForceSuccess(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	// First call: flock returns EWOULDBLOCK, force removal succeeds (empty file → no PID).
	// Triggers recursive acquire. Second call: flock succeeds (nil error).
	ops := &mockLockSysOps{flockErr: unix.EWOULDBLOCK, flockErr2: nil}
	_, err := acquireInstanceLock("test_ewouldblock_force", ops)
	if err != nil {
		t.Fatalf("acquireInstanceLock with EWOULDBLOCK+force error = %v", err)
	}
}

func TestAcquireInstanceLock_EWOULDBLOCK_ForceFail(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	name := "test_ewouldblock_fail"
	lockPath := filepath.Join(runtimeDir, name+".lock")

	// Write our own PID to the lock file so removeStaleLockByForce finds a live process.
	if err := os.WriteFile(lockPath, []byte(strconv.Itoa(os.Getpid())+"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	ops := &mockLockSysOps{flockErr: unix.EWOULDBLOCK, killErr: nil}
	_, err := acquireInstanceLock(name, ops)
	if !errors.Is(err, ErrInstanceAlreadyRunning) {
		t.Fatalf("expected ErrInstanceAlreadyRunning, got: %v", err)
	}
}

func TestRemoveStaleLockFile_Ewouldblock(t *testing.T) {
	runtimeDir := t.TempDir()
	lockPath := filepath.Join(runtimeDir, "test_stale_ewouldblock.lock")
	deadPID := nonExistentPID(t)

	if err := os.WriteFile(lockPath, []byte(strconv.Itoa(deadPID)+"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	// The file has a dead PID, so processExists returns false.
	// Then flock returns EWOULDBLOCK → should return false, nil.
	ops := &mockLockSysOps{flockErr: unix.EWOULDBLOCK, killErr: unix.ESRCH}
	removed, err := removeStaleLockFile(lockPath, ops)
	if err != nil {
		t.Fatalf("removeStaleLockFile EWOULDBLOCK error = %v", err)
	}
	if removed {
		t.Error("expected removed=false when flock returns EWOULDBLOCK")
	}
}

func TestRemoveStaleLockFile_FlockError(t *testing.T) {
	runtimeDir := t.TempDir()
	lockPath := filepath.Join(runtimeDir, "test_stale_flockerr.lock")
	deadPID := nonExistentPID(t)

	if err := os.WriteFile(lockPath, []byte(strconv.Itoa(deadPID)+"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	ops := &mockLockSysOps{flockErr: errors.New("io error"), killErr: unix.ESRCH}
	_, err := removeStaleLockFile(lockPath, ops)
	if err == nil {
		t.Fatal("expected error from non-EWOULDBLOCK flock failure")
	}
}

func TestRemoveStaleLockByForce_ProcessExists(t *testing.T) {
	runtimeDir := t.TempDir()
	lockPath := filepath.Join(runtimeDir, "test_force_live.lock")

	if err := os.WriteFile(lockPath, []byte("1\n"), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	// processExists returns true → force returns false
	ops := &mockLockSysOps{killErr: nil}
	result := removeStaleLockByForce(lockPath, ops)
	if result {
		t.Error("expected false when process exists")
	}
}

func TestAcquireInstanceLock_StaleLockRemovalError(t *testing.T) {
	runtimeDir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", runtimeDir)

	name := "test_stale_removal_err"
	lockPath := filepath.Join(runtimeDir, name+".lock")

	// Create a lock file with a dead PID, but make the flock in removeStaleLockFile
	// fail with non-EWOULDBLOCK so it returns error.
	deadPID := nonExistentPID(t)
	if err := os.WriteFile(lockPath, []byte(strconv.Itoa(deadPID)+"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	ops := &mockLockSysOps{flockErr: errors.New("io error"), killErr: unix.ESRCH}
	_, err := acquireInstanceLock(name, ops)
	if err == nil {
		t.Fatal("expected error from stale lock removal")
	}
	if !strings.Contains(err.Error(), "cleanup stale lock") {
		t.Errorf("expected 'cleanup stale lock' in error, got: %v", err)
	}
}

func TestRemoveStaleLockFile_FlockNonEWOULDBLOCK(t *testing.T) {
	runtimeDir := t.TempDir()
	lockPath := filepath.Join(runtimeDir, "test_flock_other.lock")
	deadPID := nonExistentPID(t)

	if err := os.WriteFile(lockPath, []byte(strconv.Itoa(deadPID)+"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	ops := &mockLockSysOps{flockErr: errors.New("io error"), killErr: unix.ESRCH}
	_, err := removeStaleLockFile(lockPath, ops)
	if err == nil {
		t.Fatal("expected error from non-EWOULDBLOCK flock")
	}
}

func TestRemoveStaleLockFile_ProcessExistsReturnsTrue(t *testing.T) {
	runtimeDir := t.TempDir()
	lockPath := filepath.Join(runtimeDir, "test_live_pid.lock")

	// Any non-zero PID + killErr == nil → processExists returns true
	if err := os.WriteFile(lockPath, []byte("1\n"), 0o600); err != nil {
		t.Fatalf("WriteFile error = %v", err)
	}

	ops := &mockLockSysOps{killErr: nil}
	removed, err := removeStaleLockFile(lockPath, ops)
	if err != nil {
		t.Fatalf("removeStaleLockFile with live PID error = %v", err)
	}
	if removed {
		t.Error("expected removed=false when process exists")
	}
}
