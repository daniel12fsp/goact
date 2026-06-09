package flex

import (
	"strconv"
	"strings"
	"toolkit/ferror"
)

// ParseNumber parses a CSS number string. Accepts integers and floats, may be negative.
// Returns an error for empty, non-numeric, NaN, or infinite values.
func ParseNumber(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ferror.Errorf("flex", "ParseNumber", "empty", nil)
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, ferror.Errorf("flex", "ParseNumber", s, nil)
	}
	if v != v || v > 1e308 || v < -1e308 {
		return 0, ferror.Errorf("flex", "ParseNumber", s, nil)
	}
	return v, nil
}

// ParseInteger parses a CSS integer string. Accepts whole numbers, may be negative.
// Rejects decimal points and non-numeric input.
func ParseInteger(s string) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ferror.Errorf("flex", "ParseInteger", "empty", nil)
	}
	if strings.Contains(s, ".") {
		return 0, ferror.Errorf("flex", "ParseInteger", s, nil)
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, ferror.Errorf("flex", "ParseInteger", s, nil)
	}
	return int(v), nil
}

// ParseNonNegativeNumber parses a non-negative CSS number string.
// Returns an error for negative, empty, or non-numeric input.
func ParseNonNegativeNumber(s string) (float64, error) {
	v, err := ParseNumber(s)
	if err != nil {
		return 0, err
	}
	if v < 0 {
		return 0, ferror.Errorf("flex", "ParseNonNegativeNumber", s, nil)
	}
	return v, nil
}

// ParsePXLength parses a px length string like "8px" or "0".
// "0" and "0px" are both valid zero-length values.
// Non-zero values require the "px" suffix. Unsupported units are rejected.
// The Raw field in the returned value preserves the original input string.
func ParsePXLength(s string) (CSSLengthValue, error) {
	raw := s
	s = strings.TrimSpace(s)
	if s == "" {
		return CSSLengthValue{}, ferror.Errorf("flex", "ParsePXLength", "empty", nil)
	}

	// "0" and "0px" are both valid zero lengths.
	if s == "0" || s == "0px" {
		return CSSLengthValue{Kind: CSSLengthZero, Value: 0, Raw: raw}, nil
	}

	if !strings.HasSuffix(s, "px") {
		return CSSLengthValue{}, ferror.Errorf("flex", "ParsePXLength", s, nil)
	}

	numStr := strings.TrimSuffix(s, "px")
	v, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return CSSLengthValue{}, ferror.Errorf("flex", "ParsePXLength", s, nil)
	}
	if v != v || v > 1e308 || v < -1e308 {
		return CSSLengthValue{}, ferror.Errorf("flex", "ParsePXLength", s, nil)
	}

	return CSSLengthValue{Kind: CSSLengthPX, Value: v, Raw: raw}, nil
}
