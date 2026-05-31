package dsl

import (
	"fmt"

	"toolkit/render"
	"toolkit/styles"
)

// nodeConfig holds the accumulated configuration for a DSL leaf node.
// Options are applied in order; style replacement semantics mean the last
// WithStyle call fully replaces any previous style descriptor.
type nodeConfig struct {
	style       styles.Descriptor
	hasStyle    bool
	onClick     string // "namespace:action" or empty
	onFocus     string // "namespace:action" or empty
	onBlur      string // "namespace:action" or empty
	onChange    string // "namespace:action" or empty
	instanceKey render.InstanceKey
	payload     any
}

// Option configures a DSL leaf node.
type Option func(*nodeConfig)

// WithStyle applies style options to the node. When applied multiple times,
// the last WithStyle call fully replaces any previous descriptor (no merging).
func WithStyle(opts ...styles.Option) Option {
	return func(c *nodeConfig) {
		c.style = styles.New(opts...)
		c.hasStyle = true
	}
}

// OnClick sets the click action identifier for interactive nodes.
// The identifier must follow the namespace:action format.
// A diagnostic warning is emitted when OnClick is applied to a node type
// that does not support click actions (e.g. Text, Image, InputField,
// Separator, Spacer).
func OnClick(namespace, action string) Option {
	id := namespace + ":" + action
	return func(c *nodeConfig) {
		c.onClick = id
	}
}

// OnFocus sets the focus action identifier for interactive nodes.
func OnFocus(namespace, action string) Option {
	id := namespace + ":" + action
	return func(c *nodeConfig) {
		c.onFocus = id
	}
}

// OnBlur sets the blur action identifier for interactive nodes.
func OnBlur(namespace, action string) Option {
	id := namespace + ":" + action
	return func(c *nodeConfig) {
		c.onBlur = id
	}
}

// OnChange sets the change action identifier for interactive nodes.
func OnChange(namespace, action string) Option {
	id := namespace + ":" + action
	return func(c *nodeConfig) {
		c.onChange = id
	}
}

// WithInstanceKey sets the InstanceKey for the node.
func WithInstanceKey(key render.InstanceKey) Option {
	return func(c *nodeConfig) {
		c.instanceKey = key
	}
}

// WithPayload sets the payload data for the node.
func WithPayload(data any) Option {
	return func(c *nodeConfig) {
		c.payload = data
	}
}

// interactiveKinds returns true when the node kind supports OnClick.
func interactiveKinds(k render.Kind) bool {
	switch k {
	case KindButton, KindRect:
		return true
	default:
		return false
	}
}

// nodeName returns a human-readable name for a render kind.
func nodeName(k render.Kind) string {
	switch k {
	case render.KindText:
		return "Text"
	case render.KindImage:
		return "Image"
	case KindButton:
		return "Button"
	case KindInputField:
		return "InputField"
	case KindRect:
		return "Rect"
	case KindSeparator:
		return "Separator"
	case KindSpacer:
		return "Spacer"
	default:
		return fmt.Sprintf("Kind(%d)", k)
	}
}

// applyOptions applies options to a config and validates them against the node kind.
func applyOptions(kind render.Kind, opts []Option) nodeConfig {
	var cfg nodeConfig
	for _, o := range opts {
		o(&cfg)
	}
	if cfg.onClick != "" && !interactiveKinds(kind) {
		emitDiagnostic(Diagnostic{
			Kind:    DiagWarning,
			Node:    nodeName(kind),
			Option:  "OnClick",
			Message: fmt.Sprintf("OnClick is not applicable to %s nodes", nodeName(kind)),
		})
	}
	return cfg
}

// setEventActions populates EventActions from the nodeConfig.
func setEventActions(n *render.RenderNode, cfg nodeConfig) {
	if cfg.onClick != "" {
		if n.EventActions == nil {
			n.EventActions = make(map[string]render.ActionID)
		}
		n.EventActions["click"] = render.ActionID(cfg.onClick)
	}
	if cfg.onFocus != "" {
		if n.EventActions == nil {
			n.EventActions = make(map[string]render.ActionID)
		}
		n.EventActions["focus"] = render.ActionID(cfg.onFocus)
	}
	if cfg.onBlur != "" {
		if n.EventActions == nil {
			n.EventActions = make(map[string]render.ActionID)
		}
		n.EventActions["blur"] = render.ActionID(cfg.onBlur)
	}
	if cfg.onChange != "" {
		if n.EventActions == nil {
			n.EventActions = make(map[string]render.ActionID)
		}
		n.EventActions["change"] = render.ActionID(cfg.onChange)
	}
}

// DSL custom kind constants for leaf nodes that extend render.Kind.
const (
	KindButton render.Kind = 200 + iota
	KindInputField
	KindRect
	KindSeparator
	KindSpacer
)
