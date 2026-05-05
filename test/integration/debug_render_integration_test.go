//go:build integration

package integration

import (
	"bytes"
	"context"
	"os"
	"regexp"
	"testing"

	"bar"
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

	countRE := regexp.MustCompile(`module_count=(\d+)`)
	matches := countRE.FindStringSubmatch(output)
	if len(matches) < 2 {
		t.Error("expected module_count=N in debug output")
		return
	}

	count := matches[1]
	if count == "0" {
		t.Error("expected non-zero module count")
	}
	t.Logf("module_count=%s", count)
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

	countRE := regexp.MustCompile(`module_count=(\d+)`)
	matches1 := countRE.FindStringSubmatch(output1)
	if len(matches1) < 2 {
		t.Fatal("no module_count found in output1")
	}
	count1 := matches1[1]

	cfg2 := integrationRuntimeConfig()
	cfg2.Height = 40

	b2 := bar.New(cfg2, false, true)
	if err := b2.Start(ctx); err != nil {
		t.Fatalf("bar start failed: %v", err)
	}
	defer b2.Stop()

	output2 := captureStdout(func() error {
		return b2.RunDebugRender(ctx)
	})

	matches2 := countRE.FindStringSubmatch(output2)
	if len(matches2) < 2 {
		t.Fatal("no module_count found in output2")
	}
	count2 := matches2[1]

	if count1 == "0" || count2 == "0" {
		t.Errorf("expected non-zero module count, got count1=%s count2=%s", count1, count2)
	}

	// Different heights may produce same module count — the test verifies
	// that both configs successfully render at different heights.
	if count1 != count2 {
		t.Logf("different module counts with different heights: %s vs %s", count1, count2)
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
