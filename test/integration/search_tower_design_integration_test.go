//go:build integration && !wayland

package integration

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"path/filepath"
	"testing"

	searchtower "search_tower"
	"search_tower/tabs"
	"toolkit/apputil"
	"toolkit/ui/components"
)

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

func launcherDesignFrames(t *testing.T, backend string) [][]byte {
	t.Helper()
	entries := []tabs.DesktopEntry{{Name: "1Password", GenericName: "Password Manager", Exec: "password"}}
	for i := 1; i < 15; i++ {
		entries = append(entries, tabs.DesktopEntry{Name: fmt.Sprintf("Application %02d", i), Exec: fmt.Sprintf("app-%d", i)})
	}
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
	runtime.RegisterComponents(framework)
	keys := []uint32{0}
	for i := 0; i < 14; i++ {
		keys = append(keys, components.KeySymArrowDown)
	}
	keys = append(keys, 'z', components.KeySymBackSpace, components.KeySymTab, components.KeySymISOLeftTab)
	frames := make([][]byte, 0, len(keys))
	for _, key := range keys {
		if key != 0 {
			if err := framework.HandleKey(key); err != nil {
				t.Fatal(err)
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
		var encoded bytes.Buffer
		if err := png.Encode(&encoded, frame); err != nil {
			t.Fatal(err)
		}
		frames = append(frames, encoded.Bytes())
	}
	return frames
}
