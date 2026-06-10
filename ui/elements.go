package ui

import (
	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/styles"
)

// getStyle safely extracts a styles.Descriptor from the any-typed field.
func getStyle(v any) styles.Descriptor {
	if v == nil {
		return styles.Descriptor{}
	}
	s, ok := v.(styles.Descriptor)
	if !ok {
		return styles.Descriptor{}
	}
	return s
}

// Text creates a text leaf node.
func Text(content string, opts ...Option) *Node {
	cfg := applyOpts(opts)
	n := &Node{
		Kind:        KindText,
		InstanceKey: cfg.instanceKey,
	}
	tp := &TextProps{Content: content}
	tp.Style = getStyle(cfg.style)
	tp.Hover = getStyle(cfg.hoverStyle)
	tp.Pressed = getStyle(cfg.pressedStyle)
	tp.Focused = getStyle(cfg.focusedStyle)
	tp.FocusVisible = getStyle(cfg.focusVisibleStyle)
	tp.Error = getStyle(cfg.errorStyle)
	tp.Cursor = cursor.Shape(cfg.cursor)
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
	bp.Style = getStyle(cfg.style)
	bp.Hover = getStyle(cfg.hoverStyle)
	bp.Pressed = getStyle(cfg.pressedStyle)
	bp.Focused = getStyle(cfg.focusedStyle)
	bp.FocusVisible = getStyle(cfg.focusVisibleStyle)
	bp.Error = getStyle(cfg.errorStyle)
	bp.OnClick = cfg.onClick
	bp.Cursor = cursor.Shape(cfg.cursor)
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
	ip := &ImageProps{Source: source}
	ip.Style = getStyle(cfg.style)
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
	ip.Style = getStyle(cfg.style)
	ip.Hover = getStyle(cfg.hoverStyle)
	ip.Focused = getStyle(cfg.focusedStyle)
	ip.FocusVisible = getStyle(cfg.focusVisibleStyle)
	ip.Error = getStyle(cfg.errorStyle)
	ip.OnChange = cfg.onChange
	ip.Binding = cfg.inputBinding
	ip.Cursor = cursor.Shape(cfg.cursor)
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
	rp := &rectProps{OnClick: cfg.onClick}
	rp.Style = getStyle(cfg.style)
	n.Props = rp
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

type rectProps struct {
	Style   styles.Descriptor
	OnClick func()
}

// Separator creates a visual divider leaf node.
func Separator(opts ...Option) *Node {
	cfg := applyOpts(opts)
	n := &Node{
		Kind:        KindSeparator,
		InstanceKey: cfg.instanceKey,
	}
	sp := &leafProps{}
	sp.Style = getStyle(cfg.style)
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
	sp.Style = getStyle(cfg.style)
	n.Props = sp
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

type leafProps struct {
	Style styles.Descriptor
}

// View creates a generic container node with optional style and children.
func View(children []any, opts ...Option) *Node {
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
	fp.Style = getStyle(cfg.style)
	fp.Focused = getStyle(cfg.focusedStyle)
	fp.FocusVisible = getStyle(cfg.focusVisibleStyle)
	n.Props = fp
	n.Children = children
	if hasItemOpts(cfg) {
		n.Item = buildFlexItem(cfg)
	}
	return n
}

// Row creates a flex row container. Arguments are options followed by children.
func Row(args ...any) *Node {
	return flexNode(KindRow, args...)
}

// Col creates a flex column container. Arguments are options followed by children.
func Col(args ...any) *Node {
	return flexNode(KindCol, args...)
}

func flexNode(kind Kind, args ...any) *Node {
	var opts []Option
	var children []any

	for _, a := range args {
		switch v := a.(type) {
		case Option:
			opts = append(opts, v)
		case *Node:
			children = append(children, v)
		case Component:
			children = append(children, v)
		case Func:
			children = append(children, v)
		}
	}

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
	if cfg.style != nil {
		fp.Style = getStyle(cfg.style)
	}
	fp.Focused = getStyle(cfg.focusedStyle)
	fp.FocusVisible = getStyle(cfg.focusVisibleStyle)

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
