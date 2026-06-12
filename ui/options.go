package ui

import (
	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/styles"
)

// Option is a functional option for element constructors.
type Option func(*nodeConfig)

// nodeConfig accumulates configuration during element construction.
// Fields are consumed by the appropriate constructor (leaf, container, or child).
type nodeConfig struct {
	// Leaf element fields
	alt               string
	style             styles.Descriptor
	hoverStyle        styles.Descriptor
	pressedStyle      styles.Descriptor
	focusedStyle      styles.Descriptor
	focusVisibleStyle styles.Descriptor
	errorStyle        styles.Descriptor
	onClick           func()
	onScrollUp        func()
	onScrollDown      func()
	onChange          EventHandler
	// Inline event handlers.
	onKeyDown           EventHandler
	onKeyUp             EventHandler
	onFocus             EventHandler
	onBlur              EventHandler
	onPointerEnter      EventHandler
	onPointerLeave      EventHandler
	onDrag              EventHandler
	onDragEnd           EventHandler
	onClose             EventHandler
	onResize            EventHandler
	onContextMenu       EventHandler
	onCompositionStart  EventHandler
	onCompositionUpdate EventHandler
	onCompositionEnd    EventHandler
	inputBinding        render.InputBindingRef
	cursor              cursor.Shape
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
