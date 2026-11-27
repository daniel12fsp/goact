//go:build integration

package integration

import (
	module "bar/components"
	"bar/components/battery"
	"bar/components/cpu"
	"bar/components/datetime"
	"bar/components/disk"
	"bar/components/microphone"
	"bar/components/pebble"
	"bar/components/ram"
	"bar/components/volume"
	"bar/components/wm"
	"bar/components/workspace"
	"context"
	"time"
)

const (
	visualBarFont     = "DejaVuSansMono-Bold"
	visualBarFontPath = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"
)

// Snapshot inputs intentionally exercise successful real component rendering,
// without consulting /proc, statfs, audio commands, WM sockets, or the wall clock.
// Values below warning thresholds avoid blink phases in this baseline.
type visualBarMetrics struct{}

func (visualBarMetrics) ReadCPUUsage() (float64, error) { return 25, nil }
func (visualBarMetrics) ReadMemory() (uint64, uint64, uint64, error) {
	const gib = uint64(1 << 30)
	return 32 * gib, 20 * gib, 24 * gib, nil
}
func (visualBarMetrics) ReadDiskUsage(string) (uint64, uint64, error) {
	const gib = uint64(1 << 30)
	return 48 * gib, 128 * gib, nil
}
func (visualBarMetrics) ReadBatteryInfo() (int, string, error) { return 75, "Discharging", nil }
func (visualBarMetrics) Now() time.Time                        { return time.Date(2026, time.May, 5, 10, 6, 54, 0, time.UTC) }

type visualAudioLevel int

func (level visualAudioLevel) ReadLevel() (int, bool, error) { return int(level), false, nil }

type visualWindowManager struct{}

func (visualWindowManager) Name() string { return "visual-test" }
func (visualWindowManager) GetWorkspaces() ([]wm.Workspace, error) {
	return []wm.Workspace{
		{ID: "1", Name: "1", Visible: true, Focused: true, Output: "visual"},
		{ID: "2", Name: "2", Output: "visual"},
		{ID: "3", Name: "3", Urgent: true, Output: "visual"},
	}, nil
}
func (visualWindowManager) SwitchWorkspace(string) error { return nil }
func (visualWindowManager) Subscribe() <-chan wm.Event   { return nil }
func (visualWindowManager) Close() error                 { return nil }

type visualBluetooth struct{}

func (visualBluetooth) Watch(ctx context.Context, publish func([]pebble.Device, error)) {
	publish([]pebble.Device{{Name: "M350", Battery: -1}, {Name: "K380", Battery: -1}}, nil)
	<-ctx.Done()
}

func visualBarComponents() map[string]module.Component {
	metrics := visualBarMetrics{}
	return map[string]module.Component{
		"cpu":        cpu.New(cpu.WithSource(metrics)),
		"ram":        ram.New(ram.WithSource(metrics)),
		"disk":       disk.New(disk.WithSource(metrics)),
		"battery":    battery.New(battery.WithSource(metrics)),
		"pebble":     pebble.New(visualBluetooth{}, pebble.Config{}),
		"volume":     volume.New(volume.WithSource(visualAudioLevel(42))),
		"microphone": microphone.New(microphone.WithSource(visualAudioLevel(23))),
		"datetime":   datetime.New(datetime.WithSource(metrics)),
		"workspace":  workspace.New(workspace.WithWindowManagerFactory(func(wm.Type) (wm.WindowManager, error) { return visualWindowManager{}, nil })),
	}
}
