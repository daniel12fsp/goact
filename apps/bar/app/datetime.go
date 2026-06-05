package app

import (
	"context"
	"time"

	"toolkit/signal"
	"toolkit/ui"
)

var dtStyle = ui.NewStyle(
	ui.Background(ui.RGB(30, 30, 30)),
	ui.Foreground(ui.RGB(220, 220, 220)),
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

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultClockTickInterval is the default clock poll cadence.
const DefaultClockTickInterval = 1 * time.Second

// NewDateTime creates a DateTime. Goroutine starts when Mount is called.
func NewDateTime(svc ClockService, pollInterval time.Duration) *DateTime {
	d := &DateTime{
		svc:      svc,
		interval: pollInterval,
	}
	d.signals.Time = signal.New("")
	return d
}

// Signals returns the test harness for signal access.
func (d *DateTime) Signals() DatetimeSignals { return d.signals }

// Mount starts the background clock poll goroutine.
func (d *DateTime) Mount(ctx context.Context) error {
	d.ctx, d.cancel = context.WithCancel(ctx)
	go d.poll()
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
	return ui.View([]any{
		ui.Text(d.signals.Time.Get(), ui.WithStyle(dtStyle)),
	})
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
