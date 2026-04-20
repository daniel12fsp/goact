package sysutil

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

var ErrInstanceAlreadyRunning = errors.New("instance already running")

var WasLockedOut bool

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

	file, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open lock file %s: %w", lockPath, err)
	}

	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, unix.EWOULDBLOCK) {
			WasLockedOut = true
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

func resolveLockDir() string {
	runtimeDir := strings.TrimSpace(os.Getenv("XDG_RUNTIME_DIR"))
	if runtimeDir != "" {
		return runtimeDir
	}
	return os.TempDir()
}
