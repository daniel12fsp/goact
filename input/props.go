package input

// Props defines the configurable properties of a text input.
type Props struct {
	// Placeholder is shown when the input is empty.
	Placeholder string
	// MaxLength limits the number of characters. Zero means unlimited.
	MaxLength int
}
