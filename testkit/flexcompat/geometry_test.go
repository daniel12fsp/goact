package flexcompat

import (
	"testing"
)

// canonicalFixtureIDs lists the canonical geometry fixtures that must exist
// in the manifest with supported status and explicit expected rects.
var canonicalFixtureIDs = []string{
	"canonical-two-column",
	"canonical-4x4-grid",
	"canonical-horizontal-center",
	"canonical-vertical-center",
	"canonical-both-axis-center",
	"canonical-order",
	"canonical-baseline",
}

func TestCanonicalFixtures_AllPresent(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	// Build a lookup map.
	byID := make(map[string]FixtureEntry, len(m.Fixtures))
	for _, fx := range m.Fixtures {
		byID[fx.ID] = fx
	}

	for _, wantID := range canonicalFixtureIDs {
		fx, ok := byID[wantID]
		if !ok {
			t.Errorf("missing canonical fixture %q in manifest", wantID)
			continue
		}
		if fx.Status != StatusSupported {
			t.Errorf("fixture %q: expected status %q, got %q", wantID, StatusSupported, fx.Status)
		}
		if len(fx.ExpectedRects) == 0 {
			t.Errorf("fixture %q: supported fixture must have non-empty expectedRects", wantID)
		}
		if fx.GoldenPath == "" {
			t.Errorf("fixture %q: supported fixture must have goldenPath", wantID)
		}
		if !fx.X11Parity {
			t.Errorf("fixture %q: canonical fixture must have x11Parity=true", wantID)
		}
	}
}

func TestCanonicalTwoColumn_CanonicalFloorRects(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}
	fx := findFixture(m, "canonical-two-column")
	if fx == nil {
		t.Fatal("fixture canonical-two-column not found")
	}

	expected := []ExpectedRect{
		{X: 0, Y: 0, Width: 200, Height: 200, Label: "child-0"},
		{X: 200, Y: 0, Width: 200, Height: 200, Label: "child-1"},
	}
	assertExpectedRects(t, fx.ExpectedRects, expected)
}

func TestCanonical4x4Grid_CanonicalFloorRects(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}
	fx := findFixture(m, "canonical-4x4-grid")
	if fx == nil {
		t.Fatal("fixture canonical-4x4-grid not found")
	}

	expected := make([]ExpectedRect, 0, 16)
	for row := 0; row < 4; row++ {
		for col := 0; col < 4; col++ {
			x := col * 100
			y := row * 100
			label := ""
			expected = append(expected, ExpectedRect{X: x, Y: y, Width: 100, Height: 100, Label: label})
		}
	}
	assertExpectedRects(t, fx.ExpectedRects, expected)
}

func TestCanonicalHorizontalCenter_CanonicalFloorRects(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}
	fx := findFixture(m, "canonical-horizontal-center")
	if fx == nil {
		t.Fatal("fixture canonical-horizontal-center not found")
	}

	expected := []ExpectedRect{
		{X: 150, Y: 0, Width: 100, Height: 200, Label: "centered-child"},
	}
	assertExpectedRects(t, fx.ExpectedRects, expected)
}

func TestCanonicalVerticalCenter_CanonicalFloorRects(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}
	fx := findFixture(m, "canonical-vertical-center")
	if fx == nil {
		t.Fatal("fixture canonical-vertical-center not found")
	}

	expected := []ExpectedRect{
		{X: 0, Y: 50, Width: 200, Height: 100, Label: "vertically-centered"},
	}
	assertExpectedRects(t, fx.ExpectedRects, expected)
}

func TestCanonicalOrder_CanonicalFloorRects(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}
	fx := findFixture(m, "canonical-order")
	if fx == nil {
		t.Fatal("fixture canonical-order not found")
	}

	// Source children: [order 3 at X=200, order 1 at X=0, order 2 at X=100]
	// All 100x100 centered vertically in 200px container => Y=50.
	expected := []ExpectedRect{
		{X: 200, Y: 50, Width: 100, Height: 100, Label: "child-0"},
		{X: 0, Y: 50, Width: 100, Height: 100, Label: "child-1"},
		{X: 100, Y: 50, Width: 100, Height: 100, Label: "child-2"},
	}
	assertExpectedRects(t, fx.ExpectedRects, expected)
}

func TestCanonicalBaseline_CanonicalFloorRects(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}
	fx := findFixture(m, "canonical-baseline")
	if fx == nil {
		t.Fatal("fixture canonical-baseline not found")
	}

	// 400x200 row, alignItems:baseline.
	// Source child 0: 100x80. Source child 1: 100x120.
	// Without IntrinsicMeasurement, baseline offset defaults to crossSize.
	// maxBaselineOffset = max(80, 120) = 120.
	// Child 0 baseline = 80 => crossStart = 120 - 80 = 40.
	// Child 1 baseline = 120 => crossStart = 120 - 120 = 0.
	expected := []ExpectedRect{
		{X: 0, Y: 40, Width: 100, Height: 80, Label: "child-0"},
		{X: 100, Y: 0, Width: 100, Height: 120, Label: "child-1"},
	}
	assertExpectedRects(t, fx.ExpectedRects, expected)
}

func TestCanonicalBothAxisCenter_CanonicalFloorRects(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}
	fx := findFixture(m, "canonical-both-axis-center")
	if fx == nil {
		t.Fatal("fixture canonical-both-axis-center not found")
	}

	expected := []ExpectedRect{
		{X: 150, Y: 50, Width: 100, Height: 100, Label: "both-axis-centered"},
	}
	assertExpectedRects(t, fx.ExpectedRects, expected)
}

func TestCanonicalFixtures_NoBrowserDependency(t *testing.T) {
	// All fixtures are local — no browser, no URLs, no runtime network.
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}
	for _, wantID := range canonicalFixtureIDs {
		fx := findFixture(m, wantID)
		if fx == nil {
			t.Errorf("missing canonical fixture %q", wantID)
			continue
		}
		if fx.Source != "local:canonical" {
			t.Errorf("fixture %q: expected source %q, got %q — must be local, no browser dependency",
				wantID, "local:canonical", fx.Source)
		}
	}
}

func TestCanonicalFixtures_ExpectedRectsAreAllIntegers(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}
	for _, wantID := range canonicalFixtureIDs {
		fx := findFixture(m, wantID)
		if fx == nil {
			continue
		}
		for _, r := range fx.ExpectedRects {
			// All values must be non-negative integers (canonical floor rounding).
			if r.X < 0 || r.Y < 0 || r.Width < 0 || r.Height < 0 {
				t.Errorf("fixture %q: expected rect (%d,%d %dx%d) has negative component",
					wantID, r.X, r.Y, r.Width, r.Height)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func findFixture(m *Manifest, id string) *FixtureEntry {
	for i := range m.Fixtures {
		if m.Fixtures[i].ID == id {
			return &m.Fixtures[i]
		}
	}
	return nil
}

func assertExpectedRects(t *testing.T, actual, expected []ExpectedRect) {
	t.Helper()
	if len(actual) != len(expected) {
		t.Fatalf("expected %d rects, got %d", len(expected), len(actual))
	}
	for i := range expected {
		a := actual[i]
		e := expected[i]
		if a.X != e.X || a.Y != e.Y || a.Width != e.Width || a.Height != e.Height {
			t.Errorf("rect[%d]: got (%d,%d %dx%d), want (%d,%d %dx%d)",
				i, a.X, a.Y, a.Width, a.Height, e.X, e.Y, e.Width, e.Height)
		}
	}
}
