package app

import (
	"os"
	"testing"

	"toolkit/dsl"
	"toolkit/image"
	"toolkit/render"
	"toolkit/testkit"
)

// ──────────────────────────────────────────────
// Icon file existence tests
// ──────────────────────────────────────────────

func TestIconFilesExist(t *testing.T) {
	t.Parallel()

	// Test runs from apps/bar/app/, so assets are at ../assets/icons/.
	// The icon constants are relative to the bar root package, not the app subpackage.
	icons := []struct {
		name string
		path string
	}{
		{"cpu", "../" + IconCPUSource},
		{"volume-muted", "../" + IconVolumeMutedSource},
		{"volume-low", "../" + IconVolumeLowSource},
		{"volume-medium", "../" + IconVolumeMediumSource},
		{"volume-high", "../" + IconVolumeHighSource},
	}

	for _, ic := range icons {
		t.Run(ic.name, func(t *testing.T) {
			info, err := os.Stat(ic.path)
			if err != nil {
				t.Fatalf("icon file %q not found: %v", ic.path, err)
			}
			if info.IsDir() {
				t.Errorf("icon path %q is a directory, not a file", ic.path)
			}
			if info.Size() == 0 {
				t.Errorf("icon file %q is empty", ic.path)
			}
		})
	}
}

// ──────────────────────────────────────────────
// Icon path constant tests
// ──────────────────────────────────────────────

func TestIconPathConstants(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		got    string
		expect string
	}{
		{"IconCPUSource", IconCPUSource, "assets/icons/cpu.svg"},
		{"IconVolumeMutedSource", IconVolumeMutedSource, "assets/icons/volume-muted.svg"},
		{"IconVolumeLowSource", IconVolumeLowSource, "assets/icons/volume-low.svg"},
		{"IconVolumeMediumSource", IconVolumeMediumSource, "assets/icons/volume-medium.svg"},
		{"IconVolumeHighSource", IconVolumeHighSource, "assets/icons/volume-high.svg"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expect {
				t.Errorf("%s: want %q, got %q", tt.name, tt.expect, tt.got)
			}
		})
	}
}

// ──────────────────────────────────────────────
// Alt text constant tests
// ──────────────────────────────────────────────

func TestIconAltTextConstants(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		alt  string
	}{
		{"IconCPUAlt", IconCPUAlt},
		{"IconVolumeMutedAlt", IconVolumeMutedAlt},
		{"IconVolumeLowAlt", IconVolumeLowAlt},
		{"IconVolumeMediumAlt", IconVolumeMediumAlt},
		{"IconVolumeHighAlt", IconVolumeHighAlt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.alt == "" {
				t.Errorf("%s is empty", tt.name)
			}
		})
	}
}

// ──────────────────────────────────────────────
// Image node source tests
// ──────────────────────────────────────────────

func TestImageNodeCarriesSource(t *testing.T) {
	t.Parallel()

	props := image.Props{Source: IconCPUSource}
	node := dsl.Image(props)

	if node.Kind != render.KindImage {
		t.Errorf("node.Kind: want %d (KindImage), got %d", render.KindImage, node.Kind)
	}

	srcAction, ok := node.Actions["source"]
	if !ok {
		t.Fatal("node.Actions missing 'source' key")
	}
	if string(srcAction) != IconCPUSource {
		t.Errorf("source action: want %q, got %q", IconCPUSource, string(srcAction))
	}
}

func TestImageNodeCarriesSourceWithVolumeIcon(t *testing.T) {
	t.Parallel()

	props := image.Props{Source: IconVolumeHighSource}
	node := dsl.Image(props)

	if node.Kind != render.KindImage {
		t.Errorf("node.Kind: want %d (KindImage), got %d", render.KindImage, node.Kind)
	}

	srcAction, ok := node.Actions["source"]
	if !ok {
		t.Fatal("node.Actions missing 'source' key")
	}
	if string(srcAction) != IconVolumeHighSource {
		t.Errorf("source action: want %q, got %q", IconVolumeHighSource, string(srcAction))
	}
}

// ──────────────────────────────────────────────
// Deterministic image fallback draw op tests
// ──────────────────────────────────────────────

func TestImageFallbackDrawOpDeterministic(t *testing.T) {
	t.Parallel()

	r := testkit.NewRenderer()

	// Record two identical frames with an image fallback draw op.
	frame1 := render.Frame{
		Delta: 0.016,
		DrawOps: []render.DrawOp{
			{Kind: render.KindImage, Style: "", Z: 0},
		},
	}
	frame2 := render.Frame{
		Delta: 0.016,
		DrawOps: []render.DrawOp{
			{Kind: render.KindImage, Style: "", Z: 0},
		},
	}

	r.RecordFrame(frame1)
	r.RecordFrame(frame2)

	frames := r.Frames()
	if len(frames) != 2 {
		t.Fatalf("expected 2 recorded frames, got %d", len(frames))
	}

	// Both frames must produce identical draw ops.
	for i, f := range frames {
		if len(f.DrawOps) != 1 {
			t.Errorf("frame %d: want 1 draw op, got %d", i, len(f.DrawOps))
			continue
		}
		op := f.DrawOps[0]
		if op.Kind != render.KindImage {
			t.Errorf("frame %d draw op Kind: want %d (KindImage), got %d", i, render.KindImage, op.Kind)
		}
		if op.Z != 0 {
			t.Errorf("frame %d draw op Z: want 0, got %d", i, op.Z)
		}
	}

	// Determinism: same inputs produce same outputs.
	ops1 := r.FrameDrawOps(0)
	ops2 := r.FrameDrawOps(1)
	if len(ops1) != len(ops2) {
		t.Fatalf("draw op counts differ: %d vs %d", len(ops1), len(ops2))
	}
	for i := range ops1 {
		if ops1[i] != ops2[i] {
			t.Errorf("draw op %d differs: %q vs %q", i, ops1[i], ops2[i])
		}
	}
}
