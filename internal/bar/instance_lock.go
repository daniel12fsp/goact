package bar

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"my_bar/internal/log"

	"golang.org/x/sys/unix"
)

var ErrInstanceAlreadyRunning = errors.New("instance already running")

const (
	LockRetryMax   = 10
	LockRetryDelay = 200 * time.Millisecond
)

type InstanceLock struct {
	file *os.File
	path string
}

func AcquireInstanceLock(appName string) (*InstanceLock, error) {
	name := strings.TrimSpace(appName)
	if name == "" {
		name = "my_bar"
	}

	lockPath := filepath.Join(resolveLockDir(), name+".lock")
	removedStaleLock, err := removeStaleLockFile(lockPath)
	if err != nil {
		return nil, fmt.Errorf("cleanup stale lock %s: %w", lockPath, err)
	}
	if removedStaleLock {
		log.Info("instance lock: removed stale lock file", "path", lockPath)
	}

	file, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s", ErrInstanceAlreadyRunning, name)
		}
		return nil, fmt.Errorf("open lock file %s: %w", lockPath, err)
	}

	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, unix.EWOULDBLOCK) {
			if removeStaleLockByForce(lockPath) {
				log.Info("instance lock: forcibly removed stale lock", "path", lockPath)
				return AcquireInstanceLock(appName)
			}
			return nil, fmt.Errorf("%w: %s", ErrInstanceAlreadyRunning, name)
		}
		return nil, fmt.Errorf("acquire lock %s: %w", lockPath, err)
	}

	if err := file.Truncate(0); err == nil {
		_, _ = file.WriteString(strconv.Itoa(os.Getpid()) + "\n")
		_, _ = file.Seek(0, 0)
	}

	return &InstanceLock{file: file, path: lockPath}, nil
}

func removeStaleLockFile(lockPath string) (bool, error) {
	file, err := os.OpenFile(lockPath, os.O_RDWR, 0o600)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer func() {
		_ = file.Close()
	}()

	pid, hasPID := readLockPID(file)
	if !hasPID || pid <= 0 {
		return false, nil
	}

	exists, err := processExists(pid)
	if err != nil {
		return false, nil
	}
	if exists {
		return false, nil
	}

	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		if errors.Is(err, unix.EWOULDBLOCK) {
			return false, nil
		}
		return false, err
	}
	defer func() {
		_ = unix.Flock(int(file.Fd()), unix.LOCK_UN)
	}()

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

func removeStaleLockByForce(lockPath string) bool {
	file, err := os.OpenFile(lockPath, os.O_RDWR, 0o600)
	if err != nil {
		return false
	}
	defer func() {
		_ = file.Close()
	}()

	pid, hasPID := readLockPID(file)
	if !hasPID || pid <= 0 {
		_ = os.Remove(lockPath)
		return true
	}

	exists, err := processExists(pid)
	if err != nil || exists {
		return false
	}

	_ = os.Remove(lockPath)
	return true
}

func readLockPID(file *os.File) (int, bool) {
	if _, err := file.Seek(0, 0); err != nil {
		return 0, false
	}

	raw, err := io.ReadAll(file)
	if err != nil {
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

func processExists(pid int) (bool, error) {
	if pid <= 0 {
		return false, nil
	}

	err := unix.Kill(pid, 0)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, unix.EPERM) {
		return true, nil
	}
	if errors.Is(err, unix.ESRCH) {
		return false, nil
	}

	return false, err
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

func RemoveStaleLock(appName string) error {
	name := strings.TrimSpace(appName)
	if name == "" {
		name = "my_bar"
	}

	lockPath := filepath.Join(resolveLockDir(), name+".lock")
	_, err := removeStaleLockFile(lockPath)
	return err
}

func resolveLockDir() string {
	runtimeDir := strings.TrimSpace(os.Getenv("XDG_RUNTIME_DIR"))
	if runtimeDir != "" {
		return runtimeDir
	}
	return os.TempDir()
}
