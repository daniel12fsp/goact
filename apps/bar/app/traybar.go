package app

import (
	"context"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// TrayService provides access to system tray icon state.
// Implementations manage the X11 system tray protocol and return
// icon lists for rendering.
type TrayService interface {
	// State returns the current tray host state.
	State() core.TrayState

	// Icons returns the current list of tray icons with pixel data.
	// Safe to call concurrently from the render goroutine.
	Icons() []core.TrayIcon
}

// TrayBarSignals exposes TrayBar component signals for testing.
type TrayBarSignals struct {
	State *signal.Signal[core.TrayState]
	Count *signal.Signal[int]
	Err   *signal.Signal[bool]
}

// TrayBar renders the system tray icon area.
// The component polls the tray service on a ticker, updating signals
// when tray state or icon count changes.
type TrayBar struct {
	signals  TrayBarSignals
	svc      TrayService
	interval time.Duration
	iconSize int
	spacing  int
	text     textMeasurer

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultTrayBarPollInterval is the default poll cadence for tray state.
const DefaultTrayBarPollInterval = 2 * time.Second

// trayBarIconSize is the pixel size of each tray icon in the bar.
const trayBarIconSize = 16

// trayBarSpacing is the gap between tray icons.
const trayBarSpacing = 0

// NewTrayBar creates a TrayBar component.
func NewTrayBar(svc TrayService) *TrayBar {
	if svc == nil {
		svc = &nilTrayService{}
	}
	return &TrayBar{
		svc:      svc,
		interval: DefaultTrayBarPollInterval,
		iconSize: trayBarIconSize,
		spacing:  trayBarSpacing,
		text:     defaultTextMeasurer,
	}
}

// initSignals initializes the signal set if nil.
func (t *TrayBar) initSignals() {
	if t.signals.State == nil {
		t.signals.State = signal.New(core.TrayStateUnavailable)
	}
	if t.signals.Count == nil {
		t.signals.Count = signal.New(0)
	}
	if t.signals.Err == nil {
		t.signals.Err = signal.New(false)
	}
}

// Signals returns the test harness for signal access.
func (t *TrayBar) Signals() TrayBarSignals {
	t.initSignals()
	return t.signals
}

// Mount starts the background tray poll goroutine.
func (t *TrayBar) Mount(ctx context.Context) error {
	t.initSignals()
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
func (t *TrayBar) Render() *ui.Node {
	t.initSignals()

	// No tray service: render nothing (invisible component).
	if _, ok := t.svc.(*nilTrayService); ok {
		return nil
	}

	state := t.signals.State.Get()

	switch state {
	case core.TrayStateUnavailable:
		return t.renderError("No Tray")
	case core.TrayStateBusy:
		return t.renderError("Tray Busy")
	case core.TrayStateNoIcons:
		return nil // zero-width invisible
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
		ui.ItemWidth(iconTextSegmentWidth(t.text, msg, 4)),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:traybar"),
	},
		ui.Image(IconErrorSource,
			ui.WithStyle(ui.NewStyle(ui.Foreground(dangerRed))),
			ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize),
		),
		ui.Text(msg,
			ui.WithStyle(ui.NewStyle(ui.Foreground(dangerRed), ui.FontSize(12), ui.Bold)),
			ui.ItemWidth(metricTextWidth(t.text, msg)),
			ui.ItemHeight(16),
		),
	)
}

func (t *TrayBar) renderIcons() *ui.Node {
	t.signals.Count.Get() // track dependency

	icons := t.svc.Icons()
	if len(icons) == 0 {
		return nil
	}

	// Render the traybar background segment only. The actual tray icons
	// are X11 windows reparented into the bar window and positioned by
	// the tray host. Rendering Image copies here would create duplicates.
	return ui.Row([]ui.Option{
		ui.WithStyle(traybarSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.ItemWidth(float64(len(icons)*t.iconSize) + rightSegmentHorizontalPadding*2),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:traybar"),
	})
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
			t.signals.State.Set(state)

			icons := t.svc.Icons()
			t.signals.Count.Set(len(icons))

			// Err when tray is unavailable or busy.
			t.signals.Err.Set(state == core.TrayStateUnavailable || state == core.TrayStateBusy)
		}
	}
}

// nilTrayService is a no-op tray service used when no real tray is injected.
type nilTrayService struct{}

func (n *nilTrayService) State() core.TrayState  { return core.TrayStateUnavailable }
func (n *nilTrayService) Icons() []core.TrayIcon { return nil }

// Compile-time interface check.
var _ TrayService = (*nilTrayService)(nil)
