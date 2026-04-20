//go:build unit

package render

import (
	"testing"
)

func TestIconProviderGetReturnsResourceForKnownIcon(t *testing.T) {
	p := NewIconProvider()

	knownIcons := []string{
		"battery-charging", "battery-full", "battery-discharging", "battery-low",
		"volume-high", "volume-medium", "volume-low", "volume-muted",
		"microphone-active", "microphone-muted",
		"cpu", "ram", "disk",
		"workspace-active", "workspace-inactive",
		"error",
	}

	for _, name := range knownIcons {
		res := p.Get(name)
		if res == nil {
			t.Errorf("expected resource for icon %q, got nil", name)
			continue
		}
		if res.Content() == nil || len(res.Content()) == 0 {
			t.Errorf("expected non-empty content for icon %q", name)
		}
	}
}

func TestIconProviderGetReturnsNilForUnknownIcon(t *testing.T) {
	p := NewIconProvider()

	res := p.Get("nonexistent-icon")
	if res != nil {
		t.Errorf("expected nil for unknown icon, got %v", res)
	}
}

func TestIconProviderHasReturnsTrueForKnownIcon(t *testing.T) {
	p := NewIconProvider()

	if !p.Has("battery-charging") {
		t.Error("expected Has to return true for battery-charging")
	}
}

func TestIconProviderHasReturnsFalseForUnknownIcon(t *testing.T) {
	p := NewIconProvider()

	if p.Has("nonexistent-icon") {
		t.Error("expected Has to return false for unknown icon")
	}
}

func TestIconProviderListAvailable(t *testing.T) {
	p := NewIconProvider()

	names := p.ListAvailable()
	if len(names) == 0 {
		t.Error("expected at least one available icon")
	}
}

func TestIconProviderCachesResources(t *testing.T) {
	p := NewIconProvider()

	res1 := p.Get("battery-charging")
	res2 := p.Get("battery-charging")

	if res1 == nil || res2 == nil {
		t.Fatal("expected non-nil resources")
	}

	if res1 != res2 {
		t.Error("expected cached resource to be the same instance")
	}
}

func TestIconProviderGetReturnsSVGContent(t *testing.T) {
	p := NewIconProvider()

	res := p.Get("battery-full")
	if res == nil {
		t.Fatal("expected resource for battery-full")
	}

	content := string(res.Content())
	if len(content) == 0 {
		t.Error("expected non-empty SVG content")
	}
}
