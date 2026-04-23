package tray

import (
	"testing"

	"github.com/jezek/xgb/xproto"
)

func TestIconStateTransitions(t *testing.T) {
	tests := []struct {
		name     string
		from     IconState
		to       IconState
		validate func(*TrayIcon) bool
	}{
		{
			name: "docking_to_embedded",
			from: IconStateDocking,
			to:   IconStateEmbedded,
			validate: func(icon *TrayIcon) bool {
				return icon.IsEmbedded() && icon.IsVisible()
			},
		},
		{
			name: "embedded_to_removed",
			from: IconStateEmbedded,
			to:   IconStateRemoved,
			validate: func(icon *TrayIcon) bool {
				return !icon.IsEmbedded() && !icon.IsVisible()
			},
		},
		{
			name: "docking_to_removed",
			from: IconStateDocking,
			to:   IconStateRemoved,
			validate: func(icon *TrayIcon) bool {
				return !icon.IsEmbedded() && !icon.IsVisible()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			icon := NewTrayIcon(xproto.Window(1))
			icon.State = tt.from

			switch tt.to {
			case IconStateEmbedded:
				icon.SetEmbedded()
			case IconStateRemoved:
				icon.SetRemoved()
			}

			if !tt.validate(icon) {
				t.Errorf("State transition from %d to %d failed validation", tt.from, tt.to)
			}
		})
	}
}

func TestDoubleEmbedHandling(t *testing.T) {
	icon := NewTrayIcon(xproto.Window(1))

	icon.SetEmbedded()
	if !icon.IsEmbedded() {
		t.Error("First embed failed")
	}

	icon.SetEmbedded()
	if !icon.IsEmbedded() {
		t.Error("Double embed broke icon state")
	}

	if icon.State != IconStateEmbedded {
		t.Errorf("Expected state %d, got %d", IconStateEmbedded, icon.State)
	}
}

func TestIconReconnection(t *testing.T) {
	icon := NewTrayIcon(xproto.Window(1))

	icon.SetEmbedded()
	if !icon.IsEmbedded() {
		t.Error("Initial embed failed")
	}

	icon.SetRemoved()
	if icon.IsEmbedded() {
		t.Error("Remove failed")
	}
	if icon.IsVisible() {
		t.Error("Removed icon should not be visible")
	}

	icon.State = IconStateDocking
	icon.SetEmbedded()
	if !icon.IsEmbedded() {
		t.Error("Reconnection embed failed")
	}
}

func TestInvalidStateTransitions(t *testing.T) {
	icon := NewTrayIcon(xproto.Window(1))

	icon.SetRemoved()
	icon.SetRemoved()
	if icon.State != IconStateRemoved {
		t.Error("Double remove should stay in removed state")
	}

	icon.State = IconStateEmbedded
	icon.SetEmbedded()
	if icon.State != IconStateEmbedded {
		t.Error("Double embed from embedded should stay embedded")
	}

	icon.State = IconStateDocking
	if !icon.IsVisible() {
		t.Error("Docking state should be visible")
	}
}

func TestNewIconDefaultState(t *testing.T) {
	icon := NewTrayIcon(xproto.Window(42))

	if icon.State != IconStateDocking {
		t.Errorf("Expected default state Docking (%d), got %d", IconStateDocking, icon.State)
	}

	if !icon.IsVisible() {
		t.Error("New icon should be visible")
	}

	if icon.IsEmbedded() {
		t.Error("New icon should not be embedded")
	}
}

func TestIconVisibilityCheck(t *testing.T) {
	tests := []struct {
		name     string
		state    IconState
		expected bool
	}{
		{"docking_visible", IconStateDocking, true},
		{"embedded_visible", IconStateEmbedded, true},
		{"removed_not_visible", IconStateRemoved, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			icon := NewTrayIcon(xproto.Window(1))
			icon.State = tt.state

			if icon.IsVisible() != tt.expected {
				t.Errorf("IsVisible() = %v, expected %v for state %d", icon.IsVisible(), tt.expected, tt.state)
			}
		})
	}
}

func TestIconStateMethods(t *testing.T) {
	icon := NewTrayIcon(xproto.Window(1))

	if icon.IsEmbedded() {
		t.Error("New icon should not be embedded")
	}

	icon.SetEmbedded()
	if !icon.IsEmbedded() {
		t.Error("SetEmbedded() failed")
	}

	icon.SetRemoved()
	if icon.IsEmbedded() {
		t.Error("SetRemoved() should clear embedded state")
	}
}
