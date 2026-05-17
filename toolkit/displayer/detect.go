// Package display provides the display abstraction layer for UI toolkit backends.
package display

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// DetectDisplay returns the display backend type based on environment variables.
func DetectDisplay() (string, error) {
	if os.Getenv("UI_TOOLKIT_PNG_OUTPUT") != "" {
		return DisplayPNG, nil
	}

	display := strings.TrimSpace(os.Getenv("DISPLAY"))
	if display == "" {
		return "", ErrNoDisplay
	}

	if canConnectX11(display) {
		return DisplayX11, nil
	}
	return "", ErrNoDisplay
}

func canConnectX11(display string) bool {
	displayNum, host, ok := parseDisplay(display)
	if !ok {
		// If DISPLAY is set but malformed, keep prior behavior: attempt X11 anyway.
		return true
	}

	// Local/unix display: prefer file socket, but also accept abstract socket.
	if host == "" || host == "unix" {
		path := filepath.Join("/tmp/.X11-unix", "X"+strconv.Itoa(displayNum))
		if _, err := os.Stat(path); err == nil {
			return true
		}

		// Abstract socket fallback: dial "@/tmp/.X11-unix/XN" (leading NUL).
		c, err := net.DialTimeout("unix", "\x00/tmp/.X11-unix/X"+strconv.Itoa(displayNum), 150*time.Millisecond)
		if err == nil {
			if cerr := c.Close(); cerr != nil {
				// Close failure doesn't change the probe result.
				return true
			}
			return true
		}
		return false
	}

	// Remote host: keep prior behavior (DISPLAY set => assume X11).
	// Probing TCP here risks false negatives on slow/blocked networks.
	return true
}

// parseDisplay extracts the display number and host portion from a DISPLAY string.
// It supports common forms: ":0", ":0.0", "unix/:0", "hostname:1.0".
func parseDisplay(display string) (displayNum int, host string, ok bool) {
	colonIdx := strings.LastIndex(display, ":")
	if colonIdx < 0 {
		return 0, "", false
	}

	hostPart := strings.TrimSpace(display[:colonIdx])
	if hostPart != "" {
		if slashIdx := strings.LastIndex(hostPart, "/"); slashIdx >= 0 {
			hostPart = hostPart[slashIdx+1:]
		}
	}

	numPart := display[colonIdx+1:]
	if numPart == "" {
		return 0, "", false
	}
	if dotIdx := strings.Index(numPart, "."); dotIdx >= 0 {
		numPart = numPart[:dotIdx]
	}

	n, err := strconv.Atoi(numPart)
	if err != nil || n < 0 {
		return 0, "", false
	}

	return n, hostPart, true
}
