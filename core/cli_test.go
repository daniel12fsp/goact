package core

import (
	"testing"
)

func TestParseCLIArgsEmpty(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.Headless || o.Snapshot || o.Diagnostics || o.Width != "" || o.Height != "" || o.FPS != 0 {
		t.Errorf("expected all zero overrides, got %+v", o)
	}
}

func TestParseCLIArgsHeadless(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs([]string{"--headless"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !o.Headless {
		t.Error("expected Headless=true")
	}
	if o.Snapshot {
		t.Error("expected Snapshot=false")
	}
}

func TestParseCLIArgsSnapshot(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs([]string{"--snapshot"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !o.Snapshot {
		t.Error("expected Snapshot=true")
	}
}

func TestParseCLIArgsDiagnostics(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs([]string{"--diagnostics"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !o.Diagnostics {
		t.Error("expected Diagnostics=true")
	}
}

func TestParseCLIArgsWidthEquals(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs([]string{"--width=800"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.Width != "800" {
		t.Errorf("Width = %q, want %q", o.Width, "800")
	}
}

func TestParseCLIArgsWidthNextArg(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs([]string{"--width", "800"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.Width != "800" {
		t.Errorf("Width = %q, want %q", o.Width, "800")
	}
}

func TestParseCLIArgsWidthEmpty(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"--width="})
	if err == nil {
		t.Fatal("expected error for empty --width value")
	}
}

func TestParseCLIArgsWidthMissing(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"--width"})
	if err == nil {
		t.Fatal("expected error for --width without value")
	}
}

func TestParseCLIArgsWidthPercent(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs([]string{"--width=50%"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.Width != "50%" {
		t.Errorf("Width = %q, want %q", o.Width, "50%")
	}
}

func TestParseCLIArgsWidthPx(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs([]string{"--width=32px"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.Width != "32px" {
		t.Errorf("Width = %q, want %q", o.Width, "32px")
	}
}

func TestParseCLIArgsHeightEquals(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs([]string{"--height=480"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.Height != "480" {
		t.Errorf("Height = %q, want %q", o.Height, "480")
	}
}

func TestParseCLIArgsHeightNextArg(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs([]string{"--height", "480"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.Height != "480" {
		t.Errorf("Height = %q, want %q", o.Height, "480")
	}
}

func TestParseCLIArgsHeightEmpty(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"--height="})
	if err == nil {
		t.Fatal("expected error for empty --height value")
	}
}

func TestParseCLIArgsHeightMissing(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"--height"})
	if err == nil {
		t.Fatal("expected error for --height without value")
	}
}

func TestParseCLIArgsFpsEquals(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs([]string{"--fps=60"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.FPS != 60 {
		t.Errorf("FPS = %d, want %d", o.FPS, 60)
	}
}

func TestParseCLIArgsFpsNextArg(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs([]string{"--fps", "30"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if o.FPS != 30 {
		t.Errorf("FPS = %d, want %d", o.FPS, 30)
	}
}

func TestParseCLIArgsFpsInvalid(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"--fps=abc"})
	if err == nil {
		t.Fatal("expected error for invalid --fps value")
	}
}

func TestParseCLIArgsFpsZero(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"--fps=0"})
	if err == nil {
		t.Fatal("expected error for zero --fps value")
	}
}

func TestParseCLIArgsFpsNegative(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"--fps=-1"})
	if err == nil {
		t.Fatal("expected error for negative --fps value")
	}
}

func TestParseCLIArgsRejectsDuration(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"--duration=5s"})
	if err == nil {
		t.Fatal("expected error for unsupported --duration flag")
	}
}

func TestParseCLIArgsRejectsUnknownFlag(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"--unknown"})
	if err == nil {
		t.Fatal("expected error for unknown flag")
	}
}

func TestParseCLIArgsRejectsBareArgument(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"barearg"})
	if err == nil {
		t.Fatal("expected error for bare argument without -- prefix")
	}
}

func TestParseCLIArgsRejectsHeadlessWithValue(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"--headless=true"})
	if err == nil {
		t.Fatal("expected error for --headless with explicit value")
	}
}

func TestParseCLIArgsRejectsSnapshotWithValue(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"--snapshot=1"})
	if err == nil {
		t.Fatal("expected error for --snapshot with explicit value")
	}
}

func TestParseCLIArgsRejectsDiagnosticsWithValue(t *testing.T) {
	t.Parallel()
	_, err := ParseCLIArgs([]string{"--diagnostics=1"})
	if err == nil {
		t.Fatal("expected error for --diagnostics with explicit value")
	}
}

func TestParseCLIArgsCombined(t *testing.T) {
	t.Parallel()
	o, err := ParseCLIArgs([]string{
		"--headless", "--snapshot", "--diagnostics",
		"--width=1024", "--height=768", "--fps=60",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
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
	if o.Width != "1024" {
		t.Errorf("Width = %q, want %q", o.Width, "1024")
	}
	if o.Height != "768" {
		t.Errorf("Height = %q, want %q", o.Height, "768")
	}
	if o.FPS != 60 {
		t.Errorf("FPS = %d, want %d", o.FPS, 60)
	}
}

func TestApplyCLIOverridesNoChanges(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("640", AxisWidth),
		Height: ParseSizeExpr("480", AxisHeight),
	}
	o := CLIOverrides{}
	out := cfg.ApplyCLIOverrides(o)
	if out.Width.Raw != "640" || out.Height.Raw != "480" {
		t.Errorf("expected unchanged sizes, got Width=%q Height=%q", out.Width.Raw, out.Height.Raw)
	}
	if out.Mode != "" {
		t.Errorf("expected empty Mode, got %q", out.Mode)
	}
}

func TestApplyCLIOverridesHeadless(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("640", AxisWidth),
		Height: ParseSizeExpr("480", AxisHeight),
	}
	o := CLIOverrides{Headless: true}
	out := cfg.ApplyCLIOverrides(o)
	if out.Mode != ModeHeadless {
		t.Errorf("Mode = %q, want %q", out.Mode, ModeHeadless)
	}
}

func TestApplyCLIOverridesSnapshot(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("640", AxisWidth),
		Height: ParseSizeExpr("480", AxisHeight),
	}
	o := CLIOverrides{Snapshot: true}
	out := cfg.ApplyCLIOverrides(o)
	if !out.Snapshot {
		t.Error("expected Snapshot=true")
	}
}

func TestApplyCLIOverridesDiagnostics(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("640", AxisWidth),
		Height: ParseSizeExpr("480", AxisHeight),
	}
	o := CLIOverrides{Diagnostics: true}
	out := cfg.ApplyCLIOverrides(o)
	if !out.DiagnosticsEnabled {
		t.Error("expected DiagnosticsEnabled=true")
	}
}

func TestApplyCLIOverridesWidth(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("640", AxisWidth),
		Height: ParseSizeExpr("480", AxisHeight),
	}
	o := CLIOverrides{Width: "800"}
	out := cfg.ApplyCLIOverrides(o)
	if out.Width.Raw != "800" {
		t.Errorf("Width.Raw = %q, want %q", out.Width.Raw, "800")
	}
	if out.Width.Axis != AxisWidth {
		t.Errorf("Width.Axis = %v, want %v", out.Width.Axis, AxisWidth)
	}
}

func TestApplyCLIOverridesHeight(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("640", AxisWidth),
		Height: ParseSizeExpr("480", AxisHeight),
	}
	o := CLIOverrides{Height: "600"}
	out := cfg.ApplyCLIOverrides(o)
	if out.Height.Raw != "600" {
		t.Errorf("Height.Raw = %q, want %q", out.Height.Raw, "600")
	}
	if out.Height.Axis != AxisHeight {
		t.Errorf("Height.Axis = %v, want %v", out.Height.Axis, AxisHeight)
	}
}

func TestApplyCLIOverridesFPS(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("640", AxisWidth),
		Height: ParseSizeExpr("480", AxisHeight),
	}
	o := CLIOverrides{FPS: 30}
	out := cfg.ApplyCLIOverrides(o)
	if out.TargetFPS != 30 {
		t.Errorf("TargetFPS = %d, want %d", out.TargetFPS, 30)
	}
}

func TestApplyCLIOverridesAll(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("640", AxisWidth),
		Height: ParseSizeExpr("480", AxisHeight),
	}
	o := CLIOverrides{
		Headless:    true,
		Snapshot:    true,
		Diagnostics: true,
		Width:       "1024",
		Height:      "768",
		FPS:         60,
	}
	out := cfg.ApplyCLIOverrides(o)
	if out.Mode != ModeHeadless {
		t.Errorf("Mode = %q, want %q", out.Mode, ModeHeadless)
	}
	if !out.Snapshot {
		t.Error("expected Snapshot=true")
	}
	if !out.DiagnosticsEnabled {
		t.Error("expected DiagnosticsEnabled=true")
	}
	if out.Width.Raw != "1024" {
		t.Errorf("Width.Raw = %q, want %q", out.Width.Raw, "1024")
	}
	if out.Height.Raw != "768" {
		t.Errorf("Height.Raw = %q, want %q", out.Height.Raw, "768")
	}
	if out.TargetFPS != 60 {
		t.Errorf("TargetFPS = %d, want %d", out.TargetFPS, 60)
	}
}

func TestApplyCLIOverridesPreservesOriginal(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("640", AxisWidth),
		Height: ParseSizeExpr("480", AxisHeight),
	}
	o := CLIOverrides{Width: "800"}
	_ = cfg.ApplyCLIOverrides(o)
	// Original must be unchanged.
	if cfg.Width.Raw != "640" {
		t.Errorf("original Width.Raw = %q, want %q", cfg.Width.Raw, "640")
	}
}

func TestResolveLaunchSizesPixels(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("640", AxisWidth),
		Height: ParseSizeExpr("480", AxisHeight),
	}
	w, h, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w != 640 {
		t.Errorf("width = %d, want %d", w, 640)
	}
	if h != 480 {
		t.Errorf("height = %d, want %d", h, 480)
	}
}

func TestResolveLaunchSizesPx(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("800px", AxisWidth),
		Height: ParseSizeExpr("600px", AxisHeight),
	}
	w, h, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w != 800 {
		t.Errorf("width = %d, want %d", w, 800)
	}
	if h != 600 {
		t.Errorf("height = %d, want %d", h, 600)
	}
}

func TestResolveLaunchSizesPercentages(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("50%", AxisWidth),
		Height: ParseSizeExpr("100%", AxisHeight),
	}
	w, h, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w != 960 {
		t.Errorf("width = %d, want %d", w, 960)
	}
	if h != 1080 {
		t.Errorf("height = %d, want %d", h, 1080)
	}
}

func TestResolveLaunchSizesMissingWidth(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Height: ParseSizeExpr("480", AxisHeight),
	}
	_, _, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err == nil {
		t.Fatal("expected error for missing width")
	}
}

func TestResolveLaunchSizesInvalidHeight(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("640", AxisWidth),
		Height: ParseSizeExpr("0", AxisHeight),
	}
	_, _, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err == nil {
		t.Fatal("expected error for invalid height")
	}
}

func TestResolveLaunchSizesPercentageNoBase(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("50%", AxisWidth),
		Height: ParseSizeExpr("480", AxisHeight),
	}
	_, _, err := cfg.ResolveLaunchSizes(0, 1080)
	if err == nil {
		t.Fatal("expected error for percentage with zero base width")
	}
}

func TestResolveLaunchSizesOverriddenByCLI(t *testing.T) {
	t.Parallel()
	cfg := LaunchConfig{
		Width:  ParseSizeExpr("640", AxisWidth),
		Height: ParseSizeExpr("480", AxisHeight),
	}
	o := CLIOverrides{Width: "1024", Height: "768"}
	cfg = cfg.ApplyCLIOverrides(o)
	w, h, err := cfg.ResolveLaunchSizes(1920, 1080)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w != 1024 {
		t.Errorf("width = %d, want %d", w, 1024)
	}
	if h != 768 {
		t.Errorf("height = %d, want %d", h, 768)
	}
}
