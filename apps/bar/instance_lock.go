package bar

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"toolkit/log"

	"golang.org/x/sys/unix"
)

var ErrInstanceAlreadyRunning = errors.New("instance already running")

const (
	LockRetryMax   = 10
	LockRetryDelay = 200 * time.Millisecond
)

// lockSysOps abstracts syscalls for instance lock operations, enabling DI-based testing.
type lockSysOps interface {
	flock(fd int, operation int) error
	kill(pid int, sig syscall.Signal) error
}

type realLockSysOps struct{}

func (realLockSysOps) flock(fd int, operation int) error   { return unix.Flock(fd, operation) }
func (realLockSysOps) kill(pid int, sig syscall.Signal) error { return unix.Kill(pid, sig) }

type InstanceLock struct {
	file *os.File
	path string
}

// AcquireInstanceLock acquires a file-based lock to ensure single instance.
func AcquireInstanceLock(appName string) (*InstanceLock, error) {
	return acquireInstanceLock(appName, realLockSysOps{})
}

func acquireInstanceLock(appName string, ops lockSysOps) (*InstanceLock, error) {
	name := strings.TrimSpace(appName)
	if name == "" {
		name = "ui_toolkit"
	}

	lockPath := filepath.Join(resolveLockDir(), name+".lock")
	removedStaleLock, err := removeStaleLockFile(lockPath, ops)
	if err != nil {
		return nil, fmt.Errorf("cleanup stale lock %s: %w", lockPath, err)
	}
	if removedStaleLock {
		log.Info("instance lock: removed stale lock file", "path", lockPath)
	}

	file, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open lock file %s: %w", lockPath, err)
	}

	if err := ops.flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, unix.EWOULDBLOCK) {
			if removeStaleLockByForce(lockPath, ops) {
				log.Info("instance lock: forcibly removed stale lock", "path", lockPath)
				return acquireInstanceLock(appName, ops)
			}
			return nil, fmt.Errorf("%w: %s", ErrInstanceAlreadyRunning, name)
		}
		return nil, fmt.Errorf("acquire lock %s: %w", lockPath, err)
	}

	_, _ = file.WriteString(strconv.Itoa(os.Getpid()) + "\n")
	_, _ = file.Seek(0, 0)

	return &InstanceLock{file: file, path: lockPath}, nil
}

func removeStaleLockFile(lockPath string, ops lockSysOps) (bool, error) {
	file, err := os.OpenFile(lockPath, os.O_RDWR, 0o600)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer func() { _ = file.Close() }()

	pid, hasPID := readLockPID(file)
	if !hasPID || pid <= 0 {
		return false, nil
	}

	if processExists(pid, ops) {
		return false, nil
	}

	if err := ops.flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		if errors.Is(err, unix.EWOULDBLOCK) {
			return false, nil
		}
		return false, err
	}
	defer func() { _ = ops.flock(int(file.Fd()), unix.LOCK_UN) }()

	for i := 0; i < LockRetryMax; i++ {
		if i > 0 {
			time.Sleep(LockRetryDelay)
		}
		if err := os.Remove(lockPath); err == nil {
			return true, nil
		}
		if errors.Is(err, os.ErrNotExist) {
			return true, nil
		}
	}

	return false, fmt.Errorf("failed to remove stale lock after %d retries: %s", LockRetryMax, lockPath)
}

func removeStaleLockByForce(lockPath string, ops lockSysOps) bool {
	file, err := os.OpenFile(lockPath, os.O_RDWR, 0o600)
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }()

	pid, hasPID := readLockPID(file)
	if !hasPID || pid <= 0 {
		_ = os.Remove(lockPath)
		return true
	}

	if processExists(pid, ops) {
		return false
	}

	_ = os.Remove(lockPath)
	return true
}

// readLockPID reads a PID from a lock file. Seek and ReadAll on a freshly-opened
// *os.File cannot fail, so errors are discarded (unreachable-by-design).
func readLockPID(file *os.File) (int, bool) {
	_, _ = file.Seek(0, 0)
	raw, _ := io.ReadAll(file)

	pidText := strings.TrimSpace(string(raw))
	if pidText == "" {
		return 0, false
	}

	pid, err := strconv.Atoi(pidText)
	if err != nil {
		return 0, false
	}

	return pid, true
}

// processExists checks whether a process with the given PID exists.
// Kill(pid, 0) returns nil (exists), EPERM (exists, no permission), or ESRCH (not found).
// All other errors are unreachable-by-design for signal 0.
func processExists(pid int, ops lockSysOps) bool {
	if pid <= 0 {
		return false
	}

	err := ops.kill(pid, 0)
	return err == nil || errors.Is(err, unix.EPERM)
}

func (l *InstanceLock) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}

func (l *InstanceLock) Release() error {
	if l == nil || l.file == nil {
		return nil
	}

	unlockErr := unix.Flock(int(l.file.Fd()), unix.LOCK_UN)
	closeErr := l.file.Close()
	removeErr := os.Remove(l.path)
	l.file = nil

	if unlockErr != nil {
		return fmt.Errorf("unlock %s: %w", l.path, unlockErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close %s: %w", l.path, closeErr)
	}
	if removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", l.path, removeErr)
	}

	return nil
}

// RemoveStaleLock attempts to remove a stale lock file for the given app.
func RemoveStaleLock(appName string) error {
	return removeStaleLock(appName, realLockSysOps{})
}

func removeStaleLock(appName string, ops lockSysOps) error {
	name := strings.TrimSpace(appName)
	if name == "" {
		name = "ui_toolkit"
	}

	lockPath := filepath.Join(resolveLockDir(), name+".lock")
	_, err := removeStaleLockFile(lockPath, ops)
	return err
}

func resolveLockDir() string {
	runtimeDir := strings.TrimSpace(os.Getenv("XDG_RUNTIME_DIR"))
	if runtimeDir != "" {
		return runtimeDir
	}
	return os.TempDir()
}
