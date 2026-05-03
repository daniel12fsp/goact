package components

import (
	"context"
	"io"
	"time"
)

type HostEventType string

const (
	HostEventWorkspaceChange HostEventType = "workspace_change"
	HostEventWindowFocus     HostEventType = "window_focus"
	HostEventConfigReload    HostEventType = "config_reload"
	HostEventDisplayChange   HostEventType = "display_change"
)

type HostEvent struct {
	Type    HostEventType
	Payload interface{}
}

type WindowHandle interface{}

type ModuleHost interface {
	OpenConfig(path string) (io.ReadCloser, error)
	Subscribe(events ...HostEventType) <-chan HostEvent
	Schedule(d time.Duration, fn func())
	GetWindow() WindowHandle
	GetBarHeight() int
}

type RuntimeComponent interface {
	Render(ctx context.Context) (*RenderTree, error)
	Start(ctx context.Context, host ModuleHost) error
	Stop() error
	HandleEvent(ctx context.Context, ev UIEvent) bool
}

type TriggerableRuntimeComponent interface {
	RuntimeComponent
	Trigger(ctx context.Context, requestUpdate func())
}

type ConfigurableRuntimeComponent interface {
	RuntimeComponent
	Configure(config interface{}) error
}

// ComponentDef describes how to create a component instance.
// Component packages export a value implementing this interface
// (e.g. var CPU Def where Def implements ComponentDef).
// Use with dsl.Component(def, props) — the DSL handles singleton caching.
type ComponentDef interface {
	// ComponentName returns the unique name of this component type (e.g. "cpu").
	ComponentName() string
	// NewComponent creates a new instance of this component.
	NewComponent() RuntimeComponent
}

type StateComponent interface {
	RuntimeComponent
	ID() string
	GetState() ComponentState
	SetState(ctx context.Context, patch ComponentStatePatch) error
}

type FocusedKeyComponent interface {
	StateComponent
	HandleFocusedKey(keySym uint32) bool
}

type ComponentState struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Value    any            `json:"value,omitempty"`
	Focused  bool           `json:"focused"`
	Disabled bool           `json:"disabled,omitempty"`
	Visible  bool           `json:"visible"`
	Extra    map[string]any `json:"extra,omitempty"`
}

type ComponentStatePatch struct {
	Value    any            `json:"value,omitempty"`
	Focused  *bool          `json:"focused,omitempty"`
	Disabled *bool          `json:"disabled,omitempty"`
	Extra    map[string]any `json:"extra,omitempty"`
}

type BaseRuntimeComponent struct {
	id string
}

func (b *BaseRuntimeComponent) ID() string {
	return b.id
}

func (b *BaseRuntimeComponent) GetState() ComponentState {
	return ComponentState{
		ID:      b.id,
		Visible: true,
	}
}

func (b *BaseRuntimeComponent) SetState(ctx context.Context, patch ComponentStatePatch) error {
	return nil
}

type RenderTree struct {
	Root *RenderNode
}

type RenderNodeType int

const (
	RenderNodeContainer RenderNodeType = iota
	RenderNodeText
	RenderNodeImage
	RenderNodeProgress
)

type RenderNode struct {
	Type         RenderNodeType
	Children     []*RenderNode
	Text         string
	ImageSrc     string
	ImageFit     string
	ImageAlt     string
	Style        RenderStyle
	EventPayload string
	Interactive  bool
	Tooltip      string
	ModuleName   string
}

type RenderStyle struct {
	Color        *RenderColor
	Background   *RenderColor
	FontSize     int
	FontWeight   int
	Padding      [4]int
	Margin       [4]int
	BorderWidth  int
	BorderColor  *RenderColor
	Width        int
	Flex         int
	FlexShrink   int
	FlexBasis    int
	BorderRadius int
	SeparatorBg  *RenderColor
	Direction    string
	Justify      string
	Align        string
	Gap          int
}

type RenderColor struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

type UIEventType int

const (
	UIEventButtonPress UIEventType = iota
	UIEventMotion
	UIEventKeyPress
	UIEventExpose
)

type UIEvent struct {
	Type    UIEventType
	Target  WindowHandle
	X       int
	Y       int
	KeySym  uint32
	Payload string
}

type SegmentStyle struct {
	Background   *RenderColor
	Foreground   *RenderColor
	SeparatorBg  *RenderColor
	BorderRadius int
}

type Theme struct {
	Background     *RenderColor
	Foreground     *RenderColor
	SeparatorWidth int
	BorderRadius   int
}

type LayoutUnit struct {
	Name          string
	ModuleIndices []int
	Flex          int
	Justify       string
	Position      string
	Width         int
	XOffset       int
	YOffset       int
	ContentHeight int
	Segment       SegmentStyle
	Margin        [4]int
	Padding       [4]int
}

// Backward-compatible aliases used by existing tests and adapters.
type Module = RuntimeComponent
type ConfigurableModule = ConfigurableRuntimeComponent
type NodeType = RenderNodeType

const (
	NodeContainer NodeType = RenderNodeContainer
	NodeText      NodeType = RenderNodeText
	NodeImage     NodeType = RenderNodeImage
	NodeProgress  NodeType = RenderNodeProgress
)

type RuntimeNode = RenderNode
type RuntimeStyle = RenderStyle
type RuntimeColor = RenderColor
type RuntimeSegment = SegmentStyle
