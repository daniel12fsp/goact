// Package flexcompat provides compatibility fixture manifest loading, validation,
// and a runner foundation that builds canonical flex trees from a JSON tree DSL.
package flexcompat

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Fixture status constants.
const (
	StatusSupported    = "supported"
	StatusKnownFailure = "known-failure"
)

// ---------------------------------------------------------------------------
// Manifest schema
// ---------------------------------------------------------------------------

// Manifest is the top-level compatibility fixture manifest.
type Manifest struct {
	Version  int            `json:"version"`
	Fixtures []FixtureEntry `json:"fixtures"`
}

// Validate checks manifest invariants: version > 0, non-empty fixtures, no duplicates.
func (m *Manifest) Validate() error {
	if m.Version <= 0 {
		return fmt.Errorf("manifest version must be > 0, got %d", m.Version)
	}
	if len(m.Fixtures) == 0 {
		return fmt.Errorf("manifest must contain at least one fixture entry")
	}
	seen := make(map[string]int)
	for i, fx := range m.Fixtures {
		if fx.ID == "" {
			return fmt.Errorf("fixture entry has empty id")
		}
		if idx, ok := seen[fx.ID]; ok {
			return fmt.Errorf("duplicate fixture id %q at indexes %d and %d", fx.ID, idx, i)
		}
		seen[fx.ID] = i
	}
	// Validate each fixture entry.
	for i, fx := range m.Fixtures {
		if err := fx.Validate(); err != nil {
			return fmt.Errorf("fixture[%d] %q: %w", i, fx.ID, err)
		}
	}
	return nil
}

// FixtureEntry defines one compatibility scenario.
type FixtureEntry struct {
	ID            string          `json:"id"`
	Source        string          `json:"source"`
	Status        string          `json:"status"`
	Viewport      Viewport        `json:"viewport"`
	Tree          json.RawMessage `json:"tree"` // JSON tree DSL; parsed by the runner
	ExpectedRects []ExpectedRect  `json:"expectedRects,omitempty"`
	GoldenPath    string          `json:"goldenPath,omitempty"`
	X11Parity     bool            `json:"x11Parity"`
	KnownFailure  *KnownFailure   `json:"knownFailure,omitempty"`
}

// Validate checks fixture entry invariants.
func (fx *FixtureEntry) Validate() error {
	if fx.ID == "" {
		return fmt.Errorf("fixture id is required")
	}
	if fx.Source == "" {
		return fmt.Errorf("fixture %q: source is required", fx.ID)
	}
	if fx.Status != StatusSupported && fx.Status != StatusKnownFailure {
		return fmt.Errorf("fixture %q: status must be %q or %q, got %q",
			fx.ID, StatusSupported, StatusKnownFailure, fx.Status)
	}
	if fx.Viewport.Width <= 0 || fx.Viewport.Height <= 0 {
		return fmt.Errorf("fixture %q: viewport width and height must be positive, got %dx%d",
			fx.ID, fx.Viewport.Width, fx.Viewport.Height)
	}
	if len(fx.Tree) == 0 {
		return fmt.Errorf("fixture %q: tree field is required", fx.ID)
	}
	if fx.Status == StatusSupported {
		if len(fx.ExpectedRects) == 0 {
			return fmt.Errorf("fixture %q: supported fixtures must specify expectedRects", fx.ID)
		}
		// Golden path is strongly encouraged for supported fixtures.
		if fx.GoldenPath == "" {
			return fmt.Errorf("fixture %q: supported fixtures must specify goldenPath", fx.ID)
		}
	}
	if fx.Status == StatusKnownFailure {
		if fx.KnownFailure == nil {
			return fmt.Errorf("fixture %q: known-failure fixtures must include knownFailure metadata", fx.ID)
		}
		if err := fx.KnownFailure.Validate(); err != nil {
			return fmt.Errorf("fixture %q: %w", fx.ID, err)
		}
	}
	return nil
}

// Viewport defines the scenario output size.
type Viewport struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ExpectedRect is a canonical integer pixel rectangle.
type ExpectedRect struct {
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Label  string `json:"label,omitempty"` // optional node label for diagnostics
}

// KnownFailure holds expected-failure metadata.
type KnownFailure struct {
	Reason           string `json:"reason"`
	ExpectedBrowser  string `json:"expectedBrowser"`
	CurrentToolkit   string `json:"currentToolkit"`
	AffectedBehavior string `json:"affectedBehavior"`
	RemovalCondition string `json:"removalCondition"`
	Stage            string `json:"stage,omitempty"`            // matching stage
	Path             string `json:"path,omitempty"`             // matching fixture path
	AffectedCategory string `json:"affectedCategory,omitempty"` // behavior category
}

// Validate checks that all required known-failure fields are present.
func (kf *KnownFailure) Validate() error {
	if kf.Reason == "" {
		return fmt.Errorf("knownFailure.reason is required")
	}
	if kf.ExpectedBrowser == "" {
		return fmt.Errorf("knownFailure.expectedBrowser is required")
	}
	if kf.CurrentToolkit == "" {
		return fmt.Errorf("knownFailure.currentToolkit is required")
	}
	if kf.AffectedBehavior == "" {
		return fmt.Errorf("knownFailure.affectedBehavior is required")
	}
	if kf.RemovalCondition == "" {
		return fmt.Errorf("knownFailure.removalCondition is required")
	}
	return nil
}

// ---------------------------------------------------------------------------
// Loading
// ---------------------------------------------------------------------------

// LoadManifest reads, parses, and validates a manifest from the given path.
func LoadManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("reading manifest: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parsing manifest JSON: %w", err)
	}
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("validating manifest: %w", err)
	}
	return &m, nil
}
