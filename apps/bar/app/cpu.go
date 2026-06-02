package app

import (
	"fmt"

	"toolkit/dsl"
	"toolkit/image"
	"toolkit/render"
	"toolkit/styles"

	hbar "toolkit/headless/bar"
)

// CPUSegment is a bar segment that displays CPU utilisation.
// It polls a CPUService and renders the CPU icon together with
// either the integer usage percentage or a red error indicator.
type CPUSegment struct {
	svc      hbar.CPUService
	usage    float64
	pollErr  error
	textNode *render.RenderNode
	iconNode *render.RenderNode
}

// NewCPUSegment creates a CPUSegment backed by the given service.
func NewCPUSegment(svc hbar.CPUService) *CPUSegment {
	return &CPUSegment{svc: svc}
}

// Poll fetches the latest CPU reading from the underlying service.
func (s *CPUSegment) Poll() {
	usage, err := s.svc.CPU()
	s.usage = usage
	s.pollErr = err
}

// Usage returns the last polled CPU percentage.
func (s *CPUSegment) Usage() float64 { return s.usage }

// Err returns the last poll error, or nil.
func (s *CPUSegment) Err() error { return s.pollErr }

// Render builds the render tree for the CPU segment.
//
// Normal state: CPU icon + integer percent text with no special styling.
// Error   state: CPU icon + red "ERR" text with no background.
// Neither the container nor any child carries click or scroll actions.
func (s *CPUSegment) Render() *render.RenderNode {
	iconNode := dsl.Image(image.Props{Source: IconCPUSource})
	s.iconNode = iconNode

	var textNode *render.RenderNode
	if s.pollErr != nil {
		textNode = dsl.Text("ERR", dsl.WithStyle(
			styles.WithForeground(styles.NewColor(255, 0, 0, 255)),
		))
	} else {
		textNode = dsl.Text(fmt.Sprintf("%d%%", int(s.usage)))
	}
	s.textNode = textNode

	return &render.RenderNode{
		Kind:     render.KindView,
		Children: []render.RenderNode{*iconNode, *textNode},
	}
}
