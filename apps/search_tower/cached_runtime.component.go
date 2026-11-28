package searchtower

import "context"

// IndexDependencies supplies app-owned discovery and storage implementations.
type IndexDependencies struct {
	Repository EntryRepository
	Scanner    EntryScanner
	Launcher   func(string) error
}

// NewCachedRuntime reads only the persistent snapshot before window creation.
// Discovery begins after the first frame and registration, never in constructors.
func NewCachedRuntime(ctx context.Context, config Config, history []HistoryEntry, deps IndexDependencies, closeHandler func()) *Runtime {
	rt := NewRuntimeWithCloseHandler(config, history, SourcesFromSnapshot(config, EntrySnapshot{}, deps.Launcher), closeHandler)
	rt.controller.setIndexStatus(IndexLoading)
	loader := NewIndexLoader(ctx, config, deps.Repository, deps.Scanner, func(snapshot EntrySnapshot) {
		rt.controller.ReplaceSources(SourcesFromSnapshot(config, snapshot, deps.Launcher))
	}, rt.controller.setIndexStatus)
	rt.controller.ReplaceSources(SourcesFromSnapshot(config, loader.LoadCached(), deps.Launcher))
	rt.index = loader
	return rt
}

// Stop cancels discovery before stopping UI resources.
func (r *Runtime) Stop() error {
	if r.index != nil {
		r.index.Stop()
	}
	return r.Core.Stop()
}
