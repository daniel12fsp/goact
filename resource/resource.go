// Package resource defines resource handles and loader interfaces.
package resource

import "fmt"

// Handle is a typed reference to a loaded resource.
type Handle struct {
	// Path is the resource location (e.g. file path, embedded key, URL).
	Path string
}

// String returns a human-readable representation of the handle.
func (h Handle) String() string { return h.Path }

// Loader loads a resource of type T from a Handle.
// Implementations handle platform-specific loading (file, embedded, network).
type Loader[T any] interface {
	// Load returns the resource value or a diagnostic error on failure.
	Load(handle Handle) (T, error)
}

// Error is a diagnostic resource failure with context.
type Error struct {
	Handle  Handle
	Kind    ErrorKind
	Message string
	Cause   error
}

// ErrorKind classifies a resource error.
type ErrorKind int

const (
	ErrorKindUnknown   ErrorKind = iota // unclassified failure
	ErrorKindNotFound                   // resource not found
	ErrorKindInvalid                    // malformed or invalid resource
	ErrorKindIO                         // I/O error during loading
)

func (e Error) Error() string {
	msg := fmt.Sprintf("resource %s: %s", e.Handle, e.Message)
	if e.Cause != nil {
		msg += ": " + e.Cause.Error()
	}
	return msg
}

// Unwrap returns the wrapped cause, if any.
func (e Error) Unwrap() error { return e.Cause }
