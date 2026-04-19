package ui

import (
	"testing"

	dsl "my_bar/internal/dsl"
)

func TestRuntimeStyleFromRoot_AppliesWindowStyle(t *testing.T) {
	root := dsl.Window(map[string]any{
		"height": 30,
		"style": map[string]any{
			"position":    "bottom",
			"font":        "FiraCode Nerd Font",
			"maxUpdateHz": 30,
		},
	})

	style := runtimeStyleFromRoot(root)
	if style.Position != "bottom" {
		t.Fatalf("position = %q, want %q", style.Position, "bottom")
	}
	if style.Font != "FiraCode Nerd Font" {
		t.Fatalf("font = %q, want %q", style.Font, "FiraCode Nerd Font")
	}
	if style.MaxUpdateHz != 30 {
		t.Fatalf("maxUpdateHz = %d, want %d", style.MaxUpdateHz, 30)
	}
}
