package searchtower

import (
	"context"

	"search_tower/tabs"
)

// EntrySnapshot contains canonical discovery data, never query-specific matches.
type EntrySnapshot struct {
	Desktop []tabs.DesktopEntry
	Path    []tabs.TabItem
}

// EntryRepository stores atomic snapshots. A cache failure is never fatal to UI startup.
type EntryRepository interface {
	Load(context.Context, string) (EntrySnapshot, bool, error)
	Save(context.Context, string, EntrySnapshot) error
}

// EntryScanner performs cancellable discovery for configured tabs only.
type EntryScanner interface {
	Scan(context.Context, Config) (EntrySnapshot, error)
}
