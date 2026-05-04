package flux

import "ui_toolkit/ui/components"

const (
	ActionComponentSetState   = "component.set_state"
	ActionInputSetState       = "input.set_state"
	ActionDropdownSetState    = "dropdown.set_state"
	ActionSearchTowerSetState = "searchtower.set_state"
	ActionFocusSet            = "focus.set"
	ActionFocusClear          = "focus.clear"
)

type ComponentStateActionPayload struct {
	ComponentID string
	Patch       components.ComponentStatePatch
}

func ComponentSetStateAction(componentID string, patch components.ComponentStatePatch) Action {
	return Action{Type: ActionComponentSetState, Payload: ComponentStateActionPayload{ComponentID: componentID, Patch: patch}}
}

func InputSetStateAction(componentID string, patch components.ComponentStatePatch) Action {
	return Action{Type: ActionInputSetState, Payload: ComponentStateActionPayload{ComponentID: componentID, Patch: patch}}
}

func DropdownSetStateAction(componentID string, patch components.ComponentStatePatch) Action {
	return Action{Type: ActionDropdownSetState, Payload: ComponentStateActionPayload{ComponentID: componentID, Patch: patch}}
}

func SearchTowerSetStateAction(componentID string, patch components.ComponentStatePatch) Action {
	return Action{Type: ActionSearchTowerSetState, Payload: ComponentStateActionPayload{ComponentID: componentID, Patch: patch}}
}
