//go:build integration

package integration

import (
	"bytes"
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"my_bar/internal/bar"
	"my_bar/internal/config"

	_ "my_bar/internal/bar_components/battery"
	_ "my_bar/internal/bar_components/cpu"
	_ "my_bar/internal/bar_components/datetime"
	_ "my_bar/internal/bar_components/disk"
	_ "my_bar/internal/bar_components/ram"
	_ "my_bar/internal/bar_components/space"
	_ "my_bar/internal/bar_components/traybar"
	_ "my_bar/internal/bar_components/workspace"
)

func TestDebugRender_ShowsModuleIntegrations(t *testing.T) {
	cfg, err := config.LoadConfig("/mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/my_bar/config/default.toml")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	b := bar.New(cfg, false, true)

	ctx := context.Background()
	if err := b.Start(ctx); err != nil {
		t.Fatalf("bar start failed: %v", err)
	}
	defer b.Stop()

	output := captureStdout(func() error {
		return b.RunDebugRender(ctx)
	})

	t.Logf("Debug render output:\n%s", output)

	expectedModules := []string{"workspace", "group"}
	for _, mod := range expectedModules {
		if !strings.Contains(output, "module="+mod) {
			t.Errorf("expected module %q in debug output", mod)
		}
	}

	layoutRE := regexp.MustCompile(`module=(\S+) x=(\d+) y=(\d+) w=(\d+) h=(\d+) flex=(\d+)`)
	matches := layoutRE.FindAllStringSubmatch(output, -1)

	if len(matches) < 2 {
		t.Errorf("expected at least 2 layout units (workspace + group), got %d", len(matches))
	}

	for _, m := range matches {
		if len(m) != 7 {
			continue
		}
		name, x, y, w, h, flex := m[1], m[2], m[3], m[4], m[5], m[6]
		t.Logf("module=%s x=%s y=%s w=%s h=%s flex=%s", name, x, y, w, h, flex)

		if x == "0" && y == "0" && w == "0" {
			t.Errorf("module %s has invalid layout: x=%s y=%s w=%s", name, x, y, w)
		}
	}
}

func TestDebugRender_LayoutCustomizable(t *testing.T) {
	cfg, err := config.LoadConfig("/mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/my_bar/config/default.toml")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	b1 := bar.New(cfg, false, true)
	ctx := context.Background()
	if err := b1.Start(ctx); err != nil {
		t.Fatalf("bar start failed: %v", err)
	}
	defer b1.Stop()

	output1 := captureStdout(func() error {
		return b1.RunDebugRender(ctx)
	})

	heightRE := regexp.MustCompile(`module=(\S+) x=(\d+) y=(\d+) w=(\d+) h=(\d+) flex=(\d+)`)
	matches1 := heightRE.FindAllStringSubmatch(output1, -1)
	if len(matches1) == 0 {
		t.Fatal("no layout units found in output1")
	}
	height1 := matches1[0][5]

	cfg2, err := config.LoadConfig("/mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/my_bar/config/default.toml")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	cfg2.Bar.Height = 40

	b2 := bar.New(cfg2, false, true)
	if err := b2.Start(ctx); err != nil {
		t.Fatalf("bar start failed: %v", err)
	}
	defer b2.Stop()

	output2 := captureStdout(func() error {
		return b2.RunDebugRender(ctx)
	})

	matches2 := heightRE.FindAllStringSubmatch(output2, -1)
	if len(matches2) == 0 {
		t.Fatal("no layout units found in output2")
	}
	height2 := matches2[0][5]

	if height1 == height2 {
		t.Errorf("expected different heights (30 vs 40), got both %s", height1)
	}
}

func captureStdout(fn func() error) string {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	done := make(chan error, 1)
	var buf bytes.Buffer
	go func() {
		_, err := buf.ReadFrom(r)
		done <- err
	}()

	err := fn()
	w.Close()
	os.Stdout = oldStdout

	<-done
	if err != nil {
		return buf.String()
	}
	return buf.String()
}
