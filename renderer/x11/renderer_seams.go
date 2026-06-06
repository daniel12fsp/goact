package x11

import (
	"toolkit/core"
	"toolkit/ferror"
	"toolkit/font"
)

// Sentinel errors for the X11 renderer seam layer.
var (
	ErrGLTextureCreate   = ferror.Sentinel("x11", "GLTextureCreate", "not_available")
	ErrGLFontAtlasCreate = ferror.Sentinel("x11", "GLFontAtlasCreate", "not_available")
	ErrGLImageUpload     = ferror.Sentinel("x11", "GLImageUpload", "not_available")
	ErrX11Paint          = ferror.Sentinel("x11", "Paint", "not_available")
)

// TextureID is an opaque handle to an OpenGL texture object.
type TextureID uint32

// FontAtlasID is an opaque handle to a cached font atlas texture.
type FontAtlasID uint32

// ---------------------------------------------------------------------------
// Seam function types for the X11 renderer GL layer.
// ---------------------------------------------------------------------------

// TextureCreateFunc creates a GL texture from raw RGBA pixel data.
// Returns the texture handle or an error if the operation is not available.
type TextureCreateFunc func(data core.ImageData) (TextureID, error)

// TextureDeleteFunc releases a previously created GL texture.
type TextureDeleteFunc func(id TextureID)

// FontAtlasCreateFunc builds a GL font atlas texture from a font face.
// Returns the atlas handle or an error if the operation is not available.
type FontAtlasCreateFunc func(face font.Face) (FontAtlasID, error)

// FontAtlasDeleteFunc releases a previously created font atlas texture.
type FontAtlasDeleteFunc func(id FontAtlasID)

// ImageUploadFunc uploads a decoded image's pixel data to a GL texture.
// Returns the texture handle or an error if the operation is not available.
type ImageUploadFunc func(prov core.PixelImageProvider) (TextureID, error)

// ImageDeleteFunc releases a GL texture previously uploaded from an image.
type ImageDeleteFunc func(id TextureID)

// PaintFunc fills an X11 window with a solid RGBA color.
// width and height are the window dimensions in pixels.
// color is an RGBA quad with each component in [0, 255].
// Returns an error when the paint operation is not available.
type PaintFunc func(width, height int, color [4]uint8) error

// TextureSeams groups injectable function pointers for GL texture operations.
// Each field can be replaced in tests with a fake to enable deterministic,
// GPU-independent verification.
type TextureSeams struct {
	CreateTexture TextureCreateFunc
	DeleteTexture TextureDeleteFunc
}

// FontSeams groups injectable function pointers for GL font atlas operations.
type FontSeams struct {
	CreateAtlas FontAtlasCreateFunc
	DeleteAtlas FontAtlasDeleteFunc
}

// ImageSeams groups injectable function pointers for GL image upload operations.
type ImageSeams struct {
	UploadImage ImageUploadFunc
	DeleteImage ImageDeleteFunc
}

// RendererSeams aggregates all injectable function pointers for the X11
// renderer GL layer and placeholder paint. Each subgroup can be
// independently replaced in tests.
type RendererSeams struct {
	Texture TextureSeams
	Font    FontSeams
	Image   ImageSeams
	Paint   PaintFunc
}

// DefaultRendererSeams returns a RendererSeams value wired to stub
// implementations that return the appropriate Err* sentinel errors.
//
// Use in production driver code that compiles against the stub package.
// Tests replace individual fields with fakes.
func DefaultRendererSeams() RendererSeams {
	return RendererSeams{
		Texture: TextureSeams{
			CreateTexture: func(data core.ImageData) (TextureID, error) {
				return 0, ErrGLTextureCreate
			},
			DeleteTexture: func(id TextureID) {},
		},
		Font: FontSeams{
			CreateAtlas: func(face font.Face) (FontAtlasID, error) {
				return 0, ErrGLFontAtlasCreate
			},
			DeleteAtlas: func(id FontAtlasID) {},
		},
		Image: ImageSeams{
			UploadImage: func(prov core.PixelImageProvider) (TextureID, error) {
				return 0, ErrGLImageUpload
			},
			DeleteImage: func(id TextureID) {},
		},
		Paint: func(width, height int, color [4]uint8) error {
			return ErrX11Paint
		},
	}
}

// ---------------------------------------------------------------------------
// Capability values for the X11 renderer seam layer.
// ---------------------------------------------------------------------------

// RendererCapabilities describes which GL renderer capabilities are available.
type RendererCapabilities struct {
	// GLTextures indicates whether GL texture operations are available.
	GLTextures bool
	// GLFontAtlases indicates whether GL font atlas operations are available.
	GLFontAtlases bool
	// GLImageUpload indicates whether GL image upload operations are available.
	GLImageUpload bool
	// MaxTextureSize is the maximum supported GL texture dimension (0 = unknown).
	MaxTextureSize int
	// MaxAtlasSize is the maximum supported font atlas dimension (0 = unknown).
	MaxAtlasSize int
}

// DefaultRendererCapabilities returns the baseline capability set for the
// stub X11 renderer. All GL operations are reported as unavailable.
func DefaultRendererCapabilities() RendererCapabilities {
	return RendererCapabilities{
		GLTextures:     false,
		GLFontAtlases:  false,
		GLImageUpload:  false,
		MaxTextureSize: 0,
		MaxAtlasSize:   0,
	}
}

// DiagnosticSink receives diagnostic reports from the renderer seam layer.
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
