// Package ui provides the declarative UI toolkit API: element constructors,
// styles, component contracts, and the application runtime.
package ui

import (
	"toolkit/cursor"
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
	Item        *FlexItemProps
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
	OnChange           func(text string)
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
	Direction      Direction
	JustifyContent Justify
	AlignItems     Align
	AlignContent   Align
	Wrap           Wrap
	Gap            float64
	CrossGap       float64
	Padding        [4]float64
	Margin         [4]float64
	Style          styles.Descriptor
	Focused        styles.Descriptor
	FocusVisible   styles.Descriptor
	TabIndex       int
	AutoFocus      bool
	OnClick        func()
	OnScrollUp     func()
	OnScrollDown   func()
}

// FlexItemProps carries item-sizing configuration for children of flex containers.
type FlexItemProps struct {
	Width     float64
	Height    float64
	MinWidth  float64
	MaxWidth  float64
	MinHeight float64
	MaxHeight float64
	Grow      float64
	Shrink    float64
	Basis     float64
	Order     int
	AlignSelf *Align
	Padding   [4]float64
	Border    [4]float64
	Margin    [4]float64
}

// Direction defines the main axis for flex containers.
type Direction uint8

// Direction constants.
const (
	DirectionRow Direction = iota
	DirectionColumn
	DirectionRowReverse
	DirectionColumnReverse
)

// Justify defines main-axis alignment.
type Justify uint8

// Justify constants.
const (
	JustifyFlexStart Justify = iota
	JustifyFlexEnd
	JustifyCenter
	JustifySpaceBetween
	JustifySpaceAround
	JustifySpaceEvenly
)

// Align defines cross-axis alignment.
type Align uint8

// Align constants.
const (
	AlignFlexStart Align = iota
	AlignFlexEnd
	AlignCenter
	AlignStretch
	AlignBaseline
)

// Wrap defines wrapping behavior.
type Wrap uint8

// Wrap constants.
const (
	WrapNoWrap Wrap = iota
	WrapWrap
	WrapReverse
)
