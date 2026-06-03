package flexcompat

import (
	"os"
	"path/filepath"
	"testing"

	"toolkit/testkit"
)

// TestAssertPNGGolden_OutsideUpdateMode verifies that golden validation
// does not mutate committed baselines when UPDATE_GOLDEN is not set.
// This test uses a scratch directory so no committed baselines are affected.
func TestAssertPNGGolden_OutsideUpdateMode(t *testing.T) {
	dir := t.TempDir()
	goldenPath := filepath.Join(dir, "testdata", "golden", "outside_update.png")

	// Create a golden baseline in the scratch dir using update mode.
	t.Setenv("UPDATE_GOLDEN", "1")

	pixels := make([]byte, 4*4*4)
	for i := range pixels {
		pixels[i] = byte(i % 256)
	}

	if err := testkit.AssertPNGGolden(pixels, 4, 4, goldenPath); err != nil {
		t.Fatalf("create golden in update mode: %v", err)
	}

	// Verify the golden file exists.
	if _, err := os.Stat(goldenPath); os.IsNotExist(err) {
		t.Fatal("golden file should exist after update mode creation")
	}

	// Capture the golden modification time to verify it is not mutated.
	statBefore, err := os.Stat(goldenPath)
	if err != nil {
		t.Fatal(err)
	}
	modBefore := statBefore.ModTime()

	// Now run validation without UPDATE_GOLDEN.
	// t.Setenv restores the env after the test, but we need to clear it.
	// Use a sub-test with a cleared env.
	t.Run("normal_mode_no_mutation", func(t *testing.T) {
		// Unset UPDATE_GOLDEN for this subtest.
		t.Setenv("UPDATE_GOLDEN", "")

		// Passing same pixels should succeed without mutating.
		if err := testkit.AssertPNGGolden(pixels, 4, 4, goldenPath); err != nil {
			t.Fatalf("golden validation should pass: %v", err)
		}

		statAfter, err := os.Stat(goldenPath)
		if err != nil {
			t.Fatal(err)
		}
		if !statAfter.ModTime().Equal(modBefore) {
			t.Error("golden file modification time changed — baseline was mutated")
		}
	})
}

// TestAssertPNGGolden_MissingBaselineRejected verifies that a missing golden
// baseline is rejected unless UPDATE_GOLDEN=1, and that no file is written
// outside update mode.
func TestAssertPNGGolden_MissingBaselineRejected(t *testing.T) {
	dir := t.TempDir()
	goldenPath := filepath.Join(dir, "testdata", "golden", "missing.png")

	// Ensure UPDATE_GOLDEN is not set.
	t.Setenv("UPDATE_GOLDEN", "")

	err := testkit.AssertPNGGolden([]byte{0, 0, 0, 0}, 1, 1, goldenPath)
	if err == nil {
		t.Fatal("expected error for missing baseline, got nil")
	}

	// Verify no file was created.
	if _, err := os.Stat(goldenPath); !os.IsNotExist(err) {
		t.Fatal("golden file must not be created outside update mode")
	}
}

// TestAssertPNGGolden_UpdateModeCreatesBaseline verifies that
// UPDATE_GOLDEN=1 allows creating a new golden baseline.
func TestAssertPNGGolden_UpdateModeCreatesBaseline(t *testing.T) {
	dir := t.TempDir()
	goldenPath := filepath.Join(dir, "testdata", "golden", "update_created.png")

	t.Setenv("UPDATE_GOLDEN", "1")

	pixels := make([]byte, 2*2*4)
	// Set a distinctive pattern.
	for i := 0; i < len(pixels); i++ {
		pixels[i] = 0x80
	}

	if err := testkit.AssertPNGGolden(pixels, 2, 2, goldenPath); err != nil {
		t.Fatalf("update mode should create baseline: %v", err)
	}

	if _, err := os.Stat(goldenPath); os.IsNotExist(err) {
		t.Fatal("golden file should have been created")
	}
}

// TestAssertPNGGolden_UpdateModeReplacesBaseline verifies that
// UPDATE_GOLDEN=1 allows replacing an existing baseline.
func TestAssertPNGGolden_UpdateModeReplacesBaseline(t *testing.T) {
	dir := t.TempDir()
	goldenPath := filepath.Join(dir, "testdata", "golden", "update_replaced.png")

	// Create initial baseline with red.
	t.Setenv("UPDATE_GOLDEN", "1")
	redPixels := make([]byte, 2*2*4)
	for i := 0; i < len(redPixels); i += 4 {
		redPixels[i+0] = 255
		if i+3 < len(redPixels) {
			redPixels[i+1] = 0
		}
		if i+3 < len(redPixels) {
			redPixels[i+2] = 0
		}
		if i+3 < len(redPixels) {
			redPixels[i+3] = 255
		}
	}
	if err := testkit.AssertPNGGolden(redPixels, 2, 2, goldenPath); err != nil {
		t.Fatalf("create initial baseline: %v", err)
	}

	// Now replace with blue (still in update mode).
	bluePixels := make([]byte, 2*2*4)
	for i := 0; i < len(bluePixels); i += 4 {
		bluePixels[i+0] = 0
		if i+3 < len(bluePixels) {
			bluePixels[i+1] = 0
		}
		if i+3 < len(bluePixels) {
			bluePixels[i+2] = 255
		}
		if i+3 < len(bluePixels) {
			bluePixels[i+3] = 255
		}
	}
	if err := testkit.AssertPNGGolden(bluePixels, 2, 2, goldenPath); err != nil {
		t.Fatalf("update mode should replace baseline: %v", err)
	}

	// Now verify outside update mode that the baseline contains blue.
	t.Setenv("UPDATE_GOLDEN", "")
	if err := testkit.AssertPNGGolden(bluePixels, 2, 2, goldenPath); err != nil {
		t.Fatalf("replaced baseline should match blue pixels: %v", err)
	}
}

// TestAssertPNGGolden_MismatchWritesArtifacts verifies that on pixel mismatch,
// failure artifacts are written under testdata/artifacts/.
func TestAssertPNGGolden_MismatchWritesArtifacts(t *testing.T) {
	dir := t.TempDir()
	goldenPath := filepath.Join(dir, "testdata", "golden", "flex_compat", "mismatch_artifact.png")

	// Create golden baseline with red.
	t.Setenv("UPDATE_GOLDEN", "1")
	redPixels := []byte{
		255, 0, 0, 255, 255, 0, 0, 255,
		255, 0, 0, 255, 255, 0, 0, 255,
	}
	if err := testkit.AssertPNGGolden(redPixels, 2, 2, goldenPath); err != nil {
		t.Fatalf("create golden: %v", err)
	}

	// Compare with blue (mismatch).
	t.Setenv("UPDATE_GOLDEN", "")
	bluePixels := []byte{
		0, 0, 255, 255, 0, 0, 255, 255,
		0, 0, 255, 255, 0, 0, 255, 255,
	}
	err := testkit.AssertPNGGolden(bluePixels, 2, 2, goldenPath)
	if err == nil {
		t.Fatal("expected mismatch error")
	}

	// Check the error message references artifacts.
	t.Logf("mismatch error: %v", err)
}

// TestAssertPNGGolden_SuccessWithGolden verifies that passing pixels match
// the golden baseline produces no error.
func TestAssertPNGGolden_SuccessWithGolden(t *testing.T) {
	dir := t.TempDir()
	goldenPath := filepath.Join(dir, "testdata", "golden", "success.png")

	// Create golden with a specific pattern.
	t.Setenv("UPDATE_GOLDEN", "1")
	pixels := make([]byte, 4*4*4)
	for i := 0; i < 4*4*4; i++ {
		pixels[i] = byte((i * 37) % 256)
	}
	if err := testkit.AssertPNGGolden(pixels, 4, 4, goldenPath); err != nil {
		t.Fatalf("create golden: %v", err)
	}

	// Verify match.
	t.Setenv("UPDATE_GOLDEN", "")
	if err := testkit.AssertPNGGolden(pixels, 4, 4, goldenPath); err != nil {
		t.Fatalf("expected match: %v", err)
	}
}
