package registry

import (
	module "my_bar/internal/bar_components"
	"my_bar/internal/bar_components/battery"
	"my_bar/internal/bar_components/cpu"
	"my_bar/internal/bar_components/datetime"
	"my_bar/internal/bar_components/disk"
	"my_bar/internal/bar_components/microphone"
	"my_bar/internal/bar_components/ram"
	"my_bar/internal/bar_components/space"
	"my_bar/internal/bar_components/traybar"
	"my_bar/internal/bar_components/volume"
	"my_bar/internal/bar_components/workspace"
)

func RegisterBuiltins() {
	Register("battery", func() module.Module { return battery.New() })
	Register("cpu", func() module.Module { return cpu.New() })
	Register("datetime", func() module.Module { return datetime.New() })
	Register("disk", func() module.Module { return disk.New() })
	Register("microphone", func() module.Module { return microphone.New() })
	Register("ram", func() module.Module { return ram.New() })
	Register("space", func() module.Module { return space.New() })
	Register("traybar", func() module.Module { return traybar.New() })
	Register("volume", func() module.Module { return volume.New() })
	Register("workspace", func() module.Module { return workspace.New() })
}
