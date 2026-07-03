package calendar

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// ErrNotPresent indicates a stored file does not exist yet (first sync).
var ErrNotPresent = errors.New("calendar: not present")

// Storage persists the two ICS artifacts: the per-calendar raw baseline (diff
// source) and the consolidated display calendar. Implementations must be safe
// for concurrent use from the sync goroutine.
type Storage interface {
	ReadRaw(calendarID string) ([]byte, error)
	WriteRaw(calendarID string, data []byte) error
	RawExists(calendarID string) bool
	ReadConsolidated() ([]byte, error)
	WriteConsolidated(data []byte) error
}

// FileStorage stores ICS files under a root directory. Raw files are named
// <id>.ics; the consolidated calendar is consolidated.ics.
type FileStorage struct {
	root string
}

// NewFileStorage creates a storage rooted at dir, creating it if needed.
func NewFileStorage(dir string) (*FileStorage, error) {
	if dir == "" {
		return nil, errors.New("calendar: storage dir is empty")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("calendar: create storage dir: %w", err)
	}
	return &FileStorage{root: dir}, nil
}

func (s *FileStorage) ReadRaw(calendarID string) ([]byte, error) {
	b, err := os.ReadFile(s.rawPath(calendarID))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotPresent
	}
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (s *FileStorage) WriteRaw(calendarID string, data []byte) error {
	return os.WriteFile(s.rawPath(calendarID), data, 0o600)
}

func (s *FileStorage) RawExists(calendarID string) bool {
	_, err := os.Stat(s.rawPath(calendarID))
	return err == nil
}

func (s *FileStorage) ReadConsolidated() ([]byte, error) {
	b, err := os.ReadFile(s.consolidatedPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotPresent
	}
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (s *FileStorage) WriteConsolidated(data []byte) error {
	return os.WriteFile(s.consolidatedPath(), data, 0o600)
}

func (s *FileStorage) rawPath(calendarID string) string {
	return filepath.Join(s.root, safeName(calendarID)+".ics")
}

func (s *FileStorage) consolidatedPath() string {
	return filepath.Join(s.root, "consolidated.ics")
}

// safeName reduces a calendar ID to filesystem-safe characters.
var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]`)

func safeName(id string) string {
	s := unsafeName.ReplaceAllString(id, "_")
	if s == "" {
		return "calendar"
	}
	return s
}
