package x11

import "testing"

func TestSafeLenToUint32(t *testing.T) {
	if v := safeLenToUint32(-1); v != 0 {
		t.Errorf("negative: got %d", v)
	}
	if v := safeLenToUint32(0); v != 0 {
		t.Errorf("zero: got %d", v)
	}
	if v := safeLenToUint32(42); v != 42 {
		t.Errorf("positive: got %d", v)
	}
}

func TestSafeIntToUint32(t *testing.T) {
	if v := safeIntToUint32(-5); v != 0 {
		t.Errorf("negative: got %d", v)
	}
	if v := safeIntToUint32(100); v != 100 {
		t.Errorf("positive: got %d", v)
	}
}

func TestSafeIntToUint16(t *testing.T) {
	if v := safeIntToUint16(-1); v != 0 {
		t.Errorf("negative: got %d", v)
	}
	if v := safeIntToUint16(0); v != 0 {
		t.Errorf("zero: got %d", v)
	}
	if v := safeIntToUint16(100); v != 100 {
		t.Errorf("normal: got %d", v)
	}
	if v := safeIntToUint16(100000); v != 65535 {
		t.Errorf("overflow: got %d, want 65535", v)
	}
}

func TestSafeLenToUint16(t *testing.T) {
	if v := safeLenToUint16(-1); v != 0 {
		t.Errorf("negative: got %d", v)
	}
	if v := safeLenToUint16(0); v != 0 {
		t.Errorf("zero: got %d", v)
	}
	if v := safeLenToUint16(500); v != 500 {
		t.Errorf("positive: got %d", v)
	}
}

func TestSafeIntToInt16(t *testing.T) {
	if v := safeIntToInt16(-50000); v != -32768 {
		t.Errorf("underflow: got %d, want -32768", v)
	}
	if v := safeIntToInt16(-100); v != -100 {
		t.Errorf("negative: got %d", v)
	}
	if v := safeIntToInt16(0); v != 0 {
		t.Errorf("zero: got %d", v)
	}
	if v := safeIntToInt16(100); v != 100 {
		t.Errorf("positive: got %d", v)
	}
	if v := safeIntToInt16(50000); v != 32767 {
		t.Errorf("overflow: got %d, want 32767", v)
	}
}
