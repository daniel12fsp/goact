// Package render defines rendering abstractions and primitives.
package render

import (
	"toolkit/cursor"
	"toolkit/styles"
	"toolkit/theme"
)

// Status is a bitmask of component interaction states.
type Status uint8

const (
	StatusHovered Status = 1 << iota
	StatusFocused
	StatusPressed
	StatusDisabled
	StatusError
	StatusFocusVisible
)

// FocusMode controls whether a render node participates in toolkit focus.
// FocusAuto infers focusability from explicit focus/focus-visible styles or
// input bindings; FocusEnabled forces focusability; FocusDisabled opts out.
type FocusMode uint8

const (
	FocusAuto FocusMode = iota
	FocusEnabled
	FocusDisabled
)

// Context carries per-frame interaction state into Render.
type Context struct {
	Status Status
}

// InstanceKey uniquely identifies a render node across frames.
type InstanceKey string

// Kind classifies a render node's function.
type Kind uint8

const (
	KindUnknown Kind = iota
	KindView
	KindText
	KindImage
	KindStack
)

// EventType categorises a framework event.
type EventType string

// Event is the interface all framework events satisfy.
type Event interface {
	EventType() EventType
}

// InputProps is the marker interface for input-field-specific props
// attached to RenderNode.InputProps. Implementations live in the ui package.
type InputProps interface {
	RenderInputProps()
}

// InputBindingRef is a reference to an input binding for focus/key routing.
// Implemented by core.InputBinding.
type InputBindingRef interface {
	RenderInputBindingRef()
}

// Payload carries arbitrary opaque data through the render pipeline.
type Payload = interface{}

// ActionID identifies an action within a namespace.
// Format: "namespace:action". Both parts use [a-zA-Z0-9_-]+.
type ActionID string

// Valid reports whether id follows the namespace:action format.
func (id ActionID) Valid() bool {
	if len(id) < 3 {
		return false
	}
	i := 0
	for i < len(id) && id[i] != ':' {
		if !isIDRune(rune(id[i])) {
			return false
		}
		i++
	}
	if i == 0 || i == len(id) || id[i] != ':' {
		return false
	}
	i++ // skip ':'
	if i == len(id) {
		return false
	}
	for i < len(id) {
		if !isIDRune(rune(id[i])) {
			return false
		}
		i++
	}
	return true
}

func isIDRune(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '_' || r == '-'
}

// RenderNode is a single node in the render tree.
type RenderNode struct {
	Kind                  Kind
	InstanceKey           InstanceKey
	Text                  string              // text content (for KindText nodes)
	ImageSource           string              // image source URL/path (for KindImage nodes)
	ImagePixels           []byte              // pre-loaded RGBA pixel data for KindImage nodes
	ImageWidth            int                 // image width in pixels
	ImageHeight           int                 // image height in pixels
	InputProps            InputProps          // input props (for KindInputField nodes)
	InputBinding          InputBindingRef     // input binding reference for focus/key routing
	Payload               Payload             // arbitrary payload data
	Actions               map[string]ActionID // content display metadata
	EventActions          map[string]ActionID // click, focus, blur, change
	Style                 styles.ID
	SuppressStyleBoxPaint bool // true when style affects text/font only and must not emit a box rect
	Children              []RenderNode

	// Input metadata fields
	CursorPos                   int          // rune offset of cursor (for text inputs)
	SelectionStart              int          // rune offset of selection start
	SelectionEnd                int          // rune offset of selection end
	Placeholder                 string       // placeholder text shown when empty
	ScrollOffset                int          // horizontal content scroll offset in pixels
	Alignment                   int          // core.InputAlignment value for horizontal anchoring
	OverflowIndicatorLeftStyle  styles.ID    // style ID for clipped-left indicator
	OverflowIndicatorRightStyle styles.ID    // style ID for clipped-right indicator
	NodeStatus                  Status       // bitmask set by pipeline PropagateStatus
	Disabled                    bool         // field is disabled
	ReadOnly                    bool         // field is read-only
	CursorShape                 cursor.Shape // cursor to display on hover
	HoverStyle                  styles.ID    // style ID applied on hover
	PressedStyle                styles.ID    // style ID applied when pressed
	FocusedStyle                styles.ID    // style ID applied when focused
	FocusVisibleStyle           styles.ID    // style ID applied when focus-visible
	ErrorStyle                  styles.ID    // style ID applied on error state
	FocusMode                   FocusMode    // focusability policy
	FocusVisibleOnPointer       bool         // pointer-acquired focus should render focus-visible
	AutoFocus                   bool         // request initial focus on first appearance
	ScrollAxis                  int          // scroll direction: 0=none, 1=vertical, 2=horizontal, 3=both
	TabIndex                    int          // sort key for Tab navigation; -1=unset/order last, 0=first
	GlyphAdvances               []int        // per-rune pixel advance widths (nil when unavailable)
}

// HandlerFunc is a per-frame event handler function.
type HandlerFunc func(event Event)

// HandlerMap maps action IDs to per-frame event handler functions.
type HandlerMap map[ActionID]HandlerFunc

// RenderTree is the full render tree for a frame.
type RenderTree struct {
	Root       RenderNode
	Theme      theme.ID
	HandlerMap HandlerMap
}

// DrawOpType classifies a draw operation beyond the render node Kind.
type DrawOpType uint8

const (
	DrawOpFill DrawOpType = iota
	DrawOpText
	DrawOpRect
	DrawOpClear
	DrawOpUnknown
)

func (t DrawOpType) String() string {
	switch t {
	case DrawOpFill:
		return "Fill"
	case DrawOpText:
		return "Text"
	case DrawOpRect:
		return "Rect"
	case DrawOpClear:
		return "Clear"
	default:
		return "Unknown"
	}
}

func (t DrawOpType) Valid() bool {
	return t >= DrawOpFill && t <= DrawOpUnknown
}

// DrawOp represents a single drawing operation.
type DrawOp struct {
	Type        DrawOpType // platform-neutral operation category
	Kind        Kind       // render node kind
	InstanceKey InstanceKey
	Style       styles.ID
	Z           int     // draw order, higher is on top
	Payload     Payload // arbitrary payload data
}

// DrawFillPayload carries data for a fill operation.
type DrawFillPayload struct {
	X, Y, Width, Height int
	Color               uint32 // packed RGBA color
}

// DrawTextPayload carries data for a text operation.
type DrawTextPayload struct {
	X, Y   int
	Text   string
	Size   int // font size in points or pixels
	Color  uint32
	Bold   bool
	Italic bool
}

// DrawRectPayload carries data for a rectangle outline operation.
type DrawRectPayload struct {
	X, Y, Width, Height int
	StrokeWidth         int
	Color               uint32
}

// Frame describes a render frame with timing metadata.
// This is the timing-aware frame used by the frame loop and testkit.
// For the full render pipeline contract, see RenderFrame.
type Frame struct {
	Delta   float64  // seconds since last frame
	DrawOps []DrawOp // ordered drawing operations
}
