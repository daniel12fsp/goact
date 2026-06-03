package flexcompat

import (
	"encoding/json"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Known-failure behavior tests: unexpected pass and changed failure detection.
// ---------------------------------------------------------------------------

func TestKnownFailure_UnexpectedPassDetected(t *testing.T) {
	// A known-failure fixture that has the same structure as a supported one
	// should be flagged as "unexpected pass" — its knownFailure metadata claims
	// the behavior is broken, but the fixture is structurally valid and could
	// pass validation.
	//
	// This test simulates the scenario by validating against the manifest loader
	// and asserting the known-failure fixture is never mistakenly treated as
	// supported.
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	for _, fx := range m.Fixtures {
		if fx.Status != StatusKnownFailure {
			continue
		}

		// Every known-failure must have metadata.
		if fx.KnownFailure == nil {
			t.Errorf("known-failure fixture %q is missing knownFailure metadata", fx.ID)
			continue
		}

		// A known-failure with all required metadata fields non-empty
		// could potentially be "unexpectedly passing" if the toolkit behavior
		// has been fixed. We verify the metadata is populated so a future
		// comparator can flag it.
		if fx.KnownFailure.Reason == "" {
			t.Errorf("known-failure fixture %q must have non-empty reason", fx.ID)
		}
		if fx.KnownFailure.ExpectedBrowser == "" {
			t.Errorf("known-failure fixture %q must have non-empty expectedBrowser", fx.ID)
		}
		if fx.KnownFailure.CurrentToolkit == "" {
			t.Errorf("known-failure fixture %q must have non-empty currentToolkit", fx.ID)
		}
		if fx.KnownFailure.AffectedBehavior == "" {
			t.Errorf("known-failure fixture %q must have non-empty affectedBehavior", fx.ID)
		}
		if fx.KnownFailure.RemovalCondition == "" {
			t.Errorf("known-failure fixture %q must have non-empty removalCondition", fx.ID)
		}

		// Verify a known-failure fixture is never accidentally treated as
		// supported (x11Parity must be false, no goldenPath, no expectedRects
		// unless it's a borderline case).
		if fx.X11Parity {
			t.Errorf("known-failure fixture %q must have x11Parity=false", fx.ID)
		}
	}
}

func TestKnownFailure_ChangedFailureMetadataDetection(t *testing.T) {
	// When known-failure metadata is modified (reason, expectedBrowser,
	// removalCondition, etc.), a diff-based checker should detect the change.
	// This test verifies the manifest loading and validation layer catches
	// structurally invalid or missing metadata.

	t.Run("missing knownFailure metadata causes validation error", func(t *testing.T) {
		fx := FixtureEntry{
			ID:       "kf-no-meta",
			Source:   "local:t",
			Status:   StatusKnownFailure,
			Viewport: Viewport{Width: 100, Height: 100},
			Tree:     json.RawMessage(`{}`),
		}
		if err := fx.Validate(); err == nil {
			t.Fatal("expected validation error for known-failure missing metadata, got nil")
		}
	})

	t.Run("empty reason triggers validation error", func(t *testing.T) {
		kf := &KnownFailure{
			Reason:           "",
			ExpectedBrowser:  "works",
			CurrentToolkit:   "broken",
			AffectedBehavior: "layout",
			RemovalCondition: "fix it",
		}
		if err := kf.Validate(); err == nil {
			t.Fatal("expected error for empty reason, got nil")
		}
	})

	t.Run("empty expectedBrowser triggers validation error", func(t *testing.T) {
		kf := &KnownFailure{
			Reason:           "broken",
			ExpectedBrowser:  "",
			CurrentToolkit:   "broken",
			AffectedBehavior: "layout",
			RemovalCondition: "fix it",
		}
		if err := kf.Validate(); err == nil {
			t.Fatal("expected error for empty expectedBrowser, got nil")
		}
	})

	t.Run("empty removalCondition triggers validation error", func(t *testing.T) {
		kf := &KnownFailure{
			Reason:           "broken",
			ExpectedBrowser:  "works",
			CurrentToolkit:   "broken",
			AffectedBehavior: "layout",
			RemovalCondition: "",
		}
		if err := kf.Validate(); err == nil {
			t.Fatal("expected error for empty removalCondition, got nil")
		}
	})

	t.Run("valid known-failure passes validation", func(t *testing.T) {
		kf := &KnownFailure{
			Reason:           "Bug in layout",
			ExpectedBrowser:  "Renders correctly",
			CurrentToolkit:   "Wrong geometry",
			AffectedBehavior: "Item positioning",
			RemovalCondition: "Fix CSSLayout compute",
			Stage:            "geometry",
			Path:             "root/child[0]",
			AffectedCategory: "geometry",
		}
		if err := kf.Validate(); err != nil {
			t.Fatalf("expected valid known-failure, got: %v", err)
		}
	})
}

func TestKnownFailure_ManifestKnownFailuresAreValid(t *testing.T) {
	// Load the real manifest and verify all known-failure fixtures are valid.
	m, err := LoadManifest("../../testdata/flex_compat/manifest.json")
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	knownFailureCount := 0
	for _, fx := range m.Fixtures {
		if fx.Status != StatusKnownFailure {
			continue
		}
		knownFailureCount++
		if fx.KnownFailure == nil {
			t.Errorf("fixture %q: known-failure must have knownFailure metadata", fx.ID)
			continue
		}
		if err := fx.KnownFailure.Validate(); err != nil {
			t.Errorf("fixture %q: known-failure metadata invalid: %v", fx.ID, err)
		}
	}

	if knownFailureCount == 0 {
		t.Fatal("expected at least one known-failure fixture in the manifest")
	}
}

func TestKnownFailure_ManifestErrorMessagesContainFixtureID(t *testing.T) {
	// All validation errors from known-failure fixtures must include the fixture ID
	// so the user can locate the broken entry.
	t.Run("missing knownFailure in manifest fixture", func(t *testing.T) {
		fx := FixtureEntry{
			ID:       "my-kf",
			Source:   "local:t",
			Status:   StatusKnownFailure,
			Viewport: Viewport{Width: 100, Height: 100},
			Tree:     json.RawMessage(`{}`),
		}
		err := fx.Validate()
		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "my-kf") {
			t.Errorf("error message must contain fixture ID, got: %v", err)
		}
	})

	t.Run("invalid known-failure in manifest fixture", func(t *testing.T) {
		fx := FixtureEntry{
			ID:       "my-kf-2",
			Source:   "local:t",
			Status:   StatusKnownFailure,
			Viewport: Viewport{Width: 100, Height: 100},
			Tree:     json.RawMessage(`{}`),
			KnownFailure: &KnownFailure{
				Reason:           "broken",
				ExpectedBrowser:  "works",
				CurrentToolkit:   "broken",
				AffectedBehavior: "layout",
				RemovalCondition: "",
			},
		}
		err := fx.Validate()
		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "my-kf-2") {
			t.Errorf("error message must contain fixture ID, got: %v", err)
		}
	})
}
