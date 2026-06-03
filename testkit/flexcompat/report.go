// Package flexcompat — compatibility report for the CSS Flexbox content-box preview.
//
// This file provides the CompatibilityReport type and GenerateReport function
// for summarizing fixture manifest status (supported vs known-failure),
// listing known failures with metadata, and noting the preview status.
package flexcompat

import (
	"fmt"
	"strings"
)

// ---------------------------------------------------------------------------
// CompatibilityReport
// ---------------------------------------------------------------------------

// CompatibilityReport summarizes fixture compatibility status from a manifest.
type CompatibilityReport struct {
	TotalFixtures       int                   `json:"totalFixtures"`
	SupportedCount      int                   `json:"supportedCount"`
	KnownFailureCount   int                   `json:"knownFailureCount"`
	HasSkippedParity    bool                  `json:"hasSkippedParity"`
	IsContentBoxPreview bool                  `json:"isContentBoxPreview"`
	BorderBoxRejected   bool                  `json:"borderBoxRejected"`
	KnownFailures       []KnownFailureSummary `json:"knownFailures,omitempty"`
	SupportedIDs        []string              `json:"supportedIDs,omitempty"`
}

// KnownFailureSummary is a condensed view of a known-failure fixture's metadata.
type KnownFailureSummary struct {
	ID               string `json:"id"`
	Reason           string `json:"reason"`
	AffectedBehavior string `json:"affectedBehavior"`
	RemovalCondition string `json:"removalCondition"`
	Stage            string `json:"stage,omitempty"`
	Path             string `json:"path,omitempty"`
	ExpectedBrowser  string `json:"expectedBrowser,omitempty"`
	CurrentToolkit   string `json:"currentToolkit,omitempty"`
}

// String returns a human-readable summary of the compatibility report.
func (r *CompatibilityReport) String() string {
	var b strings.Builder
	b.WriteString("CSS Flexbox Content-Box Compatibility Preview\n")
	b.WriteString("=============================================\n\n")
	fmt.Fprintf(&b, "Total fixtures:    %d\n", r.TotalFixtures)
	fmt.Fprintf(&b, "Supported:         %d\n", r.SupportedCount)
	fmt.Fprintf(&b, "Known failures:    %d\n", r.KnownFailureCount)
	fmt.Fprintf(&b, "Content-box only:  %v\n", r.IsContentBoxPreview)
	b.WriteString("Border-box:        explicitly rejected\n\n")

	if r.KnownFailureCount > 0 {
		b.WriteString("Known Failures:\n")
		b.WriteString("---------------\n")
		for _, kf := range r.KnownFailures {
			fmt.Fprintf(&b, "  %s: %s\n", kf.ID, kf.Reason)
			fmt.Fprintf(&b, "    Expected browser: %s\n", kf.ExpectedBrowser)
			fmt.Fprintf(&b, "    Current toolkit:  %s\n", kf.CurrentToolkit)
			fmt.Fprintf(&b, "    Affected:         %s\n", kf.AffectedBehavior)
			fmt.Fprintf(&b, "    Remove when:      %s\n", kf.RemovalCondition)
			if kf.Stage != "" {
				fmt.Fprintf(&b, "    Stage:            %s\n", kf.Stage)
			}
			if kf.Path != "" {
				fmt.Fprintf(&b, "    Path:             %s\n", kf.Path)
			}
		}
		b.WriteString("\n")
	}

	if r.SupportedCount > 0 {
		b.WriteString("Supported Fixtures:\n")
		for _, id := range r.SupportedIDs {
			fmt.Fprintf(&b, "  ✓ %s\n", id)
		}
		b.WriteString("\n")
	}

	b.WriteString("Note: This is a CSS Flexbox content-box compatibility preview.\n")
	b.WriteString("box-sizing: border-box is unsupported and explicitly rejected.\n")
	b.WriteString("Full CSS Flexbox parity is not claimed.\n")
	return b.String()
}

// ---------------------------------------------------------------------------
// GenerateReport
// ---------------------------------------------------------------------------

// GenerateReport creates a CompatibilityReport from a parsed manifest.
// It returns an error if the manifest is nil or contains structurally
// invalid fixture data beyond what Manifest.Validate already checks.
func GenerateReport(m *Manifest) (*CompatibilityReport, error) {
	if m == nil {
		return nil, fmt.Errorf("compatibility report: manifest is nil")
	}

	r := &CompatibilityReport{
		TotalFixtures:       len(m.Fixtures),
		IsContentBoxPreview: true,
		BorderBoxRejected:   true,
	}

	for _, fx := range m.Fixtures {
		switch fx.Status {
		case StatusSupported:
			r.SupportedCount++
			r.SupportedIDs = append(r.SupportedIDs, fx.ID)
			// A supported fixture with x11Parity=false means parity was
			// intentionally skipped (e.g. known-failure data mismatch).
			if !fx.X11Parity {
				r.HasSkippedParity = true
			}
			// Guard against supported fixtures missing required data.
			if len(fx.ExpectedRects) == 0 {
				return nil, fmt.Errorf("compatibility report: supported fixture %q has no expectedRects", fx.ID)
			}
			if fx.GoldenPath == "" {
				return nil, fmt.Errorf("compatibility report: supported fixture %q has no goldenPath", fx.ID)
			}

		case StatusKnownFailure:
			r.KnownFailureCount++
			if fx.KnownFailure == nil {
				return nil, fmt.Errorf("compatibility report: known-failure fixture %q has no knownFailure metadata", fx.ID)
			}
			r.KnownFailures = append(r.KnownFailures, KnownFailureSummary{
				ID:               fx.ID,
				Reason:           fx.KnownFailure.Reason,
				ExpectedBrowser:  fx.KnownFailure.ExpectedBrowser,
				CurrentToolkit:   fx.KnownFailure.CurrentToolkit,
				AffectedBehavior: fx.KnownFailure.AffectedBehavior,
				RemovalCondition: fx.KnownFailure.RemovalCondition,
				Stage:            fx.KnownFailure.Stage,
				Path:             fx.KnownFailure.Path,
			})

		default:
			return nil, fmt.Errorf("compatibility report: fixture %q has unknown status %q", fx.ID, fx.Status)
		}
	}

	return r, nil
}
