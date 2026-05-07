package flux

import "toolkit/ui/components"

// ComponentStateReducer handles component state mutating actions by applying
// patches to the component state map stored in state.Data["components"].
func ComponentStateReducer(prev State, action Action) State {
	next := prev
	if next.Data == nil {
		next.Data = make(map[string]any)
	}

	payload, ok := action.Payload.(ComponentStateActionPayload)
	if !ok {
		return next
	}
	if payload.ComponentID == "" {
		return next
	}

	componentsMap := getComponentStateMap(next)
	state := componentsMap[payload.ComponentID]
	state = applyPatch(state, payload.Patch)
	if state.ID == "" {
		state.ID = payload.ComponentID
	}
	componentsMap[payload.ComponentID] = state
	next.Data["components"] = componentsMap
	return next
}

func getComponentStateMap(s State) map[string]components.ComponentState {
	raw, ok := s.Data["components"]
	if !ok {
		return make(map[string]components.ComponentState)
	}
	typed, ok := raw.(map[string]components.ComponentState)
	if !ok || typed == nil {
		return make(map[string]components.ComponentState)
	}
	cloned := make(map[string]components.ComponentState, len(typed))
	for k, v := range typed {
		cloned[k] = v
	}
	return cloned
}

func applyPatch(state components.ComponentState, patch components.ComponentStatePatch) components.ComponentState {
	if patch.Value != nil {
		state.Value = patch.Value
	}
	if patch.Focused != nil {
		state.Focused = *patch.Focused
	}
	if patch.Disabled != nil {
		state.Disabled = *patch.Disabled
	}
	if patch.Extra != nil {
		if state.Extra == nil {
			state.Extra = make(map[string]any)
		}
		for k, v := range patch.Extra {
			state.Extra[k] = v
		}
	}
	return state
}

// FocusReducer tracks the focused component ID in state.Data["focused"].
func FocusReducer(prev State, action Action) State {
	next := prev
	if next.Data == nil {
		next.Data = make(map[string]any)
	}
	switch action.Type {
	case ActionFocusSet:
		if id, ok := action.Payload.(string); ok {
			next.Data["focused"] = id
		}
	case ActionFocusClear:
		next.Data["focused"] = ""
	}
	return next
}
