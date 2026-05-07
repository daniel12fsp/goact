// Package display provides the display abstraction layer for UI toolkit backends.
package display

import "os"

// DetectDisplay returns the display backend type based on environment variables.
func DetectDisplay() (string, error) {
	if os.Getenv("UI_TOOLKIT_PNG_OUTPUT") != "" {
		return DisplayPNG, nil
	}
	if os.Getenv("DISPLAY") != "" {
		return DisplayX11, nil
	}
	return "", ErrNoDisplay
}
