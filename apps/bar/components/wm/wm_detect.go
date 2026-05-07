package wm

import (
	"fmt"
	"os"
	"path/filepath"
)

// Type identifies a window manager implementation.
type Type string

const (
	// WMTypeAuto auto-detects the window manager.
	WMTypeAuto Type = "auto"
	// WMTypeI3 uses i3/Sway IPC.
	WMTypeI3 Type = "i3"
	// WMTypeGeneric is a no-op fallback.
	WMTypeGeneric Type = "generic"
)

// newI3AdapterFn is swappable for testing.
var newI3AdapterFn = NewI3Adapter

// DetectWindowManager auto-detects the running window manager.
func DetectWindowManager() WindowManager {
	if socket := os.Getenv("I3SOCK"); socket != "" {
		adapter, err := newI3AdapterFn()
		if err == nil {
			return adapter
		}
	}

	uid := os.Getuid()
	socketPath := fmt.Sprintf("/run/user/%d/i3/ipc-socket*", uid)
	if matches, err := filepath.Glob(socketPath); err == nil && len(matches) > 0 {
		adapter, err := newI3AdapterFn()
		if err == nil {
			return adapter
		}
	}

	return NewGenericAdapter()
}

// NewWindowManager creates a WindowManager for the given type.
func NewWindowManager(wmType Type) (WindowManager, error) {
	switch wmType {
	case WMTypeAuto:
		return DetectWindowManager(), nil
	case WMTypeI3:
		return NewI3Adapter()
	case WMTypeGeneric:
		return NewGenericAdapter(), nil
	default:
		return nil, fmt.Errorf("unsupported window manager type: %s", wmType)
	}
}
