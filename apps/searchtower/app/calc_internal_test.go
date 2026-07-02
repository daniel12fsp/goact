package app

import "testing"

func TestTryEvaluate(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
	}{
		// Examples from the spec.
		{"1+1", "2"},
		{"1.001+1.002", "2.003"},
		{"1,00 + 1.00", "2.00"},
		// Locale formats.
		{"1,5", "1.5"},          // PT decimal alone is a valid expression
		{"1.234,56", "1234.56"}, // PT thousands + decimal
		{"1,234.56", "1234.56"}, // EN thousands + decimal
		{"1.000,25", "1000.25"}, // PT
		{"1,000.25", "1000.25"}, // EN
		// Separator disambiguation (single separator type).
		{"1,000", "1000"},              // comma thousands
		{"1,000,000", "1000000"},       // multiple comma thousands groups
		{"123,45", "123.45"},           // comma decimal (non-3-digit group)
		{"1,5", "1.5"},                 // comma decimal
		{"1.000.000", "1000000"},       // dot thousands (>=2 groups)
		{"1.000.000,23", "1000000.23"}, // dot thousands + comma decimal (PT)
		{"1.001", "1.001"},             // dot decimal (regression guard)
		{".5", "0.5"},                  // bare fractional literal
		{"5.", "5"},                    // trailing decimal point
		// Whitespace tolerance.
		{" 1 + 1 ", "2"},
		{"1+ 1", "2"},
		// Bare number echoes (copyable).
		{"42", "42"},
		{"0042", "42"},
		{"-5", "-5"},
		// Precedence and parentheses.
		{"1+2*3", "7"},
		{"(1+2)*3", "9"},
		{"2*(3+4)-1", "13"},
		{"10/4", "2.5"},
		{"7/2", "3.5"},
		{"2*-3", "-6"},
		// Precision preservation and dust hiding.
		{"0.1+0.2", "0.3"},
		{"0.3", "0.3"},
		{"1,00*2", "2.00"},
		{"2.50+2.50", "5.00"},
		{"100*100", "10000"},
		{"3-3", "0"},
		// Non-terminating results round to a sane cap.
		{"1/3", "0.3333333333"},
		{"2/3", "0.6666666667"},
	}
	for _, tc := range cases {
		got, ok := tryEvaluate(tc.in)
		if !ok {
			t.Errorf("tryEvaluate(%q): ok=false, want %q", tc.in, tc.want)
			continue
		}
		if got != tc.want {
			t.Errorf("tryEvaluate(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestTryEvaluateRejects(t *testing.T) {
	t.Parallel()
	bad := []string{
		"",
		"   ",
		"1+",
		"+",
		"*2",
		"/",
		"()",
		"(1+2",
		"1+2)",
		"1..2",
		"1,,2",
		"1.2.3",
		"1,2,3",
		"1,234,56", // thousands group not 3 digits
		"1.234.56",
		"1e3", // no exponent notation
		"abc", // letters
		"1+abc",
		"1#2",
		"1/0",
		"0/0",
		"1/(2-2)",
		"1.0/0.0",
		"firefox",
		"~/.config",
	}
	for _, in := range bad {
		if got, ok := tryEvaluate(in); ok {
			t.Errorf("tryEvaluate(%q) = %q, want not ok", in, got)
		}
	}
}

func TestParseCalcNumber(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in       string
		wantVal  float64
		wantPrec int
	}{
		{"0", 0, 0},
		{"42", 42, 0},
		{"1.5", 1.5, 1},
		{"1,5", 1.5, 1},
		{"1.001", 1.001, 3},
		// Separator disambiguation.
		{"1,00", 1, 2},                  // comma decimal (value 1, prec 2)
		{"1,000", 1000, 0},              // comma thousands
		{"1,000,000", 1000000, 0},       // multiple comma thousands groups
		{"123,45", 123.45, 2},           // comma decimal (non-3-digit group)
		{"1.000.000", 1000000, 0},       // dot thousands (>=2 groups)
		{"1.000.000,23", 1000000.23, 2}, // dot thousands + comma decimal
		{"0.00", 0, 2},
	}
	for _, tc := range cases {
		v, prec, ok := parseCalcNumber(tc.in)
		if !ok {
			t.Errorf("parseCalcNumber(%q): ok=false", tc.in)
			continue
		}
		if v != tc.wantVal {
			t.Errorf("parseCalcNumber(%q) val = %v, want %v", tc.in, v, tc.wantVal)
		}
		if prec != tc.wantPrec {
			t.Errorf("parseCalcNumber(%q) prec = %d, want %d", tc.in, prec, tc.wantPrec)
		}
	}
}
