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
