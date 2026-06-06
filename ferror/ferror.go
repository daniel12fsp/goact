// Package ferror provides the structured FrameError type used by all
// framework packages. It lives outside core to avoid import cycles
// (core imports flex, flex needs FrameError).
package ferror

import (
	"errors"
	"fmt"
)

// Severity classifies framework error severity for diagnostic routing.
type Severity int

const (
	// SevError is the default severity for recoverable framework errors.
	SevError Severity = iota
	// SevWarn indicates a non-fatal anomaly that should be surfaced.
	SevWarn
	// SevFatal indicates an unrecoverable framework failure.
	SevFatal
)

func (s Severity) String() string {
	switch s {
	case SevWarn:
		return "warn"
	case SevFatal:
		return "fatal"
	default:
		return "error"
	}
}

// FrameError is a structured framework error carrying diagnostic metadata.
// Every framework-produced error must use this type so errors are visible
// in both diagnostic output and stderr with reproducible context.
//
// Cause is preserved via standard %w wrapping semantics: Unwrap() returns
// the cause so errors.Is / errors.As traverse the chain.
type FrameError struct {
	Op       string   // operation or function that failed, e.g. "init", "CreateWindow"
	Cause    error    // underlying error (nil for root errors / sentinels)
	Input    string   // minimal reproducing input, e.g. "display=:0"
	Severity Severity // diagnostic severity
	Source   string   // diagnostic source, e.g. "x11", "flex", "core"
}

// Error formats the error for stderr output.
func (e *FrameError) Error() string {
	msg := fmt.Sprintf("%s: %s", e.Source, e.Op)
	if e.Input != "" {
		msg += " [" + e.Input + "]"
	}
	if e.Cause != nil {
		msg += ": " + e.Cause.Error()
	}
	return msg
}

// Unwrap returns the underlying cause, enabling errors.Is / errors.As
// traversal of the error chain.
func (e *FrameError) Unwrap() error { return e.Cause }

// OutputErrorID returns a short identifier string suitable for test
// assertions or log correlation: "source:op".
func (e *FrameError) OutputErrorID() string {
	return e.Source + ":" + e.Op
}

// Diagnostics is the JSON-serializable diagnostic record for a
// framework error. Emitted alongside FrameDiagnostics.
type Diagnostics struct {
	Op       string `json:"op"`
	Source   string `json:"source"`
	Severity string `json:"severity"`
	Input    string `json:"input,omitempty"`
	Error    string `json:"error,omitempty"`
}

// ToDiagnostics converts a FrameError to a Diagnostics record.
func (e *FrameError) ToDiagnostics() Diagnostics {
	errStr := ""
	if e.Cause != nil {
		errStr = e.Cause.Error()
	}
	return Diagnostics{
		Op:       e.Op,
		Source:   e.Source,
		Severity: e.Severity.String(),
		Input:    e.Input,
		Error:    errStr,
	}
}

// Errorf creates a FrameError with a wrapped cause and plain input
// string. source is the package/component, op is the failing operation,
// and input describes the minimal parameters needed to reproduce.
// cause may be nil for root errors. Use ErrorfWith for format strings.
func Errorf(source, op, input string, cause error) *FrameError {
	return &FrameError{
		Op:       op,
		Cause:    cause,
		Input:    input,
		Severity: SevError,
		Source:   source,
	}
}

// ErrorfWith creates a FrameError with a format-string input. The input
// string is formatted with fmt.Sprintf before being stored.
// cause may be nil for root errors.
func ErrorfWith(source, op string, cause error, format string, args ...interface{}) *FrameError {
	input := fmt.Sprintf(format, args...)
	return &FrameError{
		Op:       op,
		Cause:    cause,
		Input:    input,
		Severity: SevError,
		Source:   source,
	}
}

// Sentinel creates a FrameError without a cause, suitable for
// sentinel error variables used with errors.Is / errors.As.
func Sentinel(source, op, input string) *FrameError {
	return &FrameError{
		Op:       op,
		Input:    input,
		Severity: SevError,
		Source:   source,
	}
}

// As unwraps an error chain to find a *FrameError. Returns nil
// if no FrameError is found in the chain.
func As(err error) *FrameError {
	for err != nil {
		fe := &FrameError{}
		if errors.As(err, &fe) {
			return fe
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return nil
		}
		err = u.Unwrap()
	}
	return nil
}
