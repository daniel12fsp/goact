package shared

import (
	"math"
	"testing"
)

func TestSafeUint16(t *testing.T) {
	tests := []struct {
		in    int
		want  uint16
		errOK bool
	}{
		{0, 0, false},
		{1, 1, false},
		{math.MaxUint16, math.MaxUint16, false},
		{-1, 0, true},
		{math.MaxUint16 + 1, 0, true},
	}
	for _, tt := range tests {
		got, err := SafeUint16(tt.in)
		if (err != nil) != tt.errOK {
			t.Errorf("SafeUint16(%d): err=%v, wantErr=%v", tt.in, err, tt.errOK)
		}
		if !tt.errOK && got != tt.want {
			t.Errorf("SafeUint16(%d) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestSafeUint32(t *testing.T) {
	tests := []struct {
		in    int
		want  uint32
		errOK bool
	}{
		{0, 0, false},
		{1, 1, false},
		{math.MaxUint32, math.MaxUint32, false},
		{-1, 0, true},
		{math.MaxUint32 + 1, 0, true},
	}
	for _, tt := range tests {
		got, err := SafeUint32(tt.in)
		if (err != nil) != tt.errOK {
			t.Errorf("SafeUint32(%d): err=%v, wantErr=%v", tt.in, err, tt.errOK)
		}
		if !tt.errOK && got != tt.want {
			t.Errorf("SafeUint32(%d) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestSafeInt16(t *testing.T) {
	tests := []struct {
		in    int
		want  int16
		errOK bool
	}{
		{0, 0, false},
		{math.MaxInt16, math.MaxInt16, false},
		{math.MinInt16, math.MinInt16, false},
		{math.MaxInt16 + 1, 0, true},
		{math.MinInt16 - 1, 0, true},
	}
	for _, tt := range tests {
		got, err := SafeInt16(tt.in)
		if (err != nil) != tt.errOK {
			t.Errorf("SafeInt16(%d): err=%v, wantErr=%v", tt.in, err, tt.errOK)
		}
		if !tt.errOK && got != tt.want {
			t.Errorf("SafeInt16(%d) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestSafeUint64FromInt64(t *testing.T) {
	tests := []struct {
		in    int64
		want  uint64
		errOK bool
	}{
		{0, 0, false},
		{1, 1, false},
		{math.MaxInt64, uint64(math.MaxInt64), false},
		{-1, 0, true},
	}
	for _, tt := range tests {
		got, err := SafeUint64FromInt64(tt.in)
		if (err != nil) != tt.errOK {
			t.Errorf("SafeUint64FromInt64(%d): err=%v, wantErr=%v", tt.in, err, tt.errOK)
		}
		if !tt.errOK && got != tt.want {
			t.Errorf("SafeUint64FromInt64(%d) = %d, want %d", tt.in, got, tt.want)
		}
	}
}
