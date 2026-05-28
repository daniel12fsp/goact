//go:build !nox11

package x11

import "testing"

func TestRGBAToX11ZPixmapPremultipliesAndSwizzlesBGRA(t *testing.T) {
	in := []byte{
		10, 20, 30, 255,
		100, 50, 200, 128,
	}
	got := rgbaToX11ZPixmap(in)
	want := []byte{
		30, 20, 10, 0,
		100, 25, 50, 0,
	}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("byte %d = %d, want %d (got %v)", i, got[i], want[i], got)
		}
	}
}
