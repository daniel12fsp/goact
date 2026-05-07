package flux

import "toolkit/ui/components"

// Action type constants for component state mutations.
const (
	ActionComponentSetState   = "component.set_state"
	ActionInputSetState       = "input.set_state"
	ActionDropdownSetState    = "dropdown.set_state"
	ActionSearchTowerSetState = "searchtower.set_state"
	ActionFocusSet            = "focus.set"
	ActionFocusClear          = "focus.clear"
)

// ComponentStateActionPayload is the payload carried by component state actions.
type ComponentStateActionPayload struct {
	ComponentID string
	Patch       components.ComponentStatePatch
}

// ComponentSetStateAction creates an Action to patch a generic component's state.
func ComponentSetStateAction(componentID string, patch components.ComponentStatePatch) Action {
	return Action{Type: ActionComponentSetState, Payload: ComponentStateActionPayload{ComponentID: componentID, Patch: patch}}
}

// InputSetStateAction creates an Action to patch an input component's state.
func InputSetStateAction(componentID string, patch components.ComponentStatePatch) Action {
	return Action{Type: ActionInputSetState, Payload: ComponentStateActionPayload{ComponentID: componentID, Patch: patch}}
}

// DropdownSetStateAction creates an Action to patch a dropdown component's state.
func DropdownSetStateAction(componentID string, patch components.ComponentStatePatch) Action {
	return Action{Type: ActionDropdownSetState, Payload: ComponentStateActionPayload{ComponentID: componentID, Patch: patch}}
}

// SearchTowerSetStateAction creates an Action to patch a SearchTower component's state.
func SearchTowerSetStateAction(componentID string, patch components.ComponentStatePatch) Action {
	return Action{Type: ActionSearchTowerSetState, Payload: ComponentStateActionPayload{ComponentID: componentID, Patch: patch}}
}
