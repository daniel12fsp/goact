package app

import (
	"context"
	"time"

	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// DatetimeSignals exposes DateTime component signals for testing.
type DatetimeSignals struct {
	Time *signal.Signal[string]
}

// DateTime renders the current time from a signal and runs its own poll goroutine.
type DateTime struct {
	signals  DatetimeSignals
	svc      ClockService
	interval time.Duration
	text     textMeasurer

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultClockTickInterval is the default clock poll cadence (1s per spec).
const DefaultClockTickInterval = 1 * time.Second

// NewDateTime creates a DateTime. Goroutine starts when Mount is called.
func NewDateTime(svc ClockService, pollInterval time.Duration) *DateTime {
	d := &DateTime{
		svc:      svc,
		interval: pollInterval,
		text:     defaultTextMeasurer,
	}
	timeText := "--:--"
	if svc != nil {
		if now := svc.Now(); now != "" {
			timeText = now
		}
	}
	d.signals.Time = signal.New(timeText)
	return d
}

// Signals returns the test harness for signal access.
func (d *DateTime) Signals() DatetimeSignals { return d.signals }

// Mount starts the background clock poll goroutine.
func (d *DateTime) Mount(ctx context.Context) error {
	d.ctx, d.cancel = context.WithCancel(ctx)
	if d.svc != nil {
		go d.poll()
	}
	return nil
}

// Unmount stops the poll goroutine.
func (d *DateTime) Unmount() error {
	if d.cancel != nil {
		d.cancel()
	}
	return nil
}

// Render returns the datetime render tree.
func (d *DateTime) Render() *ui.Node {
	label := d.signals.Time.Get()
	return ui.Row([]ui.Option{
		ui.WithStyle(dtSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.ItemWidth(textSegmentWidth(d.text, label)),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:datetime"),
	},
		ui.Text(label, ui.WithStyle(dtTextStyle), ui.ItemWidth(metricTextWidth(d.text, label)), ui.ItemHeight(16)),
	)
}

func (d *DateTime) poll() {
	ticker := time.NewTicker(d.interval)
	defer ticker.Stop()
	for {
		select {
		case <-d.ctx.Done():
			return
		case <-ticker.C:
			d.signals.Time.Set(d.svc.Now())
		}
	}
}
