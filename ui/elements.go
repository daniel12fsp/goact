package ui

import (
	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/styles"
)

// Text creates a text leaf node.
func Text(content string, opts ...Option) *Node {
	cfg := applyOpts(opts)
	n := &Node{
		Kind:        KindText,
		InstanceKey: cfg.instanceKey,
	}
	tp := &TextProps{Content: content}
	tp.Style = cfg.style
	tp.Hover = cfg.hoverStyle
	tp.Pressed = cfg.pressedStyle
	tp.Focused = cfg.focusedStyle
	tp.FocusVisible = cfg.focusVisibleStyle
	tp.Error = cfg.errorStyle
	tp.Cursor = cfg.cursor
	n.Props = tp
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

// Button creates an interactive button leaf node.
func Button(label string, opts ...Option) *Node {
	cfg := applyOpts(opts)
	n := &Node{
		Kind:        KindButton,
		InstanceKey: cfg.instanceKey,
	}
	bp := &ButtonProps{Label: label}
	bp.Style = cfg.style
	bp.Hover = cfg.hoverStyle
	bp.Pressed = cfg.pressedStyle
	bp.Focused = cfg.focusedStyle
	bp.FocusVisible = cfg.focusVisibleStyle
	bp.Error = cfg.errorStyle
	bp.OnClick = cfg.onClick
	bp.Cursor = cfg.cursor
	bp.TabIndex = cfg.tabIndex
	bp.AutoFocus = cfg.autoFocus
	bp.Alignment = cfg.textAlign
	n.Props = bp
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

// Image creates an image leaf node.
func Image(source string, opts ...Option) *Node {
	cfg := applyOpts(opts)
	n := &Node{
		Kind:        KindImage,
		InstanceKey: cfg.instanceKey,
	}
	ip := &ImageProps{Source: source, Alt: cfg.alt}
	ip.Style = cfg.style
	n.Props = ip
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

// InputField creates a text input leaf node.
func InputField(text string, cursorPos, selStart, selEnd int, placeholder string, opts ...Option) *Node {
	cfg := applyOpts(opts)
	n := &Node{
		Kind:        KindInputField,
		InstanceKey: cfg.instanceKey,
	}
	ip := &InputProps{
		Text:           text,
		CursorPos:      cursorPos,
		SelectionStart: selStart,
		SelectionEnd:   selEnd,
		Placeholder:    placeholder,
	}
	ip.Style = cfg.style
	ip.Hover = cfg.hoverStyle
	ip.Focused = cfg.focusedStyle
	ip.FocusVisible = cfg.focusVisibleStyle
	ip.Error = cfg.errorStyle
	ip.OnChange = cfg.onChange
	ip.Binding = cfg.inputBinding
	ip.Cursor = cfg.cursor
	ip.TabIndex = cfg.tabIndex
	ip.AutoFocus = cfg.autoFocus
	runes := []rune(ip.Text)
	advances := make([]int, len(runes))
	for i := range advances {
		advances[i] = 8
	}
	ip.GlyphAdvances = advances
	n.Props = ip
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

// Rect creates a plain rectangle leaf node.
func Rect(opts ...Option) *Node {
	cfg := applyOpts(opts)
	n := &Node{
		Kind:        KindRect,
		InstanceKey: cfg.instanceKey,
	}
	rp := &rectProps{
		OnClick:      cfg.onClick,
		OnScrollUp:   cfg.onScrollUp,
		OnScrollDown: cfg.onScrollDown,
		OnDrag:       cfg.onDrag,
		OnDragEnd:    cfg.onDragEnd,
		Cursor:       cfg.cursor,
	}
	rp.Style = cfg.style
	n.Props = rp
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

type rectProps struct {
	Style        styles.Descriptor
	OnClick      func()
	OnScrollUp   func()
	OnScrollDown func()
	OnDrag       EventHandler
	OnDragEnd    EventHandler
	Cursor       cursor.Shape
}

func (*rectProps) IsNodeProps() {}

// Separator creates a visual divider leaf node.
func Separator(opts ...Option) *Node {
	cfg := applyOpts(opts)
	n := &Node{
		Kind:        KindSeparator,
		InstanceKey: cfg.instanceKey,
	}
	sp := &leafProps{}
	sp.Style = cfg.style
	n.Props = sp
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

// Spacer creates an empty spacer leaf node for layout.
func Spacer(opts ...Option) *Node {
	cfg := applyOpts(opts)
	n := &Node{
		Kind:        KindSpacer,
		InstanceKey: cfg.instanceKey,
	}
	sp := &leafProps{}
	sp.Style = cfg.style
	n.Props = sp
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

type leafProps struct {
	Style styles.Descriptor
}

func (*leafProps) IsNodeProps() {}

// View creates a generic container node with optional style and children.
func View(children []NodeChild, opts ...Option) *Node {
	cfg := applyOpts(opts)
	n := &Node{
		Kind:        KindView,
		InstanceKey: cfg.instanceKey,
	}
	fp := &FlexProps{
		OnClick:             cfg.onClick,
		OnScrollUp:          cfg.onScrollUp,
		OnScrollDown:        cfg.onScrollDown,
		OnKeyDown:           cfg.onKeyDown,
		OnKeyUp:             cfg.onKeyUp,
		OnFocus:             cfg.onFocus,
		OnBlur:              cfg.onBlur,
		OnPointerEnter:      cfg.onPointerEnter,
		OnPointerLeave:      cfg.onPointerLeave,
		OnDrag:              cfg.onDrag,
		OnDragEnd:           cfg.onDragEnd,
		OnClose:             cfg.onClose,
		OnResize:            cfg.onResize,
		OnContextMenu:       cfg.onContextMenu,
		OnCompositionStart:  cfg.onCompositionStart,
		OnCompositionUpdate: cfg.onCompositionUpdate,
		OnCompositionEnd:    cfg.onCompositionEnd,
		TabIndex:            cfg.tabIndex,
		AutoFocus:           cfg.autoFocus,
	}
	fp.Style = cfg.style
	fp.Focused = cfg.focusedStyle
	fp.FocusVisible = cfg.focusVisibleStyle
	n.Props = fp
	n.Children = children
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

// Row creates a flex row container with options and children.
func Row(opts []Option, children ...NodeChild) *Node {
	return flexNode(KindRow, opts, children...)
}

// Col creates a flex column container with options and children.
func Col(opts []Option, children ...NodeChild) *Node {
	return flexNode(KindCol, opts, children...)
}

func flexNode(kind Kind, opts []Option, children ...NodeChild) *Node {
	cfg := applyOpts(opts)

	fp := &FlexProps{
		Container: flex.Container{
			Direction:      cfg.direction,
			JustifyContent: cfg.justifyContent,
			AlignItems:     cfg.alignItems,
			AlignContent:   cfg.alignContent,
			Wrap:           cfg.wrap,
			Gap:            cfg.gap,
			CrossGap:       cfg.crossGap,
		},
		OnClick:             cfg.onClick,
		OnScrollUp:          cfg.onScrollUp,
		OnScrollDown:        cfg.onScrollDown,
		OnKeyDown:           cfg.onKeyDown,
		OnKeyUp:             cfg.onKeyUp,
		OnFocus:             cfg.onFocus,
		OnBlur:              cfg.onBlur,
		OnPointerEnter:      cfg.onPointerEnter,
		OnPointerLeave:      cfg.onPointerLeave,
		OnDrag:              cfg.onDrag,
		OnDragEnd:           cfg.onDragEnd,
		OnClose:             cfg.onClose,
		OnResize:            cfg.onResize,
		OnContextMenu:       cfg.onContextMenu,
		OnCompositionStart:  cfg.onCompositionStart,
		OnCompositionUpdate: cfg.onCompositionUpdate,
		OnCompositionEnd:    cfg.onCompositionEnd,
		TabIndex:            cfg.tabIndex,
		AutoFocus:           cfg.autoFocus,
	}
	if kind == KindCol {
		fp.Direction = flex.DirectionColumn
	}
	fp.Style = cfg.style
	fp.Focused = cfg.focusedStyle
	fp.FocusVisible = cfg.focusVisibleStyle

	n := &Node{
		Kind:        kind,
		Props:       fp,
		Children:    children,
		InstanceKey: cfg.instanceKey,
	}
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

func hasItemOpts(cfg nodeConfig) bool {
	return cfg.width != 0 || cfg.height != 0 ||
		cfg.minWidth != 0 || cfg.maxWidth != 0 ||
		cfg.minHeight != 0 || cfg.maxHeight != 0 ||
		cfg.grow != 0 || cfg.shrink != 0 ||
		cfg.order != 0 || cfg.alignSelf != nil
}

func buildFlexItem(cfg nodeConfig) *flex.Item {
	return &flex.Item{
		Width:     cfg.width,
		Height:    cfg.height,
		MinWidth:  cfg.minWidth,
		MaxWidth:  cfg.maxWidth,
		MinHeight: cfg.minHeight,
		MaxHeight: cfg.maxHeight,
		Grow:      cfg.grow,
		Shrink:    cfg.shrink,
		Order:     cfg.order,
		AlignSelf: cfg.alignSelf,
	}
}
