package components

import (
	"context"
	"io"
	"time"

	flex "toolkit/flex"
)

// ── Core runtime interfaces ──

// WindowHandle is an opaque handle to the native window.
type WindowHandle interface{}

// ModuleHost is injected into every RuntimeComponent at Start.
type ModuleHost interface {
	OpenConfig(path string) (io.ReadCloser, error)
	Subscribe(events ...HostEventType) <-chan HostEvent
	Schedule(d time.Duration, fn func())
	GetWindow() WindowHandle
	GetBarHeight() int
}

// RuntimeComponent is the interface every feature module implements.
type RuntimeComponent interface {
	Render(ctx context.Context) (*RenderTree, error)
	Start(ctx context.Context, host ModuleHost) error
	Stop() error
	HandleEvent(ctx context.Context, ev UIEvent) bool
}

// TriggerableRuntimeComponent extends RuntimeComponent with Trigger.
type TriggerableRuntimeComponent interface {
	RuntimeComponent
	Trigger(ctx context.Context, requestUpdate func())
}

// ConfigurableRuntimeComponent extends RuntimeComponent with Configure.
type ConfigurableRuntimeComponent interface {
	RuntimeComponent
	Configure(config interface{}) error
}

// ComponentDef describes how to create a component instance.
// Component packages export a value implementing this interface
// (e.g. var CPU Def where Def implements ComponentDef).
// Use with dsl.Component(def, props) — each element receives its own runtime instance.
type ComponentDef interface {
	// ComponentName returns the unique name of this component type (e.g. "cpu").
	ComponentName() string
	// NewComponent creates a new instance of this component.
	NewComponent() RuntimeComponent
}

// StateComponent is a RuntimeComponent with state management.
type StateComponent interface {
	RuntimeComponent
	ID() string
	GetState() ComponentState
	SetState(ctx context.Context, patch ComponentStatePatch) error
}

// FocusedKeyComponent is a StateComponent that handles keyboard input.
type FocusedKeyComponent interface {
	StateComponent
	HandleFocusedKey(keySym uint32) bool
}

// ── UI component interfaces ──

// Component is the base UI component interface.
type Component interface {
	Trigger(ctx context.Context, requestUpdate func())
	Render(ctx context.Context) (*RenderTree, error)
	GetLayout() flex.Item
	Handle(ctx context.Context, ev Event) bool
}

// KeyHandler handles key events.
type KeyHandler interface {
	OnKeyPress(ctx context.Context, ev Event) bool
}

// Backend abstracts window creation and management.
type Backend interface {
	CreateWindow(parent WindowID, box Box) (WindowID, error)
	DestroyWindow(id WindowID) error
	ConfigureWindow(id WindowID, box Box) error
	SetParent(child, parent WindowID) error
}

// ── Tree builder ──

// ComponentRegistrar registers components during tree building.
type ComponentRegistrar interface {
	Register(id string, comp StateComponent)
}

// ── Search tower ──

// SearchTowerController drives the search tower UI.
type SearchTowerController interface {
	ActiveTabID() string
	SwitchNextTab() string
	SwitchPreviousTab() string
	UIItems(query string) []SearchTowerItem
	UISelect(item SearchTowerItem)
}

// SearchTowerMode describes an available launcher mode without app dependencies.
type SearchTowerMode struct {
	ID    string
	Label string
}

// SearchTowerModeProvider optionally supplies the configured footer modes.
type SearchTowerModeProvider interface {
	UIModes() []SearchTowerMode
}

// ── Internal interfaces ──

// inputClipboardProvider abstracts system clipboard access.
type inputClipboardProvider interface {
	Set(string) error
	Get() (string, error)
}

// clipboardCommandRunner runs external clipboard commands.
type clipboardCommandRunner interface {
	LookPath(name string) error
	CombinedOutput(ctx context.Context, name string, args []string, stdin io.Reader) ([]byte, error)
}

// runtimeModuleProvider provides module info for lifecycle collection.
type runtimeModuleProvider interface {
	runtimeModuleInfo() (string, RuntimeComponent)
}
