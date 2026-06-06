package headless

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"toolkit/ferror"

	adapter "toolkit/adapter/headless"
)

var errInvalidImageDimensions = ferror.Sentinel("headless", "EncodePNG", "invalid_dims")

// EncodePNG encodes a PixelBuffer into PNG-format bytes. The encoded PNG
// uses NRGBA colour model so every pixel is explicitly stored regardless
// of alpha value (unlike RGBA where premultiplied alpha can lose data).
//
// Determinism: EncodePNG is deterministic for the same PixelBuffer
// across runs — image/png produces identical output for identical input.
func EncodePNG(buf *adapter.PixelBuffer) ([]byte, error) {
	if buf == nil {
		return nil, nil
	}
	// Use image.NRGBA (non-premultiplied alpha) for lossless encoding.
	// The PNG encoder stores straight alpha, matching our PixelBuffer layout.
	img := image.NewNRGBA(image.Rect(0, 0, buf.Width, buf.Height))
	copy(img.Pix, buf.Pixels)

	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// DecodePNG decodes PNG-format bytes into a new PixelBuffer. The output
// PixelBuffer uses non-premultiplied (straight) RGBA pixels, matching
// PixelBuffer's convention.
//
// Returns an error if the data is not valid PNG or if the image
// dimensions are zero.
func DecodePNG(data []byte) (*adapter.PixelBuffer, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil, errInvalidImageDimensions
	}
	buf := adapter.NewPixelBuffer(w, h)

	// Fast path: if the decoded image is already *image.NRGBA, copy
	// Pix directly to avoid RGBA() premultiplication in Go 1.26+.
	if nrgba, ok := img.(*image.NRGBA); ok {
		copy(buf.Pixels, nrgba.Pix)
		return buf, nil
	}

	// Generic fallback: convert via At(x,y).RGBA() for other types.
	// Note: Go 1.26+ NRGBA.RGBA() returns premultiplied values, so we
	// un-premultiply here to preserve straight alpha in PixelBuffer.
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r16, g16, b16, a16 := img.At(x, y).RGBA()
			idx := (y*w + x) * 4
			a8 := uint8(a16 >> 8)
			if a8 == 0 {
				buf.Pixels[idx+0] = 0
				buf.Pixels[idx+1] = 0
				buf.Pixels[idx+2] = 0
				buf.Pixels[idx+3] = 0
				continue
			}
			// Un-premultiply: result = (component16 * 0xFFFF / a16) >> 8
			buf.Pixels[idx+0] = uint8((r16 * 0xFFFF / a16) >> 8)
			buf.Pixels[idx+1] = uint8((g16 * 0xFFFF / a16) >> 8)
			buf.Pixels[idx+2] = uint8((b16 * 0xFFFF / a16) >> 8)
			buf.Pixels[idx+3] = a8
		}
	}
	return buf, nil
}

// SavePNG writes a PixelBuffer to a PNG file at the given path. Existing
// files are overwritten. Parent directories must already exist.
func SavePNG(buf *adapter.PixelBuffer, path string) error {
	data, err := EncodePNG(buf)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// LoadPNG reads a PNG file from the given path and decodes it into a new
// PixelBuffer. Returns an error if the file cannot be read or is not a
// valid PNG image.
func LoadPNG(path string) (*adapter.PixelBuffer, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	return DecodePNG(data)
}
