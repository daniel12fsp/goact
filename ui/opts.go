package ui

import (
	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/styles"
)

// --- Style options ---

// WithStyle sets the primary style for an element.
func WithStyle(s styles.Descriptor) Option {
	return func(c *nodeConfig) { c.style = s }
}

// WithHover sets the hover state style.
func WithHover(s styles.Descriptor) Option {
	return func(c *nodeConfig) { c.hoverStyle = s }
}

// WithPressed sets the pressed state style.
func WithPressed(s styles.Descriptor) Option {
	return func(c *nodeConfig) { c.pressedStyle = s }
}

// WithFocused sets the focused state style.
func WithFocused(s styles.Descriptor) Option {
	return func(c *nodeConfig) { c.focusedStyle = s }
}

// WithFocusVisible sets the focus-visible state style.
func WithFocusVisible(s styles.Descriptor) Option {
	return func(c *nodeConfig) { c.focusVisibleStyle = s }
}

// WithError sets the error state style.
func WithError(s styles.Descriptor) Option {
	return func(c *nodeConfig) { c.errorStyle = s }
}

// --- Event options ---

// OnClick sets the click handler for interactive elements.
func OnClick(fn func()) Option {
	return func(c *nodeConfig) { c.onClick = fn }
}

// OnScrollUp sets the scroll-up handler for scrollable containers.
func OnScrollUp(fn func()) Option {
	return func(c *nodeConfig) { c.onScrollUp = fn }
}

// OnScrollDown sets the scroll-down handler for scrollable containers.
func OnScrollDown(fn func()) Option {
	return func(c *nodeConfig) { c.onScrollDown = fn }
}

// OnChange sets the text change handler for input fields.
// The handler receives the full event as any (cast to core.Event for the new text via evt.Data).
func OnChange(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onChange = fn }
}

// WithInputBinding sets the core-compatible input binding for input fields.
func WithInputBinding(binding any) Option {
	return func(c *nodeConfig) { c.inputBinding = binding }
}

// --- Cursor & focus ---

// WithCursor sets the cursor shape for an element.
func WithCursor(shape cursor.Shape) Option {
	return func(c *nodeConfig) { c.cursor = int(shape) }
}

// WithTabIndex sets the tab navigation order.
func WithTabIndex(n int) Option {
	return func(c *nodeConfig) {
		c.tabIndex = n
		c.hasTabIndex = true
	}
}

// WithAutoFocus marks the element to receive focus on mount.
func WithAutoFocus() Option {
	return func(c *nodeConfig) { c.autoFocus = true }
}

// --- Flex container options ---

// Dir sets the main axis direction.
func Dir(d flex.Direction) Option {
	return func(c *nodeConfig) { c.direction = d }
}

// JustifyContent sets main-axis alignment.
func JustifyContent(j flex.Justify) Option {
	return func(c *nodeConfig) { c.justifyContent = j }
}

// AlignItems sets cross-axis alignment for children.
func AlignItems(a flex.AlignItems) Option {
	return func(c *nodeConfig) { c.alignItems = a }
}

// AlignContent sets cross-axis alignment for wrapped lines.
func AlignContent(a flex.AlignContent) Option {
	return func(c *nodeConfig) { c.alignContent = a }
}

// FlexWrap sets wrapping behavior.
func FlexWrap(w flex.Wrap) Option {
	return func(c *nodeConfig) { c.wrap = w }
}

// Gap sets the main-axis gap between children.
func Gap(g float64) Option {
	return func(c *nodeConfig) { c.gap = g }
}

// CrossGap sets the cross-axis gap between wrapped lines.
func CrossGap(g float64) Option {
	return func(c *nodeConfig) { c.crossGap = g }
}

// --- Flex item options ---

// Grow sets the flex grow factor for a child in a flex container.
func Grow(grow float64) Option {
	return func(c *nodeConfig) { c.grow = grow }
}

// ItemWidth sets the preferred width of a flex child.
func ItemWidth(w float64) Option {
	return func(c *nodeConfig) { c.width = w }
}

// ItemHeight sets the preferred height of a flex child.
func ItemHeight(h float64) Option {
	return func(c *nodeConfig) { c.height = h }
}

// ItemMinWidth sets the minimum width of a flex child.
func ItemMinWidth(w float64) Option {
	return func(c *nodeConfig) { c.minWidth = w }
}

// ItemMaxWidth sets the maximum width of a flex child.
func ItemMaxWidth(w float64) Option {
	return func(c *nodeConfig) { c.maxWidth = w }
}

// ItemMinHeight sets the minimum height of a flex child.
func ItemMinHeight(h float64) Option {
	return func(c *nodeConfig) { c.minHeight = h }
}

// ItemMaxHeight sets the maximum height of a flex child.
func ItemMaxHeight(h float64) Option {
	return func(c *nodeConfig) { c.maxHeight = h }
}

// FlexShrink sets the flex-shrink factor of a flex child.
func FlexShrink(s float64) Option {
	return func(c *nodeConfig) { c.shrink = s }
}

// ItemOrder sets the CSS order of a flex child.
func ItemOrder(n int) Option {
	return func(c *nodeConfig) { c.order = n }
}

// AlignSelf sets the cross-axis alignment override for a flex child.
func AlignSelf(a flex.AlignSelf) Option {
	return func(c *nodeConfig) { c.alignSelf = &a }
}

// --- Identity ---

// WithInstanceKey sets an explicit InstanceKey on the node.
func WithInstanceKey(key InstanceKey) Option {
	return func(c *nodeConfig) { c.instanceKey = key }
}

// TextAlign sets horizontal text alignment for button labels.
func TextAlign(a int) Option {
	return func(c *nodeConfig) { c.textAlign = a }
}

// --- Inline event handlers ---

// OnKeyDown sets the key-down handler for interactive elements.
// The handler receives the full event as any (cast to core.Event for details).
func OnKeyDown(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onKeyDown = fn }
}

// OnKeyUp sets the key-up handler.
func OnKeyUp(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onKeyUp = fn }
}

// OnFocus sets the focus handler.
func OnFocus(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onFocus = fn }
}

// OnBlur sets the blur handler.
func OnBlur(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onBlur = fn }
}

// OnPointerEnter sets the pointer-enter handler.
func OnPointerEnter(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onPointerEnter = fn }
}

// OnPointerLeave sets the pointer-leave handler.
func OnPointerLeave(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onPointerLeave = fn }
}

// OnDrag sets the drag handler (receives DragEventData delta).
func OnDrag(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onDrag = fn }
}

// OnDragEnd sets the drag-end handler.
func OnDragEnd(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onDragEnd = fn }
}

// OnClose sets the close handler (WM_DELETE_WINDOW).
func OnClose(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onClose = fn }
}

// OnResize sets the resize handler (ConfigureNotify).
func OnResize(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onResize = fn }
}

// OnContextMenu sets the right-click context menu handler.
func OnContextMenu(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onContextMenu = fn }
}

// OnCompositionStart sets the IME composition-start handler.
func OnCompositionStart(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onCompositionStart = fn }
}

// OnCompositionUpdate sets the IME composition-update handler.
func OnCompositionUpdate(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onCompositionUpdate = fn }
}

// OnCompositionEnd sets the IME composition-end handler.
func OnCompositionEnd(fn func(event any)) Option {
	return func(c *nodeConfig) { c.onCompositionEnd = fn }
}
