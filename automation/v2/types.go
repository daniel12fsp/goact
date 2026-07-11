package v2

import (
	"time"

	adapter "toolkit/adapter/headless"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/testkit"
)

type BackendMode string

const (
	BackendHeadless BackendMode = "headless"
	BackendX11      BackendMode = "x11"
)

type StartConfig struct {
	Mode       BackendMode
	Width      int
	Height     int
	FPS        int
	Fixture    string
	AppFactory func(fixture string) (core.AppDefinition, error)
	XvfbPolicy testkit.XvfbPolicy
}

type Capability string

const (
	CapabilityObserve    Capability = "observe"
	CapabilityClick      Capability = "click"
	CapabilityKeyboard   Capability = "keyboard"
	CapabilityScroll     Capability = "scroll"
	CapabilityCheckpoint Capability = "checkpoint"
)

func Capabilities() []Capability {
	return []Capability{CapabilityObserve, CapabilityClick, CapabilityKeyboard, CapabilityScroll, CapabilityCheckpoint}
}

type Rect struct{ X, Y, Width, Height float64 }

type CompactNode struct {
	Ref               Ref           `json:"ref"`
	Role              string        `json:"role"`
	Name              string        `json:"name,omitempty"`
	Text              string        `json:"text,omitempty"`
	Value             string        `json:"value,omitempty"`
	Enabled           bool          `json:"enabled"`
	Visible           bool          `json:"visible"`
	Focused           bool          `json:"focused,omitempty"`
	Selected          bool          `json:"selected,omitempty"`
	Checked           bool          `json:"checked,omitempty"`
	Expanded          bool          `json:"expanded,omitempty"`
	Style             string        `json:"style,omitempty"`
	HoverStyle        string        `json:"hoverStyle,omitempty"`
	PressedStyle      string        `json:"pressedStyle,omitempty"`
	FocusedStyle      string        `json:"focusedStyle,omitempty"`
	FocusVisibleStyle string        `json:"focusVisibleStyle,omitempty"`
	ErrorStyle        string        `json:"errorStyle,omitempty"`
	Position          Rect          `json:"position"`
	Size              Rect          `json:"size"`
	Children          []CompactNode `json:"children,omitempty"`
}

type Observation struct {
	Root CompactNode `json:"root"`
}

type ObserveRequest struct {
	Selector      Selector
	MaxDepth      int
	IncludeHidden bool
}

type Snapshot struct {
	Observation Observation
	Width       int
	Height      int
	Pixels      []byte
}

type Ref struct {
	Key  string `json:"key"`
	Role string `json:"role,omitempty"`
	Name string `json:"name,omitempty"`
}

type Selector struct {
	Key   string
	Role  string
	Name  string
	Text  string
	Value string
	Ref   Ref
}

func ByKey(key string) Selector     { return Selector{Key: key} }
func ByRole(role string) Selector   { return Selector{Role: role} }
func ByName(name string) Selector   { return Selector{Name: name} }
func ByText(text string) Selector   { return Selector{Text: text} }
func ByValue(value string) Selector { return Selector{Value: value} }
func ByRef(ref Ref) Selector        { return Selector{Ref: ref} }

type Key string

const (
	KeyEnter      Key = "Enter"
	KeyEscape     Key = "Escape"
	KeyTab        Key = "Tab"
	KeyArrowUp    Key = "ArrowUp"
	KeyArrowDown  Key = "ArrowDown"
	KeyArrowLeft  Key = "ArrowLeft"
	KeyArrowRight Key = "ArrowRight"
	KeyBackspace  Key = "Backspace"
	KeyDelete     Key = "Delete"
)

type ActResult struct {
	Target  Ref
	Events  []string
	Before  Observation
	After   Observation
	Changes Diff
}

type Condition func(Observation) (bool, string)
type Assertion func(Observation) error

type LogFilter struct {
	Severity string
	Contains string
}
type LogEntry struct {
	Time     time.Time
	Severity string
	Message  string
}

type CaptureKind string

const (
	CaptureSemantic   CaptureKind = "semantic"
	CaptureScreenshot CaptureKind = "screenshot"
)

type Diff struct {
	Name    string
	Changes []Change
}
type Change struct {
	Path   string
	Before string
	After  string
}

type frameState struct {
	tree       render.RenderTree
	positioned []layout.PositionedNode
	hits       []core.HitResult
	pixels     *adapter.PixelBuffer
	viewport   flex.Rect
}
