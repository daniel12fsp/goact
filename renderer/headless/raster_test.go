package headless

import (
	"testing"

	adapter "toolkit/adapter/headless"
)

// ---------------------------------------------------------------------------
// Digest tests
// ---------------------------------------------------------------------------

func TestDigest_Deterministic(t *testing.T) {
	buf := adapter.NewPixelBuffer(4, 4)
	// Fill with a known pattern.
	for i := 0; i < len(buf.Pixels); i++ {
		buf.Pixels[i] = byte(i * 7)
	}

	d1 := Digest(buf)
	d2 := Digest(buf)

	if d1 != d2 {
		t.Fatalf("digest not deterministic: %s vs %s", d1, d2)
	}
	if d1 == "nil" || len(d1) == 0 {
		t.Fatalf("unexpected digest: %s", d1)
	}
}

func TestDigest_DifferentPixels(t *testing.T) {
	a := adapter.NewPixelBuffer(4, 4)
	b := adapter.NewPixelBuffer(4, 4)

	// Set one pixel differently.
	a.Pixels[0] = 255
	b.Pixels[0] = 0

	da := Digest(a)
	db := Digest(b)
	if da == db {
		t.Error("different buffers should have different digests")
	}
}

func TestDigest_DifferentSize(t *testing.T) {
	a := adapter.NewPixelBuffer(4, 4)
	b := adapter.NewPixelBuffer(8, 4)

	da := Digest(a)
	db := Digest(b)
	if da == db {
		t.Error("different sizes should have different digests")
	}
}

func TestDigest_AllTransparent(t *testing.T) {
	buf := adapter.NewPixelBuffer(2, 2)
	d := Digest(buf)
	if d == "nil" || len(d) < 16 {
		t.Errorf("unexpected digest for empty buffer: %s", d)
	}
}

func TestDigest_NonNilNotEmpty(t *testing.T) {
	buf := adapter.NewPixelBuffer(1, 1)
	d := Digest(buf)
	if d == "nil" || d == "" {
		t.Fatal("digest should be non-empty for a 1x1 buffer")
	}
}

func TestDigest_NilBuffer(t *testing.T) {
	d := Digest(nil)
	if d != "nil" {
		t.Errorf("expected digest 'nil', got %q", d)
	}
}

// ---------------------------------------------------------------------------
// Equal tests
// ---------------------------------------------------------------------------

func TestEqual_Identical(t *testing.T) {
	a := adapter.NewPixelBuffer(10, 10)
	b := adapter.NewPixelBuffer(10, 10)

	// Set same pattern.
	for i := 0; i < len(a.Pixels); i++ {
		a.Pixels[i] = byte(i)
		b.Pixels[i] = byte(i)
	}

	if !Equal(a, b) {
		t.Error("identical buffers should be equal")
	}
}

func TestEqual_DifferentPixel(t *testing.T) {
	a := adapter.NewPixelBuffer(3, 3)
	b := adapter.NewPixelBuffer(3, 3)

	a.Pixels[0] = 100
	b.Pixels[0] = 200

	if Equal(a, b) {
		t.Error("buffers with different pixels should not be equal")
	}
}

func TestEqual_DifferentSize(t *testing.T) {
	a := adapter.NewPixelBuffer(4, 4)
	b := adapter.NewPixelBuffer(8, 8)

	if Equal(a, b) {
		t.Error("different size buffers should not be equal")
	}
}

func TestEqual_NilBoth(t *testing.T) {
	if !Equal(nil, nil) {
		t.Error("two nil buffers should be equal")
	}
}

func TestEqual_NilOne(t *testing.T) {
	a := adapter.NewPixelBuffer(2, 2)
	if Equal(a, nil) {
		t.Error("non-nil vs nil should not be equal")
	}
	if Equal(nil, a) {
		t.Error("nil vs non-nil should not be equal")
	}
}

func TestEqual_SameInstance(t *testing.T) {
	buf := adapter.NewPixelBuffer(5, 5)
	if !Equal(buf, buf) {
		t.Error("a buffer should equal itself")
	}
}

func TestEqual_EmptyAndNonEmpty(t *testing.T) {
	empty := adapter.NewPixelBuffer(0, 0)    // clamped to 1x1 internally
	nonEmpty := adapter.NewPixelBuffer(1, 1) // also 1x1

	// Both clamp to 1x1 with all-zero pixels, so they are equal.
	if !Equal(empty, nonEmpty) {
		t.Error("both 0-dim and 1-dim buffers clamp to 1x1 transparent black")
	}
}

func TestEqual_AfterMutation(t *testing.T) {
	a := adapter.NewPixelBuffer(2, 2)
	b := a.Copy()

	if !Equal(a, b) {
		t.Error("copy should be equal to original")
	}

	// Mutate original.
	a.Pixels[0] = 99
	if Equal(a, b) {
		t.Error("after mutation, original and copy should differ")
	}
}
