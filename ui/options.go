package ui

import "toolkit/flex"

// Option is a functional option for element constructors.
type Option func(*nodeConfig)

// nodeConfig accumulates configuration during element construction.
// Fields are consumed by the appropriate constructor (leaf, container, or child).
type nodeConfig struct {
	// Leaf element fields
	style             any // styles.Descriptor
	hoverStyle        any
	pressedStyle      any
	focusedStyle      any
	focusVisibleStyle any
	errorStyle        any
	onClick           func()
	onScrollUp        func()
	onScrollDown      func()
	onChange          func(event any)
	// Inline event handlers (stored as func(event any)).
	onKeyDown           func(event any)
	onKeyUp             func(event any)
	onFocus             func(event any)
	onBlur              func(event any)
	onPointerEnter      func(event any)
	onPointerLeave      func(event any)
	onDrag              func(event any)
	onDragEnd           func(event any)
	onClose             func(event any)
	onResize            func(event any)
	onContextMenu       func(event any)
	onCompositionStart  func(event any)
	onCompositionUpdate func(event any)
	onCompositionEnd    func(event any)
	inputBinding        any
	cursor              int // cursor.Shape
	tabIndex            int
	hasTabIndex         bool
	autoFocus           bool
	instanceKey         InstanceKey
	textAlign           int // core.InputAlignment for button text

	// Flex container fields
	direction      flex.Direction
	justifyContent flex.Justify
	alignItems     flex.AlignItems
	alignContent   flex.AlignContent
	wrap           flex.Wrap
	gap            float64
	crossGap       float64

	// Flex item fields
	width     float64
	height    float64
	minWidth  float64
	maxWidth  float64
	minHeight float64
	maxHeight float64
	grow      float64
	shrink    float64
	order     int
	alignSelf *flex.AlignSelf
}

func applyOpts(opts []Option) nodeConfig {
	var cfg nodeConfig
	cfg.direction = flex.DirectionRow
	cfg.justifyContent = flex.JustifyFlexStart
	cfg.alignItems = flex.AlignItemsStretch
	cfg.alignContent = flex.AlignContentStretch
	cfg.wrap = flex.WrapNoWrap
	for _, o := range opts {
		o(&cfg)
	}
	return cfg
}
