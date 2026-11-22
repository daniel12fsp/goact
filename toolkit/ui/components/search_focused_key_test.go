package components

import "testing"

var _ FocusedKeyComponent = (*SearchTowerComponent)(nil)

func TestSearchTowerFocusedKeyUsesSharedHandler(t *testing.T) {
	controller := &fakeSearchController{}
	component := NewSearchTowerComponent(map[string]any{"controller": controller})
	if !component.HandleFocusedKey('f') || component.GetState().Value != "f" {
		t.Fatalf("focused key did not update query: %+v", component.GetState())
	}
	if !component.HandleFocusedKey(KeySymBackSpace) || component.GetState().Value != "" {
		t.Fatalf("focused backspace did not clear query: %+v", component.GetState())
	}
	if NewSearchTowerComponent(nil).HandleFocusedKey('f') {
		t.Fatal("launcher without controller must not consume keys")
	}
}
