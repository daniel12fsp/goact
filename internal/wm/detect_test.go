package wm

import (
	"os"
	"testing"
)

func TestDetectWindowManager_Generic(t *testing.T) {
	origI3 := os.Getenv("I3SOCK")
	origRuntime := os.Getenv("XDG_RUNTIME_DIR")

	defer func() {
		if origI3 != "" {
			os.Setenv("I3SOCK", origI3)
		} else {
			os.Unsetenv("I3SOCK")
		}
		if origRuntime != "" {
			os.Setenv("XDG_RUNTIME_DIR", origRuntime)
		} else {
			os.Unsetenv("XDG_RUNTIME_DIR")
		}
	}()

	os.Unsetenv("I3SOCK")
	os.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	wm := DetectWindowManager()
	if wm == nil {
		t.Fatal("Expected WindowManager, got nil")
	}

	if wm.Name() != "generic" {
		t.Errorf("Expected generic, got %s", wm.Name())
	}
}

func TestNewWindowManager(t *testing.T) {
	origI3 := os.Getenv("I3SOCK")
	defer func() {
		if origI3 != "" {
			os.Setenv("I3SOCK", origI3)
		} else {
			os.Unsetenv("I3SOCK")
		}
	}()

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
