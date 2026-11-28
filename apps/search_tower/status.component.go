package searchtower

import (
	"maps"

	"toolkit/flux"
	"toolkit/ui/components"
)

// IndexStatus tracks discovery and persistence independently of query/focus.
type IndexStatus string

const (
	// IndexLoading means entry discovery/persistence is still running.
	IndexLoading IndexStatus = "loading"
	// IndexReady means discovery and optional cache persistence completed.
	IndexReady IndexStatus = "ready"
	// IndexFailed means discovery failed; previous entries remain usable.
	IndexFailed IndexStatus = "failed"
	// IndexCacheFailed means fresh entries are usable but could not be persisted.
	IndexCacheFailed IndexStatus = "cache_failed"
)

func indexStatusReducer(prev flux.State, action flux.Action) flux.State {
	if action.Type != "search_tower/index_status" {
		return prev
	}
	status, valid := action.Payload.(IndexStatus)
	state, ok := prev.Data[controllerKey].(controllerState)
	if !valid || !ok {
		return prev
	}
	state.Status = status
	next := prev
	next.Data = maps.Clone(prev.Data)
	next.Data[controllerKey] = state
	return next
}

func (s *SearchTower) setIndexStatus(status IndexStatus) {
	s.store.Dispatch(flux.Action{Type: "search_tower/index_status", Payload: status})
	s.store.Dispatch(flux.Action{Type: flux.ActionInvalidate})
}

// UISearchStatus exposes a backend-independent readiness indicator to the UI.
func (s *SearchTower) UISearchStatus() components.SearchTowerStatus {
	switch s.snapshot().Status {
	case IndexLoading:
		return components.SearchTowerStatus{Label: "Loading…", Busy: true}
	case IndexReady:
		return components.SearchTowerStatus{Label: "Ready"}
	case IndexFailed:
		return components.SearchTowerStatus{Label: "Refresh failed", Failed: true}
	case IndexCacheFailed:
		return components.SearchTowerStatus{Label: "Cache save failed", Failed: true}
	default:
		return components.SearchTowerStatus{}
	}
}
