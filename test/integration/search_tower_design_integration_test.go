//go:build integration && !wayland

package integration

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"strings"
	"testing"

	searchtower "search_tower"
	"search_tower/tabs"
	"toolkit/apputil"
	"toolkit/ui/components"
)

type searchDesignRegistrar struct {
	components.ComponentRegistrar
	query components.StateComponent
}

func (r *searchDesignRegistrar) Register(id string, component components.StateComponent) {
	r.ComponentRegistrar.Register(id, component)
	if id == "search-query" {
		r.query = component
	}
}

func TestSearchTowerX11DesignParity(t *testing.T) {
	t.Setenv("UI_TOOLKIT_PNG_OUTPUT", filepath.Join(t.TempDir(), "reference.png"))
	x11 := launcherDesignFrames(t, "x11")
	reference := launcherDesignFrames(t, "png")
	for i := range x11 {
		if !bytes.Equal(x11[i], reference[i]) {
			t.Fatalf("frame %d: X11 differs from the backend-neutral launcher", i)
		}
	}
}

func assertLauncherFrameEdges(t *testing.T, frame image.Image) {
	t.Helper()
	bounds := frame.Bounds()
	for _, point := range []image.Point{{}, {X: bounds.Dx() - 1}, {Y: bounds.Dy() - 1}, {X: bounds.Dx() - 1, Y: bounds.Dy() - 1}} {
		_, _, _, alpha := frame.At(point.X, point.Y).RGBA()
		if alpha != 0 {
			t.Fatalf("launcher has an opaque rectangle outside its radius at %v", point)
		}
	}
	border := color.RGBA{R: 96, G: 106, B: 121, A: 255}
	points := []image.Point{
		{X: 0, Y: bounds.Dy() / 2}, {X: bounds.Dx() - 1, Y: bounds.Dy() / 2},
		{X: bounds.Dx() / 2, Y: 0}, {X: bounds.Dx() / 2, Y: bounds.Dy() - 1},
	}
	for _, point := range points {
		if got := color.RGBAModel.Convert(frame.At(point.X, point.Y)); got != border {
			t.Fatalf("launcher border is not aligned to window at %v: %v, want %v", point, got, border)
		}
	}
}

func launcherDesignFrames(t *testing.T, backend string) [][]byte {
	t.Helper()
	entries := []tabs.DesktopEntry{{Name: "1Password", GenericName: "Password Manager", Exec: "password"}}
	for i := 1; i < 15; i++ {
		entries = append(entries, tabs.DesktopEntry{Name: fmt.Sprintf("Application %02d", i), Exec: fmt.Sprintf("app-%d", i)})
	}
	entries[1] = tabs.DesktopEntry{Name: "Screensaver", GenericName: "Screensaver", Comment: "Screensaver settings", Categories: []string{"Settings", "DesktopSettings"}, Keywords: []string{"screensaver"}}
	config := searchtower.DefaultConfig()
	runtime := searchtower.NewRuntime(config, nil, map[string]tabs.TabSource{
		"desktop": tabs.NewDesktopTabSource(entries, nil),
		"path":    tabs.NewDesktopTabSource([]tabs.DesktopEntry{{Name: "terminal", Exec: "terminal"}}, nil),
	})
	ctx := context.Background()
	if err := runtime.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer runtime.Stop()
	framework, err := apputil.NewFrameworkRuntime(runtime, searchtower.NewIconProvider(nil), apputil.RuntimeConfig{BackendTarget: backend})
	if err != nil {
		t.Fatal(err)
	}
	defer framework.Close()
	if err := framework.RenderFrame(ctx); err != nil {
		t.Fatal(err)
	}
	registrar := &searchDesignRegistrar{ComponentRegistrar: framework}
	runtime.RegisterComponents(registrar)
	keys := []uint32{0}
	for i := 0; i < 14; i++ {
		keys = append(keys, components.KeySymArrowDown)
	}
	keys = append(keys, 'z', components.KeySymBackSpace, components.KeySymTab, components.KeySymISOLeftTab)
	for i := 0; i < 11; i++ {
		keys = append(keys, 's')
	}
	keys = append(keys, '%')
	frames := make([][]byte, 0, len(keys))
	for _, key := range keys {
		if key != 0 {
			if err := framework.HandleKey(key); err != nil {
				t.Fatal(err)
			}
		}
		if key == '%' {
			state := registrar.query.GetState()
			if state.Value != strings.Repeat("s", 11)+"%" || state.Extra["itemCount"] != 0 {
				t.Fatalf("repeated/symbol query retained unrelated results: %+v", state)
			}
		}
		if err := framework.RenderFrame(ctx); err != nil {
			t.Fatal(err)
		}
		frame, err := framework.CaptureScreenshot(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if frame.Bounds().Dx() != 455 || frame.Bounds().Dy() != 422 {
			t.Fatalf("launcher size = %v", frame.Bounds())
		}
		assertLauncherFrameEdges(t, frame)
		var encoded bytes.Buffer
		if err := png.Encode(&encoded, frame); err != nil {
			t.Fatal(err)
		}
		frames = append(frames, encoded.Bytes())
	}
	return frames
}
