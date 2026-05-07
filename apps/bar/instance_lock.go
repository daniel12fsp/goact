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

// ErrInstanceAlreadyRunning is returned when another instance is already active.
var ErrInstanceAlreadyRunning = errors.New("instance already running")

const (
	// LockRetryMax is the maximum number of retries for stale lock removal.
	LockRetryMax = 10
	// LockRetryDelay is the delay between stale lock removal retries.
	LockRetryDelay = 200 * time.Millisecond
)

// lockSysOps abstracts syscalls for instance lock operations, enabling DI-based testing.
type lockSysOps interface {
	flock(fd int, operation int) error
	kill(pid int, sig syscall.Signal) error
}

type realLockSysOps struct{}

func (realLockSysOps) flock(fd int, operation int) error      { return unix.Flock(fd, operation) }
func (realLockSysOps) kill(pid int, sig syscall.Signal) error { return unix.Kill(pid, sig) }

// InstanceLock represents an acquired single-instance lock file.
type InstanceLock struct {
	file *os.File
	path string
}

// AcquireInstanceLock acquires a file-based lock to ensure single instance.
func AcquireInstanceLock(appName string) (*InstanceLock, error) {
	return acquireInstanceLock(appName, realLockSysOps{})
}

func acquireInstanceLock(appName string, ops lockSysOps) (*InstanceLock, error) {
	name := sanitizeLockName(appName)
	lockPath := filepath.Join(resolveLockDir(), name+".lock")

	if removed, err := removeStaleLockFile(lockPath, ops); err != nil {
		return nil, fmt.Errorf("cleanup stale lock %s: %w", lockPath, err)
	} else if removed {
		log.Info("instance lock: removed stale lock file", "path", lockPath)
	}

	file, err := os.OpenFile(filepath.Clean(lockPath), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open lock file %s: %w", lockPath, err)
	}

	if retry, lockErr := handleFlockError(file, lockPath, name, ops); lockErr != nil {
		if retry {
			return acquireInstanceLock(appName, ops)
		}
		return nil, lockErr
	}

	writeLockPID(file)
	return &InstanceLock{file: file, path: lockPath}, nil
}

func sanitizeLockName(appName string) string {
	name := strings.TrimSpace(appName)
	if name == "" {
		return "ui_toolkit"
	}
	return name
}

func handleFlockError(file *os.File, lockPath, name string, ops lockSysOps) (retry bool, err error) {
	flockErr := ops.flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if flockErr == nil {
		return false, nil
	}
	if closeErr := file.Close(); closeErr != nil {
		log.Warn("instance lock: close after flock error", "error", closeErr)
	}
	if !errors.Is(flockErr, unix.EWOULDBLOCK) {
		return false, fmt.Errorf("acquire lock %s: %w", lockPath, flockErr)
	}
	if !removeStaleLockByForce(lockPath, ops) {
		return false, fmt.Errorf("%w: %s", ErrInstanceAlreadyRunning, name)
	}
	log.Info("instance lock: forcibly removed stale lock", "path", lockPath)
	return true, nil
}

func writeLockPID(file *os.File) {
	if _, err := file.WriteString(strconv.Itoa(os.Getpid()) + "\n"); err != nil {
		log.Warn("instance lock: write pid to lock file", "error", err)
	}
	if _, err := file.Seek(0, 0); err != nil {
		log.Warn("instance lock: seek lock file after write", "error", err)
	}
}

func removeStaleLockFile(lockPath string, ops lockSysOps) (bool, error) {
	file, err := openStaleLockFile(lockPath)
	if err != nil || file == nil {
		return false, err
	}
	defer safeCloseStaleFile(file)

	pid, hasPID := readLockPID(file)
	if !hasPID || pid <= 0 || processExists(pid, ops) {
		return false, nil
	}

	if err := ops.flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		if errors.Is(err, unix.EWOULDBLOCK) {
			return false, nil
		}
		return false, err
	}
	defer safeUnlockStaleFile(int(file.Fd()), ops)

	return retryRemoveLockFile(lockPath), nil
}

func openStaleLockFile(lockPath string) (*os.File, error) {
	file, err := os.OpenFile(filepath.Clean(lockPath), os.O_RDWR, 0o600)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return file, err
}

func safeCloseStaleFile(file *os.File) {
	if err := file.Close(); err != nil {
		log.Warn("instance lock: close stale lock file", "error", err)
	}
}

func safeUnlockStaleFile(fd int, ops lockSysOps) {
	if err := ops.flock(fd, unix.LOCK_UN); err != nil {
		log.Warn("instance lock: unlock stale lock file", "error", err)
	}
}

func retryRemoveLockFile(lockPath string) bool {
	for i := 0; i < LockRetryMax; i++ {
		if i > 0 {
			time.Sleep(LockRetryDelay)
		}
		err := os.Remove(lockPath)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			return true
		}
	}
	return false
}

func removeStaleLockByForce(lockPath string, ops lockSysOps) bool {
	cleanPath := filepath.Clean(lockPath)
	file, err := os.OpenFile(cleanPath, os.O_RDWR, 0o600)
	if err != nil {
		return false
	}
	defer func() {
		if err := file.Close(); err != nil {
			log.Warn("instance lock: close force remove file", "error", err)
		}
	}()

	pid, hasPID := readLockPID(file)
	if !hasPID || pid <= 0 {
		if err := os.Remove(lockPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Warn("instance lock: remove lock path (force, no pid)", "error", err)
		}
		return true
	}

	if processExists(pid, ops) {
		return false
	}

	if err := os.Remove(lockPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Warn("instance lock: remove lock path (force)", "error", err)
	}
	return true
}

// readLockPID reads a PID from a lock file. Seek and ReadAll on a freshly-opened
// *os.File cannot fail in normal operation; errors are logged as a safety net.
func readLockPID(file *os.File) (int, bool) {
	if _, err := file.Seek(0, 0); err != nil {
		log.Debug("instance lock: seek in readLockPID", "error", err)
		return 0, false
	}
	raw, err := io.ReadAll(file)
	if err != nil {
		log.Debug("instance lock: read in readLockPID", "error", err)
		return 0, false
	}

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

// Path returns the lock file path.
func (l *InstanceLock) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}

// Release unlocks and removes the lock file.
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
