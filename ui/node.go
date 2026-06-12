// Package ui provides the declarative UI toolkit API: element constructors,
// styles, component contracts, and the application runtime.
package ui

import (
	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/styles"
)

// Kind classifies a node's role in the render tree.
type Kind uint8

// Node kind constants.
const (
	KindUnknown Kind = iota
	KindView
	KindText
	KindImage
	KindStack
	KindRow
	KindCol
	KindButton
	KindInputField
	KindRect
	KindSeparator
	KindSpacer
)

// InstanceKey uniquely identifies a node across frames.
type InstanceKey string

// NodeChild is the interface for valid node children.
// Implemented by *Node, Component, and Func.
type NodeChild interface {
	IsNodeChild()
}

// NodeProps is the interface for kind-specific node properties.
type NodeProps interface {
	IsNodeProps()
}

// ComponentProps carries arbitrary props to Component.Render.
type ComponentProps = interface{}

// EventHandler is a typed event handler function.
type EventHandler func(event render.Event)

// Node is a single element in the render tree.
// Props carries the kind-specific typed props struct (TextProps, FlexProps, etc.).
// Children may contain *Node, Component, or Func references.
// Item carries flex item configuration when this node is a child of a flex container.
type Node struct {
	Kind        Kind
	Props       NodeProps
	Children    []NodeChild
	InstanceKey InstanceKey
	Item        *flex.Item
}

// Component is the contract for a stateful, lazily-rendered UI component.
type Component interface {
	Render(props ComponentProps) *Node
}

// Func is a functional component: a zero-argument function returning a *Node.
// Func components are called eagerly during parent rendering.
type Func func() *Node

func (*Node) IsNodeChild() {}
func (Func) IsNodeChild()  {}

// componentChild wraps a Component as NodeChild.
type componentChild struct{ comp Component }

func (componentChild) IsNodeChild() {}

// Child wraps a Component for use in Row/Col/Stack/View children.
func Child(c Component) NodeChild {
	return componentChild{comp: c}
}

// TextProps carries configuration for KindText nodes.
type TextProps struct {
	Content      string
	Style        styles.Descriptor
	Hover        styles.Descriptor
	Pressed      styles.Descriptor
	Focused      styles.Descriptor
	FocusVisible styles.Descriptor
	Error        styles.Descriptor
	Cursor       cursor.Shape
}

func (*TextProps) IsNodeProps() {}

// ButtonProps carries configuration for KindButton nodes.
type ButtonProps struct {
	Label        string
	Style        styles.Descriptor
	Hover        styles.Descriptor
	Pressed      styles.Descriptor
	Focused      styles.Descriptor
	FocusVisible styles.Descriptor
	Error        styles.Descriptor
	OnClick      func()
	Cursor       cursor.Shape
	TabIndex     int
	AutoFocus    bool
	Alignment    int // horizontal text alignment
}

func (*ButtonProps) IsNodeProps() {}

// ImageProps carries configuration for KindImage nodes.
type ImageProps struct {
	Source    string
	Alt       string
	Pixels    []byte
	ImgWidth  int
	ImgHeight int
	Style     styles.Descriptor
}

func (*ImageProps) IsNodeProps() {}

// InputProps carries configuration for KindInputField nodes.
type InputProps struct {
	Text               string
	CursorPos          int
	SelectionStart     int
	SelectionEnd       int
	Placeholder        string
	ScrollOffset       int
	Alignment          int
	Style              styles.Descriptor
	Hover              styles.Descriptor
	Focused            styles.Descriptor
	FocusVisible       styles.Descriptor
	Error              styles.Descriptor
	OnChange           EventHandler
	Binding            render.InputBindingRef
	Cursor             cursor.Shape
	TabIndex           int
	AutoFocus          bool
	GlyphAdvances      []int
	OverflowLeftStyle  styles.Descriptor
	OverflowRightStyle styles.Descriptor
}

func (*InputProps) IsNodeProps()      {}
func (*InputProps) RenderInputProps() {}

// FlexProps carries layout and interaction configuration for KindRow/KindCol containers.
type FlexProps struct {
	flex.Container
	Style        styles.Descriptor
	Focused      styles.Descriptor
	FocusVisible styles.Descriptor
	TabIndex     int
	AutoFocus    bool
	OnClick      func()
	OnScrollUp   func()
	OnScrollDown func()
	// Inline event handlers (wrapped during Convert).
	OnKeyDown           EventHandler
	OnKeyUp             EventHandler
	OnFocus             EventHandler
	OnBlur              EventHandler
	OnPointerEnter      EventHandler
	OnPointerLeave      EventHandler
	OnDrag              EventHandler
	OnDragEnd           EventHandler
	OnClose             EventHandler
	OnResize            EventHandler
	OnContextMenu       EventHandler
	OnCompositionStart  EventHandler
	OnCompositionUpdate EventHandler
	OnCompositionEnd    EventHandler
}

func (*FlexProps) IsNodeProps() {}
