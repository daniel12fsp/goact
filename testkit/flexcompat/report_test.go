package flexcompat

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Report generation from the real manifest
// ---------------------------------------------------------------------------

func TestGenerateReport_FromRealManifest(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	r, err := GenerateReport(m)
	if err != nil {
		t.Fatalf("GenerateReport failed: %v", err)
	}

	// Verify basic structure.
	if r.TotalFixtures != len(m.Fixtures) {
		t.Errorf("TotalFixtures = %d, want %d", r.TotalFixtures, len(m.Fixtures))
	}

	if r.SupportedCount+r.KnownFailureCount != r.TotalFixtures {
		t.Errorf("supported (%d) + known-failure (%d) != total (%d)",
			r.SupportedCount, r.KnownFailureCount, r.TotalFixtures)
	}

	// Must be content-box preview with border-box rejected.
	if !r.IsContentBoxPreview {
		t.Error("expected IsContentBoxPreview = true")
	}
	if !r.BorderBoxRejected {
		t.Error("expected BorderBoxRejected = true")
	}

	// Must have at least one known failure (manifest has 3 known-failure entries).
	if r.KnownFailureCount == 0 {
		t.Error("expected at least one known failure in report")
	}

	// Known failures must have metadata.
	for _, kf := range r.KnownFailures {
		if kf.Reason == "" {
			t.Errorf("known failure %q has empty reason", kf.ID)
		}
		if kf.RemovalCondition == "" {
			t.Errorf("known failure %q has empty removalCondition", kf.ID)
		}
	}
}

func TestGenerateReport_StringContainsPreviewLabel(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}
	r, err := GenerateReport(m)
	if err != nil {
		t.Fatalf("GenerateReport failed: %v", err)
	}

	s := r.String()
	if !strings.Contains(s, "Content-Box Compatibility Preview") {
		t.Error("report string must contain 'Content-Box Compatibility Preview'")
	}
	if !strings.Contains(s, "explicitly rejected") {
		t.Error("report string must mention border-box is rejected")
	}
	if !strings.Contains(s, "Full CSS Flexbox parity") {
		t.Error("report string must clarify full parity is not claimed")
	}
}

// ---------------------------------------------------------------------------
// Edge cases: invalid inputs
// ---------------------------------------------------------------------------

func TestGenerateReport_NilManifest(t *testing.T) {
	_, err := GenerateReport(nil)
	if err == nil {
		t.Fatal("expected error for nil manifest, got nil")
	}
	if !strings.Contains(err.Error(), "manifest is nil") {
		t.Errorf("error must mention nil manifest, got: %v", err)
	}
}

func TestGenerateReport_EmptyFixtures(t *testing.T) {
	m := &Manifest{Version: 1}
	r, err := GenerateReport(m)
	if err != nil {
		t.Fatalf("GenerateReport failed on empty fixtures: %v", err)
	}
	if r.TotalFixtures != 0 {
		t.Errorf("TotalFixtures = %d, want 0", r.TotalFixtures)
	}
	if r.SupportedCount != 0 {
		t.Errorf("SupportedCount = %d, want 0", r.SupportedCount)
	}
	if r.KnownFailureCount != 0 {
		t.Errorf("KnownFailureCount = %d, want 0", r.KnownFailureCount)
	}
	if !r.IsContentBoxPreview {
		t.Error("expected IsContentBoxPreview = true for empty report")
	}
}

func TestGenerateReport_SupportedFixtureMissingExpectedRects(t *testing.T) {
	m := &Manifest{
		Version: 1,
		Fixtures: []FixtureEntry{
			{
				ID:         "missing-rects",
				Source:     "local:t",
				Status:     StatusSupported,
				Viewport:   Viewport{Width: 100, Height: 100},
				Tree:       []byte(`{}`),
				GoldenPath: "test.png",
				X11Parity:  true,
			},
		},
	}
	_, err := GenerateReport(m)
	if err == nil {
		t.Fatal("expected error for supported fixture missing expectedRects, got nil")
	}
	if !strings.Contains(err.Error(), "missing-rects") {
		t.Errorf("error must contain fixture ID, got: %v", err)
	}
	if !strings.Contains(err.Error(), "expectedRects") {
		t.Errorf("error must mention expectedRects, got: %v", err)
	}
}

func TestGenerateReport_SupportedFixtureMissingGoldenPath(t *testing.T) {
	m := &Manifest{
		Version: 1,
		Fixtures: []FixtureEntry{
			{
				ID:            "no-golden",
				Source:        "local:t",
				Status:        StatusSupported,
				Viewport:      Viewport{Width: 100, Height: 100},
				Tree:          []byte(`{}`),
				ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
				X11Parity:     true,
			},
		},
	}
	_, err := GenerateReport(m)
	if err == nil {
		t.Fatal("expected error for supported fixture missing goldenPath, got nil")
	}
	if !strings.Contains(err.Error(), "no-golden") {
		t.Errorf("error must contain fixture ID, got: %v", err)
	}
}

func TestGenerateReport_KnownFailureMissingMetadata(t *testing.T) {
	m := &Manifest{
		Version: 1,
		Fixtures: []FixtureEntry{
			{
				ID:       "kf-no-meta",
				Source:   "local:t",
				Status:   StatusKnownFailure,
				Viewport: Viewport{Width: 100, Height: 100},
				Tree:     []byte(`{}`),
			},
		},
	}
	_, err := GenerateReport(m)
	if err == nil {
		t.Fatal("expected error for known-failure fixture missing metadata, got nil")
	}
	if !strings.Contains(err.Error(), "kf-no-meta") {
		t.Errorf("error must contain fixture ID, got: %v", err)
	}
}

func TestGenerateReport_UnknownStatus(t *testing.T) {
	m := &Manifest{
		Version: 1,
		Fixtures: []FixtureEntry{
			{
				ID:       "weird-status",
				Source:   "local:t",
				Status:   "unknown",
				Viewport: Viewport{Width: 100, Height: 100},
				Tree:     []byte(`{}`),
			},
		},
	}
	_, err := GenerateReport(m)
	if err == nil {
		t.Fatal("expected error for unknown fixture status, got nil")
	}
	if !strings.Contains(err.Error(), "weird-status") {
		t.Errorf("error must contain fixture ID, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Known failures appear in report
// ---------------------------------------------------------------------------

func TestGenerateReport_KnownFailuresListed(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	r, err := GenerateReport(m)
	if err != nil {
		t.Fatalf("GenerateReport failed: %v", err)
	}

	// Collect fixture IDs from manifest that are known-failure.
	wantIDs := make(map[string]bool)
	for _, fx := range m.Fixtures {
		if fx.Status == StatusKnownFailure {
			wantIDs[fx.ID] = true
		}
	}

	if len(wantIDs) == 0 {
		t.Fatal("expected known-failure fixtures in manifest")
	}

	gotIDs := make(map[string]bool)
	for _, kf := range r.KnownFailures {
		if wantIDs[kf.ID] {
			gotIDs[kf.ID] = true
		} else {
			t.Errorf("unexpected known failure in report: %q", kf.ID)
		}
	}

	for id := range wantIDs {
		if !gotIDs[id] {
			t.Errorf("known failure %q missing from report", id)
		}
	}
}

func TestGenerateReport_StringContainsKnownFailures(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	r, err := GenerateReport(m)
	if err != nil {
		t.Fatalf("GenerateReport failed: %v", err)
	}

	s := r.String()
	// All known-failure IDs must appear in the string output.
	for _, kf := range r.KnownFailures {
		if !strings.Contains(s, kf.ID) {
			t.Errorf("report string must mention known-failure fixture %q", kf.ID)
		}
		if !strings.Contains(s, kf.Reason) {
			t.Errorf("report string must mention reason for %q", kf.ID)
		}
	}
}

func TestGenerateReport_SupportedIDsListed(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	r, err := GenerateReport(m)
	if err != nil {
		t.Fatalf("GenerateReport failed: %v", err)
	}

	// All supported fixture IDs must be in the SupportedIDs list.
	for _, fx := range m.Fixtures {
		if fx.Status != StatusSupported {
			continue
		}
		found := false
		for _, id := range r.SupportedIDs {
			if id == fx.ID {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("supported fixture %q missing from SupportedIDs", fx.ID)
		}
	}
}

// ---------------------------------------------------------------------------
// Deterministic expectations — no random, time-dependent, or system-font
// assertions.
// ---------------------------------------------------------------------------

func TestGenerateReport_Deterministic(t *testing.T) {
	// Run twice — must produce identical results.
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	r1, err := GenerateReport(m)
	if err != nil {
		t.Fatalf("first GenerateReport failed: %v", err)
	}
	r2, err := GenerateReport(m)
	if err != nil {
		t.Fatalf("second GenerateReport failed: %v", err)
	}

	if r1.TotalFixtures != r2.TotalFixtures {
		t.Errorf("TotalFixtures changed: %d vs %d", r1.TotalFixtures, r2.TotalFixtures)
	}
	if r1.SupportedCount != r2.SupportedCount {
		t.Errorf("SupportedCount changed: %d vs %d", r1.SupportedCount, r2.SupportedCount)
	}
	if r1.KnownFailureCount != r2.KnownFailureCount {
		t.Errorf("KnownFailureCount changed: %d vs %d", r1.KnownFailureCount, r2.KnownFailureCount)
	}

	s1 := r1.String()
	s2 := r2.String()
	if s1 != s2 {
		t.Error("report String() is not deterministic between runs")
	}
}
