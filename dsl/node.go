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
	if cfg.onClick != "" {
		if n.Actions == nil {
			n.Actions = make(map[string]render.ActionID)
		}
		n.Actions["click"] = render.ActionID(cfg.onClick)
	}
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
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
	if cfg.onClick != "" {
		n.Actions["click"] = render.ActionID(cfg.onClick)
	}
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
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
	if cfg.onClick != "" {
		n.Actions["click"] = render.ActionID(cfg.onClick)
	}
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
	flex.WithItem(n, flex.WithItemWidth(16), flex.WithItemHeight(16))
	return n
}

// InputField creates a text input leaf node with the given binding and options.
func InputField(binding *input.Binding, opts ...Option) *render.RenderNode {
	cfg := applyOptions(KindInputField, opts)
	n := &render.RenderNode{
		Kind:       KindInputField,
		Text:       binding.State.Snapshot(),
		InputProps: &binding.Props,
		Actions: map[string]render.ActionID{
			"placeholder": render.ActionID(binding.Props.Placeholder),
		},
	}
	if cfg.hasStyle {
		setStyle(n, cfg.style)
	}
	if cfg.onClick != "" {
		n.Actions["click"] = render.ActionID(cfg.onClick)
	}
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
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
	if cfg.onClick != "" {
		n.Actions = map[string]render.ActionID{
			"click": render.ActionID(cfg.onClick),
		}
	}
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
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
	if cfg.onClick != "" {
		n.Actions = map[string]render.ActionID{
			"click": render.ActionID(cfg.onClick),
		}
	}
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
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
	if cfg.onClick != "" {
		n.Actions = map[string]render.ActionID{
			"click": render.ActionID(cfg.onClick),
		}
	}
	if cfg.instanceKey != "" {
		n.InstanceKey = cfg.instanceKey
	}
	if cfg.payload != nil {
		n.Payload = cfg.payload
	}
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
	_, _ = fmt.Fprintf(h, "%v|%v|%f|%f|%f|%v|%v", s.Background, s.Foreground, s.Opacity, s.Width, s.Height, s.Padding, s.Margin)
	return styles.ID(fmt.Sprintf("dsl-%x", h.Sum64()))
}
