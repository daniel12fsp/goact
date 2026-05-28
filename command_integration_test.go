// Package toolkit_ui_test validates CLI command behavior, mode selection,
// size resolution, error handling, and X11/Xvfb policy enforcement.
package toolkit_ui_test

import (
	"testing"

	"toolkit/core"
)

// ──────────────────────────────────────────────
// CLI flag parsing
// ──────────────────────────────────────────────

// TestCLIParseHeadlessFlag verifies --headless is parsed correctly.
func TestCLIParseHeadlessFlag(t *testing.T) {
	t.Parallel()

	o, err := core.ParseCLIArgs([]string{"--headless"})
	if err != nil {
		t.Fatalf("ParseCLIArgs error: %v", err)
	}
	if !o.Headless {
		t.Error("expected Headless=true")
	}
}

// TestCLIParseSnapshotFlag verifies --snapshot is parsed correctly.
func TestCLIParseSnapshotFlag(t *testing.T) {
	t.Parallel()

	o, err := core.ParseCLIArgs([]string{"--snapshot"})
	if err != nil {
		t.Fatalf("ParseCLIArgs error: %v", err)
	}
	if !o.Snapshot {
		t.Error("expected Snapshot=true")
	}
}

// TestCLIParseDiagnosticsFlag verifies --diagnostics is parsed correctly.
func TestCLIParseDiagnosticsFlag(t *testing.T) {
	t.Parallel()

	o, err := core.ParseCLIArgs([]string{"--diagnostics"})
	if err != nil {
		t.Fatalf("ParseCLIArgs error: %v", err)
	}
	if !o.Diagnostics {
		t.Error("expected Diagnostics=true")
	}
}

// TestCLIParseWidthFlag verifies --width is parsed with = syntax.
func TestCLIParseWidthFlag(t *testing.T) {
	t.Parallel()

	o, err := core.ParseCLIArgs([]string{"--width=800px"})
	if err != nil {
		t.Fatalf("ParseCLIArgs error: %v", err)
	}
	if o.Width != "800px" {
		t.Errorf("Width: want %q, got %q", "800px", o.Width)
	}
}

// TestCLIParseWidthFlagSpaceSeparated verifies --width as space-separated.
func TestCLIParseWidthFlagSpaceSeparated(t *testing.T) {
	t.Parallel()

	o, err := core.ParseCLIArgs([]string{"--width", "800px"})
	if err != nil {
		t.Fatalf("ParseCLIArgs error: %v", err)
	}
	if o.Width != "800px" {
		t.Errorf("Width: want %q, got %q", "800px", o.Width)
	}
}

// TestCLIParseHeightFlag verifies --height is parsed with = syntax.
func TestCLIParseHeightFlag(t *testing.T) {
	t.Parallel()

	o, err := core.ParseCLIArgs([]string{"--height=600px"})
	if err != nil {
		t.Fatalf("ParseCLIArgs error: %v", err)
	}
	if o.Height != "600px" {
		t.Errorf("Height: want %q, got %q", "600px", o.Height)
	}
}

// TestCLIParseFPSFlag verifies --fps is parsed correctly.
func TestCLIParseFPSFlag(t *testing.T) {
	t.Parallel()

	o, err := core.ParseCLIArgs([]string{"--fps=120"})
	if err != nil {
		t.Fatalf("ParseCLIArgs error: %v", err)
	}
	if o.FPS != 120 {
		t.Errorf("FPS: want 120, got %d", o.FPS)
	}
}

// TestCLIParseAllFlags verifies all supported flags together.
func TestCLIParseAllFlags(t *testing.T) {
	t.Parallel()

	o, err := core.ParseCLIArgs([]string{
		"--headless", "--snapshot", "--diagnostics",
		"--width=1024px", "--height=768px", "--fps=30",
	})
	if err != nil {
		t.Fatalf("ParseCLIArgs error: %v", err)
	}
	if !o.Headless {
		t.Error("expected Headless=true")
	}
	if !o.Snapshot {
		t.Error("expected Snapshot=true")
	}
	if !o.Diagnostics {
		t.Error("expected Diagnostics=true")
	}
	if o.Width != "1024px" {
		t.Errorf("Width: want %q, got %q", "1024px", o.Width)
	}
	if o.Height != "768px" {
		t.Errorf("Height: want %q, got %q", "768px", o.Height)
	}
	if o.FPS != 30 {
		t.Errorf("FPS: want 30, got %d", o.FPS)
	}
}

// ──────────────────────────────────────────────
// CLI error handling — unsupported flags
// ──────────────────────────────────────────────

// TestCLIRejectsUnsupportedFlag verifies that unknown flags are rejected.
func TestCLIRejectsUnsupportedFlag(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--unsupported"})
	if err == nil {
		t.Fatal("expected error for unsupported flag")
	}
}

// TestCLIRejectsDurationFlag verifies --duration is explicitly rejected.
func TestCLIRejectsDurationFlag(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--duration=5s"})
	if err == nil {
		t.Fatal("expected error for --duration flag")
	}
}

// TestCLIRejectsHeadlessWithValue verifies --headless does not take a value.
func TestCLIRejectsHeadlessWithValue(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--headless=true"})
	if err == nil {
		t.Fatal("expected error for --headless with value")
	}
}

// TestCLIRejectsSnapshotWithValue verifies --snapshot does not take a value.
func TestCLIRejectsSnapshotWithValue(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--snapshot=true"})
	if err == nil {
		t.Fatal("expected error for --snapshot with value")
	}
}

// TestCLIRejectsFPSNonPositive verifies --fps requires a positive value.
func TestCLIRejectsFPSNonPositive(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--fps=0"})
	if err == nil {
		t.Fatal("expected error for --fps=0")
	}

	_, err = core.ParseCLIArgs([]string{"--fps=-1"})
	if err == nil {
		t.Fatal("expected error for --fps=-1")
	}
}

// TestCLIRejectsFPSNonNumeric verifies --fps rejects non-numeric values.
func TestCLIRejectsFPSNonNumeric(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--fps=abc"})
	if err == nil {
		t.Fatal("expected error for --fps=abc")
	}
}

// TestCLIRejectsEmptyWidth verifies --width with empty value is rejected.
func TestCLIRejectsEmptyWidth(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--width="})
	if err == nil {
		t.Fatal("expected error for empty --width")
	}
}

// TestCLIRejectsEmptyHeight verifies --height with empty value is rejected.
func TestCLIRejectsEmptyHeight(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--height="})
	if err == nil {
		t.Fatal("expected error for empty --height")
	}
}

// TestCLIRejectsWidthWithoutValue verifies --width without value is rejected.
func TestCLIRejectsWidthWithoutValue(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--width"})
	if err == nil {
		t.Fatal("expected error for --width without value")
	}
}

// TestCLIRejectsHeightWithoutValue verifies --height without value is rejected.
func TestCLIRejectsHeightWithoutValue(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--height"})
	if err == nil {
		t.Fatal("expected error for --height without value")
	}
}

// TestCLIRejectsFPSWithoutValue verifies --fps without value is rejected.
func TestCLIRejectsFPSWithoutValue(t *testing.T) {
	t.Parallel()

	_, err := core.ParseCLIArgs([]string{"--fps"})
	if err == nil {
		t.Fatal("expected error for --fps without value")
	}
}

// ──────────────────────────────────────────────
// LaunchConfig mode selection
// ──────────────────────────────────────────────

// TestLaunchConfigDefaultMode verifies the default mode is zero (no mode).
func TestLaunchConfigDefaultMode(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("100%", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	if cfg.Mode != "" {
		t.Errorf("default mode: want empty, got %q", cfg.Mode)
	}
}

// TestLaunchConfigHeadlessMode verifies headless mode via CLI override.
func TestLaunchConfigHeadlessMode(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("100%", core.AxisWidth),
		Height: core.ParseSizeExpr("32px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{Headless: true}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if cfg.Mode != core.ModeHeadless {
		t.Errorf("mode after override: want %q, got %q", core.ModeHeadless, cfg.Mode)
	}
}

// TestLaunchConfigSnapshotEnabled verifies snapshot mode via CLI override.
func TestLaunchConfigSnapshotEnabled(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("640px", core.AxisWidth),
		Height: core.ParseSizeExpr("480px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{Snapshot: true}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if !cfg.Snapshot {
		t.Error("expected Snapshot=true after override")
	}
}

// TestLaunchConfigSnapshotDefaultOff verifies snapshot is off by default.
func TestLaunchConfigSnapshotDefaultOff(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("640px", core.AxisWidth),
		Height: core.ParseSizeExpr("480px", core.AxisHeight),
	}

	if cfg.Snapshot {
		t.Error("expected Snapshot=false by default")
	}
}

// TestLaunchConfigSnapshotValidatePasses verifies ValidateSnapshot
// does not reject valid snapshot configurations.
func TestLaunchConfigSnapshotValidatePasses(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:    core.ParseSizeExpr("640px", core.AxisWidth),
		Height:   core.ParseSizeExpr("480px", core.AxisHeight),
		Snapshot: true,
	}

	if err := cfg.ValidateSnapshot(); err != nil {
		t.Errorf("ValidateSnapshot: unexpected error: %v", err)
	}
}

// TestLaunchConfigSnapshotInHeadlessMode verifies snapshot with headless.
func TestLaunchConfigSnapshotInHeadlessMode(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:    core.ParseSizeExpr("640px", core.AxisWidth),
		Height:   core.ParseSizeExpr("480px", core.AxisHeight),
		Mode:     core.ModeHeadless,
		Snapshot: true,
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate error: %v", err)
	}
	if err := cfg.ValidateSnapshot(); err != nil {
		t.Errorf("ValidateSnapshot error: %v", err)
	}
}

// ──────────────────────────────────────────────
// LaunchConfig diagnostics mode
// ──────────────────────────────────────────────

// TestLaunchConfigDiagnosticsEnabled verifies diagnostics via CLI override.
func TestLaunchConfigDiagnosticsEnabled(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("640px", core.AxisWidth),
		Height: core.ParseSizeExpr("480px", core.AxisHeight),
	}

	overrides := core.CLIOverrides{Diagnostics: true}
	cfg = cfg.ApplyCLIOverrides(overrides)

	if !cfg.DiagnosticsEnabled {
		t.Error("expected DiagnosticsEnabled=true")
	}
}

// TestLaunchConfigDiagnosticsDefaultOff verifies diagnostics is off by default.
func TestLaunchConfigDiagnosticsDefaultOff(t *testing.T) {
	t.Parallel()

	cfg := core.LaunchConfig{
		Width:  core.ParseSizeExpr("640px", core.AxisWidth),
		Height: core.ParseSizeExpr("480px", core.AxisHeight),
	}

	if cfg.DiagnosticsEnabled {
		t.Error("expected DiagnosticsEnabled=false by default")
	}
}

// ──────────────────────────────────────────────
// Size expression validation
// ──────────────────────────────────────────────

// TestSizeExprPixel validates pixel size expressions.
func TestSizeExprPixel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		raw      string
		axis     core.Axis
		wantPx   int
		baseSize int
	}{
		{"32", core.AxisWidth, 32, 1920},
		{"32px", core.AxisWidth, 32, 1920},
		{"640px", core.AxisWidth, 640, 1920},
		{"480px", core.AxisHeight, 480, 1080},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			expr := core.ParseSizeExpr(tt.raw, tt.axis)
			if !expr.Valid() {
				t.Fatal("expected valid size expression")
			}
			px, err := expr.Resolve(tt.baseSize)
			if err != nil {
				t.Fatalf("Resolve error: %v", err)
			}
			if px != tt.wantPx {
				t.Errorf("resolved pixels: want %d, got %d", tt.wantPx, px)
			}
		})
	}
}

// TestSizeExprPercent validates percentage size expressions.
func TestSizeExprPercent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		raw      string
		axis     core.Axis
		baseSize int
		wantPx   int
	}{
		{"100% width", "100%", core.AxisWidth, 1920, 1920},
		{"50% width", "50%", core.AxisWidth, 1920, 960},
		{"25% width", "25%", core.AxisWidth, 1920, 480},
		{"100% height", "100%", core.AxisHeight, 1080, 1080},
		{"50% height", "50%", core.AxisHeight, 1080, 540},
		{"1% small", "1%", core.AxisWidth, 100, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr := core.ParseSizeExpr(tt.raw, tt.axis)
			if !expr.Valid() {
				t.Fatal("expected valid size expression")
			}
			px, err := expr.Resolve(tt.baseSize)
			if err != nil {
				t.Fatalf("Resolve error: %v", err)
			}
			if px != tt.wantPx {
				t.Errorf("resolved pixels: want %d, got %d", tt.wantPx, px)
			}
		})
	}
}

// TestSizeExprInvalid verifies invalid size expressions are rejected.
func TestSizeExprInvalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		raw      string
		axis     core.Axis
		baseSize int
	}{
		{"empty", "", core.AxisWidth, 1920},
		{"zero px", "0px", core.AxisWidth, 1920},
		{"negative px", "-100px", core.AxisWidth, 1920},
		{"zero percent", "0%", core.AxisHeight, 1080},
		{">100 percent", "150%", core.AxisWidth, 1920},
		{"fractional px", "1.5px", core.AxisWidth, 1920},
		{"unknown unit", "100em", core.AxisWidth, 1920},
		{"negative percent", "-50%", core.AxisWidth, 1920},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expr := core.ParseSizeExpr(tt.raw, tt.axis)
			if expr.Valid() {
				// Valid parsing doesn't mean valid resolution.
				// Try resolving — it should fail for invalid values.
				_, err := expr.Resolve(tt.baseSize)
				if err == nil {
					t.Errorf("expected Resolve error for %q", tt.raw)
				}
			}
		})
	}
}

// TestSizeExprPercentWithoutBase verifies percentage requires a base size.
func TestSizeExprPercentWithoutBase(t *testing.T) {
	t.Parallel()

	expr := core.ParseSizeExpr("50%", core.AxisWidth)
	if !expr.Valid() {
		t.Skip("expression not parsed as valid, skipping")
	}

	// Resolve with base 0 should fail.
	_, err := expr.Resolve(0)
	if err == nil {
		t.Error("expected Resolve error for percentage with base=0")
	}
}
