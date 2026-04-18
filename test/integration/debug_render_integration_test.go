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
)

func TestDebugRender_ShowsModuleIntegrations(t *testing.T) {
	cfg := integrationRuntimeConfig()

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
	cfg := integrationRuntimeConfig()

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

	cfg2 := integrationRuntimeConfig()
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
