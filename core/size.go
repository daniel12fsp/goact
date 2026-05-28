package core

import (
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalidConfig is an error type for invalid configuration.
func ErrInvalidConfig(msg string) error { return fmt.Errorf("config: %s", msg) }

// ErrInvalidTransition is an error type for invalid lifecycle transitions.
func ErrInvalidTransition(msg string) error { return fmt.Errorf("transition: %s", msg) }

// Axis identifies the dimension a size expression applies to.
type Axis int

const (
	AxisWidth Axis = iota
	AxisHeight
)

// String returns a human-readable name for the axis.
func (a Axis) String() string {
	switch a {
	case AxisWidth:
		return "width"
	case AxisHeight:
		return "height"
	default:
		return "unknown"
	}
}

// SizeExpr represents an explicit width or height configuration
// before runtime startup. It supports positive pixel values,
// positive integers with "px" suffix, and percentages in (0%, 100%].
type SizeExpr struct {
	// Raw is the author-provided expression string.
	Raw string

	// Axis identifies which dimension this expression applies to.
	Axis Axis

	// ResolvedPixels is the final integer pixel size after resolution.
	// Set by Resolve. Zero means unresolved.
	ResolvedPixels int
}

// Valid reports whether the raw expression is syntactically valid
// (has non-empty content) without resolving it.
func (e SizeExpr) Valid() bool {
	return strings.TrimSpace(e.Raw) != ""
}

// IsPercentage reports whether the expression is a percentage.
func (e SizeExpr) IsPercentage() bool {
	return strings.HasSuffix(strings.TrimSpace(e.Raw), "%")
}

// IsPixels reports whether the expression is a pixel value
// (bare integer or integer with "px" suffix).
func (e SizeExpr) IsPixels() bool {
	raw := strings.TrimSpace(e.Raw)
	if strings.HasSuffix(raw, "px") {
		raw = strings.TrimSuffix(raw, "px")
	}
	_, err := strconv.Atoi(raw)
	return err == nil
}

// Resolve converts the size expression to a pixel value.
// For bare integers or "px" values, the integer is returned directly.
// For percentages, the percentage of baseSize is returned using
// integer floor division, clamped to a minimum of 1.
// Returns an error for invalid expressions or when baseSize < 1
// for percentage resolution.
func (e SizeExpr) Resolve(baseSize int) (int, error) {
	raw := strings.TrimSpace(e.Raw)
	if raw == "" {
		return 0, ErrInvalidConfig("empty expression")
	}

	if strings.HasSuffix(raw, "%") {
		pctStr := strings.TrimSuffix(raw, "%")
		pct, err := strconv.Atoi(strings.TrimSpace(pctStr))
		if err != nil {
			return 0, ErrInvalidConfig(fmt.Sprintf("invalid percentage %q", e.Raw))
		}
		if pct <= 0 || pct > 100 {
			return 0, ErrInvalidConfig(fmt.Sprintf("percentage %q out of range (0,100]", e.Raw))
		}
		if baseSize < 1 {
			return 0, ErrInvalidConfig(fmt.Sprintf("cannot resolve percentage %q without positive base size (got %d)", e.Raw, baseSize))
		}
		pixels := (pct * baseSize) / 100
		if pixels < 1 {
			pixels = 1
		}
		return pixels, nil
	}

	if strings.HasSuffix(raw, "px") {
		raw = strings.TrimSuffix(raw, "px")
	}
	pixels, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, ErrInvalidConfig(fmt.Sprintf("invalid pixel expression %q", e.Raw))
	}
	if pixels < 1 {
		return 0, ErrInvalidConfig(fmt.Sprintf("pixel value %d must be >= 1", pixels))
	}
	return pixels, nil
}

// PixelSize returns the resolved pixel value.
// It panics if the expression has not been resolved. Call Resolve first.
func (e SizeExpr) PixelSize() int {
	if e.ResolvedPixels == 0 && e.Valid() {
		panic(fmt.Sprintf("core: SizeExpr %q has not been resolved", e.Raw))
	}
	return e.ResolvedPixels
}

// ParseSizeExpr parses a raw string into a SizeExpr for the given axis.
// It does not resolve the expression. Call Resolve to get pixel values.
func ParseSizeExpr(raw string, axis Axis) SizeExpr {
	return SizeExpr{
		Raw:  raw,
		Axis: axis,
	}
}

// ResolveSizeExpr is a convenience function that parses and resolves
// a size expression in one call.
func ResolveSizeExpr(raw string, axis Axis, baseSize int) (SizeExpr, error) {
	expr := ParseSizeExpr(raw, axis)
	pixels, err := expr.Resolve(baseSize)
	if err != nil {
		return SizeExpr{}, err
	}
	expr.ResolvedPixels = pixels
	return expr, nil
}


