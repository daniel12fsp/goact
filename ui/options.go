package ui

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
	onChange          func(text string)
	inputBinding      any
	cursor            int // cursor.Shape
	tabIndex          int
	hasTabIndex       bool
	autoFocus         bool
	instanceKey       InstanceKey
	textAlign         int // core.InputAlignment for button text

	// Flex container fields
	direction      Direction
	justifyContent Justify
	alignItems     Align
	alignContent   Align
	wrap           Wrap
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
	alignSelf *Align
}

func applyOpts(opts []Option) nodeConfig {
	var cfg nodeConfig
	cfg.direction = DirectionRow
	cfg.justifyContent = JustifyFlexStart
	cfg.alignItems = AlignStretch
	cfg.alignContent = AlignStretch
	cfg.wrap = WrapNoWrap
	for _, o := range opts {
		o(&cfg)
	}
	return cfg
}
