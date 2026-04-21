package bar

import "testing"

func TestImageProviderNew(t *testing.T) {
	provider := NewImageProvider()
	if provider == nil {
		t.Fatal("NewImageProvider() returned nil")
	}
	if provider.images == nil {
		t.Error("expected images map to be initialized")
	}
}

func TestImageProviderHas(t *testing.T) {
	provider := NewImageProvider()

	if !provider.Has("cpu.svg") {
		t.Error("expected cpu.svg to exist")
	}
	if !provider.Has("battery-charging.svg") {
		t.Error("expected battery-charging.svg to exist")
	}
	if !provider.Has("volume-high.svg") {
		t.Error("expected volume-high.svg to exist")
	}
}

func TestImageProviderHasNotFound(t *testing.T) {
	provider := NewImageProvider()

	if provider.Has("nonexistent-icon.svg") {
		t.Error("expected nonexistent icon to return false")
	}
}

func TestImageProviderListAvailable(t *testing.T) {
	provider := NewImageProvider()

	icons := provider.ListAvailable()
	if len(icons) == 0 {
		t.Error("expected at least one icon")
	}

	found := false
	for _, icon := range icons {
		if icon == "cpu.svg" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected 'cpu.svg' in available icons")
	}
}

func TestImageProviderGetImage(t *testing.T) {
	provider := NewImageProvider()

	img, err := provider.GetImage("cpu.svg", 16)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if img == nil || img.Image() == nil {
		t.Error("expected non-nil image for cpu.svg")
	}
}

func TestImageProviderGetImageCaching(t *testing.T) {
	provider := NewImageProvider()

	img1, err := provider.GetImage("cpu.svg", 16)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	img2, err := provider.GetImage("cpu.svg", 16)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if img1 != img2 {
		t.Error("expected cached image to be returned")
	}
}
