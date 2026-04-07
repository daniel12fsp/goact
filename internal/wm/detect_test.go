package wm

import (
	"os"
	"testing"
)

func TestDetectWindowManager_Hyprland(t *testing.T) {
	origSig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	origSway := os.Getenv("SWAYSOCK")
	origI3 := os.Getenv("I3SOCK")

	defer func() {
		if origSig != "" {
			os.Setenv("HYPRLAND_INSTANCE_SIGNATURE", origSig)
		} else {
			os.Unsetenv("HYPRLAND_INSTANCE_SIGNATURE")
		}
		if origSway != "" {
			os.Setenv("SWAYSOCK", origSway)
		} else {
			os.Unsetenv("SWAYSOCK")
		}
		if origI3 != "" {
			os.Setenv("I3SOCK", origI3)
		} else {
			os.Unsetenv("I3SOCK")
		}
	}()

	os.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test-signature")
	os.Unsetenv("SWAYSOCK")
	os.Unsetenv("I3SOCK")

	wm := DetectWindowManager()
	if wm == nil {
		t.Fatal("Expected WindowManager, got nil")
	}

	if wm.Name() != "hyprland" {
		t.Errorf("Expected hyprland, got %s", wm.Name())
	}
}

func TestDetectWindowManager_Sway(t *testing.T) {
	origSig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	origSway := os.Getenv("SWAYSOCK")
	origI3 := os.Getenv("I3SOCK")

	defer func() {
		if origSig != "" {
			os.Setenv("HYPRLAND_INSTANCE_SIGNATURE", origSig)
		} else {
			os.Unsetenv("HYPRLAND_INSTANCE_SIGNATURE")
		}
		if origSway != "" {
			os.Setenv("SWAYSOCK", origSway)
		} else {
			os.Unsetenv("SWAYSOCK")
		}
		if origI3 != "" {
			os.Setenv("I3SOCK", origI3)
		} else {
			os.Unsetenv("I3SOCK")
		}
	}()

	os.Unsetenv("HYPRLAND_INSTANCE_SIGNATURE")
	os.Unsetenv("SWAYSOCK")
	os.Unsetenv("I3SOCK")

	wm := DetectWindowManager()
	if wm == nil {
		t.Fatal("Expected WindowManager, got nil")
	}

	validNames := map[string]bool{"generic": true, "i3": true, "sway": true, "hyprland": true}
	if !validNames[wm.Name()] {
		t.Errorf("Expected valid window manager name, got %s", wm.Name())
	}
}

func TestDetectWindowManager_I3(t *testing.T) {
	origSig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	origSway := os.Getenv("SWAYSOCK")
	origI3 := os.Getenv("I3SOCK")

	defer func() {
		if origSig != "" {
			os.Setenv("HYPRLAND_INSTANCE_SIGNATURE", origSig)
		} else {
			os.Unsetenv("HYPRLAND_INSTANCE_SIGNATURE")
		}
		if origSway != "" {
			os.Setenv("SWAYSOCK", origSway)
		} else {
			os.Unsetenv("SWAYSOCK")
		}
		if origI3 != "" {
			os.Setenv("I3SOCK", origI3)
		} else {
			os.Unsetenv("I3SOCK")
		}
	}()

	os.Unsetenv("HYPRLAND_INSTANCE_SIGNATURE")
	os.Unsetenv("SWAYSOCK")
	os.Setenv("I3SOCK", "/tmp/i3-ipc.sock")

	wm := DetectWindowManager()
	if wm == nil {
		t.Fatal("Expected WindowManager, got nil")
	}

	if wm.Name() != "generic" {
		t.Errorf("Expected generic (fallback), got %s", wm.Name())
	}
}

func TestDetectWindowManager_Generic(t *testing.T) {
	origSig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	origSway := os.Getenv("SWAYSOCK")
	origI3 := os.Getenv("I3SOCK")

	defer func() {
		if origSig != "" {
			os.Setenv("HYPRLAND_INSTANCE_SIGNATURE", origSig)
		} else {
			os.Unsetenv("HYPRLAND_INSTANCE_SIGNATURE")
		}
		if origSway != "" {
			os.Setenv("SWAYSOCK", origSway)
		} else {
			os.Unsetenv("SWAYSOCK")
		}
		if origI3 != "" {
			os.Setenv("I3SOCK", origI3)
		} else {
			os.Unsetenv("I3SOCK")
		}
	}()

	os.Unsetenv("HYPRLAND_INSTANCE_SIGNATURE")
	os.Unsetenv("SWAYSOCK")
	os.Unsetenv("I3SOCK")

	wm := DetectWindowManager()
	if wm == nil {
		t.Fatal("Expected WindowManager, got nil")
	}

	validNames := map[string]bool{"generic": true, "i3": true, "sway": true, "hyprland": true}
	if !validNames[wm.Name()] {
		t.Errorf("Expected valid window manager name, got %s", wm.Name())
	}
}

func TestNewWindowManager(t *testing.T) {
	origSig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	origSway := os.Getenv("SWAYSOCK")
	origI3 := os.Getenv("I3SOCK")
	defer func() {
		if origSig != "" {
			os.Setenv("HYPRLAND_INSTANCE_SIGNATURE", origSig)
		} else {
			os.Unsetenv("HYPRLAND_INSTANCE_SIGNATURE")
		}
		if origSway != "" {
			os.Setenv("SWAYSOCK", origSway)
		} else {
			os.Unsetenv("SWAYSOCK")
		}
		if origI3 != "" {
			os.Setenv("I3SOCK", origI3)
		} else {
			os.Unsetenv("I3SOCK")
		}
	}()

	os.Unsetenv("HYPRLAND_INSTANCE_SIGNATURE")
	os.Unsetenv("SWAYSOCK")
	os.Unsetenv("I3SOCK")

	tests := []struct {
		name        string
		wmType      WMType
		shouldError bool
	}{
		{"auto", WMTypeAuto, false},
		{"generic", WMTypeGeneric, false},
		{"invalid", "invalid", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wm, err := NewWindowManager(tt.wmType)
			if tt.shouldError {
				if err == nil {
					t.Errorf("Expected error for %s, got nil", tt.wmType)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewWindowManager(%s) returned error: %v", tt.wmType, err)
			}

			if wm == nil {
				t.Fatalf("Expected WindowManager, got nil")
			}
		})
	}
}

func TestNewWindowManager_Invalid(t *testing.T) {
	_, err := NewWindowManager("invalid")
	if err == nil {
		t.Error("Expected error for invalid WM type, got nil")
	}
}
