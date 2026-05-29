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

// ValidateContainerConfig validates all CSS container configuration fields and appends
// any validation errors to the given AggregatedError with the specified path prefix.
// Empty fields are skipped (they default to standard CSS values).
func ValidateContainerConfig(cfg *CSSContainerConfig, path string, agg *AggregatedError) {
	if cfg == nil {
		return
	}

	if cfg.Direction != "" {
		if _, err := ParseDirection(cfg.Direction); err != nil {
			agg.Add(path, "flex-direction", cfg.Direction, err.Error())
		}
	}

	if cfg.Wrap != "" {
		if _, err := ParseWrap(cfg.Wrap); err != nil {
			agg.Add(path, "flex-wrap", cfg.Wrap, err.Error())
		}
	}

	if cfg.JustifyContent != "" {
		if _, err := ParseJustifyContent(cfg.JustifyContent); err != nil {
			agg.Add(path, "justify-content", cfg.JustifyContent, err.Error())
		}
	}

	if cfg.AlignItems != "" {
		if _, err := ParseAlignItems(cfg.AlignItems); err != nil {
			agg.Add(path, "align-items", cfg.AlignItems, err.Error())
		}
	}

	if cfg.AlignContent != "" {
		if _, err := ParseAlignContent(cfg.AlignContent); err != nil {
			agg.Add(path, "align-content", cfg.AlignContent, err.Error())
		}
	}

	if cfg.Gap != "" {
		if _, err := ParsePXLength(cfg.Gap); err != nil {
			agg.Add(path, "gap", cfg.Gap, err.Error())
		}
	}

	if cfg.RowGap != "" {
		if _, err := ParsePXLength(cfg.RowGap); err != nil {
			agg.Add(path, "row-gap", cfg.RowGap, err.Error())
		}
	}

	if cfg.ColumnGap != "" {
		if _, err := ParsePXLength(cfg.ColumnGap); err != nil {
			agg.Add(path, "column-gap", cfg.ColumnGap, err.Error())
		}
	}

	if cfg.BoxSizing != "" {
		if err := ValidateBoxSizing(cfg.BoxSizing); err != nil {
			agg.Add(path, "box-sizing", cfg.BoxSizing, err.Error())
		}
	}
}

// ValidateItemConfig validates all CSS item configuration fields and appends
// any validation errors to the given AggregatedError with the specified path prefix.
// Empty fields are skipped (they default to standard CSS values).
func ValidateItemConfig(cfg *CSSItemConfig, path string, agg *AggregatedError) {
	if cfg == nil {
		return
	}

	if cfg.Grow != "" {
		if _, err := ParseNonNegativeNumber(cfg.Grow); err != nil {
			agg.Add(path, "flex-grow", cfg.Grow, err.Error())
		}
	}

	if cfg.Shrink != "" {
		if _, err := ParseNonNegativeNumber(cfg.Shrink); err != nil {
			agg.Add(path, "flex-shrink", cfg.Shrink, err.Error())
		}
	}

	if cfg.Basis != "" {
		if _, err := ParseFlexBasis(cfg.Basis); err != nil {
			agg.Add(path, "flex-basis", cfg.Basis, err.Error())
		}
	}

	if cfg.Order != "" {
		if _, err := ParseInteger(cfg.Order); err != nil {
			agg.Add(path, "order", cfg.Order, err.Error())
		}
	}

	if cfg.AlignSelf != "" {
		if _, err := ParseAlignSelf(cfg.AlignSelf); err != nil {
			agg.Add(path, "align-self", cfg.AlignSelf, err.Error())
		}
	}

	if cfg.BoxSizing != "" {
		if err := ValidateBoxSizing(cfg.BoxSizing); err != nil {
			agg.Add(path, "box-sizing", cfg.BoxSizing, err.Error())
		}
	}
}

