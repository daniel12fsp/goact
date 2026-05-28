package sample

import (
	"toolkit/apps/sample/app"
	"toolkit/core"
)

// SampleInputProps holds configurable properties for SampleInput.
type SampleInputProps = app.SampleInputProps

// SampleInput is a component that mirrors text input into a label signal.
type SampleInput = app.SampleInput

// NewSampleInput creates a SampleInput with the given props.
func NewSampleInput(props SampleInputProps) *SampleInput {
	return app.NewSampleInput(props)
}

// Ensure SampleInput implements core.Target.
var _ core.Target = (*SampleInput)(nil)
