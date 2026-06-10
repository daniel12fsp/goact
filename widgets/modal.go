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

// SetTitle updates the modal title.
func (m *Modal) SetTitle(title string) {
	m.title = title
}

// SetBody updates the modal body content.
func (m *Modal) SetBody(body *ui.Node) {
	m.body = body
}

// NodeIdentity implements core.Target.
func (m *Modal) NodeIdentity() string { return "modal" }

// HandleEvent implements core.Target.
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

// Render returns the modal overlay UI tree.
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

	// Backdrop.
	backdrop := ui.Col([]ui.Option{
		ui.ItemWidth(vpW),
		ui.ItemHeight(vpH),
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGBA(0, 0, 0, 220)))),
		ui.OnClick(func() {
			if m.onBackdrop != nil {
				m.onBackdrop()
			}
		}),
	})

	// Title bar.
	titleBar := ui.Row([]ui.Option{
		ui.ItemWidth(dialogW),
		ui.ItemHeight(36),
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(51, 65, 85)), ui.Padding(12))),
		ui.AlignItems(flex.AlignItemsCenter),
	},
		ui.Text(m.title, ui.WithStyle(ui.NewStyle(ui.Foreground(ui.RGB(226, 232, 240)), ui.FontSize(14)))),
	)

	// Body row.
	var bodyRow *ui.Node
	if m.body != nil {
		bodyRow = ui.Row([]ui.Option{
			ui.ItemWidth(dialogW),
			ui.ItemHeight(bodyH),
			ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(17, 24, 39)), ui.Padding(16))),
			ui.OnClick(func() {}),
		},
			ui.Col([]ui.Option{ui.Grow(1)}, m.body),
		)
	}

	// Button row.
	var buttonNodes []ui.NodeChild
	for i := range m.buttons {
		b := &m.buttons[i]
		bg := ui.RGB(71, 85, 105)
		btnW := 88.0
		if b.Primary {
			bg = ui.RGB(37, 99, 235)
			btnW = 104
		}
		buttonNodes = append(buttonNodes, ui.Button(b.Label,
			ui.WithStyle(ui.NewStyle(ui.Background(bg), ui.Foreground(ui.RGB(248, 250, 252)), ui.Padding(6), ui.Radius(4), ui.FontSize(12))),
			ui.ItemWidth(btnW),
			ui.ItemHeight(28),
			ui.OnClick(b.OnClick),
		))
		if i < len(m.buttons)-1 {
			buttonNodes = append(buttonNodes, ui.Spacer(ui.ItemWidth(8)))
		}
	}
	buttonNodes = append(buttonNodes, ui.Spacer(ui.ItemWidth(12)))

	footer := ui.Row([]ui.Option{
		ui.ItemWidth(dialogW),
		ui.ItemHeight(52),
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(17, 24, 39)), ui.Padding(12))),
		ui.AlignItems(flex.AlignItemsCenter),
	}, buttonNodes...)

	// Dialog content.
	dialogChildren := make([]ui.NodeChild, 0, 3)
	dialogChildren = append(dialogChildren, titleBar)
	if bodyRow != nil {
		dialogChildren = append(dialogChildren, bodyRow)
	}
	dialogChildren = append(dialogChildren, footer)

	dialog := ui.Col([]ui.Option{
		ui.ItemWidth(dialogW),
		ui.ItemHeight(dialogH),
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(17, 24, 39)),
			ui.Border(ui.RGB(203, 213, 225), 1),
			ui.Radius(8),
			ui.Shadow(0, 4, 24, ui.RGBA(0, 0, 0, 220)),
		)),
		ui.OnClick(func() {}),
	}, dialogChildren...)

	// Centering row.
	centeringRow := ui.Row([]ui.Option{
		ui.ItemWidth(vpW),
		ui.ItemHeight(vpH),
		ui.JustifyContent(flex.JustifyCenter),
		ui.AlignItems(flex.AlignItemsCenter),
	}, dialog)

	return ui.Stack([]ui.Option{}, backdrop, centeringRow)
}

// RenderComponent implements ui.Component.
func (m *Modal) RenderComponent(props ui.ComponentProps) *ui.Node {
	if !m.visible.Get() {
		return nil
	}
	return m.Render()
}
