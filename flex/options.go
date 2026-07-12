package flex

// ContainerOption is a functional option for configuring a Container.
type ContainerOption func(*Container)

// WithDirection sets the flex direction.
func WithDirection(d Direction) ContainerOption {
	return func(c *Container) { c.Direction = d }
}

// WithJustifyContent sets the main-axis alignment.
func WithJustifyContent(j Justify) ContainerOption {
	return func(c *Container) { c.JustifyContent = j }
}

// WithAlignItems sets the cross-axis alignment.
func WithAlignItems(a AlignItems) ContainerOption {
	return func(c *Container) { c.AlignItems = a }
}

// WithAlignContent sets the cross-axis line distribution.
func WithAlignContent(a AlignContent) ContainerOption {
	return func(c *Container) { c.AlignContent = a }
}

// WithWrap sets the wrap mode.
func WithWrap(w Wrap) ContainerOption {
	return func(c *Container) { c.Wrap = w }
}

// WithGap sets the main-axis gap between items.
func WithGap(g float64) ContainerOption {
	return func(c *Container) { c.Gap = g }
}

// WithCrossGap sets the cross-axis gap between lines.
func WithCrossGap(g float64) ContainerOption {
	return func(c *Container) { c.CrossGap = g }
}

// WithSize sets the container width and height.
func WithSize(w, h float64) ContainerOption {
	return func(c *Container) {
		c.Width = w
		c.Height = h
	}
}

// WithPaddingTRBL sets padding per side in top, right, bottom, left order.
func WithPaddingTRBL(top, right, bottom, left float64) ContainerOption {
	return func(c *Container) {
		c.Padding = [4]float64{top, right, bottom, left}
	}
}

// WithItemPaddingTRBL sets item padding per side in top, right, bottom, left order.
func WithItemPaddingTRBL(top, right, bottom, left float64) ItemOption {
	return func(it *Item) {
		it.Padding = [4]float64{top, right, bottom, left}
	}
}

// WithItemBorderTRBL sets item border widths per side in top, right, bottom, left order.
func WithItemBorderTRBL(top, right, bottom, left float64) ItemOption {
	return func(it *Item) {
		it.Border = [4]float64{top, right, bottom, left}
	}
}

// WithItemMarginTRBL sets item margin per side in top, right, bottom, left order.
func WithItemMarginTRBL(top, right, bottom, left float64) ItemOption {
	return func(it *Item) {
		it.Margin = [4]float64{top, right, bottom, left}
	}
}

// NewContainer creates a Container with the given options and default values.
func NewContainer(opts ...ContainerOption) Container {
	c := Container{
		Direction:      DirectionRow,
		JustifyContent: JustifyFlexStart,
		AlignItems:     AlignItemsStretch,
		AlignContent:   AlignContentFlexStart,
		Wrap:           WrapNoWrap,
	}
	for _, o := range opts {
		o(&c)
	}
	return c
}
