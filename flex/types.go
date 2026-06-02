// Package flex implements flexbox layout computation.
package flex

// Direction defines the main axis direction.
type Direction uint8

const (
	DirectionRow Direction = iota
	DirectionColumn
	DirectionRowReverse
	DirectionColumnReverse
)

// Justify defines main axis alignment.
type Justify uint8

const (
	JustifyFlexStart Justify = iota
	JustifyFlexEnd
	JustifyCenter
	JustifySpaceBetween
	JustifySpaceAround
	JustifySpaceEvenly
)

// AlignItems defines cross axis alignment for items.
type AlignItems uint8

const (
	AlignItemsFlexStart AlignItems = iota
	AlignItemsFlexEnd
	AlignItemsCenter
	AlignItemsStretch
	AlignItemsBaseline
)

// AlignSelf defines cross axis alignment override for a single item.
type AlignSelf uint8

const (
	AlignSelfAuto AlignSelf = iota
	AlignSelfFlexStart
	AlignSelfFlexEnd
	AlignSelfCenter
	AlignSelfStretch
	AlignSelfBaseline
)

// AlignContent defines cross axis alignment for multi-line layouts.
type AlignContent uint8

const (
	AlignContentFlexStart AlignContent = iota
	AlignContentFlexEnd
	AlignContentCenter
	AlignContentSpaceBetween
	AlignContentSpaceAround
	AlignContentStretch
)

// Wrap defines wrapping behavior.
type Wrap uint8

const (
	WrapNoWrap Wrap = iota
	WrapWrap
	WrapReverse
)

// Rect is a positioned rectangle.
type Rect struct {
	X, Y, Width, Height float64
}

// Container describes a flex container's layout parameters.
// Padding reduces the inner content area for layout computation.
type Container struct {
	Direction      Direction
	JustifyContent Justify
	AlignItems     AlignItems
	AlignContent   AlignContent
	Wrap           Wrap
	Gap            float64
	CrossGap       float64
	Width          float64
	Height         float64
	Padding        [4]float64
	Margin         [4]float64
}

// Item describes a flex item's sizing, alignment, ordering, and content-box layout behavior.
type Item struct {
	Width     float64
	Height    float64
	MinWidth  float64
	MaxWidth  float64
	MinHeight float64
	MaxHeight float64
	Grow      float64
	Shrink    float64
	Basis     CSSLengthValue // resolved flex-basis (for percentage resolution against inner main size)
	AlignSelf *AlignSelf
	Order     int        // CSS order (0 = default); affects layout and paint order
	Padding   [4]float64 // top, right, bottom, left content-box padding
	Border    [4]float64 // top, right, bottom, left border widths
	Margin    [4]float64 // top, right, bottom, left outer margins
}
