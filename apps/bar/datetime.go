package bar

import (
	"toolkit/apps/bar/app"

	hbar "toolkit/headless/bar"
)

// DatetimeSegment is a bar segment that displays the current time.
type DatetimeSegment = app.DatetimeSegment

// NewDatetimeSegment creates a DatetimeSegment backed by the given clock service.
func NewDatetimeSegment(svc hbar.ClockService) *DatetimeSegment {
	return app.NewDatetimeSegment(svc)
}
