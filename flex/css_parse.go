package flex

import (
	"strconv"
	"strings"
	"toolkit/ferror"
)

const (
	cssFlexStart = "flex-start"
	cssFlexEnd   = "flex-end"
	cssCenter    = "center"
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

// ParsePercentage parses a percentage string like "25%".
// Requires the "%" suffix. Returns an error for empty or non-numeric input.
// The Raw field in the returned value preserves the original input string.
func ParsePercentage(s string) (CSSLengthValue, error) {
	raw := s
	s = strings.TrimSpace(s)
	if s == "" {
		return CSSLengthValue{}, ferror.Errorf("flex", "ParsePercentage", "empty", nil)
	}

	if !strings.HasSuffix(s, "%") {
		return CSSLengthValue{}, ferror.Errorf("flex", "ParsePercentage", s, nil)
	}

	numStr := strings.TrimSuffix(s, "%")
	v, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return CSSLengthValue{}, ferror.Errorf("flex", "ParsePercentage", s, nil)
	}
	if v != v || v > 1e308 || v < -1e308 {
		return CSSLengthValue{}, ferror.Errorf("flex", "ParsePercentage", s, nil)
	}

	return CSSLengthValue{Kind: CSSLengthPercent, Value: v, Raw: raw}, nil
}

// ParseFlexBasis parses a flex-basis value string.
// Accepted: auto, content, 0, px lengths, and percentages.
// Returns an error for unsupported units, calc(), or malformed tokens.
// The Raw field in the returned value preserves the original input string.
func ParseFlexBasis(s string) (CSSLengthValue, error) {
	raw := s
	s = strings.TrimSpace(s)
	if s == "" {
		return CSSLengthValue{}, ferror.Errorf("flex", "ParseFlexBasis", "empty", nil)
	}

	// Keywords.
	lower := strings.ToLower(s)
	if lower == "auto" {
		return CSSLengthValue{Kind: CSSLengthAuto, Raw: raw}, nil
	}
	if lower == "content" {
		return CSSLengthValue{Kind: CSSLengthContent, Raw: raw}, nil
	}

	// "0" is a valid zero length.
	if s == "0" {
		return CSSLengthValue{Kind: CSSLengthZero, Value: 0, Raw: raw}, nil
	}

	// Percentage.
	if strings.HasSuffix(s, "%") {
		lv, err := ParsePercentage(raw)
		if err != nil {
			return CSSLengthValue{}, err
		}
		lv.Raw = raw
		return lv, nil
	}

	// PX length (including "0px").
	if strings.HasSuffix(s, "px") {
		lv, err := ParsePXLength(raw)
		if err != nil {
			return CSSLengthValue{}, err
		}
		lv.Raw = raw
		return lv, nil
	}

	return CSSLengthValue{}, ferror.Errorf("flex", "ParseFlexBasis", s, nil)
}

// ParseDirection parses a flex-direction CSS token.
// Valid: row, column, row-reverse, column-reverse. Case-insensitive.
func ParseDirection(s string) (Direction, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ferror.Errorf("flex", "ParseDirection", "empty", nil)
	}
	switch strings.ToLower(s) {
	case "row":
		return DirectionRow, nil
	case "column":
		return DirectionColumn, nil
	case "row-reverse":
		return DirectionRowReverse, nil
	case "column-reverse":
		return DirectionColumnReverse, nil
	default:
		return 0, ferror.Errorf("flex", "ParseDirection", s, nil)
	}
}

// ParseWrap parses a flex-wrap CSS token.
// Valid: nowrap, wrap, wrap-reverse. Case-insensitive.
func ParseWrap(s string) (Wrap, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ferror.Errorf("flex", "ParseWrap", "empty", nil)
	}
	switch strings.ToLower(s) {
	case "nowrap":
		return WrapNoWrap, nil
	case "wrap":
		return WrapWrap, nil
	case "wrap-reverse":
		return WrapReverse, nil
	default:
		return 0, ferror.Errorf("flex", "ParseWrap", s, nil)
	}
}

// ParseJustifyContent parses a justify-content CSS token.
// Valid: flex-start, flex-end, center, space-between, space-around, space-evenly.
// Case-insensitive.
func ParseJustifyContent(s string) (Justify, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ferror.Errorf("flex", "ParseJustifyContent", "empty", nil)
	}
	switch strings.ToLower(s) {
	case cssFlexStart:
		return JustifyFlexStart, nil
	case cssFlexEnd:
		return JustifyFlexEnd, nil
	case cssCenter:
		return JustifyCenter, nil
	case "space-between":
		return JustifySpaceBetween, nil
	case "space-around":
		return JustifySpaceAround, nil
	case "space-evenly":
		return JustifySpaceEvenly, nil
	default:
		return 0, ferror.Errorf("flex", "ParseJustifyContent", s, nil)
	}
}

// ParseAlignItems parses an align-items CSS token.
// Valid: flex-start, flex-end, center, stretch, baseline. Case-insensitive.
func ParseAlignItems(s string) (AlignItems, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ferror.Errorf("flex", "ParseAlignItems", "empty", nil)
	}
	switch strings.ToLower(s) {
	case cssFlexStart:
		return AlignItemsFlexStart, nil
	case cssFlexEnd:
		return AlignItemsFlexEnd, nil
	case cssCenter:
		return AlignItemsCenter, nil
	case "stretch":
		return AlignItemsStretch, nil
	case "baseline":
		return AlignItemsBaseline, nil
	default:
		return 0, ferror.Errorf("flex", "ParseAlignItems", s, nil)
	}
}

// ParseAlignSelf parses an align-self CSS token.
// Valid: auto, flex-start, flex-end, center, stretch, baseline. Case-insensitive.
func ParseAlignSelf(s string) (AlignSelf, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ferror.Errorf("flex", "ParseAlignSelf", "empty", nil)
	}
	switch strings.ToLower(s) {
	case "auto":
		return AlignSelfAuto, nil
	case cssFlexStart:
		return AlignSelfFlexStart, nil
	case cssFlexEnd:
		return AlignSelfFlexEnd, nil
	case cssCenter:
		return AlignSelfCenter, nil
	case "stretch":
		return AlignSelfStretch, nil
	case "baseline":
		return AlignSelfBaseline, nil
	default:
		return 0, ferror.Errorf("flex", "ParseAlignSelf", s, nil)
	}
}

// ParseAlignContent parses an align-content CSS token.
// Valid: flex-start, flex-end, center, space-between, space-around, stretch.
// Case-insensitive.
func ParseAlignContent(s string) (AlignContent, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ferror.Errorf("flex", "ParseAlignContent", "empty", nil)
	}
	switch strings.ToLower(s) {
	case cssFlexStart:
		return AlignContentFlexStart, nil
	case cssFlexEnd:
		return AlignContentFlexEnd, nil
	case cssCenter:
		return AlignContentCenter, nil
	case "space-between":
		return AlignContentSpaceBetween, nil
	case "space-around":
		return AlignContentSpaceAround, nil
	case "stretch":
		return AlignContentStretch, nil
	default:
		return 0, ferror.Errorf("flex", "ParseAlignContent", s, nil)
	}
}

// ValidateBoxSizing validates a box-sizing CSS value.
// Only "content-box" or empty (default) are accepted.
// "border-box" is explicitly rejected as unsupported.
func ValidateBoxSizing(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if strings.EqualFold(s, "content-box") {
		return nil
	}
	if strings.EqualFold(s, "border-box") {
		return ferror.Errorf("flex", "ValidateBoxSizing", "border-box", nil)
	}
	return ferror.Errorf("flex", "ValidateBoxSizing", s, nil)
}
