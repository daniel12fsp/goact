package png

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	display "ui_toolkit/displayer"
)

func TestPNGBackend_Name(t *testing.T) {
	backend := NewPNGBackend()
	if backend.Name() != "png" {
		t.Errorf("Name() = %q, want %q", backend.Name(), "png")
	}
}

func TestPNGBackend_Init(t *testing.T) {
	backend := NewPNGBackend()
	err := backend.Init(&display.DisplayConfig{
		Type:     "png",
		Position: display.PositionTop,
		Height:   30,
	})
	if err != nil {
		t.Errorf("Init() error = %v", err)
	}
	backend.Close()
}

func TestPNGBackend_CreateBar(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{
		Width:  1920,
		Height: 30,
	})
	if err != nil {
		t.Fatalf("CreateBar() error = %v", err)
	}
	if surface == nil {
		t.Fatal("CreateBar() returned nil surface")
	}
	if surface.GetWidth() != 1920 {
		t.Errorf("GetWidth() = %d, want %d", surface.GetWidth(), 1920)
	}
	if surface.GetHeight() != 30 {
		t.Errorf("GetHeight() = %d, want %d", surface.GetHeight(), 30)
	}
	surface.Close()
	backend.Close()
}

func TestPNGBackend_Update(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "test_*.png")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	os.Setenv("UI_TOOLKIT_PNG_OUTPUT", tmpfile.Name())
	defer os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")

	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{
		Width:  100,
		Height: 100,
	})
	if err != nil {
		t.Fatalf("CreateBar() error = %v", err)
	}

	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img.Set(50, 50, color.RGBA{R: 255, G: 0, B: 0, A: 255})

	err = surface.Update(img, nil, nil, nil)
	if err != nil {
		t.Errorf("Update() error = %v", err)
	}

	surface.Close()
	backend.Close()

	file, err := os.Open(tmpfile.Name())
	if err != nil {
		t.Errorf("Failed to open output file: %v", err)
	}
	defer file.Close()

	_, err = png.Decode(file)
	if err != nil {
		t.Errorf("Failed to decode PNG: %v", err)
	}
}

func TestPNGBackend_LegacyEnvFallback(t *testing.T) {
	os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")
	defer os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")

	tmpfile, err := os.CreateTemp("", "legacy_*.png")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	os.Setenv("MY_BAR_PNG_OUTPUT", tmpfile.Name())
	defer os.Unsetenv("MY_BAR_PNG_OUTPUT")

	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 100})
	if err != nil {
		t.Fatalf("CreateBar() error = %v", err)
	}

	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img.Set(50, 50, color.RGBA{R: 0, G: 255, B: 0, A: 255})

	err = surface.Update(img, nil, nil, nil)
	if err != nil {
		t.Errorf("Update() error = %v", err)
	}

	surface.Close()
	backend.Close()

	file, err := os.Open(tmpfile.Name())
	if err != nil {
		t.Errorf("Failed to open output file: %v", err)
	}
	defer file.Close()

	_, err = png.Decode(file)
	if err != nil {
		t.Errorf("Failed to decode PNG: %v", err)
	}
}

func TestPNGBackend_GenericEnvPrecedence(t *testing.T) {
	tmpfileGeneric, err := os.CreateTemp("", "generic_*.png")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfileGeneric.Name())
	tmpfileGeneric.Close()

	tmpfileLegacy, err := os.CreateTemp("", "legacy_*.png")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfileLegacy.Name())
	tmpfileLegacy.Close()

	os.Setenv("UI_TOOLKIT_PNG_OUTPUT", tmpfileGeneric.Name())
	os.Setenv("MY_BAR_PNG_OUTPUT", tmpfileLegacy.Name())
	defer os.Unsetenv("UI_TOOLKIT_PNG_OUTPUT")
	defer os.Unsetenv("MY_BAR_PNG_OUTPUT")

	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 100})
	if err != nil {
		t.Fatalf("CreateBar() error = %v", err)
	}

	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	img.Set(50, 50, color.RGBA{R: 0, G: 0, B: 255, A: 255})

	err = surface.Update(img, nil, nil, nil)
	if err != nil {
		t.Errorf("Update() error = %v", err)
	}

	surface.Close()
	backend.Close()

	genericWritten := false
	if info, err := os.Stat(tmpfileGeneric.Name()); err == nil && info.Size() > 0 {
		genericWritten = true
	}

	legacyWritten := false
	if info, err := os.Stat(tmpfileLegacy.Name()); err == nil && info.Size() > 0 {
		legacyWritten = true
	}

	if !genericWritten {
		t.Error("Expected generic UI_TOOLKIT_PNG_OUTPUT file to be written")
	}
	if legacyWritten {
		t.Error("Expected legacy MY_BAR_PNG_OUTPUT file to NOT be written when generic is set")
	}
}

func TestPNGBackend_SurfaceSetSize(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 30})
	if err != nil {
		t.Fatal(err)
	}

	err = surface.SetSize(200, 60)
	if err != nil {
		t.Error(err)
	}
	if surface.GetWidth() != 200 {
		t.Errorf("GetWidth() = %d, want %d", surface.GetWidth(), 200)
	}
	if surface.GetHeight() != 60 {
		t.Errorf("GetHeight() = %d, want %d", surface.GetHeight(), 60)
	}

	surface.Close()
	backend.Close()
}

func TestPNGBackend_SurfaceSetPosition(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 30})
	if err != nil {
		t.Fatal(err)
	}

	err = surface.SetPosition(10, 20)
	if err != nil {
		t.Error(err)
	}

	surface.Close()
	backend.Close()
}

func TestPNGBackend_ShowHide(t *testing.T) {
	backend := NewPNGBackend()
	surface, err := backend.CreateBar(display.BarOptions{Width: 100, Height: 30})
	if err != nil {
		t.Fatal(err)
	}

	err = surface.Show()
	if err != nil {
		t.Error(err)
	}

	err = surface.Hide()
	if err != nil {
		t.Error(err)
	}

	surface.Close()
	backend.Close()
}
