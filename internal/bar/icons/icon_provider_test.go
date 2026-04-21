package bar

import (
	"testing"
)

func TestIconProviderNew(t *testing.T) {
	provider := NewIconProvider()
	if provider == nil {
		t.Fatal("NewIconProvider() returned nil")
	}
	if provider.images == nil {
		t.Error("expected images map to be initialized")
	}
}

func TestIconProviderHas(t *testing.T) {
	provider := NewIconProvider()

	if !provider.Has("cpu") {
		t.Error("expected cpu icon to exist")
	}
	if !provider.Has("battery-charging") {
		t.Error("expected battery-charging icon to exist")
	}
	if !provider.Has("volume-high") {
		t.Error("expected volume-high icon to exist")
	}
}

func TestIconProviderHasNotFound(t *testing.T) {
	provider := NewIconProvider()

	if provider.Has("nonexistent-icon") {
		t.Error("expected nonexistent icon to return false")
	}
}

func TestIconProviderListAvailable(t *testing.T) {
	provider := NewIconProvider()

	icons := provider.ListAvailable()
	if len(icons) == 0 {
		t.Error("expected at least one icon")
	}

	found := false
	for _, icon := range icons {
		if icon == "cpu" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected 'cpu' in available icons")
	}
}

func TestIconProviderListAvailableNoDuplicates(t *testing.T) {
	provider := NewIconProvider()

	icons := provider.ListAvailable()
	seen := make(map[string]bool)
	for _, icon := range icons {
		if seen[icon] {
			t.Errorf("duplicate icon: %s", icon)
		}
		seen[icon] = true
	}
}

func TestIconProviderGetImage(t *testing.T) {
	provider := NewIconProvider()

	img := provider.GetImage("cpu", 16)
	if img == nil {
		t.Error("expected non-nil image for cpu")
	}
}

func TestIconProviderGetImageDefaultSize(t *testing.T) {
	provider := NewIconProvider()

	img := provider.GetImage("cpu", 0)
	if img == nil {
		t.Error("expected non-nil image with default size")
	}
}

func TestIconProviderGetImageNegSize(t *testing.T) {
	provider := NewIconProvider()

	img := provider.GetImage("cpu", -5)
	if img == nil {
		t.Error("expected non-nil image with negative size (should default to 14)")
	}
}

func TestIconProviderGetImageCaching(t *testing.T) {
	provider := NewIconProvider()

	img1 := provider.GetImage("cpu", 16)
	img2 := provider.GetImage("cpu", 16)

	if img1 != img2 {
		t.Error("expected cached image to be returned")
	}
}

func TestIconProviderGetImageDifferentSizes(t *testing.T) {
	provider := NewIconProvider()

	img16 := provider.GetImage("cpu", 32)

	provider.mu.RLock()
	sizes, ok := provider.images["cpu"]
	provider.mu.RUnlock()

	if !ok {
		t.Fatal("expected sizes map for cpu")
	}
	if sizes[32] == nil {
		t.Error("expected 32-size image to be cached")
	}
	_ = img16
}

func TestIconProviderGetImageNotFound(t *testing.T) {
	provider := NewIconProvider()

	img := provider.GetImage("nonexistent", 16)
	if img != nil {
		t.Error("expected nil for nonexistent icon")
	}
}

func TestIconProviderConcurrentAccess(t *testing.T) {
	provider := NewIconProvider()
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func() {
			provider.GetImage("cpu", 16)
			provider.Has("cpu")
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}
