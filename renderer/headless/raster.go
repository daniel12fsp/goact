package headless

import (
	"crypto/sha256"
	"fmt"

	adapter "toolkit/adapter/headless"
)

// Digest computes a deterministic hex digest of a PixelBuffer. The digest
// includes the buffer dimensions (width, height) followed by pixel data.
// For the same PixelBuffer content, Digest always returns the same string.
func Digest(buf *adapter.PixelBuffer) string {
	if buf == nil {
		return "nil"
	}
	h := sha256.New()
	// Include dimensions so that Digest differentiates buffers of
	// different sizes even if the pixel data is identical after copy.
	h.Write([]byte{byte(buf.Width >> 8), byte(buf.Width), byte(buf.Height >> 8), byte(buf.Height)})
	h.Write(buf.Pixels)
	return fmt.Sprintf("%x", h.Sum(nil))
}

// Equal reports whether two PixelBuffers have identical dimensions and
// pixel data. Two nil buffers are considered equal; a nil and non-nil
// buffer are not equal.
func Equal(a, b *adapter.PixelBuffer) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Width != b.Width || a.Height != b.Height {
		return false
	}
	if len(a.Pixels) != len(b.Pixels) {
		return false
	}
	for i := range a.Pixels {
		if a.Pixels[i] != b.Pixels[i] {
			return false
		}
	}
	return true
}
