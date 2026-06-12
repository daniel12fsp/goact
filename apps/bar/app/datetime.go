package app

import (
	"context"
	"time"

	"toolkit/apps/bar/app/services"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// DateTime renders the current time from a signal and runs its own poll goroutine.
type DateTime struct {
	Time *signal.Signal[string]

	svc      services.ClockService
	interval time.Duration

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultClockTickInterval is the default clock poll cadence (1s per spec).
const DefaultClockTickInterval = 1 * time.Second

// NewDateTime creates a DateTime. Goroutine starts when Mount is called.
func NewDateTime(svc services.ClockService, pollInterval time.Duration) *DateTime {
	d := &DateTime{
		svc:      svc,
		interval: pollInterval,
	}
	timeText := "--:--"
	if svc != nil {
		if now := svc.Now(); now != "" {
			timeText = now
		}
	}
	d.Time = signal.New(timeText)
	return d
}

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
func (d *DateTime) Render(_ interface{}) *ui.Node {
	label := d.Time.Get()
	return ui.Row([]ui.Option{
		ui.WithStyle(dtSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:datetime"),
	},
		ui.Text(label, ui.WithStyle(dtTextStyle), ui.ItemHeight(16)),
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
			d.Time.Set(d.svc.Now())
		}
	}
}
