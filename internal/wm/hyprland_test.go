package wm

import (
	"os"
	"testing"
)

func TestHyprlandAdapter_NoSignature(t *testing.T) {
	origSig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	defer func() {
		if origSig != "" {
			os.Setenv("HYPRLAND_INSTANCE_SIGNATURE", origSig)
		} else {
			os.Unsetenv("HYPRLAND_INSTANCE_SIGNATURE")
		}
	}()

	os.Unsetenv("HYPRLAND_INSTANCE_SIGNATURE")

	_, err := NewHyprlandAdapter()
	if err == nil {
		t.Error("Expected error when HYPRLAND_INSTANCE_SIGNATURE is not set")
	}

	if err != ErrNoHyprlandSignature {
		t.Errorf("Expected ErrNoHyprlandSignature, got %v", err)
	}
}

func TestHyprlandAdapter_WithSignature(t *testing.T) {
	origSig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	defer func() {
		if origSig != "" {
			os.Setenv("HYPRLAND_INSTANCE_SIGNATURE", origSig)
		} else {
			os.Unsetenv("HYPRLAND_INSTANCE_SIGNATURE")
		}
	}()

	os.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "test-signature")

	adapter, err := NewHyprlandAdapter()
	if err != nil {
		t.Fatalf("Failed to create HyprlandAdapter: %v", err)
	}

	if adapter.Name() != "hyprland" {
		t.Errorf("Expected name 'hyprland', got %s", adapter.Name())
	}

	err = adapter.Close()
	if err != nil {
		t.Errorf("Unexpected error on close: %v", err)
	}
}
