package registry_test

import (
	"testing"

	_ "my_bar/internal/bar/components/battery"
	_ "my_bar/internal/bar/components/cpu"
	_ "my_bar/internal/bar/components/datetime"
	_ "my_bar/internal/bar/components/disk"
	_ "my_bar/internal/bar/components/microphone"
	_ "my_bar/internal/bar/components/ram"
	"my_bar/internal/bar/components/registry"
	_ "my_bar/internal/bar/components/space"
	_ "my_bar/internal/bar/components/traybar"
	_ "my_bar/internal/bar/components/volume"
	_ "my_bar/internal/bar/components/workspace"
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
