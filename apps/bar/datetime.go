package bar

import (
	"toolkit/dsl"
	"toolkit/render"
	"toolkit/styles"

	hbar "toolkit/headless/bar"
)

// DatetimeSegment is a bar segment that displays the current time.
// It polls a ClockService and renders the formatted time string with
// a dark background and light foreground. The segment has no interactive
// actions.
type DatetimeSegment struct {
	svc      hbar.ClockService
	timeStr  string
	textNode *render.RenderNode
}

// NewDatetimeSegment creates a DatetimeSegment backed by the given clock service.
func NewDatetimeSegment(svc hbar.ClockService) *DatetimeSegment {
	return &DatetimeSegment{svc: svc}
}

// Poll fetches the latest formatted time from the underlying service.
func (s *DatetimeSegment) Poll() {
	s.timeStr = s.svc.Now()
}

// TimeStr returns the last polled formatted time string.
func (s *DatetimeSegment) TimeStr() string { return s.timeStr }

// Render builds the render tree for the datetime segment.
//
// The container is a plain View with no actions. The single child is a
// Text node showing the formatted time with a dark background (rgb(30,30,30))
// and light foreground (rgb(220,220,220)).
func (s *DatetimeSegment) Render() *render.RenderNode {
	textNode := dsl.Text(s.timeStr, dsl.WithStyle(
		styles.WithBackground(styles.NewColor(30, 30, 30, 255)),
		styles.WithForeground(styles.NewColor(220, 220, 220, 255)),
	))
	s.textNode = textNode

	return &render.RenderNode{
		Kind:     render.KindView,
		Children: []render.RenderNode{*textNode},
	}
}
