package components

import (
	"context"
	"image"
)

// HostEventType classifies host-level events delivered to components.
type HostEventType string

const (
	// HostEventWorkspaceChange fires when the workspace layout changes.
	HostEventWorkspaceChange HostEventType = "workspace_change"
	// HostEventWindowFocus fires when window focus changes.
	HostEventWindowFocus HostEventType = "window_focus"
	// HostEventConfigReload fires when the configuration is reloaded.
	HostEventConfigReload HostEventType = "config_reload"
	// HostEventDisplayChange fires when display geometry changes.
	HostEventDisplayChange HostEventType = "display_change"
)

// HostEvent represents a host-level event with its type and optional payload.
type HostEvent struct {
	Type    HostEventType
	Payload interface{}
}

// ComponentState is the serializable state of a UI component.
type ComponentState struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Value    any            `json:"value,omitempty"`
	Focused  bool           `json:"focused"`
	Disabled bool           `json:"disabled,omitempty"`
	Visible  bool           `json:"visible"`
	Extra    map[string]any `json:"extra,omitempty"`
}

// ComponentStatePatch describes a partial update to a ComponentState.
type ComponentStatePatch struct {
	Value    any            `json:"value,omitempty"`
	Focused  *bool          `json:"focused,omitempty"`
	Disabled *bool          `json:"disabled,omitempty"`
	Extra    map[string]any `json:"extra,omitempty"`
}

// BaseRuntimeComponent provides default implementations of the RuntimeComponent
// interface. Embed it in custom components to satisfy the interface quickly.
type BaseRuntimeComponent struct {
	id string
}

// ID returns the component's identifier.
func (b *BaseRuntimeComponent) ID() string {
	return b.id
}

// GetState returns the component's current state.
func (b *BaseRuntimeComponent) GetState() ComponentState {
	return ComponentState{
		ID:      b.id,
		Visible: true,
	}
}

// SetState applies a partial state update to the component.
func (b *BaseRuntimeComponent) SetState(ctx context.Context, patch ComponentStatePatch) error {
	return nil
}

// RenderTree represents a complete render tree produced by a component.
type RenderTree struct {
	Root *RenderNode
}

// RenderNodeType enumerates the kinds of render nodes.
type RenderNodeType int

const (
	// RenderNodeContainer groups children in a flex layout.
	RenderNodeContainer RenderNodeType = iota
	// RenderNodeText displays text content.
	RenderNodeText
	// RenderNodeImage displays an image.
	RenderNodeImage
	// RenderNodeProgress displays a progress indicator.
	RenderNodeProgress
)

// RenderNode is a single node in a render tree, capable of representing
// containers, text, images, or progress bars.
type RenderNode struct {
	Type     RenderNodeType
	Children []*RenderNode
	Text     string
	// Image is an immutable in-memory icon, preferred over ImageSrc.
	Image        image.Image
	ImageSrc     string
	ImageFit     string
	ImageAlt     string
	Style        RenderStyle
	EventPayload string
	Interactive  bool
	Tooltip      string
	Popup        string
	PopupContent func(monthOffset int) *RenderNode
	ModuleName   string

	// CaretIndex, when set on a RenderNodeText, requests the renderer to draw a caret
	// at the given rune index within Text (0..len([]rune(Text))). This avoids
	// embedding a caret glyph into the text content (which would shift layout).
	CaretIndex *int
	CaretColor *RenderColor
	CaretWidth int
}

// RenderStyle holds visual layout properties for a render node.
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
	Height       int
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

// RenderColor is an RGBA color value.
type RenderColor struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

// UIEventType enumerates the kinds of user-interface events.
type UIEventType int

const (
	// UIEventButtonPress fires on pointer button press.
	UIEventButtonPress UIEventType = iota
	// UIEventMotion fires on pointer motion.
	UIEventMotion
	// UIEventKeyPress fires on keyboard input.
	UIEventKeyPress
	// UIEventExpose fires when a region needs redrawing.
	UIEventExpose
)

// UIEvent represents a user-interface event.
type UIEvent struct {
	Type    UIEventType
	Target  WindowHandle
	X       int
	Y       int
	KeySym  uint32
	Payload string
}

// SegmentStyle holds styling for a single bar segment.
type SegmentStyle struct {
	Background   *RenderColor
	Foreground   *RenderColor
	SeparatorBg  *RenderColor
	BorderRadius int
}

// Theme holds global appearance settings.
type Theme struct {
	Background     *RenderColor
	Foreground     *RenderColor
	SeparatorWidth int
	BorderRadius   int
}

// LayoutUnit describes a single layout unit within a bar or workspace.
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

// Module is an alias for RuntimeComponent.
type Module = RuntimeComponent

// ConfigurableModule is an alias for ConfigurableRuntimeComponent.
type ConfigurableModule = ConfigurableRuntimeComponent

// NodeType is an alias for RenderNodeType.
type NodeType = RenderNodeType

const (
	// NodeContainer is an alias for RenderNodeContainer.
	NodeContainer NodeType = RenderNodeContainer
	// NodeText is an alias for RenderNodeText.
	NodeText NodeType = RenderNodeText
	// NodeImage is an alias for RenderNodeImage.
	NodeImage NodeType = RenderNodeImage
	// NodeProgress is an alias for RenderNodeProgress.
	NodeProgress NodeType = RenderNodeProgress
)

// RuntimeNode is an alias for RenderNode.
type RuntimeNode = RenderNode

// RuntimeStyle is an alias for RenderStyle.
type RuntimeStyle = RenderStyle

// RuntimeColor is an alias for RenderColor.
type RuntimeColor = RenderColor

// RuntimeSegment is an alias for SegmentStyle.
type RuntimeSegment = SegmentStyle
