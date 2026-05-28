package core

// Standard clipboard MIME types.
const (
	ClipboardText = "text/plain"
	ClipboardHTML = "text/html"
)

// Clipboard provides read/write access to the system clipboard.
type Clipboard interface {
	// Read returns the clipboard contents for the given MIME type.
	// Returns empty string when the clipboard is empty or the MIME type
	// is not available.
	Read(mime string) (string, error)

	// Write stores data on the clipboard under the given MIME type.
	Write(mime, data string) error
}
