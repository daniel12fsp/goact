package wm

import (
	"fmt"
	"toolkit/log"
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
	if _, err := findI3Socket(); err == nil {
		adapter, err := newI3AdapterFn()
		if err == nil {
			return adapter
		}
		log.Warn("wm: IPC adapter unavailable", "error", err)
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
