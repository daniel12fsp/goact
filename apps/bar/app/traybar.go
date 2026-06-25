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

	lastState, lastCount, lastTrayErr int
	cachedErr                         *ui.Node
	cachedIcons                       *ui.Node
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
	same := t.State.Generation() == t.lastState && t.Count.Generation() == t.lastCount && t.Err.Generation() == t.lastTrayErr

	switch state {
	case core.TrayStateUnavailable:
		if same && t.cachedErr != nil {
			return t.cachedErr
		}
		t.lastState = t.State.Generation()
		t.lastCount = t.Count.Generation()
		t.lastTrayErr = t.Err.Generation()
		t.cachedErr = t.renderError("No Tray")
		return t.cachedErr
	case core.TrayStateBusy:
		if same && t.cachedErr != nil {
			return t.cachedErr
		}
		t.lastState = t.State.Generation()
		t.lastCount = t.Count.Generation()
		t.lastTrayErr = t.Err.Generation()
		t.cachedErr = t.renderError("Tray Busy")
		return t.cachedErr
	case core.TrayStateNoIcons:
		return nil
	case core.TrayStateActive:
		if same && t.cachedIcons != nil {
			return t.cachedIcons
		}
		t.lastState = t.State.Generation()
		t.lastCount = t.Count.Generation()
		t.lastTrayErr = t.Err.Generation()
		t.cachedIcons = t.renderIcons()
		return t.cachedIcons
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
	count := t.Count.Get()

	if count == 0 {
		return nil
	}

	return ui.Row([]ui.Option{
		ui.WithStyle(traybarSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.ItemWidth(t.reservedIconWidth(count)),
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
