package app

import (
	"toolkit/signal"
	"toolkit/ui"
)

var dtStyle = ui.NewStyle(
	ui.Background(ui.RGB(30, 30, 30)),
	ui.Foreground(ui.RGB(220, 220, 220)),
)

// DatetimeSegment renders the current time from a signal.
type DatetimeSegment struct {
	timeStr *signal.Signal[string]
}

// NewDatetimeSegment creates a DatetimeSegment bound to the given signal.
func NewDatetimeSegment(timeStr *signal.Signal[string]) *DatetimeSegment {
	return &DatetimeSegment{timeStr: timeStr}
}

// TimeStr returns the current time string for testing.
func (s *DatetimeSegment) TimeStr() string { return s.timeStr.Get() }

// Render returns the datetime segment render tree.
func (s *DatetimeSegment) Render() *ui.Node {
	return ui.View([]any{
		ui.Text(s.timeStr.Get(), ui.WithStyle(dtStyle)),
	})
}
