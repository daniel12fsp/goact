package input

import (
	"toolkit/core"
	"toolkit/styles"
)

// Alignment controls horizontal text anchoring when input content fits.
type Alignment = core.InputAlignment

const (
	// AlignStart anchors text to the logical start edge (left for LTR).
	AlignStart = core.InputAlignStart
	// AlignEnd anchors text to the logical end edge (right for RTL/trailing UI).
	AlignEnd = core.InputAlignEnd
)

// Props defines the configurable properties of a text input.
type Props struct {
	// Placeholder is shown when the input is empty.
	Placeholder string
	// MaxLength limits the number of characters. Zero means unlimited.
	MaxLength int
	// Value is the initial/default value of the input.
	Value string
	// Name is a field identifier for form submission or reference.
	Name string
	// Required marks the field as required.
	Required bool
	// Disabled disables the input when true.
	Disabled bool
	// ReadOnly prevents edits when true.
	ReadOnly bool
	// Alignment anchors non-overflowing text. Zero value is AlignStart.
	Alignment Alignment
	// OverflowIndicatorLeftStyle styles the clipped-left indicator.
	OverflowIndicatorLeftStyle styles.ID
	// OverflowIndicatorRightStyle styles the clipped-right indicator.
	OverflowIndicatorRightStyle styles.ID
	// Validate is an optional validation function.
	Validate func(string) error
}
