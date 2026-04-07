package wm

import (
	"fmt"
	"os"
	"path/filepath"
)

type WMType string

const (
	WMTypeAuto     WMType = "auto"
	WMTypeI3       WMType = "i3"
	WMTypeSway     WMType = "sway"
	WMTypeHyprland WMType = "hyprland"
	WMTypeGeneric  WMType = "generic"
)

func DetectWindowManager() WindowManager {
	if sig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE"); sig != "" {
		adapter, err := NewHyprlandAdapter()
		if err == nil {
			return adapter
		}
	}

	if socket := os.Getenv("SWAYSOCK"); socket != "" {
		adapter, err := NewSwayAdapter()
		if err == nil {
			return adapter
		}
	}

	if socket := os.Getenv("I3SOCK"); socket != "" {
		adapter, err := NewI3Adapter()
		if err == nil {
			return adapter
		}
	}

	uid := os.Getuid()
	socketPath := fmt.Sprintf("/run/user/%d/i3/ipc-socket*", uid)
	if matches, _ := filepath.Glob(socketPath); len(matches) > 0 {
		adapter, err := NewI3Adapter()
		if err == nil {
			return adapter
		}
	}

	return NewGenericWaylandAdapter()
}

func NewWindowManager(wmType WMType) (WindowManager, error) {
	switch wmType {
	case WMTypeAuto:
		return DetectWindowManager(), nil
	case WMTypeI3:
		return NewI3Adapter()
	case WMTypeSway:
		return NewSwayAdapter()
	case WMTypeHyprland:
		return NewHyprlandAdapter()
	case WMTypeGeneric:
		return NewGenericWaylandAdapter(), nil
	default:
		return nil, fmt.Errorf("unsupported window manager type: %s", wmType)
	}
}
