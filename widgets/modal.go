package widgets

import (
	"toolkit/core"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// ModalButton describes a button in a modal dialog.
type ModalButton struct {
	Label   string
	OnClick func()
	Primary bool // first primary button fires on Enter key
}

// Modal is a generic overlay dialog widget.
// It renders a backdrop-dimming overlay with a centered dialog box
// containing a title, body content, and action buttons.
//
// Usage:
//
//	modal := widgets.NewModal("Title", bodyNode, buttons, onBackdrop)
//	modal.SetViewport(vp)
//
// In the render tree, use modal as a Component or call modal.Render().
// Handle keyboard events by delegating to modal.HandleEvent() from the
// app's root target.
type Modal struct {
	visible    *signal.Signal[bool]
	title      string
	body       *ui.Node
	buttons    []ModalButton
	viewport   flex.Rect
	onBackdrop func()
	dirty      func()
}

// NewModal creates a new Modal widget.
// visible is a signal owned by the caller that controls modal visibility.
// body is the content node rendered between title and buttons.
// onBackdrop is called when the backdrop is clicked or Esc is pressed.
// dirty is called to trigger a re-render (typically increments a counter).
func NewModal(
	visible *signal.Signal[bool],
	title string,
	body *ui.Node,
	buttons []ModalButton,
	onBackdrop func(),
	dirty func(),
) *Modal {
	return &Modal{
		visible:    visible,
		title:      title,
		body:       body,
		buttons:    buttons,
		onBackdrop: onBackdrop,
		dirty:      dirty,
	}
}

// SetViewport updates the viewport dimensions used for centering.
func (m *Modal) SetViewport(vp flex.Rect) {
	m.viewport = vp
}

// SetTitle updates the modal title. Call before render.
func (m *Modal) SetTitle(title string) {
	m.title = title
}

// SetBody updates the modal body content. Call before render.
func (m *Modal) SetBody(body *ui.Node) {
	m.body = body
}

// NodeIdentity implements core.Target.
func (m *Modal) NodeIdentity() string { return "modal" }

// HandleEvent implements core.Target. Handles keyboard events:
// Enter = primary button, Esc = backdrop/cancel.
func (m *Modal) HandleEvent(evt core.Event) {
	if !m.visible.Get() {
		return
	}
	if evt.Type != core.EventKeyDown {
		return
	}
	data, ok := evt.Data.(core.KeyEventData)
	if !ok {
		return
	}
	switch data.Key {
	case "Enter":
		for _, b := range m.buttons {
			if b.Primary && b.OnClick != nil {
				b.OnClick()
				return
			}
		}
		// Fallback: first button with a callback.
		for _, b := range m.buttons {
			if b.OnClick != nil {
				b.OnClick()
				return
			}
		}
	case "Escape":
		if m.onBackdrop != nil {
			m.onBackdrop()
		}
	}
}

// Render returns the modal overlay UI tree, or nil when viewport is unset.
// The returned node is a Stack: backdrop (dim overlay, click to cancel)
// behind a centered dialog box. Use as a child of a Stack to overlay on
// background content.
func (m *Modal) Render() *ui.Node {
	if m.viewport.Width <= 0 || m.viewport.Height <= 0 {
		return nil
	}
	vpW := m.viewport.Width
	vpH := m.viewport.Height

	dialogW := 560.0
	if vpW < dialogW+48 {
		dialogW = vpW - 48
	}
	if dialogW < 280 {
		dialogW = 280
	}
	bodyH := 112.0
	dialogH := 36 + bodyH + 52
	if vpH < dialogH+48 {
		bodyH = vpH - 36 - 52 - 48
		if bodyH < 72 {
			bodyH = 72
		}
		dialogH = 36 + bodyH + 52
	}

	// Backdrop: dim overlay covering full viewport.
	backdrop := ui.Col(
		ui.ItemWidth(vpW),
		ui.ItemHeight(vpH),
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGBA(0, 0, 0, 220)),
		)),
		ui.OnClick(func() {
			if m.onBackdrop != nil {
				m.onBackdrop()
			}
		}),
	)

	// Dialog: centered box with no-op click to block backdrop hit fall-through.
	dialogChildren := make([]any, 0, 5+len(m.buttons))

	// Title bar.
	dialogChildren = append(dialogChildren,
		ui.Row(
			ui.ItemWidth(dialogW),
			ui.ItemHeight(36),
			ui.WithStyle(ui.NewStyle(
				ui.Background(ui.RGB(51, 65, 85)),
				ui.Padding(12),
			)),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.Text(m.title,
				ui.WithStyle(ui.NewStyle(
					ui.Foreground(ui.RGB(226, 232, 240)),
					ui.FontSize(14),
				)),
			),
		),
	)

	// Body.
	if m.body != nil {
		dialogChildren = append(dialogChildren,
			ui.Row(
				ui.ItemWidth(dialogW),
				ui.ItemHeight(bodyH),
				ui.WithStyle(ui.NewStyle(
					ui.Background(ui.RGB(17, 24, 39)),
					ui.Padding(16),
				)),
				ui.OnClick(func() {}),
				ui.Col(ui.Grow(1), m.body),
			),
		)
	}

	// Button row.
	btnChildren := make([]any, 0, len(m.buttons)*2)
	for i := range m.buttons {
		b := &m.buttons[i]
		bg := ui.RGB(71, 85, 105)
		if b.Primary {
			bg = ui.RGB(37, 99, 235)
		}
		btnW := 88.0
		if b.Primary {
			btnW = 104
		}
		btn := ui.Button(b.Label,
			ui.WithStyle(ui.NewStyle(
				ui.Background(bg),
				ui.Foreground(ui.RGB(248, 250, 252)),
				ui.Padding(6),
				ui.Radius(4),
				ui.FontSize(12),
			)),
			ui.ItemWidth(btnW),
			ui.ItemHeight(28),
			ui.OnClick(b.OnClick),
		)
		btnChildren = append(btnChildren, btn)
		if i < len(m.buttons)-1 {
			btnChildren = append(btnChildren, ui.Spacer(ui.ItemWidth(8)))
		}
	}
	footerChildren := make([]any, 0, 6+len(btnChildren))
	footerChildren = append(footerChildren,
		ui.ItemWidth(dialogW),
		ui.ItemHeight(52),
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(17, 24, 39)),
			ui.Padding(12),
		)),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.Spacer(ui.Grow(1)),
	)
	footerChildren = append(footerChildren, btnChildren...)
	footerChildren = append(footerChildren, ui.Spacer(ui.ItemWidth(12)))
	dialogChildren = append(dialogChildren, ui.Row(footerChildren...))

	dialogArgs := make([]any, 0, len(dialogChildren)+4)
	dialogArgs = append(dialogArgs,
		ui.ItemWidth(dialogW),
		ui.ItemHeight(dialogH),
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(17, 24, 39)),
			ui.Border(ui.RGB(203, 213, 225), 1),
			ui.Radius(8),
			ui.Shadow(0, 4, 24, ui.RGBA(0, 0, 0, 220)),
		)),
		// Block backdrop hit-test from capturing clicks inside the dialog.
		ui.OnClick(func() {}),
	)
	dialogArgs = append(dialogArgs, dialogChildren...)
	dialog := ui.Col(dialogArgs...)

	// Centering container: fills viewport, centers dialog.
	centeringRow := ui.Row(
		ui.ItemWidth(vpW),
		ui.ItemHeight(vpH),
		ui.JustifyContent(flex.JustifyCenter),
		ui.AlignItems(flex.AlignItemsCenter),
		dialog,
	)

	return ui.Stack(backdrop, centeringRow)
}

// RenderComponent implements ui.Component for use as a lazy component
// in the render tree.
func (m *Modal) RenderComponent(props any) *ui.Node {
	if !m.visible.Get() {
		return nil
	}
	return m.Render()
}
