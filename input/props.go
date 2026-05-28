package input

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
}
