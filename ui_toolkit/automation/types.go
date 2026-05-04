package automation

import "ui_toolkit/ui/components"

type ActionType string

const (
	ActionClick    ActionType = "click"
	ActionTypeText ActionType = "type"
	ActionTyping   ActionType = "typing"
	ActionFocus    ActionType = "focus"
	ActionBlur     ActionType = "blur"
	ActionSetState ActionType = "setState"
	ActionDispatch ActionType = "dispatch"
	ActionWait     ActionType = "wait"
)

type Action struct {
	Type        ActionType
	ComponentID string
	Payload     any
}

type ComponentState = components.ComponentState
type ComponentStatePatch = components.ComponentStatePatch
