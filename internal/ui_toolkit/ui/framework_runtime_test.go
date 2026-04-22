package ui

import "testing"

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
