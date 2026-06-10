// Package ui provides the declarative UI toolkit API: element constructors,
// styles, component contracts, and the application runtime.
package ui

import (
	"toolkit/cursor"
	"toolkit/flex"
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

// Node is a single element in the render tree.
// Props carries the kind-specific typed props struct (TextProps, FlexProps, etc.).
// Children may contain *Node, Component, or Func references.
// Item carries flex item configuration when this node is a child of a flex container.
type Node struct {
	Kind        Kind
	Props       any
	Children    []any // *Node | Component | Func
	InstanceKey InstanceKey
	Item        *flex.Item
}

// Component is the contract for a stateful, lazily-rendered UI component.
type Component interface {
	Render(props any) *Node
}

// Func is a functional component: a zero-argument function returning a *Node.
// Func components are called eagerly during parent rendering.
type Func func() *Node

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

// ImageProps carries configuration for KindImage nodes.
type ImageProps struct {
	Source    string
	Pixels    []byte
	ImgWidth  int
	ImgHeight int
	Style     styles.Descriptor
}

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
	OnChange           func(event any)
	Binding            any
	Cursor             cursor.Shape
	TabIndex           int
	AutoFocus          bool
	GlyphAdvances      []int
	OverflowLeftStyle  styles.Descriptor
	OverflowRightStyle styles.Descriptor
}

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
	// Inline event handlers (wrapped as func(event any) during Convert).
	OnKeyDown           func(event any)
	OnKeyUp             func(event any)
	OnFocus             func(event any)
	OnBlur              func(event any)
	OnPointerEnter      func(event any)
	OnPointerLeave      func(event any)
	OnDrag              func(event any)
	OnDragEnd           func(event any)
	OnClose             func(event any)
	OnResize            func(event any)
	OnContextMenu       func(event any)
	OnCompositionStart  func(event any)
	OnCompositionUpdate func(event any)
	OnCompositionEnd    func(event any)
}
