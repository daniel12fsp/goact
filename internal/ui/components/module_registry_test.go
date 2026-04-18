package components

import "testing"

func TestGetModuleComponent_ReturnsKnownKind(t *testing.T) {
	c := GetModuleComponent("cpu", nil, nil, nil, "")
	if c == nil {
		t.Fatal("expected component for known kind")
	}
}

func TestGetModuleComponent_UnknownKindPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for unknown module kind")
		}
	}()

	_ = GetModuleComponent("unknown", nil, nil, nil, "")
}
