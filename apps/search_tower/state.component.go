package searchtower

import (
	"maps"

	"search_tower/tabs"
	"toolkit/flux"
)

const controllerKey = "search_tower/controller"

type controllerState struct {
	Sources    map[string]tabs.TabSource
	TabIndex   int
	History    []HistoryEntry
	HistoryMap map[string]int
	Generation uint64
	Status     IndexStatus
}

func controllerReducer(tabCount int) flux.Reducer {
	return func(prev flux.State, action flux.Action) flux.State {
		state, ok := prev.Data[controllerKey].(controllerState)
		if !ok {
			return prev
		}
		switch action.Type {
		case "search_tower/tab":
			delta, valid := action.Payload.(int)
			if !valid {
				return prev
			}
			state.TabIndex = (state.TabIndex + delta + tabCount) % tabCount
		case "search_tower/selected":
			exec, valid := action.Payload.(string)
			if !valid {
				return prev
			}
			state.History = IncrementHistory(state.History, exec)
			state.HistoryMap = maps.Clone(state.HistoryMap)
			state.HistoryMap[exec]++
		case "search_tower/sources":
			sources, valid := action.Payload.(map[string]tabs.TabSource)
			if !valid {
				return prev
			}
			state.Sources = sources
			state.Generation++
		default:
			return prev
		}
		next := prev
		next.Data = maps.Clone(prev.Data)
		next.Data[controllerKey] = state
		return next
	}
}

func (s *SearchTower) snapshot() controllerState {
	state, ok := s.store.GetState().Data[controllerKey].(controllerState)
	if !ok {
		panic("search_tower: controller state missing from store")
	}
	return state
}

// ItemsVersion changes when background discovery publishes a new immutable source set.
func (s *SearchTower) ItemsVersion() uint64 { return s.snapshot().Generation }

// ReplaceSources atomically replaces discovery results without resetting tabs or history.
func (s *SearchTower) ReplaceSources(sources map[string]tabs.TabSource) {
	s.store.Dispatch(flux.Action{Type: "search_tower/sources", Payload: maps.Clone(sources)})
	s.store.Dispatch(flux.Action{Type: flux.ActionInvalidate})
}
