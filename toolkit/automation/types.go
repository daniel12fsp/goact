package automation

import "toolkit/ui/components"

// ActionType classifies the kind of automation action.
type ActionType string

const (
	// ActionClick performs a click on the target component.
	ActionClick ActionType = "click"
	// ActionTypeText replaces the component's text value.
	ActionTypeText ActionType = "type"
	// ActionTyping appends text to the component's current value.
	ActionTyping ActionType = "typing"
	// ActionFocus moves input focus to the target component.
	ActionFocus ActionType = "focus"
	// ActionBlur removes focus from the currently focused component.
	ActionBlur ActionType = "blur"
	// ActionSetState applies a ComponentStatePatch to the target component.
	ActionSetState ActionType = "setState"
	// ActionKeyPress dispatches a key symbol to the framework for event bubbling.
	ActionKeyPress ActionType = "keyPress"
	// ActionDispatch sends a custom Action through the dispatcher.
	ActionDispatch ActionType = "dispatch"
	// ActionWait pauses execution for a given duration.
	ActionWait ActionType = "wait"
)

// Action describes an automation operation to perform.
type Action struct {
	Type        ActionType
	ComponentID string
	Payload     any
}

// ComponentState is an alias for the shared component state type.
type ComponentState = components.ComponentState

// ComponentStatePatch is an alias for the shared component state patch type.
type ComponentStatePatch = components.ComponentStatePatch
