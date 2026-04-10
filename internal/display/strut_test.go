//go:build unit

package display

import (
	"testing"
)

func TestStrutManagerInterface(t *testing.T) {
	var _ StrutManager = (*X11Strut)(nil)
}

func TestX11StrutSetDockWindow(t *testing.T) {
	strut := NewX11Strut()

	err := strut.SetDockWindow(100, 30, PositionTop)
	if err != nil {
		t.Errorf("SetDockWindow failed: %v", err)
	}
}

func TestX11StrutClear(t *testing.T) {
	strut := NewX11Strut()

	err := strut.SetDockWindow(100, 30, PositionTop)
	if err != nil {
		t.Fatalf("SetDockWindow failed: %v", err)
	}

	err = strut.Clear()
	if err != nil {
		t.Errorf("Clear failed: %v", err)
	}
}
