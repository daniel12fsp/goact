package app

import (
	"context"
	"time"

	"toolkit/apps/bar/app/services"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// TrayBar renders the system tray icon area.
// The component polls the tray service on a ticker, updating signals
// when tray state or icon count changes.
type TrayBar struct {
	State *signal.Signal[core.TrayState]
	Count *signal.Signal[int]
	Err   *signal.Signal[bool]

	svc      services.TrayService
	interval time.Duration
	iconSize int
	spacing  int

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultTrayBarPollInterval is the default poll cadence for tray state.
const DefaultTrayBarPollInterval = 2 * time.Second

const trayBarIconSize = 16
const trayBarSpacing = 0

// NewTrayBar creates a TrayBar component.
func NewTrayBar(svc services.TrayService) *TrayBar {
	if svc == nil {
		svc = &nilTrayService{}
	}
	return &TrayBar{
		svc:      svc,
		interval: DefaultTrayBarPollInterval,
		iconSize: trayBarIconSize,
		spacing:  trayBarSpacing,
		State:    signal.New(core.TrayStateUnavailable),
		Count:    signal.New(0),
		Err:      signal.New(false),
	}
}

// Mount starts the background tray poll goroutine.
func (t *TrayBar) Mount(ctx context.Context) error {
	t.ctx, t.cancel = context.WithCancel(ctx)
	go t.poll()
	return nil
}

// Unmount stops the poll goroutine.
func (t *TrayBar) Unmount() error {
	if t.cancel != nil {
		t.cancel()
	}
	return nil
}

// Render returns the traybar render tree per state machine.
func (t *TrayBar) Render(_ interface{}) *ui.Node {
	if _, ok := t.svc.(*nilTrayService); ok {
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

func (t *TrayBar) poll() {
	ticker := time.NewTicker(t.interval)
	defer ticker.Stop()

	for {
		select {
		case <-t.ctx.Done():
			return
		case <-ticker.C:
			if t.svc == nil {
				continue
			}

			state := t.svc.State()
			t.State.Set(state)

			icons := t.svc.Icons()
			t.Count.Set(len(icons))

			t.Err.Set(state == core.TrayStateUnavailable || state == core.TrayStateBusy)
		}
	}
}

type nilTrayService struct{}

func (n *nilTrayService) State() core.TrayState  { return core.TrayStateUnavailable }
func (n *nilTrayService) Icons() []core.TrayIcon { return nil }

var _ services.TrayService = (*nilTrayService)(nil)
