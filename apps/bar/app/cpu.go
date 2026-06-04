package app

import (
	"fmt"

	"toolkit/signal"
	"toolkit/ui"
)

var cpuErrStyle = ui.NewStyle(
	ui.Foreground(ui.RGB(255, 0, 0)),
)

// CPUSegment renders CPU usage from signals.
type CPUSegment struct {
	usage *signal.Signal[float64]
	err   *signal.Signal[bool]
}

// NewCPUSegment creates a CPUSegment bound to the given signals.
func NewCPUSegment(usage *signal.Signal[float64], err *signal.Signal[bool]) *CPUSegment {
	return &CPUSegment{usage: usage, err: err}
}

// Usage returns the current usage value for testing.
func (s *CPUSegment) Usage() float64 { return s.usage.Get() }

// HasErr returns whether there is a poll error for testing.
func (s *CPUSegment) HasErr() bool { return s.err.Get() }

// Render returns the CPU segment render tree.
func (s *CPUSegment) Render() *ui.Node {
	iconNode := ui.Image(IconCPUSource)

	usage := s.usage.Get()
	hasErr := s.err.Get()

	var textNode *ui.Node
	if hasErr {
		textNode = ui.Text("ERR", ui.WithStyle(cpuErrStyle))
	} else {
		textNode = ui.Text(fmt.Sprintf("%d%%", int(usage)))
	}

	return ui.View([]any{iconNode, textNode})
}
