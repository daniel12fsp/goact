package dsl

import (
	"fmt"

	"toolkit/cursor"
	"toolkit/layout"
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

	// New option fields
	hoverStyle            styles.Descriptor
	hasHoverStyle         bool
	pressedStyle          styles.Descriptor
	hasPressedStyle       bool
	focusedStyle          styles.Descriptor
	hasFocusedStyle       bool
	focusVisibleStyle     styles.Descriptor
	hasFocusVisibleStyle  bool
	errorStyle            styles.Descriptor
	hasErrorStyle         bool
	cursorShape           cursor.Shape
	tabIndex              int
	hasTabIndex           bool
	scrollAxis            layout.ScrollAxis
	hasScrollAxis         bool
	autoFocus             bool
	hasAutoFocus          bool
	focusMode             render.FocusMode
	hasFocusMode          bool
	focusVisibleOnPointer bool
	shortcutKey           string
	shortcutMods          uint16
	shortcutAction        render.ActionID
	hasShortcut           bool
	contextMenuAction     render.ActionID
	hasContextMenu        bool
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
	case KindButton, KindRect, KindInputField:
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
	if cfg.hasShortcut && !cfg.shortcutAction.Valid() {
		emitDiagnostic(Diagnostic{
			Kind:    DiagWarning,
			Node:    nodeName(kind),
			Option:  "WithShortcut",
			Message: fmt.Sprintf("WithShortcut action ID %q is invalid — must follow namespace:action format", string(cfg.shortcutAction)),
		})
		cfg.hasShortcut = false
	}
	return cfg
}

// setEventActions populates EventActions from the nodeConfig.
func setEventActions(n *render.RenderNode, cfg nodeConfig) {
	if n.EventActions == nil {
		n.EventActions = make(map[string]render.ActionID)
	}
	if cfg.onClick != "" {
		n.EventActions["click"] = render.ActionID(cfg.onClick)
	}
	if cfg.onFocus != "" {
		n.EventActions["focus"] = render.ActionID(cfg.onFocus)
	}
	if cfg.onBlur != "" {
		n.EventActions["blur"] = render.ActionID(cfg.onBlur)
	}
	if cfg.onChange != "" {
		n.EventActions["change"] = render.ActionID(cfg.onChange)
	}
	if cfg.hasShortcut {
		key := "shortcut:" + cfg.shortcutKey + ":" + fmt.Sprintf("%d", cfg.shortcutMods)
		n.EventActions[key] = cfg.shortcutAction
	}
	if cfg.hasContextMenu {
		n.EventActions["contextmenu"] = cfg.contextMenuAction
	}
	if len(n.EventActions) == 0 {
		n.EventActions = nil
	}
}

// WithHover sets the style descriptor applied when the cursor hovers over the node.
func WithHover(s styles.Descriptor) Option {
	return func(c *nodeConfig) {
		c.hoverStyle = s
		c.hasHoverStyle = true
	}
}

// WithPressedStyle sets the style descriptor applied while the node is pressed.
func WithPressedStyle(s styles.Descriptor) Option {
	return func(c *nodeConfig) {
		c.pressedStyle = s
		c.hasPressedStyle = true
	}
}

// WithFocusedStyle sets the style descriptor applied when the node is focused.
func WithFocusedStyle(s styles.Descriptor) Option {
	return func(c *nodeConfig) {
		c.focusedStyle = s
		c.hasFocusedStyle = true
	}
}

// WithFocusVisibleStyle sets the style descriptor applied when the node has
// browser-like focus-visible state.
func WithFocusVisibleStyle(s styles.Descriptor) Option {
	return func(c *nodeConfig) {
		c.focusVisibleStyle = s
		c.hasFocusVisibleStyle = true
	}
}

// WithFocusMode controls whether the node can receive toolkit focus.
func WithFocusMode(mode render.FocusMode) Option {
	return func(c *nodeConfig) {
		c.focusMode = mode
		c.hasFocusMode = true
	}
}

// WithFocusVisibleOnPointer makes pointer-acquired focus render focus-visible.
func WithFocusVisibleOnPointer() Option {
	return func(c *nodeConfig) {
		c.focusVisibleOnPointer = true
	}
}

// WithValidationErrorStyle sets the style descriptor applied when validation fails.
func WithValidationErrorStyle(s styles.Descriptor) Option {
	return func(c *nodeConfig) {
		c.errorStyle = s
		c.hasErrorStyle = true
	}
}

// WithCursor sets the cursor shape displayed when hovering over the node.
func WithCursor(shape cursor.Shape) Option {
	return func(c *nodeConfig) {
		c.cursorShape = shape
	}
}

// WithTabIndex sets the tab navigation order index.
// Negative values are clamped to 0.
func WithTabIndex(n int) Option {
	return func(c *nodeConfig) {
		if n < 0 {
			n = 0
		}
		c.tabIndex = n
		c.hasTabIndex = true
	}
}

// WithShortcut registers a keyboard shortcut that triggers the given action.
// The action ID must follow the namespace:action format.
// Shortcut key names reference keysym constants (e.g. keysym.KeyEscape).
func WithShortcut(key string, mods uint16, action render.ActionID) Option {
	return func(c *nodeConfig) {
		c.shortcutKey = key
		c.shortcutMods = mods
		c.shortcutAction = action
		c.hasShortcut = true
	}
}

// WithScrollable enables scrolling on the specified axis.
func WithScrollable(axis layout.ScrollAxis) Option {
	return func(c *nodeConfig) {
		c.scrollAxis = axis
		c.hasScrollAxis = true
	}
}

// WithOnContextMenu sets the action triggered on context menu (right-click).
func WithOnContextMenu(action render.ActionID) Option {
	return func(c *nodeConfig) {
		c.contextMenuAction = action
		c.hasContextMenu = true
	}
}

// WithAutoFocus marks the node to receive focus automatically when mounted.
func WithAutoFocus() Option {
	return func(c *nodeConfig) {
		c.autoFocus = true
		c.hasAutoFocus = true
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
