package app_test

import (
	"path/filepath"
	"runtime"
	"testing"

	sampleapp "toolkit/apps/sample/app"
	"toolkit/automation"
	"toolkit/testkit"
)

func pkgDir() string {
	_, f, _, _ := runtime.Caller(0) //nolint:dogsled // test-only helper, non-production
	return filepath.Dir(f)
}

func goldenPath(name string) string {
	return filepath.Join(pkgDir(), "testdata", "golden", name+".png")
}

func TestSampleIntegration_DefaultRender(t *testing.T) {
	h := testkit.NewHarness(640, 480)
	screen := sampleapp.NewSampleScreen()

	err := automation.Snapshot(h, screen, automation.SnapshotOpts{
		Golden: goldenPath("sample_default"),
	})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
}

func TestSampleIntegration_ClickIncrement(t *testing.T) {
	h := testkit.NewHarness(640, 480)
	screen := sampleapp.NewSampleScreen()

	// Find the +1 button and click it.
	el, err := automation.Find(h, screen, automation.ByLabel("+1"))
	if err != nil {
		t.Fatalf("Find +1 button: %v", err)
	}

	if err := el.Click(); err != nil {
		t.Fatalf("Click +1: %v", err)
	}

	err = automation.Snapshot(h, screen, automation.SnapshotOpts{
		Golden: goldenPath("sample_count_1"),
	})
	if err != nil {
		t.Fatalf("Snapshot after increment: %v", err)
	}
}

func TestSampleIntegration_ClickDecrement(t *testing.T) {
	h := testkit.NewHarness(640, 480)
	screen := sampleapp.NewSampleScreen()

	// Find the -1 button and click it.
	el, err := automation.Find(h, screen, automation.ByLabel("-1"))
	if err != nil {
		t.Fatalf("Find -1 button: %v", err)
	}

	if err := el.Click(); err != nil {
		t.Fatalf("Click -1: %v", err)
	}

	err = automation.Snapshot(h, screen, automation.SnapshotOpts{
		Golden: goldenPath("sample_count_minus1"),
	})
	if err != nil {
		t.Fatalf("Snapshot after decrement: %v", err)
	}
}

func TestSampleIntegration_Close(t *testing.T) {
	screen := sampleapp.NewSampleScreen()
	if err := screen.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}
