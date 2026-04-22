package ui

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"my_bar/internal/log"
	"my_bar/internal/ui_toolkit/ui/components"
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
			want:  components.RenderColor{R: 0x11, G: 0x22, B: 0x33, A: 0xff},
			valid: true,
		},
		{
			name:  "rgba without hash",
			in:    "11223344",
			want:  components.RenderColor{R: 0x11, G: 0x22, B: 0x33, A: 0x44},
			valid: true,
		},
		{
			name:  "uppercase hex",
			in:    "#A1B2C3D4",
			want:  components.RenderColor{R: 0xa1, G: 0xb2, B: 0xc3, A: 0xd4},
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

	fallback := components.RenderColor{R: 30, G: 30, B: 30, A: 255}
	got := parseThemeRenderColor("#xyz", "Background", fallback)
	if got != fallback {
		t.Fatalf("expected fallback color, got %+v", got)
	}

	out := buf.String()
	if !strings.Contains(out, "invalid theme color") {
		t.Fatalf("expected warning log, got %q", out)
	}
	if !strings.Contains(out, "field=Background") {
		t.Fatalf("expected field in warning log, got %q", out)
	}
}
