package automation

// AutomationDriver provides programmatic control over UI components.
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
