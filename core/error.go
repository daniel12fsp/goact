// Package core — error.go provides core-specific error constructors
// that delegate to the framework error types in goact/ferror.
package core

import "goact/ferror"

// ErrInvalidConfig returns a FrameError for invalid configuration.
func ErrInvalidConfig(msg string) error {
	return &ferror.FrameError{Op: "config", Source: "core", Input: msg, Severity: ferror.SevError}
}

// ErrInvalidTransition returns a FrameError for invalid lifecycle transitions.
func ErrInvalidTransition(msg string) error {
	return &ferror.FrameError{Op: "transition", Source: "core", Input: msg, Severity: ferror.SevError}
}
