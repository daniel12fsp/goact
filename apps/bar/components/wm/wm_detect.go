package wm

import (
	"fmt"
	"os"
	"path/filepath"
)

type WMType string

const (
	WMTypeAuto    WMType = "auto"
	WMTypeI3      WMType = "i3"
	WMTypeGeneric WMType = "generic"
)

// newI3AdapterFn is swappable for testing.
var newI3AdapterFn = NewI3Adapter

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

func NewWindowManager(wmType WMType) (WindowManager, error) {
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
