package x11

import (
	"toolkit/core"
	"toolkit/ferror"
)

// Sentinel errors for the X11 image seam layer.
var (
	ErrImageDecode = ferror.Sentinel("x11", "ImageDecode", "not_available")
	ErrImageResize = ferror.Sentinel("x11", "ImageResize", "not_available")
	ErrPixelAccess = ferror.Sentinel("x11", "PixelAccess", "not_available")
)

// ImageHandle is an opaque reference to a decoded image in the X11
// adapter layer.
type ImageHandle struct {
	path string
}

// String returns the path associated with this handle.
func (h ImageHandle) String() string { return h.path }

// ---------------------------------------------------------------------------
// Seam function types for the X11 image adapter layer.
// ---------------------------------------------------------------------------

// ImageDecodeFunc decodes an image file from a filesystem path and returns
// a handle that can be used for subsequent pixel access or resize operations.
// Returns an error if the decode operation is not available.
type ImageDecodeFunc func(path string) (ImageHandle, error)

// ImageResizeFunc resizes a decoded image to the given dimensions and
// returns the resized pixel data as an ImageData value.
type ImageResizeFunc func(h ImageHandle, width, height int) (core.ImageData, error)

// ImagePixelAccessFunc returns a PixelImageProvider for reading pixel data
// from a decoded image handle without re-decoding from disk.
type ImagePixelAccessFunc func(h ImageHandle) (core.PixelImageProvider, error)

// ImageReleaseFunc releases resources associated with a decoded image handle.
type ImageReleaseFunc func(h ImageHandle)

// ImageSeams groups injectable function pointers for X11 image operations.
// Each field can be replaced in tests with a fake to enable deterministic,
// display-independent verification.
type ImageSeams struct {
	DecodeImage ImageDecodeFunc
	ResizeImage ImageResizeFunc
	PixelAccess ImagePixelAccessFunc
	Release     ImageReleaseFunc
}

// DefaultImageSeams returns an ImageSeams value wired to stub
// implementations that return the appropriate Err* sentinel errors.
//
// Use in production driver code that compiles against the stub package.
// Tests replace individual fields with fakes.
func DefaultImageSeams() ImageSeams {
	return ImageSeams{
		DecodeImage: func(path string) (ImageHandle, error) {
			return ImageHandle{}, ErrImageDecode
		},
		ResizeImage: func(h ImageHandle, width, height int) (core.ImageData, error) {
			return core.ImageData{}, ErrImageResize
		},
		PixelAccess: func(h ImageHandle) (core.PixelImageProvider, error) {
			return nil, ErrPixelAccess
		},
		Release: func(h ImageHandle) {},
	}
}

// ---------------------------------------------------------------------------
// Diagnostic types for the X11 image adapter layer.
// ---------------------------------------------------------------------------

// DiagnosticSink receives diagnostic reports from the image seam layer.
// Implementations must not block or allocate in hot paths.
type DiagnosticSink interface {
	// Report receives a diagnostic message with an associated severity.
	Report(severity DiagnosticSeverity, message string)
}

// DiagnosticSeverity indicates the level of a diagnostic report.
type DiagnosticSeverity int

const (
	// SevDebug is a low-level debug diagnostic.
	SevDebug DiagnosticSeverity = iota
	// SevInfo is an informational diagnostic.
	SevInfo
	// SevWarn is a warning diagnostic.
	SevWarn
	// SevError is an error diagnostic.
	SevError
)

// String returns the human-readable name of the diagnostic severity.
func (s DiagnosticSeverity) String() string {
	switch s {
	case SevDebug:
		return "DEBUG"
	case SevInfo:
		return "INFO"
	case SevWarn:
		return "WARN"
	case SevError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// ---------------------------------------------------------------------------
// Capability values for the X11 image adapter layer.
// ---------------------------------------------------------------------------

// ImageAdapterCapabilities describes which image adapter operations are
// available on the current X11 platform.
type ImageAdapterCapabilities struct {
	// Decode indicates whether image file decoding is available.
	Decode bool
	// Resize indicates whether image resizing is available.
	Resize bool
	// PixelAccess indicates whether pixel-level image access is available.
	PixelAccess bool
	// MaxDecodeWidth is the maximum supported decode width (0 = unknown).
	MaxDecodeWidth int
	// MaxDecodeHeight is the maximum supported decode height (0 = unknown).
	MaxDecodeHeight int
	// SupportedFormats lists the image formats supported for decode.
	SupportedFormats []string
}

// DefaultImageAdapterCapabilities returns the baseline capability set for
// the stub X11 image adapter. All operations are reported as unavailable.
func DefaultImageAdapterCapabilities() ImageAdapterCapabilities {
	return ImageAdapterCapabilities{
		Decode:           false,
		Resize:           false,
		PixelAccess:      false,
		MaxDecodeWidth:   0,
		MaxDecodeHeight:  0,
		SupportedFormats: nil,
	}
}
