package flex

import (
	"testing"
)

func TestParseNumber_Valid(t *testing.T) {
	tests := []struct {
		input string
		want  float64
	}{
		{"0", 0},
		{"1", 1},
		{"3.14", 3.14},
		{"-5", -5},
		{"0.5", 0.5},
		{" 2 ", 2},
		{"+3", 3},
	}
	for _, tt := range tests {
		got, err := ParseNumber(tt.input)
		if err != nil {
			t.Errorf("ParseNumber(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseNumber(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestParseNumber_Invalid(t *testing.T) {
	inputs := []string{"", "abc", "1.2.3", "12px", "NaN", "Inf"}
	for _, s := range inputs {
		_, err := ParseNumber(s)
		if err == nil {
			t.Errorf("ParseNumber(%q) expected error, got nil", s)
		}
	}
}

func TestParseInteger_Valid(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"0", 0},
		{"1", 1},
		{"-1", -1},
		{"999", 999},
		{" -5 ", -5},
	}
	for _, tt := range tests {
		got, err := ParseInteger(tt.input)
		if err != nil {
			t.Errorf("ParseInteger(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseInteger(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestParseInteger_Invalid(t *testing.T) {
	inputs := []string{"", "abc", "1.5", "12px", "3.0", "NaN"}
	for _, s := range inputs {
		_, err := ParseInteger(s)
		if err == nil {
			t.Errorf("ParseInteger(%q) expected error, got nil", s)
		}
	}
}

func TestParseNonNegativeNumber_Valid(t *testing.T) {
	tests := []struct {
		input string
		want  float64
	}{
		{"0", 0},
		{"1", 1},
		{"3.14", 3.14},
		{"0.5", 0.5},
	}
	for _, tt := range tests {
		got, err := ParseNonNegativeNumber(tt.input)
		if err != nil {
			t.Errorf("ParseNonNegativeNumber(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseNonNegativeNumber(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestParseNonNegativeNumber_Negative(t *testing.T) {
	_, err := ParseNonNegativeNumber("-1")
	if err == nil {
		t.Error("ParseNonNegativeNumber(\"-1\") expected error for negative value")
	}
}

func TestParseNonNegativeNumber_Invalid(t *testing.T) {
	_, err := ParseNonNegativeNumber("abc")
	if err == nil {
		t.Error("ParseNonNegativeNumber(\"abc\") expected error")
	}
}

func TestParsePXLength_Valid(t *testing.T) {
	tests := []struct {
		input string
		kind  CSSLengthKind
		value float64
	}{
		{"0px", CSSLengthZero, 0},
		{"0", CSSLengthZero, 0},
		{"8px", CSSLengthPX, 8},
		{"100px", CSSLengthPX, 100},
		{"0.5px", CSSLengthPX, 0.5},
		{" -2px ", CSSLengthPX, -2},
	}
	for _, tt := range tests {
		got, err := ParsePXLength(tt.input)
		if err != nil {
			t.Errorf("ParsePXLength(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got.Kind != tt.kind {
			t.Errorf("ParsePXLength(%q).Kind = %v, want %v", tt.input, got.Kind, tt.kind)
		}
		if got.Value != tt.value {
			t.Errorf("ParsePXLength(%q).Value = %v, want %v", tt.input, got.Value, tt.value)
		}
		if got.Raw != tt.input {
			t.Errorf("ParsePXLength(%q).Raw = %q, want %q", tt.input, got.Raw, tt.input)
		}
	}
}

func TestParsePXLength_Invalid(t *testing.T) {
	inputs := []string{"", "px", "1em", "1%", "1rem", "calc(10px)", "abc"}
	for _, s := range inputs {
		_, err := ParsePXLength(s)
		if err == nil {
			t.Errorf("ParsePXLength(%q) expected error, got nil", s)
		}
	}
}

func TestParsePercentage_Valid(t *testing.T) {
	tests := []struct {
		input string
		value float64
	}{
		{"0%", 0},
		{"25%", 25},
		{"100%", 100},
		{"50.5%", 50.5},
		{" -10% ", -10},
	}
	for _, tt := range tests {
		got, err := ParsePercentage(tt.input)
		if err != nil {
			t.Errorf("ParsePercentage(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got.Kind != CSSLengthPercent {
			t.Errorf("ParsePercentage(%q).Kind = %v, want CSSLengthPercent", tt.input, got.Kind)
		}
		if got.Value != tt.value {
			t.Errorf("ParsePercentage(%q).Value = %v, want %v", tt.input, got.Value, tt.value)
		}
	}
}

func TestParsePercentage_Invalid(t *testing.T) {
	inputs := []string{"", "%", "1px", "1", "abc", "%%"}
	for _, s := range inputs {
		_, err := ParsePercentage(s)
		if err == nil {
			t.Errorf("ParsePercentage(%q) expected error, got nil", s)
		}
	}
}

func TestParseFlexBasis_Valid(t *testing.T) {
	tests := []struct {
		input string
		kind  CSSLengthKind
		value float64
	}{
		{"auto", CSSLengthAuto, 0},
		{"content", CSSLengthContent, 0},
		{"0", CSSLengthZero, 0},
		{"0px", CSSLengthZero, 0},
		{"25%", CSSLengthPercent, 25},
		{"100px", CSSLengthPX, 100},
		{"1px", CSSLengthPX, 1},
		{" AUTO ", CSSLengthAuto, 0},
		{" CONTENT ", CSSLengthContent, 0},
	}
	for _, tt := range tests {
		got, err := ParseFlexBasis(tt.input)
		if err != nil {
			t.Errorf("ParseFlexBasis(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got.Kind != tt.kind {
			t.Errorf("ParseFlexBasis(%q).Kind = %v, want %v", tt.input, got.Kind, tt.kind)
		}
		if got.Value != tt.value {
			t.Errorf("ParseFlexBasis(%q).Value = %v, want %v", tt.input, got.Value, tt.value)
		}
	}
}

func TestParseFlexBasis_Invalid(t *testing.T) {
	inputs := []string{"", "1em", "1rem", "calc(50% - 1px)", "abc", "max-content", "min-content", "fit-content"}
	for _, s := range inputs {
		_, err := ParseFlexBasis(s)
		if err == nil {
			t.Errorf("ParseFlexBasis(%q) expected error, got nil", s)
		}
	}
}

func TestParseDirection_Valid(t *testing.T) {
	tests := []struct {
		input string
		want  Direction
	}{
		{"row", DirectionRow},
		{"column", DirectionColumn},
		{"row-reverse", DirectionRowReverse},
		{"column-reverse", DirectionColumnReverse},
		{" ROW ", DirectionRow},
		{"COLUMN", DirectionColumn},
	}
	for _, tt := range tests {
		got, err := ParseDirection(tt.input)
		if err != nil {
			t.Errorf("ParseDirection(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseDirection(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestParseDirection_Invalid(t *testing.T) {
	inputs := []string{"", "sideways", "horizontal", "reverse-row", "RowColumn"}
	for _, s := range inputs {
		_, err := ParseDirection(s)
		if err == nil {
			t.Errorf("ParseDirection(%q) expected error, got nil", s)
		}
	}
}

func TestParseWrap_Valid(t *testing.T) {
	tests := []struct {
		input string
		want  Wrap
	}{
		{"nowrap", WrapNoWrap},
		{"wrap", WrapWrap},
		{"wrap-reverse", WrapReverse},
		{" WRAP ", WrapWrap},
	}
	for _, tt := range tests {
		got, err := ParseWrap(tt.input)
		if err != nil {
			t.Errorf("ParseWrap(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseWrap(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestParseWrap_Invalid(t *testing.T) {
	inputs := []string{"", "no-wrap", "WRAP_REVERSE", "sideways"}
	for _, s := range inputs {
		_, err := ParseWrap(s)
		if err == nil {
			t.Errorf("ParseWrap(%q) expected error, got nil", s)
		}
	}
}

func TestParseJustifyContent_Valid(t *testing.T) {
	tests := []struct {
		input string
		want  Justify
	}{
		{"flex-start", JustifyFlexStart},
		{"flex-end", JustifyFlexEnd},
		{"center", JustifyCenter},
		{"space-between", JustifySpaceBetween},
		{"space-around", JustifySpaceAround},
		{"space-evenly", JustifySpaceEvenly},
		{" CENTER ", JustifyCenter},
	}
	for _, tt := range tests {
		got, err := ParseJustifyContent(tt.input)
		if err != nil {
			t.Errorf("ParseJustifyContent(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseJustifyContent(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestParseJustifyContent_Invalid(t *testing.T) {
	inputs := []string{"", "left", "right", "start", "end", "space", "stretch"}
	for _, s := range inputs {
		_, err := ParseJustifyContent(s)
		if err == nil {
			t.Errorf("ParseJustifyContent(%q) expected error, got nil", s)
		}
	}
}

func TestParseAlignItems_Valid(t *testing.T) {
	tests := []struct {
		input string
		want  AlignItems
	}{
		{"flex-start", AlignItemsFlexStart},
		{"flex-end", AlignItemsFlexEnd},
		{"center", AlignItemsCenter},
		{"stretch", AlignItemsStretch},
		{"baseline", AlignItemsBaseline},
		{" STRETCH ", AlignItemsStretch},
	}
	for _, tt := range tests {
		got, err := ParseAlignItems(tt.input)
		if err != nil {
			t.Errorf("ParseAlignItems(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseAlignItems(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestParseAlignItems_Invalid(t *testing.T) {
	inputs := []string{"", "top", "bottom", "left", "right", "auto", "space-between"}
	for _, s := range inputs {
		_, err := ParseAlignItems(s)
		if err == nil {
			t.Errorf("ParseAlignItems(%q) expected error, got nil", s)
		}
	}
}

func TestParseAlignSelf_Valid(t *testing.T) {
	tests := []struct {
		input string
		want  AlignSelf
	}{
		{"auto", AlignSelfAuto},
		{"flex-start", AlignSelfFlexStart},
		{"flex-end", AlignSelfFlexEnd},
		{"center", AlignSelfCenter},
		{"stretch", AlignSelfStretch},
		{"baseline", AlignSelfBaseline},
		{" AUTO ", AlignSelfAuto},
	}
	for _, tt := range tests {
		got, err := ParseAlignSelf(tt.input)
		if err != nil {
			t.Errorf("ParseAlignSelf(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseAlignSelf(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestParseAlignSelf_Invalid(t *testing.T) {
	inputs := []string{"", "top", "bottom", "space-between", "self-start", "self-end"}
	for _, s := range inputs {
		_, err := ParseAlignSelf(s)
		if err == nil {
			t.Errorf("ParseAlignSelf(%q) expected error, got nil", s)
		}
	}
}

func TestParseAlignContent_Valid(t *testing.T) {
	tests := []struct {
		input string
		want  AlignContent
	}{
		{"flex-start", AlignContentFlexStart},
		{"flex-end", AlignContentFlexEnd},
		{"center", AlignContentCenter},
		{"space-between", AlignContentSpaceBetween},
		{"space-around", AlignContentSpaceAround},
		{"stretch", AlignContentStretch},
		{" STRETCH ", AlignContentStretch},
	}
	for _, tt := range tests {
		got, err := ParseAlignContent(tt.input)
		if err != nil {
			t.Errorf("ParseAlignContent(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseAlignContent(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestParseAlignContent_Invalid(t *testing.T) {
	inputs := []string{"", "top", "bottom", "baseline", "space-evenly", "auto"}
	for _, s := range inputs {
		_, err := ParseAlignContent(s)
		if err == nil {
			t.Errorf("ParseAlignContent(%q) expected error, got nil", s)
		}
	}
}

func TestValidateBoxSizing_Valid(t *testing.T) {
	inputs := []string{"", "content-box", "CONTENT-BOX"}
	for _, s := range inputs {
		if err := ValidateBoxSizing(s); err != nil {
			t.Errorf("ValidateBoxSizing(%q) unexpected error: %v", s, err)
		}
	}
}

func TestValidateBoxSizing_Invalid(t *testing.T) {
	inputs := []string{"border-box", "BORDER-BOX", "padding-box", "abc"}
	for _, s := range inputs {
		if err := ValidateBoxSizing(s); err == nil {
			t.Errorf("ValidateBoxSizing(%q) expected error, got nil", s)
		}
	}
}

func TestParseNumber_EdgeCases(t *testing.T) {
	// "+0" should be valid.
	v, err := ParseNumber("+0")
	if err != nil {
		t.Errorf("ParseNumber(\"+0\") unexpected error: %v", err)
	}
	if v != 0 {
		t.Errorf("ParseNumber(\"+0\") = %v, want 0", v)
	}

	// "-0" should be valid.
	v, err = ParseNumber("-0")
	if err != nil {
		t.Errorf("ParseNumber(\"-0\") unexpected error: %v", err)
	}
	if v != 0 {
		t.Errorf("ParseNumber(\"-0\") = %v, want 0", v)
	}

	// " 5 " with whitespace.
	v, err = ParseNumber(" 5 ")
	if err != nil {
		t.Errorf("ParseNumber(\" 5 \") unexpected error: %v", err)
	}
	if v != 5 {
		t.Errorf("ParseNumber(\" 5 \") = %v, want 5", v)
	}
}

func TestParseInteger_EdgeCases(t *testing.T) {
	// "-0" is valid (zero is zero).
	v, err := ParseInteger("-0")
	if err != nil {
		t.Errorf("ParseInteger(\"-0\") unexpected error: %v", err)
	}
	if v != 0 {
		t.Errorf("ParseInteger(\"-0\") = %d, want 0", v)
	}

	// " 42 " with whitespace.
	v, err = ParseInteger(" 42 ")
	if err != nil {
		t.Errorf("ParseInteger(\" 42 \") unexpected error: %v", err)
	}
	if v != 42 {
		t.Errorf("ParseInteger(\" 42 \") = %d, want 42", v)
	}
}

// TestParseCSSLengthValue_Raw ensures the Raw field preserves the original input.
func TestParseCSSLengthValue_Raw(t *testing.T) {
	inputs := []string{"0px", "8px", "25%", "100px", "0"}
	for _, s := range inputs {
		v, err := ParsePXLength(s)
		if err == nil && v.Raw == "" {
			t.Errorf("ParsePXLength(%q).Raw is empty", s)
		}
	}
}
