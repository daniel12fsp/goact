package components

import (
	"toolkit/core"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/ui"
)

// ModalButton describes a button in a modal dialog.
type ModalButton struct {
	Label   string
	OnClick func()
	Primary bool // first primary button fires on Enter key
}

// Modal is a generic overlay dialog component.
// It renders a backdrop-dimming overlay with a centered dialog box
// containing a title, body content, and action buttons.
type Modal struct {
	visible    *signal.Signal[bool]
	title      string
	body       *ui.Node
	buttons    []ModalButton
	Viewport   *signal.Signal[flex.Rect]
	onBackdrop func()
	dirty      func()
}

// NewModal creates a new Modal component.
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
		Viewport:   signal.New(flex.Rect{}),
		onBackdrop: onBackdrop,
		dirty:      dirty,
	}
}

// SetTitle updates the modal title.
func (m *Modal) SetTitle(title string) {
	m.title = title
}

// SetBody updates the modal body content.
func (m *Modal) SetBody(body *ui.Node) {
	m.body = body
}

type modalLayout struct {
	vpW     float64
	vpH     float64
	dialogW float64
	dialogH float64
	bodyH   float64
}

// Render returns the modal overlay UI tree.
func (m *Modal) Render() *ui.Node {
	layout, ok := m.layout()
	if !ok {
		return nil
	}

	dialog := m.renderDialog(layout)
	centeringRow := ui.Row([]ui.Option{
		ui.ItemWidth(layout.vpW),
		ui.ItemHeight(layout.vpH),
		ui.JustifyContent(flex.JustifyCenter),
		ui.AlignItems(flex.AlignItemsCenter),
	}, dialog)

	return ui.Stack([]ui.Option{ui.OnKeyDown(m.handleKeyDown)}, m.renderBackdrop(layout), centeringRow)
}

func (m *Modal) layout() (modalLayout, bool) {
	vp := m.Viewport.Get()
	if vp.Width <= 0 || vp.Height <= 0 {
		return modalLayout{}, false
	}

	dialogW := 560.0
	if vp.Width < dialogW+48 {
		dialogW = vp.Width - 48
	}
	if dialogW < 280 {
		dialogW = 280
	}

	bodyH := 112.0
	dialogH := 36 + bodyH + 52
	if vp.Height < dialogH+48 {
		bodyH = vp.Height - 36 - 52 - 48
		if bodyH < 72 {
			bodyH = 72
		}
		dialogH = 36 + bodyH + 52
	}

	return modalLayout{vpW: vp.Width, vpH: vp.Height, dialogW: dialogW, dialogH: dialogH, bodyH: bodyH}, true
}

func (m *Modal) renderBackdrop(layout modalLayout) *ui.Node {
	return ui.Col([]ui.Option{
		ui.ItemWidth(layout.vpW),
		ui.ItemHeight(layout.vpH),
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGBA(0, 0, 0, 220)))),
		ui.OnClick(func() {
			if m.onBackdrop != nil {
				m.onBackdrop()
			}
		}),
	})
}

func (m *Modal) renderDialog(layout modalLayout) *ui.Node {
	children := []ui.NodeChild{m.renderTitleBar(layout)}
	if body := m.renderBody(layout); body != nil {
		children = append(children, body)
	}
	children = append(children, m.renderFooter(layout))

	return ui.Col([]ui.Option{
		ui.ItemWidth(layout.dialogW),
		ui.ItemHeight(layout.dialogH),
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGB(17, 24, 39)),
			ui.Border(ui.RGB(203, 213, 225), 1),
			ui.Radius(8),
			ui.Shadow(0, 4, 24, ui.RGBA(0, 0, 0, 220)),
		)),
		ui.OnClick(func() {}),
	}, children...)
}

func (m *Modal) renderTitleBar(layout modalLayout) *ui.Node {
	return ui.Row([]ui.Option{
		ui.ItemWidth(layout.dialogW),
		ui.ItemHeight(36),
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(51, 65, 85)), ui.Padding(12))),
		ui.AlignItems(flex.AlignItemsCenter),
	},
		ui.Text(m.title, ui.WithStyle(ui.NewStyle(ui.Foreground(ui.RGB(226, 232, 240)), ui.FontSize(14)))),
	)
}

func (m *Modal) renderBody(layout modalLayout) *ui.Node {
	if m.body == nil {
		return nil
	}
	return ui.Row([]ui.Option{
		ui.ItemWidth(layout.dialogW),
		ui.ItemHeight(layout.bodyH),
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(17, 24, 39)), ui.Padding(16))),
		ui.OnClick(func() {}),
	},
		ui.Col([]ui.Option{ui.Grow(1)}, m.body),
	)
}

func (m *Modal) renderFooter(layout modalLayout) *ui.Node {
	return ui.Row([]ui.Option{
		ui.ItemWidth(layout.dialogW),
		ui.ItemHeight(52),
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(17, 24, 39)), ui.Padding(12))),
		ui.AlignItems(flex.AlignItemsCenter),
	}, m.renderButtonNodes()...)
}

func (m *Modal) renderButtonNodes() []ui.NodeChild {
	buttonNodes := make([]ui.NodeChild, 0, len(m.buttons)*2+1)
	for i := range m.buttons {
		buttonNodes = append(buttonNodes, renderModalButton(&m.buttons[i]))
		if i < len(m.buttons)-1 {
			buttonNodes = append(buttonNodes, ui.Spacer(ui.ItemWidth(8)))
		}
	}
	return append(buttonNodes, ui.Spacer(ui.ItemWidth(12)))
}

func renderModalButton(button *ModalButton) *ui.Node {
	bg := ui.RGB(71, 85, 105)
	btnW := 88.0
	if button.Primary {
		bg = ui.RGB(37, 99, 235)
		btnW = 104
	}
	style := StyleFromDescriptor(ui.NewStyle(ui.Background(bg), ui.Foreground(ui.RGB(248, 250, 252)), ui.Padding(6), ui.Radius(4), ui.FontSize(12)))
	return Button(ButtonConfig{
		Label:   button.Label,
		OnClick: button.OnClick,
		Style: ButtonStyles{
			Style:        style,
			Hover:        style,
			Pressed:      style,
			Focused:      style,
			FocusVisible: style,
		},
		Options: []ui.Option{
			ui.ItemWidth(btnW),
			ui.ItemHeight(28),
		},
	})
}

func (m *Modal) handleKeyDown(evt render.Event) {
	ce, ok := evt.(core.Event)
	if !ok || ce.Type != core.EventKeyDown {
		return
	}
	data, ok := ce.Data.(core.KeyEventData)
	if !ok {
		return
	}
	switch data.Key {
	case "Enter":
		m.clickDefaultButton()
	case "Escape":
		if m.onBackdrop != nil {
			m.onBackdrop()
		}
	}
}

func (m *Modal) clickDefaultButton() {
	for _, button := range m.buttons {
		if button.Primary && button.OnClick != nil {
			button.OnClick()
			return
		}
	}
	for _, button := range m.buttons {
		if button.OnClick != nil {
			button.OnClick()
			return
		}
	}
}
