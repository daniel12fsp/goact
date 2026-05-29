package flex

import (
	"fmt"
	"strings"
)

// ValidationError describes one validation failure with stable path context.
// Path follows the form "root/child[0]/child[2]" for nested builder trees.
type ValidationError struct {
	Path     string // e.g. "root/child[0]"
	Property string // e.g. "flex-direction"
	RawValue string // e.g. "sideways"
	Message  string // human-readable explanation
}

func (e *ValidationError) Error() string {
	if e.Path != "" {
		return fmt.Sprintf("%s: property %q with value %q: %s",
			e.Path, e.Property, e.RawValue, e.Message)
	}
	return fmt.Sprintf("property %q with value %q: %s",
		e.Property, e.RawValue, e.Message)
}

// AggregatedError collects multiple ValidationError instances and formats them
// as a single error. Implements the error interface.
type AggregatedError struct {
	Errors []ValidationError
}

// Error returns a multi-line formatted string listing every collected error.
func (e *AggregatedError) Error() string {
	if len(e.Errors) == 0 {
		return "no validation errors"
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%d validation error(s):\n", len(e.Errors)))
	for i, ve := range e.Errors {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(ve.Error())
	}
	return b.String()
}

// Add appends a validation error with the given path, property, raw value, and message.
func (e *AggregatedError) Add(path, property, rawValue, message string) {
	e.Errors = append(e.Errors, ValidationError{
		Path:     path,
		Property: property,
		RawValue: rawValue,
		Message:  message,
	})
}

// Len returns the number of collected validation errors.
func (e *AggregatedError) Len() int {
	return len(e.Errors)
}
