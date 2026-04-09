package config

import (
	"testing"
)

func TestDefaultIconsAreNotEmpty(t *testing.T) {
	batteryIcons := DefaultBatteryIcons()
	if batteryIcons.Charging == "" {
		t.Error("DefaultBatteryIcons.Charging is empty")
	}
	if batteryIcons.Discharging == "" {
		t.Error("DefaultBatteryIcons.Discharging is empty")
	}
	if batteryIcons.Full == "" {
		t.Error("DefaultBatteryIcons.Full is empty")
	}
	if batteryIcons.Low == "" {
		t.Error("DefaultBatteryIcons.Low is empty")
	}
	
	volumeIcons := DefaultVolumeIcons()
	if volumeIcons.Muted == "" {
		t.Error("DefaultVolumeIcons.Muted is empty")
	}
	if volumeIcons.Low == "" {
		t.Error("DefaultVolumeIcons.Low is empty")
	}
	if volumeIcons.Medium == "" {
		t.Error("DefaultVolumeIcons.Medium is empty")
	}
	if volumeIcons.High == "" {
		t.Error("DefaultVolumeIcons.High is empty")
	}
	
	micIcons := DefaultMicrophoneIcons()
	if micIcons.Muted == "" {
		t.Error("DefaultMicrophoneIcons.Muted is empty")
	}
	if micIcons.Active == "" {
		t.Error("DefaultMicrophoneIcons.Active is empty")
	}
	
	cpuCfg := DefaultCPUConfig()
	if cpuCfg.Icon == "" {
		t.Error("DefaultCPUConfig.Icon is empty")
	}
	
	ramCfg := DefaultRAMConfig()
	if ramCfg.Icon == "" {
		t.Error("DefaultRAMConfig.Icon is empty")
	}
	
	diskCfg := DefaultDiskConfig()
	if diskCfg.Icon == ""{
		t.Error("DefaultDiskConfig.Icon is empty")
	}
}
