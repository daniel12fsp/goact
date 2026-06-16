package components

import (
	"toolkit/core"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/styles"
	"toolkit/ui"
)

// ModalStyles customizes modal visual regions. Nil fields use defaults.
type ModalStyles struct {
	Overlay   *Style
	Dialog    *Style
	TitleBar  *Style
	Body      *Style
	Footer    *Style
	ButtonRow *Style
}

// ModalConfig describes an overlay dialog component.
type ModalConfig struct {
	InstanceKey ui.InstanceKey
	Visible     bool
	Title       string
	Body        *ui.Node
	Buttons     []ButtonConfig
	Viewport    flex.Rect
	OnBackdrop  func()
	Style       ModalStyles

	Options []ui.Option
}

// ModalState provides mutation methods for a Modal instance.
// SetTitle and SetBody trigger re-render via the dirty callback.
type ModalState struct {
	title string
	body  *ui.Node
	dirty func()
}

// SetTitle updates the modal title and triggers re-render.
func (ms *ModalState) SetTitle(title string) {
	ms.title = title
	if ms.dirty != nil {
		ms.dirty()
	}
}

// SetBody updates the modal body content and triggers re-render.
func (ms *ModalState) SetBody(body *ui.Node) {
	ms.body = body
	if ms.dirty != nil {
		ms.dirty()
	}
}

// Title returns the current modal title.
func (ms *ModalState) Title() string {
	return ms.title
}

// Body returns the current modal body.
func (ms *ModalState) Body() *ui.Node {
	return ms.body
}

// Modal renders an overlay dialog with backdrop dimming, title bar, body, and action buttons.
// Returns the UI node and a state handle for runtime mutations.
func Modal(cfg ModalConfig) (*ui.Node, *ModalState) {
	if cfg.Viewport.Width <= 0 || cfg.Viewport.Height <= 0 || !cfg.Visible {
		return nil, nil
	}

	st := &ModalState{
		title: cfg.Title,
		body:  cfg.Body,
	}
	resolvedStyles := resolveModalStyles(cfg.Style)

	layout := computeModalLayout(cfg.Viewport)

	dialog := renderModalDialog(layout, st, resolvedStyles, cfg.Buttons)
	centeringRow := ui.Row([]ui.Option{
		ui.ItemWidth(layout.vpW),
		ui.ItemHeight(layout.vpH),
		ui.JustifyContent(flex.JustifyCenter),
		ui.AlignItems(flex.AlignItemsCenter),
	}, dialog)

	opts := append([]ui.Option{}, cfg.Options...)
	opts = append(opts, ui.WithInstanceKey(cfg.InstanceKey))
	if cfg.OnBackdrop != nil || len(cfg.Buttons) > 0 {
		opts = append(opts, ui.OnKeyDown(modalKeyDownHandler(cfg.Buttons, cfg.OnBackdrop)))
	}

	return ui.Stack(opts, renderModalOverlay(layout, resolvedStyles, cfg.OnBackdrop), centeringRow), st
}

type modalLayout struct {
	vpW     float64
	vpH     float64
	dialogW float64
	dialogH float64
	bodyH   float64
}

func computeModalLayout(vp flex.Rect) modalLayout {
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

	return modalLayout{vpW: vp.Width, vpH: vp.Height, dialogW: dialogW, dialogH: dialogH, bodyH: bodyH}
}

func renderModalOverlay(layout modalLayout, resolved resolvedModalStyles, onBackdrop func()) *ui.Node {
	opts := []ui.Option{
		ui.ItemWidth(layout.vpW),
		ui.ItemHeight(layout.vpH),
		ui.WithStyle(resolved.Overlay),
	}
	if onBackdrop != nil {
		opts = append(opts, ui.OnClick(onBackdrop))
	}
	return ui.Col(opts)
}

func renderModalDialog(layout modalLayout, st *ModalState, resolved resolvedModalStyles, buttons []ButtonConfig) *ui.Node {
	children := []ui.NodeChild{
		renderModalTitleBar(layout, st, resolved),
	}
	if body := renderModalBody(layout, st, resolved); body != nil {
		children = append(children, body)
	}
	children = append(children, renderModalFooter(layout, resolved, buttons))

	dialogOpts := []ui.Option{
		ui.ItemWidth(layout.dialogW),
		ui.ItemHeight(layout.dialogH),
		ui.WithStyle(resolved.Dialog),
		ui.OnClick(func() {}),
	}
	return ui.Col(dialogOpts, children...)
}

func renderModalTitleBar(layout modalLayout, st *ModalState, resolved resolvedModalStyles) *ui.Node {
	return ui.Row([]ui.Option{
		ui.ItemWidth(layout.dialogW),
		ui.ItemHeight(36),
		ui.WithStyle(resolved.TitleBar),
		ui.AlignItems(flex.AlignItemsCenter),
	},
		ui.Text(st.title, ui.WithStyle(ui.NewStyle(ui.Foreground(ui.RGB(226, 232, 240)), ui.FontSize(14)))),
	)
}

func renderModalBody(layout modalLayout, st *ModalState, resolved resolvedModalStyles) *ui.Node {
	if st.body == nil {
		return nil
	}
	return ui.Row([]ui.Option{
		ui.ItemWidth(layout.dialogW),
		ui.ItemHeight(layout.bodyH),
		ui.WithStyle(resolved.Body),
		ui.OnClick(func() {}),
	},
		ui.Col([]ui.Option{ui.Grow(1)}, st.body),
	)
}

func renderModalFooter(layout modalLayout, resolved resolvedModalStyles, buttons []ButtonConfig) *ui.Node {
	buttonNodes := make([]ui.NodeChild, 0, len(buttons)*2+1)
	for i := range buttons {
		buttonNodes = append(buttonNodes, renderModalFooterButton(&buttons[i]))
		if i < len(buttons)-1 {
			buttonNodes = append(buttonNodes, ui.Spacer(ui.ItemWidth(8)))
		}
	}
	buttonNodes = append(buttonNodes, ui.Spacer(ui.ItemWidth(12)))

	return ui.Row([]ui.Option{
		ui.ItemWidth(layout.dialogW),
		ui.ItemHeight(52),
		ui.WithStyle(resolved.Footer),
		ui.AlignItems(flex.AlignItemsCenter),
	}, buttonNodes...)
}

func renderModalFooterButton(cfg *ButtonConfig) *ui.Node {
	bg := ui.RGB(71, 85, 105)
	btnW := 88.0
	if cfg.Primary {
		bg = ui.RGB(37, 99, 235)
		btnW = 104
	}
	style := StyleFromDescriptor(ui.NewStyle(ui.Background(bg), ui.Foreground(ui.RGB(248, 250, 252)), ui.Padding(6), ui.Radius(4), ui.FontSize(12)))
	cfgCopy := *cfg
	cfgCopy.Style = ButtonStyles{
		Style:        style,
		Hover:        style,
		Pressed:      style,
		Focused:      style,
		FocusVisible: style,
	}
	cfgCopy.Options = append([]ui.Option{ui.ItemWidth(btnW), ui.ItemHeight(28)}, cfg.Options...)
	return Button(cfgCopy)
}

func modalKeyDownHandler(buttons []ButtonConfig, onBackdrop func()) ui.EventHandler {
	return func(event render.Event) {
		ce, ok := event.(core.Event)
		if !ok || ce.Type != core.EventKeyDown {
			return
		}
		data, ok := ce.Data.(core.KeyEventData)
		if !ok {
			return
		}
		switch data.Key {
		case "Enter":
			for _, btn := range buttons {
				if btn.Primary && btn.OnClick != nil {
					btn.OnClick()
					return
				}
			}
			for _, btn := range buttons {
				if btn.OnClick != nil {
					btn.OnClick()
					return
				}
			}
		case "Escape":
			if onBackdrop != nil {
				onBackdrop()
			}
		}
	}
}

type resolvedModalStyles struct {
	Overlay   styles.Descriptor
	Dialog    styles.Descriptor
	TitleBar  styles.Descriptor
	Body      styles.Descriptor
	Footer    styles.Descriptor
	ButtonRow styles.Descriptor
}

func resolveModalStyles(custom ModalStyles) resolvedModalStyles {
	defaults := defaultModalStyles()
	return resolvedModalStyles{
		Overlay:   resolveStyle(defaults.Overlay, custom.Overlay),
		Dialog:    resolveStyle(defaults.Dialog, custom.Dialog),
		TitleBar:  resolveStyle(defaults.TitleBar, custom.TitleBar),
		Body:      resolveStyle(defaults.Body, custom.Body),
		Footer:    resolveStyle(defaults.Footer, custom.Footer),
		ButtonRow: resolveStyle(defaults.ButtonRow, custom.ButtonRow),
	}
}

func defaultModalStyles() resolvedModalStyles {
	return resolvedModalStyles{
		Overlay: ui.NewStyle(ui.Background(ui.RGBA(0, 0, 0, 220))),
		Dialog: ui.NewStyle(
			ui.Background(ui.RGB(17, 24, 39)),
			ui.Border(ui.RGB(203, 213, 225), 1),
			ui.Radius(8),
			ui.Shadow(0, 4, 24, ui.RGBA(0, 0, 0, 220)),
		),
		TitleBar: ui.NewStyle(ui.Background(ui.RGB(51, 65, 85)), ui.Padding(12)),
		Body:     ui.NewStyle(ui.Background(ui.RGB(17, 24, 39)), ui.Padding(16)),
		Footer:   ui.NewStyle(ui.Background(ui.RGB(17, 24, 39)), ui.Padding(12)),
	}
}
