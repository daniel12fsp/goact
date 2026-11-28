package searchtower

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // Registers the SQLite database/sql driver.
	"toolkit/log"
)

func closeIndex(db *sql.DB) {
	if err := db.Close(); err != nil {
		log.Warn("search_tower/index: close database", "error", err)
	}
}

const indexSchema = 1

// SQLiteRepository persists one canonical snapshot in an atomic SQLite row.
// Connections are short-lived: reads never create directories or migrate schema.
type SQLiteRepository struct{ Path string }

// DefaultIndexPath honors the requested cache layout, including its .config segment.
func DefaultIndexPath() (string, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("search_tower/index: cache directory: %w", err)
	}
	return filepath.Join(root, ".config", "search_tower", "index.sqlite3"), nil
}

func (r SQLiteRepository) open(mode string) (*sql.DB, error) {
	absolute, err := filepath.Abs(r.Path)
	if err != nil {
		return nil, fmt.Errorf("search_tower/index: absolute path: %w", err)
	}
	uri := url.URL{Scheme: "file", Path: absolute}
	query := url.Values{"mode": {mode}, "_pragma": {"busy_timeout(25)"}}
	uri.RawQuery = query.Encode()
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, fmt.Errorf("search_tower/index: open: %w", err)
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

// Load reads a compatible snapshot. Missing caches are normal cache misses.
func (r SQLiteRepository) Load(ctx context.Context, fingerprint string) (EntrySnapshot, bool, error) {
	if _, err := os.Stat(r.Path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return EntrySnapshot{}, false, nil
		}
		return EntrySnapshot{}, false, fmt.Errorf("search_tower/index: stat: %w", err)
	}
	db, err := r.open("ro")
	if err != nil {
		return EntrySnapshot{}, false, err
	}
	defer closeIndex(db)
	var version int
	var environment string
	var payload []byte
	err = db.QueryRowContext(ctx, "SELECT version, environment, payload FROM snapshot WHERE id = 1").Scan(&version, &environment, &payload)
	if errors.Is(err, sql.ErrNoRows) {
		return EntrySnapshot{}, false, nil
	}
	if err != nil {
		return EntrySnapshot{}, false, fmt.Errorf("search_tower/index: read snapshot: %w", err)
	}
	if version != indexSchema || environment != fingerprint {
		return EntrySnapshot{}, false, nil
	}
	var snapshot EntrySnapshot
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		return EntrySnapshot{}, false, fmt.Errorf("search_tower/index: decode: %w", err)
	}
	return snapshot, true, nil
}

// Save replaces the entire generation with one atomic statement. A crash or
// concurrent reader cannot observe partially updated desktop/PATH results.
func (r SQLiteRepository) Save(ctx context.Context, fingerprint string, snapshot EntrySnapshot) error {
	payload, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("search_tower/index: encode: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(r.Path), 0o700); err != nil {
		return fmt.Errorf("search_tower/index: mkdir: %w", err)
	}
	db, err := r.open("rwc")
	if err != nil {
		return err
	}
	defer closeIndex(db)
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS snapshot (
 id INTEGER PRIMARY KEY CHECK (id = 1), version INTEGER NOT NULL,
 environment TEXT NOT NULL, payload BLOB NOT NULL)`); err != nil {
		return fmt.Errorf("search_tower/index: create schema: %w", err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO snapshot (id, version, environment, payload) VALUES (1, ?, ?, ?)
 ON CONFLICT(id) DO UPDATE SET version=excluded.version, environment=excluded.environment, payload=excluded.payload`, indexSchema, fingerprint, payload)
	if err != nil {
		return fmt.Errorf("search_tower/index: replace snapshot: %w", err)
	}
	return nil
}
