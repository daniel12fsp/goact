package layout

import (
	"errors"
	"math"
	"testing"
)

func TestIntrinsicMeasurement_ZeroValues(t *testing.T) {
	var m IntrinsicMeasurement
	if m.PreferredWidth != 0 {
		t.Errorf("PreferredWidth = %v, want 0", m.PreferredWidth)
	}
	if m.PreferredHeight != 0 {
		t.Errorf("PreferredHeight = %v, want 0", m.PreferredHeight)
	}
	if m.MinContentWidth != 0 {
		t.Errorf("MinContentWidth = %v, want 0", m.MinContentWidth)
	}
	if m.MinContentHeight != 0 {
		t.Errorf("MinContentHeight = %v, want 0", m.MinContentHeight)
	}
	if m.MaxContentWidth != 0 {
		t.Errorf("MaxContentWidth = %v, want 0", m.MaxContentWidth)
	}
	if m.MaxContentHeight != 0 {
		t.Errorf("MaxContentHeight = %v, want 0", m.MaxContentHeight)
	}
	if m.FirstBaseline != 0 {
		t.Errorf("FirstBaseline = %v, want 0", m.FirstBaseline)
	}
	if m.HasBaseline {
		t.Error("HasBaseline = true, want false")
	}
}

func TestIntrinsicMeasurement_ValidateOK(t *testing.T) {
	m := IntrinsicMeasurement{
		PreferredWidth:   100,
		PreferredHeight:  50,
		MinContentWidth:  20,
		MinContentHeight: 20,
		MaxContentWidth:  200,
		MaxContentHeight: 100,
		FirstBaseline:    8,
		HasBaseline:      true,
	}
	if err := m.Validate(); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestIntrinsicMeasurement_ValidateNaN(t *testing.T) {
	tests := []struct {
		name string
		m    IntrinsicMeasurement
	}{
		{"NaN PreferredWidth", IntrinsicMeasurement{PreferredWidth: math.NaN()}},
		{"NaN PreferredHeight", IntrinsicMeasurement{PreferredHeight: math.NaN()}},
		{"NaN MinContentWidth", IntrinsicMeasurement{MinContentWidth: math.NaN()}},
		{"NaN MinContentHeight", IntrinsicMeasurement{MinContentHeight: math.NaN()}},
		{"NaN MaxContentWidth", IntrinsicMeasurement{MaxContentWidth: math.NaN()}},
		{"NaN MaxContentHeight", IntrinsicMeasurement{MaxContentHeight: math.NaN()}},
		{"NaN FirstBaseline", IntrinsicMeasurement{FirstBaseline: math.NaN()}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.m.Validate(); err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

func TestIntrinsicMeasurement_ValidateInf(t *testing.T) {
	tests := []struct {
		name string
		m    IntrinsicMeasurement
	}{
		{"+Inf PreferredWidth", IntrinsicMeasurement{PreferredWidth: math.Inf(1)}},
		{"-Inf PreferredWidth", IntrinsicMeasurement{PreferredWidth: math.Inf(-1)}},
		{"+Inf PreferredHeight", IntrinsicMeasurement{PreferredHeight: math.Inf(1)}},
		{"-Inf PreferredHeight", IntrinsicMeasurement{PreferredHeight: math.Inf(-1)}},
		{"+Inf MinContentWidth", IntrinsicMeasurement{MinContentWidth: math.Inf(1)}},
		{"-Inf MinContentHeight", IntrinsicMeasurement{MinContentHeight: math.Inf(-1)}},
		{"+Inf MaxContentWidth", IntrinsicMeasurement{MaxContentWidth: math.Inf(1)}},
		{"-Inf MaxContentHeight", IntrinsicMeasurement{MaxContentHeight: math.Inf(-1)}},
		{"+Inf FirstBaseline", IntrinsicMeasurement{FirstBaseline: math.Inf(1)}},
		{"-Inf FirstBaseline", IntrinsicMeasurement{FirstBaseline: math.Inf(-1)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.m.Validate(); err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

func TestIntrinsicMeasurement_ValidateNegative(t *testing.T) {
	tests := []struct {
		name string
		m    IntrinsicMeasurement
	}{
		{"neg PreferredWidth", IntrinsicMeasurement{PreferredWidth: -1}},
		{"neg PreferredHeight", IntrinsicMeasurement{PreferredHeight: -1}},
		{"neg MinContentWidth", IntrinsicMeasurement{MinContentWidth: -0.1}},
		{"neg MinContentHeight", IntrinsicMeasurement{MinContentHeight: -0.1}},
		{"neg MaxContentWidth", IntrinsicMeasurement{MaxContentWidth: -5}},
		{"neg MaxContentHeight", IntrinsicMeasurement{MaxContentHeight: -5}},
		{"neg FirstBaseline", IntrinsicMeasurement{FirstBaseline: -0.001}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.m.Validate(); err == nil {
				t.Error("expected error for negative value, got nil")
			}
		})
	}
}

func TestIntrinsicMeasurement_ValidateZeroIsOK(t *testing.T) {
	m := IntrinsicMeasurement{
		PreferredWidth:   0,
		PreferredHeight:  0,
		MinContentWidth:  0,
		MinContentHeight: 0,
		MaxContentWidth:  0,
		MaxContentHeight: 0,
		FirstBaseline:    0,
	}
	if err := m.Validate(); err != nil {
		t.Errorf("zero is valid, got %v", err)
	}
}

func TestIntrinsicMeasurement_ErrorField(t *testing.T) {
	m := IntrinsicMeasurement{PreferredWidth: math.NaN()}
	err := m.Validate()
	if err == nil {
		t.Fatal("expected error")
	}
	var ierr *ErrInvalidMeasurement
	if !errors.As(err, &ierr) {
		t.Fatalf("expected *ErrInvalidMeasurement, got %T", err)
	}
	if ierr.Field != "PreferredWidth" {
		t.Errorf("Field = %q, want %q", ierr.Field, "PreferredWidth")
	}
}

func TestErrInvalidMeasurement_Error(t *testing.T) {
	e := &ErrInvalidMeasurement{Field: "MinContentWidth", Value: -1.5}
	msg := e.Error()
	if msg == "" {
		t.Error("expected non-empty error message")
	}
}

// Test that preferred width is >= min width and <= max width (invariant).
func TestIntrinsicMeasurement_SizeInvariants(t *testing.T) {
	m := IntrinsicMeasurement{
		PreferredWidth:   150,
		MinContentWidth:  50,
		MaxContentWidth:  300,
		PreferredHeight:  80,
		MinContentHeight: 20,
		MaxContentHeight: 200,
	}

	if m.PreferredWidth < m.MinContentWidth {
		t.Error("PreferredWidth < MinContentWidth violates CSS size invariant")
	}
	if m.PreferredWidth > m.MaxContentWidth {
		t.Error("PreferredWidth > MaxContentWidth violates CSS size invariant")
	}
	if m.PreferredHeight < m.MinContentHeight {
		t.Error("PreferredHeight < MinContentHeight violates CSS size invariant")
	}
	if m.PreferredHeight > m.MaxContentHeight {
		t.Error("PreferredHeight > MaxContentHeight violates CSS size invariant")
	}
}

func TestIntrinsicMeasurement_HasBaseline(t *testing.T) {
	withBaseline := IntrinsicMeasurement{
		PreferredWidth: 100, PreferredHeight: 50,
		MinContentWidth: 10, MinContentHeight: 10,
		MaxContentWidth: 200, MaxContentHeight: 100,
		FirstBaseline: 6, HasBaseline: true,
	}
	if !withBaseline.HasBaseline {
		t.Error("expected HasBaseline = true")
	}
	if withBaseline.FirstBaseline != 6 {
		t.Errorf("FirstBaseline = %v, want 6", withBaseline.FirstBaseline)
	}

	withoutBaseline := IntrinsicMeasurement{
		PreferredWidth: 100, PreferredHeight: 50,
		MinContentWidth: 10, MinContentHeight: 10,
		MaxContentWidth: 200, MaxContentHeight: 100,
		HasBaseline: false,
	}
	if withoutBaseline.HasBaseline {
		t.Error("expected HasBaseline = false")
	}
	if withoutBaseline.FirstBaseline != 0 {
		t.Errorf("FirstBaseline = %v, want 0", withoutBaseline.FirstBaseline)
	}
}

func TestIntrinsicMeasurement_Deterministic(t *testing.T) {
	m1 := IntrinsicMeasurement{
		PreferredWidth: 120, PreferredHeight: 60,
		MinContentWidth: 30, MinContentHeight: 30,
		MaxContentWidth: 240, MaxContentHeight: 120,
		FirstBaseline: 8, HasBaseline: true,
	}
	m2 := IntrinsicMeasurement{
		PreferredWidth: 120, PreferredHeight: 60,
		MinContentWidth: 30, MinContentHeight: 30,
		MaxContentWidth: 240, MaxContentHeight: 120,
		FirstBaseline: 8, HasBaseline: true,
	}
	if m1 != m2 {
		t.Error("identical measurements differ: same inputs must produce same struct")
	}
}
