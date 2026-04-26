package automation

import "ui_toolkit/ui/components"

type ActionType string

const (
	ActionClick    ActionType = "click"
	ActionTypeText ActionType = "type"
	ActionFocus    ActionType = "focus"
	ActionBlur     ActionType = "blur"
	ActionSetState ActionType = "setState"
)

type Action struct {
	Type        ActionType
	ComponentID string
	Payload     any
}

type ComponentState = components.ComponentState
type ComponentStatePatch = components.ComponentStatePatch

type AutomationDriver interface {
	Click(id string) error
	Type(id string, text string) error
	Focus(id string) error
	Blur() error
	SetState(id string, patch ComponentStatePatch) error
	GetState(id string) (ComponentState, bool)
	GetAllState() map[string]ComponentState
	GetFocused() string
	Reset() error
}
