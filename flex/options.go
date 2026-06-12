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

// WithPadding sets uniform padding.
func WithPadding(p float64) ContainerOption {
	return WithPaddingTRBL(p, p, p, p)
}

// WithPaddingTRBL sets padding per side in top, right, bottom, left order.
func WithPaddingTRBL(top, right, bottom, left float64) ContainerOption {
	return func(c *Container) {
		c.Padding = [4]float64{top, right, bottom, left}
	}
}

// WithMargin sets uniform margin metadata on a container.
func WithMargin(m float64) ContainerOption {
	return WithMarginTRBL(m, m, m, m)
}

// WithMarginTRBL sets margin metadata per side in top, right, bottom, left order.
func WithMarginTRBL(top, right, bottom, left float64) ContainerOption {
	return func(c *Container) {
		c.Margin = [4]float64{top, right, bottom, left}
	}
}

// WithItemPadding sets uniform padding on a flex item (content-box padding).
func WithItemPadding(p float64) ItemOption {
	return WithItemPaddingTRBL(p, p, p, p)
}

// WithItemPaddingTRBL sets item padding per side in top, right, bottom, left order.
func WithItemPaddingTRBL(top, right, bottom, left float64) ItemOption {
	return func(it *Item) {
		it.Padding = [4]float64{top, right, bottom, left}
	}
}

// WithItemBorder sets uniform border width on a flex item.
func WithItemBorder(b float64) ItemOption {
	return WithItemBorderTRBL(b, b, b, b)
}

// WithItemBorderTRBL sets item border widths per side in top, right, bottom, left order.
func WithItemBorderTRBL(top, right, bottom, left float64) ItemOption {
	return func(it *Item) {
		it.Border = [4]float64{top, right, bottom, left}
	}
}

// WithItemMargin sets uniform margin on a flex item.
func WithItemMargin(m float64) ItemOption {
	return WithItemMarginTRBL(m, m, m, m)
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
