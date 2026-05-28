package sample

import (
	"toolkit/apps/sample/app"
	"toolkit/core"
)

// SampleScreenProps holds configurable properties for SampleScreen.
type SampleScreenProps = app.SampleScreenProps

// SampleScreen is a composite screen that renders SampleCount and SampleInput
// in a vertical (column) layout.
type SampleScreen = app.SampleScreen

// NewSampleScreen creates a SampleScreen with a SampleCount and SampleInput.
func NewSampleScreen() *SampleScreen {
	return app.NewSampleScreen()
}

// Ensure SampleScreen implements core.Target.
var _ core.Target = (*SampleScreen)(nil)
