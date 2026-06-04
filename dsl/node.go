package dsl

import (
	"fmt"
	"hash/fnv"

	"toolkit/flex"
	"toolkit/image"
	"toolkit/input"
	"toolkit/render"
	"toolkit/styles"
)

// Text creates a text leaf node with the given content and style options.
func Text(content string, opts ...Option) *render.RenderNode {
	cfg := applyOptions(render.KindText, opts)
	n := &render.RenderNode{
		Kind: render.KindText,
		Text: content,
		Actions: map[string]render.ActionID{
			"content": render.ActionID(content),
		},
	}
	if cfg.hasStyle {
		setStyle(n, cfg.style)
	}
	setEventActions(n, cfg)
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
	applyExtraConfig(n, cfg)
	flex.WithItem(n, flex.WithItemWidth(float64(max(1, len(content))*8)), flex.WithItemHeight(14))
	return n
}

// Button creates an interactive button leaf node with the given label and options.
func Button(label string, opts ...Option) *render.RenderNode {
	cfg := applyOptions(KindButton, opts)
	n := &render.RenderNode{
		Kind: KindButton,
		Text: label,
		Actions: map[string]render.ActionID{
			"label": render.ActionID(label),
		},
	}
	if cfg.hasStyle {
		setStyle(n, cfg.style)
	}
	setEventActions(n, cfg)
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
	applyExtraConfig(n, cfg)
	flex.WithItem(n, flex.WithItemWidth(float64(max(1, len(label))*8+16)), flex.WithItemHeight(24))
	return n
}

// Image creates an image leaf node with the given props and options.
func Image(props image.Props, opts ...Option) *render.RenderNode {
	cfg := applyOptions(render.KindImage, opts)
	n := &render.RenderNode{
		Kind:        render.KindImage,
		ImageSource: props.Source,
		Actions: map[string]render.ActionID{
			"source": render.ActionID(props.Source),
		},
	}
	if cfg.hasStyle {
		setStyle(n, cfg.style)
	}
	setEventActions(n, cfg)
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
	applyExtraConfig(n, cfg)
	flex.WithItem(n, flex.WithItemWidth(16), flex.WithItemHeight(16))
	return n
}

// InputField creates a text input leaf node with the given text content, cursor
// position, selection range, placeholder, binding, and options.
func InputField(text string, cursorPos, selStart, selEnd int, placeholder string, binding *input.Binding, opts ...Option) *render.RenderNode {
	cfg := applyOptions(KindInputField, opts)
	n := &render.RenderNode{
		Kind:                        KindInputField,
		Text:                        text,
		CursorPos:                   cursorPos,
		SelectionStart:              selStart,
		SelectionEnd:                selEnd,
		Placeholder:                 placeholder,
		ScrollOffset:                binding.ScrollOffset(),
		Alignment:                   int(binding.Props.Alignment),
		OverflowIndicatorLeftStyle:  binding.Props.OverflowIndicatorLeftStyle,
		OverflowIndicatorRightStyle: binding.Props.OverflowIndicatorRightStyle,
		InputProps:                  &binding.Props,
		InputBinding:                binding,
		FocusVisibleOnPointer:       true,
		Actions: map[string]render.ActionID{
			"placeholder": render.ActionID(placeholder),
		},
	}
	if cfg.hasStyle {
		setStyle(n, cfg.style)
	}
	setEventActions(n, cfg)
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
	applyExtraConfig(n, cfg)

	// Compute per-rune glyph advances for click-to-position mapping.
	// Bitmap font: fixed 8px advance per rune.
	runes := []rune(text)
	advances := make([]int, len(runes))
	for i := range advances {
		advances[i] = 8
	}
	n.GlyphAdvances = advances

	flex.WithItem(n, flex.WithItemWidth(160), flex.WithItemHeight(24))
	return n
}

// Rect creates a plain rectangle leaf node with optional style and click action.
func Rect(opts ...Option) *render.RenderNode {
	cfg := applyOptions(KindRect, opts)
	n := &render.RenderNode{
		Kind: KindRect,
	}
	if cfg.hasStyle {
		setStyle(n, cfg.style)
	}
	setEventActions(n, cfg)
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
	applyExtraConfig(n, cfg)
	return n
}

// Separator creates a visual divider leaf node.
func Separator(opts ...Option) *render.RenderNode {
	cfg := applyOptions(KindSeparator, opts)
	n := &render.RenderNode{
		Kind: KindSeparator,
	}
	if cfg.hasStyle {
		setStyle(n, cfg.style)
	}
	setEventActions(n, cfg)
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
	applyExtraConfig(n, cfg)
	return n
}

// Spacer creates an empty spacer leaf node for layout.
func Spacer(opts ...Option) *render.RenderNode {
	cfg := applyOptions(KindSpacer, opts)
	n := &render.RenderNode{
		Kind: KindSpacer,
	}
	if cfg.hasStyle {
		setStyle(n, cfg.style)
	}
	setEventActions(n, cfg)
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
	applyExtraConfig(n, cfg)
	return n
}

// setStyle stores a style descriptor for the given node and assigns a stable
// style ID so copied render nodes can still be rasterized.
func setStyle(n *render.RenderNode, s styles.Descriptor) {
	id := stableStyleID(s)
	n.Style = id
	styles.DefaultRegistry().RegisterDescriptor(id, s)

	styleMu.Lock()
	styleStore[n] = s
	styleMu.Unlock()
}

func stableStyleID(s styles.Descriptor) styles.ID {
	h := fnv.New64a()
	if _, err := fmt.Fprintf(h, "%v|%v|%f|%f|%f|%v|%v|%v|%f|%v|%v|%s|%f|%d|%d|%s", s.Background, s.Foreground, s.Opacity, s.Width, s.Height, s.Padding, s.Margin, s.Border, s.Radius, s.Gradient, s.Shadow, s.FontFamily, s.FontSize, s.FontWeight, s.FontStyle, s.Parent); err != nil {
		return styles.ID("dsl-hash-error")
	}
	return styles.ID(fmt.Sprintf("dsl-%x", h.Sum64()))
}

// registerDescriptor registers a style descriptor and returns its stable ID.
func registerDescriptor(s styles.Descriptor) styles.ID {
	id := stableStyleID(s)
	styles.DefaultRegistry().RegisterDescriptor(id, s)
	return id
}

// applyExtraConfig applies cursor, tabIndex, scrollAxis, and auxiliary style
// (hover, focused, error) options from cfg to n.
// Called from all leaf constructors after base options are applied.
func applyExtraConfig(n *render.RenderNode, cfg nodeConfig) {
	n.CursorShape = cfg.cursorShape
	if cfg.hasTabIndex {
		n.TabIndex = cfg.tabIndex
	}
	if cfg.hasScrollAxis {
		n.ScrollAxis = int(cfg.scrollAxis)
	}
	if cfg.hasHoverStyle {
		n.HoverStyle = registerDescriptor(cfg.hoverStyle)
	}
	if cfg.hasPressedStyle {
		n.PressedStyle = registerDescriptor(cfg.pressedStyle)
	}
	if cfg.hasFocusedStyle {
		n.FocusedStyle = registerDescriptor(cfg.focusedStyle)
	}
	if cfg.hasFocusVisibleStyle {
		n.FocusVisibleStyle = registerDescriptor(cfg.focusVisibleStyle)
	}
	if cfg.hasFocusMode {
		n.FocusMode = cfg.focusMode
	}
	if cfg.focusVisibleOnPointer {
		n.FocusVisibleOnPointer = true
	}
	if cfg.hasErrorStyle {
		n.ErrorStyle = registerDescriptor(cfg.errorStyle)
	}
	if cfg.hasAutoFocus {
		n.NodeStatus |= render.StatusFocused
	}
}
