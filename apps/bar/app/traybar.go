package app

import (
	"toolkit/core"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"

	"toolkit/apps/bar/app/services"
)

// TrayBar renders the system tray icon area.
type TrayBar struct {
	State *signal.Signal[core.TrayState]
	Count *signal.Signal[int]
	Err   *signal.Signal[bool]

	svc      services.TrayService
	iconSize int
	spacing  int
}

const trayBarIconSize = 16
const trayBarSpacing = 0

// NewTrayBar creates a TrayBar component.
func NewTrayBar(svc services.TrayService) *TrayBar {
	return &TrayBar{
		svc:      svc,
		iconSize: trayBarIconSize,
		spacing:  trayBarSpacing,
		State:    signal.New(core.TrayStateUnavailable),
		Count:    signal.New(0),
		Err:      signal.New(false),
	}
}

// Render returns the traybar render tree per state machine.
func (t *TrayBar) Render(_ interface{}) *ui.Node {
	if t.svc == nil {
		return nil
	}

	state := t.State.Get()

	switch state {
	case core.TrayStateUnavailable:
		return t.renderError("No Tray")
	case core.TrayStateBusy:
		return t.renderError("Tray Busy")
	case core.TrayStateNoIcons:
		return nil
	case core.TrayStateActive:
		return t.renderIcons()
	default:
		return nil
	}
}

func (t *TrayBar) renderError(msg string) *ui.Node {
	return ui.Row([]ui.Option{
		ui.WithStyle(traybarSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.Gap(4),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:traybar"),
	},
		ui.Image("error.svg",
			ui.WithStyle(ui.NewStyle(ui.Foreground(dangerRed))),
			ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize),
		),
		ui.Text(msg,
			ui.WithStyle(ui.NewStyle(ui.Foreground(dangerRed), ui.FontSize(12), ui.Bold)),
			ui.ItemHeight(16),
		),
	)
}

func (t *TrayBar) renderIcons() *ui.Node {
	t.Count.Get()

	icons := t.svc.Icons()
	if len(icons) == 0 {
		return nil
	}

	return ui.Row([]ui.Option{
		ui.WithStyle(traybarSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.ItemWidth(t.reservedIconWidth(len(icons))),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:traybar"),
	})
}

func (t *TrayBar) reservedIconWidth(count int) float64 {
	if count <= 0 {
		return 0
	}
	spacing := t.spacing
	if spacing < 0 {
		spacing = 0
	}
	return float64(count*t.iconSize + (count-1)*spacing)
}
