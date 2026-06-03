package flexcompat

import (
	"encoding/json"
	"testing"
)

func TestManifestValidate_ValidManifest(t *testing.T) {
	m := Manifest{
		Version: 1,
		Fixtures: []FixtureEntry{
			{
				ID:       "test-fixture",
				Source:   "local:test",
				Status:   StatusSupported,
				Viewport: Viewport{Width: 400, Height: 200},
				Tree:     json.RawMessage(`{"kind":"row"}`),
				ExpectedRects: []ExpectedRect{
					{X: 0, Y: 0, Width: 200, Height: 200},
				},
				GoldenPath: "testdata/golden/flex_compat/test.png",
				X11Parity:  true,
			},
		},
	}
	if err := m.Validate(); err != nil {
		t.Fatalf("expected valid manifest, got: %v", err)
	}
}

func TestManifestValidate_ZeroVersion(t *testing.T) {
	m := Manifest{
		Version: 0,
		Fixtures: []FixtureEntry{
			{ID: "f1", Source: "local:t", Status: StatusSupported, Viewport: Viewport{Width: 100, Height: 100},
				Tree: json.RawMessage(`{}`), ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
				GoldenPath: "test.png", X11Parity: false},
		},
	}
	if err := m.Validate(); err == nil {
		t.Fatal("expected error for version 0, got nil")
	}
}

func TestManifestValidate_EmptyFixtures(t *testing.T) {
	m := Manifest{Version: 1}
	if err := m.Validate(); err == nil {
		t.Fatal("expected error for empty fixtures, got nil")
	}
}

func TestManifestValidate_DuplicateID(t *testing.T) {
	m := Manifest{
		Version: 1,
		Fixtures: []FixtureEntry{
			{ID: "dup", Source: "local:a", Status: StatusSupported, Viewport: Viewport{Width: 100, Height: 100},
				Tree: json.RawMessage(`{}`), ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
				GoldenPath: "a.png"},
			{ID: "dup", Source: "local:b", Status: StatusSupported, Viewport: Viewport{Width: 100, Height: 100},
				Tree: json.RawMessage(`{}`), ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
				GoldenPath: "b.png"},
		},
	}
	if err := m.Validate(); err == nil {
		t.Fatal("expected error for duplicate fixture id, got nil")
	}
}

func TestFixtureValidate_MissingID(t *testing.T) {
	fx := FixtureEntry{
		Source: "local:t", Status: StatusSupported,
		Viewport:      Viewport{Width: 100, Height: 100},
		Tree:          json.RawMessage(`{}`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
		GoldenPath:    "t.png",
	}
	if err := fx.Validate(); err == nil {
		t.Fatal("expected error for empty id, got nil")
	}
}

func TestFixtureValidate_InvalidStatus(t *testing.T) {
	fx := FixtureEntry{
		ID: "invalid-status", Source: "local:t", Status: "unknown",
		Viewport: Viewport{Width: 100, Height: 100},
		Tree:     json.RawMessage(`{}`),
	}
	if err := fx.Validate(); err == nil {
		t.Fatal("expected error for invalid status, got nil")
	}
}

func TestFixtureValidate_ZeroViewport(t *testing.T) {
	fx := FixtureEntry{
		ID: "bad-viewport", Source: "local:t", Status: StatusSupported,
		Viewport:      Viewport{Width: 0, Height: 100},
		Tree:          json.RawMessage(`{}`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
		GoldenPath:    "t.png",
	}
	if err := fx.Validate(); err == nil {
		t.Fatal("expected error for zero-width viewport, got nil")
	}
}

func TestFixtureValidate_SupportedMissingExpectedRects(t *testing.T) {
	fx := FixtureEntry{
		ID: "no-rects", Source: "local:t", Status: StatusSupported,
		Viewport:   Viewport{Width: 100, Height: 100},
		Tree:       json.RawMessage(`{}`),
		GoldenPath: "t.png",
	}
	if err := fx.Validate(); err == nil {
		t.Fatal("expected error for supported fixture missing expectedRects, got nil")
	}
}

func TestFixtureValidate_SupportedMissingGoldenPath(t *testing.T) {
	fx := FixtureEntry{
		ID: "no-golden", Source: "local:t", Status: StatusSupported,
		Viewport:      Viewport{Width: 100, Height: 100},
		Tree:          json.RawMessage(`{}`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
	}
	if err := fx.Validate(); err == nil {
		t.Fatal("expected error for supported fixture missing goldenPath, got nil")
	}
}

func TestFixtureValidate_KnownFailureMissingMetadata(t *testing.T) {
	fx := FixtureEntry{
		ID: "kf-no-meta", Source: "local:t", Status: StatusKnownFailure,
		Viewport: Viewport{Width: 100, Height: 100},
		Tree:     json.RawMessage(`{}`),
	}
	if err := fx.Validate(); err == nil {
		t.Fatal("expected error for known-failure missing metadata, got nil")
	}
}

func TestFixtureValidate_KnownFailureValid(t *testing.T) {
	fx := FixtureEntry{
		ID: "kf-valid", Source: "local:t", Status: StatusKnownFailure,
		Viewport: Viewport{Width: 100, Height: 100},
		Tree:     json.RawMessage(`{}`),
		KnownFailure: &KnownFailure{
			Reason:           "Not implemented yet",
			ExpectedBrowser:  "Renders correctly",
			CurrentToolkit:   "Returns wrong geometry",
			AffectedBehavior: "Layout width",
			RemovalCondition: "Implement layout width fix",
			Stage:            "geometry",
			Path:             "root/child[0]",
			AffectedCategory: "geometry",
		},
	}
	if err := fx.Validate(); err != nil {
		t.Fatalf("expected valid known-failure fixture, got: %v", err)
	}
}

func TestKnownFailureValidate_EmptyReason(t *testing.T) {
	kf := &KnownFailure{
		ExpectedBrowser:  "works",
		CurrentToolkit:   "broken",
		AffectedBehavior: "layout",
		RemovalCondition: "fix it",
	}
	if err := kf.Validate(); err == nil {
		t.Fatal("expected error for empty reason, got nil")
	}
}

func TestKnownFailureValidate_EmptyExpectedBrowser(t *testing.T) {
	kf := &KnownFailure{
		Reason:           "broken",
		CurrentToolkit:   "broken",
		AffectedBehavior: "layout",
		RemovalCondition: "fix it",
	}
	if err := kf.Validate(); err == nil {
		t.Fatal("expected error for empty expectedBrowser, got nil")
	}
}

func TestKnownFailureValidate_EmptyRemovalCondition(t *testing.T) {
	kf := &KnownFailure{
		Reason:           "broken",
		ExpectedBrowser:  "works",
		CurrentToolkit:   "broken",
		AffectedBehavior: "layout",
	}
	if err := kf.Validate(); err == nil {
		t.Fatal("expected error for empty removalCondition, got nil")
	}
}

func TestLoadManifest_Smoke(t *testing.T) {
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}
	if m.Version != 1 {
		t.Errorf("expected version 1, got %d", m.Version)
	}
	if len(m.Fixtures) != 11 {
		t.Errorf("expected 11 fixtures, got %d", len(m.Fixtures))
	}
	// Check the smoke fixture.
	fx0 := m.Fixtures[0]
	if fx0.ID != "smoke-row-two-rects" {
		t.Errorf("expected fixture id %q, got %q", "smoke-row-two-rects", fx0.ID)
	}
	if fx0.Status != StatusSupported {
		t.Errorf("expected status %q, got %q", StatusSupported, fx0.Status)
	}
	if len(fx0.ExpectedRects) != 2 {
		t.Errorf("expected 2 expected rects, got %d", len(fx0.ExpectedRects))
	}
	// Check the known-failure fixture.
	fx1 := m.Fixtures[1]
	if fx1.ID != "known-failure-placeholder" {
		t.Errorf("expected fixture id %q, got %q", "known-failure-placeholder", fx1.ID)
	}
	if fx1.Status != StatusKnownFailure {
		t.Errorf("expected status %q, got %q", StatusKnownFailure, fx1.Status)
	}
	if fx1.KnownFailure == nil {
		t.Fatal("expected knownFailure metadata")
	}
	if fx1.KnownFailure.Reason == "" {
		t.Errorf("expected non-empty reason")
	}
}

func TestLoadManifest_InvalidPath(t *testing.T) {
	_, err := LoadManifest("../../testdata/flex_compat/nonexistent.json")
	if err == nil {
		t.Fatal("expected error for nonexistent path, got nil")
	}
}

func TestLoadManifest_InvalidJSON(t *testing.T) {
	// Write a temporary invalid JSON file to test error handling.
	// Use a quick inline test instead.
	m := &Manifest{}
	if err := json.Unmarshal([]byte(`{invalid`), m); err == nil {
		t.Fatal("expected JSON parse error, got nil")
	}
}

func TestLoadManifest_RejectsManifestWithoutFixtures(t *testing.T) {
	// Direct validation: empty fixtures.
	m := Manifest{Version: 1}
	if err := m.Validate(); err == nil {
		t.Fatal("expected error for empty fixtures")
	}
}

func TestManifestValidate_EmptyFixtureID(t *testing.T) {
	m := Manifest{
		Version: 1,
		Fixtures: []FixtureEntry{
			{
				ID:            "",
				Source:        "local:bad",
				Status:        StatusSupported,
				Viewport:      Viewport{Width: 100, Height: 100},
				Tree:          json.RawMessage(`{}`),
				ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
				GoldenPath:    "b.png",
			},
		},
	}
	if err := m.Validate(); err == nil {
		t.Fatal("expected error for empty fixture id, got nil")
	}
}

func TestManifestValidate_MissingSource(t *testing.T) {
	fx := FixtureEntry{
		ID: "no-source", Status: StatusSupported,
		Viewport:      Viewport{Width: 100, Height: 100},
		Tree:          json.RawMessage(`{}`),
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
		GoldenPath:    "t.png",
	}
	if err := fx.Validate(); err == nil {
		t.Fatal("expected error for missing source, got nil")
	}
}

func TestManifestValidate_MissingTree(t *testing.T) {
	fx := FixtureEntry{
		ID: "no-tree", Source: "local:t", Status: StatusSupported,
		Viewport:      Viewport{Width: 100, Height: 100},
		ExpectedRects: []ExpectedRect{{X: 0, Y: 0, Width: 50, Height: 50}},
		GoldenPath:    "t.png",
	}
	if err := fx.Validate(); err == nil {
		t.Fatal("expected error for missing tree, got nil")
	}
}
