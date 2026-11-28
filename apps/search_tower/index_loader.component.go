package searchtower

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"sync"
	"time"

	"search_tower/tabs"
	"toolkit/log"
)

// FilesystemScanner discovers only the configured source types.
type FilesystemScanner struct{}

// Scan returns a complete snapshot, retaining the previous generation on any failure.
func (FilesystemScanner) Scan(ctx context.Context, config Config) (EntrySnapshot, error) {
	var snapshot EntrySnapshot
	seen := make(map[TabType]bool)
	for _, tab := range config.Tabs {
		if err := ctx.Err(); err != nil {
			return EntrySnapshot{}, fmt.Errorf("search_tower/index: cancelled: %w", err)
		}
		if seen[tab.Type] {
			continue
		}
		seen[tab.Type] = true
		var err error
		switch tab.Type {
		case TabTypeDesktop:
			snapshot.Desktop, err = tabs.ScanDesktopEntries(ctx)
		case TabTypePath:
			snapshot.Path, err = tabs.ScanPathEntries(ctx)
		}
		if err != nil {
			return EntrySnapshot{}, fmt.Errorf("search_tower/index: discover %s: %w", tab.Type, err)
		}
	}
	return snapshot, nil
}

// IndexFingerprint invalidates snapshots when discovery inputs or configured tabs change.
func IndexFingerprint(config Config) string {
	inputs := []string{os.Getenv("HOME"), os.Getenv("PATH"), os.Getenv("XDG_DATA_HOME"), os.Getenv("XDG_DATA_DIRS"),
		os.Getenv("LANG"), os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("XDG_CURRENT_DESKTOP")}
	for _, tab := range config.Tabs {
		inputs = append(inputs, tab.ID, string(tab.Type))
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%q", inputs))))
}

// SourcesFromSnapshot creates all configured sources without filesystem access.
func SourcesFromSnapshot(config Config, snapshot EntrySnapshot, launcher func(string) error) map[string]tabs.TabSource {
	sources := make(map[string]tabs.TabSource, len(config.Tabs))
	for _, tab := range config.Tabs {
		switch tab.Type {
		case TabTypeDesktop:
			sources[tab.ID] = tabs.NewDesktopTabSource(snapshot.Desktop, launcher)
		case TabTypePath:
			sources[tab.ID] = tabs.NewPathTabSourceFromItems(snapshot.Path, launcher)
		}
	}
	return sources
}

// IndexLoader owns a single background refresh and its shutdown cancellation.
type IndexLoader struct {
	ctx         context.Context
	cancel      context.CancelFunc
	once        sync.Once
	workers     sync.WaitGroup
	repository  EntryRepository
	scanner     EntryScanner
	config      Config
	fingerprint string
	publish     func(EntrySnapshot)
	report      func(IndexStatus)
}

// NewIndexLoader injects storage, scanning, and publication dependencies.
func NewIndexLoader(ctx context.Context, config Config, repository EntryRepository, scanner EntryScanner, publish func(EntrySnapshot), status ...func(IndexStatus)) *IndexLoader {
	ctx, cancel := context.WithCancel(ctx)
	var report func(IndexStatus)
	if len(status) > 0 {
		report = status[0]
	}
	return &IndexLoader{ctx: ctx, cancel: cancel, repository: repository, scanner: scanner, config: config, fingerprint: IndexFingerprint(config), publish: publish, report: report}
}

// LoadCached bounds lock/database waiting on the startup path; failures are misses.
func (l *IndexLoader) LoadCached() EntrySnapshot {
	if l.repository == nil {
		return EntrySnapshot{}
	}
	ctx, cancel := context.WithTimeout(l.ctx, 50*time.Millisecond)
	defer cancel()
	started := time.Now()
	snapshot, hit, err := l.repository.Load(ctx, l.fingerprint)
	if err != nil {
		log.Warn("search_tower: index cache load failed", "error", err)
	}
	log.Info("search_tower: index cache loaded", "hit", hit, "elapsed", time.Since(started))
	if err != nil || !hit {
		return EntrySnapshot{}
	}
	return snapshot
}

// Start begins discovery once, after initial component registration.
func (l *IndexLoader) Start() {
	l.once.Do(func() {
		l.workers.Add(1)
		go func() { defer l.workers.Done(); l.refresh() }()
	})
}

func (l *IndexLoader) reportCompletion(status IndexStatus) {
	if l.report != nil && l.ctx.Err() == nil {
		l.report(status)
	}
}

// Stop cancels and joins refresh even if the window was closed before readiness.
func (l *IndexLoader) Stop() { l.cancel(); l.Start(); l.workers.Wait() }

func (l *IndexLoader) refresh() {
	if l.ctx.Err() != nil {
		return
	}
	result := IndexReady
	defer func() { l.reportCompletion(result) }()
	if l.scanner == nil {
		return
	}
	started := time.Now()
	snapshot, err := l.scanner.Scan(l.ctx, l.config)
	if err != nil {
		log.Warn("search_tower: index discovery failed; retaining cached entries", "error", err)
		result = IndexFailed
		return
	}
	if l.ctx.Err() != nil {
		return
	}
	// Publish before persistence: a slow/locked database must not delay fresh results.
	if l.publish != nil {
		l.publish(snapshot)
	}
	if l.repository != nil {
		ctx, cancel := context.WithTimeout(l.ctx, 250*time.Millisecond)
		defer cancel()
		if err := l.repository.Save(ctx, l.fingerprint, snapshot); err != nil {
			log.Warn("search_tower: index cache save failed", "error", err)
			result = IndexCacheFailed
		}
	}
	log.Info("search_tower: index refreshed", "desktop", len(snapshot.Desktop), "path", len(snapshot.Path), "elapsed", time.Since(started))
}
