package registry_test

import (
	"testing"

	_ "my_bar/internal/bar/bar_components/battery"
	_ "my_bar/internal/bar/bar_components/cpu"
	_ "my_bar/internal/bar/bar_components/datetime"
	_ "my_bar/internal/bar/bar_components/disk"
	_ "my_bar/internal/bar/bar_components/microphone"
	_ "my_bar/internal/bar/bar_components/ram"
	"my_bar/internal/bar/bar_components/registry"
	_ "my_bar/internal/bar/bar_components/space"
	_ "my_bar/internal/bar/bar_components/traybar"
	_ "my_bar/internal/bar/bar_components/volume"
	_ "my_bar/internal/bar/bar_components/workspace"
)

func TestNewRegisteredModules(t *testing.T) {
	moduleNames := []string{
		"workspace",
		"cpu",
		"ram",
		"disk",
		"battery",
		"volume",
		"microphone",
		"datetime",
		"traybar",
		"space",
	}

	for _, name := range moduleNames {
		if mod := registry.New(name); mod == nil {
			t.Fatalf("module %q is not registered", name)
		}
	}
}
