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

// DatetimeSignals exposes Datetime segment signals for testing.
type DatetimeSignals struct {
	Time *signal.Signal[string]
}

// DatetimeSegment renders the current time from a signal and runs its own poll goroutine.
type DatetimeSegment struct {
	signals  DatetimeSignals
	svc      ClockService
	interval time.Duration

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultClockTickInterval is the default clock poll cadence.
const DefaultClockTickInterval = 1 * time.Second

// NewDatetimeSegment creates a DatetimeSegment. Goroutine starts when Start is called.
func NewDatetimeSegment(svc ClockService, pollInterval time.Duration) *DatetimeSegment {
	s := &DatetimeSegment{
		svc:      svc,
		interval: pollInterval,
	}
	s.signals.Time = signal.New("clock.time", "")
	return s
}

// Signals returns the test harness for signal access.
func (s *DatetimeSegment) Signals() DatetimeSignals { return s.signals }

// TimeStr returns the current time string.
func (s *DatetimeSegment) TimeStr() string { return s.signals.Time.Get() }

// Start begins the background clock poll goroutine.
func (s *DatetimeSegment) Start(ctx context.Context) {
	s.ctx, s.cancel = context.WithCancel(ctx)
	go s.poll()
}

// Close stops the poll goroutine.
func (s *DatetimeSegment) Close() {
	if s.cancel != nil {
		s.cancel()
	}
}

// Render returns the datetime segment render tree.
func (s *DatetimeSegment) Render() *ui.Node {
	return ui.View([]any{
		ui.Text(s.signals.Time.Get(), ui.WithStyle(dtStyle)),
	})
}

func (s *DatetimeSegment) poll() {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.signals.Time.Set(s.svc.Now())
		}
	}
}
