package ui

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	dsl "ui_toolkit/dsl"
	"ui_toolkit/log"
	"ui_toolkit/ui/components"
)

func TestClickPayloadForButton_VolumeScroll(t *testing.T) {
	if got := clickPayloadForButton("volume", "toggle", 4); got != "up" {
		t.Fatalf("expected up, got %q", got)
	}
	if got := clickPayloadForButton("volume", "toggle", 5); got != "down" {
		t.Fatalf("expected down, got %q", got)
	}
}

func TestClickPayloadForButton_MicrophoneScroll(t *testing.T) {
	if got := clickPayloadForButton("microphone", "toggle", 4); got != "up" {
		t.Fatalf("expected up, got %q", got)
	}
	if got := clickPayloadForButton("microphone", "toggle", 5); got != "down" {
		t.Fatalf("expected down, got %q", got)
	}
}

func TestClickPayloadForButton_NonAudioAndNormalClick(t *testing.T) {
	if got := clickPayloadForButton("workspace", "1", 4); got != "1" {
		t.Fatalf("expected unchanged payload, got %q", got)
	}
	if got := clickPayloadForButton("volume", "toggle", 1); got != "toggle" {
		t.Fatalf("expected toggle for regular click, got %q", got)
	}
	if got := clickPayloadForButton("volume", "", 4); got != "" {
		t.Fatalf("expected empty payload, got %q", got)
	}
}

func TestParseHexRenderColor(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		want  components.RenderColor
		valid bool
	}{
		{
			name:  "rgb with hash",
			in:    "#112233",
			want:  mustParseHexRenderColor("#112233ff"),
			valid: true,
		},
		{
			name:  "rgba without hash",
			in:    "11223344",
			want:  mustParseHexRenderColor("#11223344"),
			valid: true,
		},
		{
			name:  "uppercase hex",
			in:    "#A1B2C3D4",
			want:  mustParseHexRenderColor("#a1b2c3d4"),
			valid: true,
		},
		{name: "reject short rgb", in: "#abc", valid: false},
		{name: "reject short rgba", in: "#abcd", valid: false},
		{name: "reject bad length", in: "#1122334", valid: false},
		{name: "reject non-hex", in: "#11223z", valid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseHexRenderColor(tt.in)
			if ok != tt.valid {
				t.Fatalf("valid mismatch: got %v want %v", ok, tt.valid)
			}
			if !tt.valid {
				return
			}
			if got != tt.want {
				t.Fatalf("color mismatch: got %+v want %+v", got, tt.want)
			}
		})
	}
}

func TestParseThemeRenderColorInvalidLogsAndFallsBack(t *testing.T) {
	var buf bytes.Buffer
	log.Init(&buf, slog.LevelWarn)

	fallback := mustParseHexRenderColor("#1e1e1eff")
	got := parseThemeRenderColor("#xyz", "Background", fallback)
	if got != fallback {
		t.Fatalf("expected fallback color, got %+v", got)
	}

	out := buf.String()
	if !strings.Contains(out, "invalid theme color") {
		t.Fatalf("expected warning log, got %q", out)
	}
	if !strings.Contains(out, `"field":"Background"`) {
		t.Fatalf("expected field in warning log, got %q", out)
	}
}

func TestEffectiveModuleGap_UsesInnerFlexGap(t *testing.T) {
	root := dsl.Window(map[string]any{"width": 1920, "height": 30},
		dsl.Flex(map[string]any{"direction": "row", "justify": "space-between", "gap": 0},
			dsl.Text("left"),
			dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "gap": 7},
				dsl.Text("a"),
				dsl.Text("b"),
			),
		),
	)

	if got := effectiveModuleGap(root); got != 7 {
		t.Fatalf("expected module gap 7, got %d", got)
	}
}

func TestEffectiveModuleGap_NoInnerFlex(t *testing.T) {
	root := dsl.Window(map[string]any{"width": 1920, "height": 30},
		dsl.Flex(map[string]any{"direction": "row", "justify": "space-between", "gap": 0},
			dsl.Text("left"),
			dsl.Text("right"),
		),
	)

	if got := effectiveModuleGap(root); got != 0 {
		t.Fatalf("expected module gap 0, got %d", got)
	}
}

func TestAutomationStepsPathFromEnv(t *testing.T) {
	t.Setenv("ui_toolkit_test_steps_file", "")
	t.Setenv("UI_TOOLKIT_TEST_STEPS_FILE", "")
	if got := automationStepsPathFromEnv(); got != "" {
		t.Fatalf("expected empty path, got %q", got)
	}

	t.Setenv("UI_TOOLKIT_TEST_STEPS_FILE", "upper.json")
	if got := automationStepsPathFromEnv(); got != "upper.json" {
		t.Fatalf("expected upper env path, got %q", got)
	}

	t.Setenv("ui_toolkit_test_steps_file", "lower.json")
	if got := automationStepsPathFromEnv(); got != "lower.json" {
		t.Fatalf("expected lower env to win, got %q", got)
	}

}
