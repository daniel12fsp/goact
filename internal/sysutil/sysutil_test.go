package sysutil

import (
	"errors"
	"testing"
)

func TestGetDiskUsage(t *testing.T) {
	tests := []struct {
		name    string
		mount   string
		wantErr bool
	}{
		{"root partition", "/", false},
		{"invalid mount", "/nonexistent", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			used, total, err := GetDiskUsage(tt.mount)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetDiskUsage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err == nil {
				if used >= total {
					t.Errorf("GetDiskUsage() used = %v, should be < total = %v", used, total)
				}
				if total == 0 {
					t.Error("GetDiskUsage() total should not be zero")
				}
			}
		})
	}
}

func TestGetMemInfo(t *testing.T) {
	total, free, available, err := GetMemInfo()
	if err != nil {
		t.Fatalf("GetMemInfo() error = %v", err)
	}

	if total == 0 {
		t.Error("GetMemInfo() total should not be zero")
	}

	if free > total {
		t.Errorf("GetMemInfo() free = %v, should be <= total = %v", free, total)
	}

	if available > total {
		t.Errorf("GetMemInfo() available = %v, should be <= total = %v", available, total)
	}
}

func TestGetCPUUsage(t *testing.T) {
	usage1, err := GetCPUUsage()
	if err != nil {
		t.Fatalf("GetCPUUsage() first call error = %v", err)
	}

	if usage1 < 0 || usage1 > 100 {
		t.Errorf("GetCPUUsage() usage1 = %v, should be in range [0, 100]", usage1)
	}

	usage2, err := GetCPUUsage()
	if err != nil {
		t.Fatalf("GetCPUUsage() second call error = %v", err)
	}

	if usage2 < 0 || usage2 > 100 {
		t.Errorf("GetCPUUsage() usage2 = %v, should be in range [0, 100]", usage2)
	}
}

func TestGetBatteryInfo(t *testing.T) {
	capacity, status, err := GetBatteryInfo()
	if err != nil {
		if errors.Is(err, ErrNoBattery) {
			t.Skip("no battery present")
		}
		t.Fatalf("GetBatteryInfo() error = %v", err)
	}

	if capacity < 0 || capacity > 100 {
		t.Errorf("GetBatteryInfo() capacity = %v, should be in range [0, 100]", capacity)
	}

	validStatuses := []string{"Charging", "Discharging", "Full", "Unknown", "Not charging"}
	valid := false
	for _, s := range validStatuses {
		if status == s {
			valid = true
			break
		}
	}
	if !valid {
		t.Errorf("GetBatteryInfo() status = %v, unexpected status", status)
	}
}

func TestGetAudioVolume(t *testing.T) {
	volume, _, err := GetAudioVolume()
	if err != nil {
		if errors.Is(err, ErrNoAudioBackend) {
			t.Skip("no audio backend available")
		}
		t.Fatalf("GetAudioVolume() error = %v", err)
	}

	if volume < 0 || volume > 100 {
		t.Errorf("GetAudioVolume() volume = %v, should be in range [0, 100]", volume)
	}
}

func TestGetMicLevel(t *testing.T) {
	volume, _, err := GetMicLevel()
	if err != nil {
		if errors.Is(err, ErrNoAudioBackend) {
			t.Skip("no audio backend available")
		}
		t.Fatalf("GetMicLevel() error = %v", err)
	}

	if volume < 0 || volume > 100 {
		t.Errorf("GetMicLevel() volume = %v, should be in range [0, 100]", volume)
	}
}

func TestDetectAudioBackend(t *testing.T) {
	backend := DetectAudioBackend()
	validBackends := []string{"", "pipewire", "pulseaudio", "alsa"}

	valid := false
	for _, b := range validBackends {
		if backend == b {
			valid = true
			break
		}
	}

	if !valid {
		t.Errorf("DetectAudioBackend() returned unexpected backend: %v", backend)
	}
}
