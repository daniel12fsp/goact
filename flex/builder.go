package flex

import (
	"fmt"

	"toolkit/render"
)

// --- ChildBuilder ---

// ChildBuilder wraps a render node with optional CSS item configuration.
// Create one with Child() and apply CSS options via chaining.
type ChildBuilder struct {
	node    *render.RenderNode
	options []ItemCSSOption
}

// Child creates a ChildBuilder wrapping the given render node.
// node must not be nil; nil children are caught at Node() finalization.
func Child(node *render.RenderNode) *ChildBuilder {
	return &ChildBuilder{node: node}
}

// Node returns the wrapped render node as-is for use in simpler contexts.
// For canonical validation use Row/Col builders instead.
func (cb *ChildBuilder) Node() *render.RenderNode {
	return cb.node
}

// WithItem applies CSS item configuration options to this child wrapper.
func (cb *ChildBuilder) WithItem(opts ...ItemCSSOption) *ChildBuilder {
	cb.options = append(cb.options, opts...)
	return cb
}

// Grow sets flex-grow as a CSS number string.
func (cb *ChildBuilder) Grow(s string) *ChildBuilder {
	return cb.WithItem(Grow(s))
}

// Shrink sets flex-shrink as a CSS number string.
func (cb *ChildBuilder) Shrink(s string) *ChildBuilder {
	return cb.WithItem(Shrink(s))
}

// Basis sets flex-basis as a CSS value string (auto, content, 0, px, %).
func (cb *ChildBuilder) Basis(s string) *ChildBuilder {
	return cb.WithItem(Basis(s))
}

// Order sets the CSS order value as an integer string.
func (cb *ChildBuilder) Order(s string) *ChildBuilder {
	return cb.WithItem(Order(s))
}

// AlignSelf sets the CSS align-self value.
func (cb *ChildBuilder) AlignSelf(s string) *ChildBuilder {
	return cb.WithItem(AlignSelfCSS(s))
}

// ItemWidth sets the preferred width as a CSS length string.
func (cb *ChildBuilder) ItemWidth(s string) *ChildBuilder {
	return cb.WithItem(ItemWidth(s))
}

// ItemHeight sets the preferred height as a CSS length string.
func (cb *ChildBuilder) ItemHeight(s string) *ChildBuilder {
	return cb.WithItem(ItemHeight(s))
}

// ItemMinWidth sets the minimum width as a CSS length string.
func (cb *ChildBuilder) ItemMinWidth(s string) *ChildBuilder {
	return cb.WithItem(ItemMinWidth(s))
}

// ItemMaxWidth sets the maximum width as a CSS length string.
func (cb *ChildBuilder) ItemMaxWidth(s string) *ChildBuilder {
	return cb.WithItem(ItemMaxWidth(s))
}

// ItemMinHeight sets the minimum height as a CSS length string.
func (cb *ChildBuilder) ItemMinHeight(s string) *ChildBuilder {
	return cb.WithItem(ItemMinHeight(s))
}

// ItemMaxHeight sets the maximum height as a CSS length string.
func (cb *ChildBuilder) ItemMaxHeight(s string) *ChildBuilder {
	return cb.WithItem(ItemMaxHeight(s))
}

// --- ContainerBuilder ---

// ContainerBuilder builds a flex container with CSS configuration and child wrappers.
// Create one via Row() or Col(), apply options via chaining, and call Node() to finalize.
type ContainerBuilder struct {
	kind          render.Kind
	containerOpts []ContainerCSSOption
	children      []*ChildBuilder
}

// NewRow creates a flex row container builder with the given child wrappers.
// Canonical usage: NewRow(Child(a), Child(b)).Direction("row").Gap("8px").Node()
// Row() with raw render nodes is deprecated; use NewRow() with Child() wrappers.
func NewRow(children ...*ChildBuilder) *ContainerBuilder {
	return &ContainerBuilder{
		kind:     KindRow,
		children: children,
	}
}

// NewCol creates a flex column container builder with the given child wrappers.
func NewCol(children ...*ChildBuilder) *ContainerBuilder {
	return &ContainerBuilder{
		kind:     KindCol,
		children: children,
	}
}

// WithContainer applies CSS container configuration options to this builder.
func (b *ContainerBuilder) WithContainer(opts ...ContainerCSSOption) *ContainerBuilder {
	b.containerOpts = append(b.containerOpts, opts...)
	return b
}

// Direction sets flex-direction as a CSS token string ("row", "column", etc.).
func (b *ContainerBuilder) Direction(s string) *ContainerBuilder {
	b.containerOpts = append(b.containerOpts, func(cfg *CSSContainerConfig) { cfg.Direction = s })
	return b
}

// Wrap sets flex-wrap as a CSS token string ("nowrap", "wrap", "wrap-reverse").
func (b *ContainerBuilder) Wrap(s string) *ContainerBuilder {
	b.containerOpts = append(b.containerOpts, func(cfg *CSSContainerConfig) { cfg.Wrap = s })
	return b
}

// Gap sets the main-axis gap as a CSS px length string.
func (b *ContainerBuilder) Gap(s string) *ContainerBuilder {
	b.containerOpts = append(b.containerOpts, func(cfg *CSSContainerConfig) { cfg.Gap = s })
	return b
}

// CrossGap sets the cross-axis gap as a CSS px length string.
func (b *ContainerBuilder) CrossGap(s string) *ContainerBuilder {
	b.containerOpts = append(b.containerOpts, func(cfg *CSSContainerConfig) { cfg.RowGap = s })
	return b
}

// JustifyContent sets justify-content as a CSS token string.
func (b *ContainerBuilder) JustifyContent(s string) *ContainerBuilder {
	b.containerOpts = append(b.containerOpts, func(cfg *CSSContainerConfig) { cfg.JustifyContent = s })
	return b
}

// AlignItems sets align-items as a CSS token string.
func (b *ContainerBuilder) AlignItems(s string) *ContainerBuilder {
	b.containerOpts = append(b.containerOpts, func(cfg *CSSContainerConfig) { cfg.AlignItems = s })
	return b
}

// AlignContent sets align-content as a CSS token string.
func (b *ContainerBuilder) AlignContent(s string) *ContainerBuilder {
	b.containerOpts = append(b.containerOpts, func(cfg *CSSContainerConfig) { cfg.AlignContent = s })
	return b
}

// Width sets the container width as a CSS length/percentage/auto string.
func (b *ContainerBuilder) Width(s string) *ContainerBuilder {
	b.containerOpts = append(b.containerOpts, func(cfg *CSSContainerConfig) { cfg.Width = s })
	return b
}

// Height sets the container height as a CSS length/percentage/auto string.
func (b *ContainerBuilder) Height(s string) *ContainerBuilder {
	b.containerOpts = append(b.containerOpts, func(cfg *CSSContainerConfig) { cfg.Height = s })
	return b
}

// Node finalizes the builder, validates all CSS configuration, and returns the render node
// or an aggregated validation error with stable path context.
func (b *ContainerBuilder) Node() (*render.RenderNode, error) {
	// Build container config from options.
	cfg := CSSContainerConfig{}
	for _, o := range b.containerOpts {
		o(&cfg)
	}

	// Infer direction from builder kind when no explicit CSS direction is set.
	if cfg.Direction == "" && b.kind == KindCol {
		cfg.Direction = "column"
	}

	// Validate container config.
	agg := &AggregatedError{}
	ValidateContainerConfig(&cfg, "root", agg)

	// Build and validate child configs.
	childConfigs := make([]CSSItemConfig, len(b.children))
	for i, child := range b.children {
		if child == nil || child.node == nil {
			agg.Add(fmt.Sprintf("root/child[%d]", i), "child", "nil", "child wrapper must wrap a non-nil render node")
			continue
		}
		for _, o := range child.options {
			o(&childConfigs[i])
		}
		ValidateItemConfig(&childConfigs[i], fmt.Sprintf("root/child[%d]", i), agg)
	}

	if agg.Len() > 0 {
		return nil, agg
	}

	// Build native Container from valid CSS config.
	cont := buildContainer(cfg)

	// Build render node: the existing newNode clones children and copies flex metadata.
	// Attach item metadata to originals so cloneFlexMetadataTree propagates it.
	nodes := make([]*render.RenderNode, len(b.children))
	for i, child := range b.children {
		nodes[i] = child.node
		it := buildItem(childConfigs[i])
		mu.Lock()
		itemStore[child.node] = it
		mu.Unlock()
	}

	n := newNode(b.kind, nodes...)

	// Attach container metadata to the root node.
	mu.Lock()
	recordContainer(n, cont)
	mu.Unlock()

	return n, nil
}

// --- ItemCSSOption ---

// ItemCSSOption is a functional option for configuring a CSSItemConfig.
type ItemCSSOption func(*CSSItemConfig)

// Grow sets flex-grow as a non-negative CSS number string.
func Grow(s string) ItemCSSOption {
	return func(cfg *CSSItemConfig) { cfg.Grow = s }
}

// Shrink sets flex-shrink as a non-negative CSS number string.
func Shrink(s string) ItemCSSOption {
	return func(cfg *CSSItemConfig) { cfg.Shrink = s }
}

// Basis sets flex-basis as a CSS value string (auto, content, 0, px, %).
func Basis(s string) ItemCSSOption {
	return func(cfg *CSSItemConfig) { cfg.Basis = s }
}

// Order sets the CSS order value as an integer string.
func Order(s string) ItemCSSOption {
	return func(cfg *CSSItemConfig) { cfg.Order = s }
}

// AlignSelfCSS sets the CSS align-self value.
// Named AlignSelfCSS to avoid conflict with the AlignSelf type.
func AlignSelfCSS(s string) ItemCSSOption {
	return func(cfg *CSSItemConfig) { cfg.AlignSelf = s }
}

// ItemWidth sets the preferred width as a CSS length string.
func ItemWidth(s string) ItemCSSOption {
	return func(cfg *CSSItemConfig) { cfg.Width = s }
}

// ItemHeight sets the preferred height as a CSS length string.
func ItemHeight(s string) ItemCSSOption {
	return func(cfg *CSSItemConfig) { cfg.Height = s }
}

// ItemMinWidth sets the minimum width as a CSS length string.
func ItemMinWidth(s string) ItemCSSOption {
	return func(cfg *CSSItemConfig) { cfg.MinWidth = s }
}

// ItemMaxWidth sets the maximum width as a CSS length string.
func ItemMaxWidth(s string) ItemCSSOption {
	return func(cfg *CSSItemConfig) { cfg.MaxWidth = s }
}

// ItemMinHeight sets the minimum height as a CSS length string.
func ItemMinHeight(s string) ItemCSSOption {
	return func(cfg *CSSItemConfig) { cfg.MinHeight = s }
}

// ItemMaxHeight sets the maximum height as a CSS length string.
func ItemMaxHeight(s string) ItemCSSOption {
	return func(cfg *CSSItemConfig) { cfg.MaxHeight = s }
}

// --- ContainerCSSOption ---

// ContainerCSSOption is a functional option for configuring a CSSContainerConfig.
type ContainerCSSOption func(*CSSContainerConfig)

// ContainerDirection sets flex-direction as a CSS token string.
func ContainerDirection(s string) ContainerCSSOption {
	return func(cfg *CSSContainerConfig) { cfg.Direction = s }
}

// ContainerWrap sets flex-wrap as a CSS token string.
func ContainerWrap(s string) ContainerCSSOption {
	return func(cfg *CSSContainerConfig) { cfg.Wrap = s }
}

// ContainerGap sets the main-axis gap as a CSS px length string.
func ContainerGap(s string) ContainerCSSOption {
	return func(cfg *CSSContainerConfig) { cfg.Gap = s }
}

// ContainerJustifyContent sets justify-content as a CSS token string.
func ContainerJustifyContent(s string) ContainerCSSOption {
	return func(cfg *CSSContainerConfig) { cfg.JustifyContent = s }
}

// ContainerAlignItems sets align-items as a CSS token string.
func ContainerAlignItems(s string) ContainerCSSOption {
	return func(cfg *CSSContainerConfig) { cfg.AlignItems = s }
}

// ContainerAlignContent sets align-content as a CSS token string.
func ContainerAlignContent(s string) ContainerCSSOption {
	return func(cfg *CSSContainerConfig) { cfg.AlignContent = s }
}

// ContainerSize sets the container width and height as CSS length strings.
func ContainerSize(w, h string) ContainerCSSOption {
	return func(cfg *CSSContainerConfig) {
		cfg.Width = w
		cfg.Height = h
	}
}

// --- internal helpers ---

// buildContainer converts a validated CSSContainerConfig into a native Container.
// Assumes cfg has already passed ValidateContainerConfig.
func buildContainer(cfg CSSContainerConfig) Container {
	c := NewContainer()
	if cfg.Direction != "" {
		if d, err := ParseDirection(cfg.Direction); err == nil {
			c.Direction = d
		}
	}
	if cfg.Wrap != "" {
		if w, err := ParseWrap(cfg.Wrap); err == nil {
			c.Wrap = w
		}
	}
	if cfg.JustifyContent != "" {
		if j, err := ParseJustifyContent(cfg.JustifyContent); err == nil {
			c.JustifyContent = j
		}
	}
	if cfg.AlignItems != "" {
		if a, err := ParseAlignItems(cfg.AlignItems); err == nil {
			c.AlignItems = a
		}
	}
	if cfg.AlignContent != "" {
		if a, err := ParseAlignContent(cfg.AlignContent); err == nil {
			c.AlignContent = a
		}
	}
	applyContainerGaps(cfg, &c)
	applyContainerSize(cfg, &c)
	return c
}

func applyContainerGaps(cfg CSSContainerConfig, c *Container) {
	if cfg.Gap != "" {
		if lv, err := ParsePXLength(cfg.Gap); err == nil {
			c.Gap = lv.Value
		}
	}
	if cfg.RowGap != "" {
		if lv, err := ParsePXLength(cfg.RowGap); err == nil {
			c.CrossGap = lv.Value
		}
	}
	if cfg.ColumnGap != "" {
		if lv, err := ParsePXLength(cfg.ColumnGap); err == nil {
			c.Gap = lv.Value
		}
	}
}

func applyContainerSize(cfg CSSContainerConfig, c *Container) {
	if cfg.Width != "" {
		if lv, err := ParsePXLength(cfg.Width); err == nil {
			c.Width = lv.Value
		}
	}
	if cfg.Height != "" {
		if lv, err := ParsePXLength(cfg.Height); err == nil {
			c.Height = lv.Value
		}
	}
}

// buildItem converts a validated CSSItemConfig into a native Item.
// Assumes cfg has already passed ValidateItemConfig.
func buildItem(cfg CSSItemConfig) Item {
	it := Item{}
	if cfg.Grow != "" {
		if v, err := ParseNonNegativeNumber(cfg.Grow); err == nil {
			it.Grow = v
		}
	}
	if cfg.Shrink != "" {
		if v, err := ParseNonNegativeNumber(cfg.Shrink); err == nil {
			it.Shrink = v
		}
	}
	applyItemBasis(cfg, &it)
	if cfg.Order != "" {
		if v, err := ParseInteger(cfg.Order); err == nil {
			it.Order = v
		}
	}
	applyItemSizes(cfg, &it)
	applyItemAlignSelf(cfg, &it)
	return it
}

func applyItemBasis(cfg CSSItemConfig, it *Item) {
	if cfg.Basis == "" {
		return
	}
	lv, err := ParseFlexBasis(cfg.Basis)
	if err != nil {
		return
	}
	switch lv.Kind {
	case CSSLengthPX, CSSLengthZero:
		it.Width = lv.Value
	case CSSLengthAuto, CSSLengthContent, CSSLengthPercent, CSSLengthNone, CSSLengthNumber:
	}
}

func applyItemSizes(cfg CSSItemConfig, it *Item) {
	if cfg.Width != "" {
		if lv, err := ParsePXLength(cfg.Width); err == nil {
			it.Width = lv.Value
		}
	}
	if cfg.Height != "" {
		if lv, err := ParsePXLength(cfg.Height); err == nil {
			it.Height = lv.Value
		}
	}
	if cfg.MinWidth != "" {
		if lv, err := ParsePXLength(cfg.MinWidth); err == nil {
			it.MinWidth = lv.Value
		}
	}
	if cfg.MaxWidth != "" {
		if lv, err := ParsePXLength(cfg.MaxWidth); err == nil {
			it.MaxWidth = lv.Value
		}
	}
	if cfg.MinHeight != "" {
		if lv, err := ParsePXLength(cfg.MinHeight); err == nil {
			it.MinHeight = lv.Value
		}
	}
	if cfg.MaxHeight != "" {
		if lv, err := ParsePXLength(cfg.MaxHeight); err == nil {
			it.MaxHeight = lv.Value
		}
	}
}

func applyItemAlignSelf(cfg CSSItemConfig, it *Item) {
	if cfg.AlignSelf == "" {
		return
	}
	a, err := ParseAlignSelf(cfg.AlignSelf)
	if err != nil {
		return
	}
	switch a {
	case AlignSelfFlexStart, AlignSelfFlexEnd, AlignSelfCenter, AlignSelfStretch, AlignSelfBaseline:
		it.AlignSelf = &a
	case AlignSelfAuto:
	}
}
