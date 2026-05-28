package sample

import (
	"toolkit/apps/sample/app"
	"toolkit/core"
	"toolkit/signal"
)

// SampleCountProps are the props for SampleCount.
type SampleCountProps = app.SampleCountProps

// SampleCount is a counter component with +1/-1 buttons and a count label.
type SampleCount = app.SampleCount

// NewSampleCount creates a SampleCount with an initial count of zero.
func NewSampleCount() *SampleCount {
	return app.NewSampleCount()
}

// Ensure SampleCount implements core.Target.
var _ core.Target = (*SampleCount)(nil)

// Ensure the CountSignal accessor is available.
func SampleCountSignal(s *SampleCount) *signal.Signal[int] {
	return s.CountSignal()
}
