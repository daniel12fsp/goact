package core

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDiagnosticsWriterWritesJSONL(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	dw := NewDiagnosticsWriter(&buf)

	diag := FrameDiagnostics{
		FrameIndex:         0,
		TotalFrameDuration: 16*time.Millisecond + 666*time.Microsecond,
		UIWorkDuration:     time.Millisecond,
		Rendered:           true,
	}

	if err := dw.WriteFrame(diag); err != nil {
		t.Fatalf("WriteFrame error: %v", err)
	}

	// Verify valid JSON.
	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	// Verify fields.
	if decoded["frame_index"].(float64) != 0 {
		t.Errorf("frame_index: want 0, got %v", decoded["frame_index"])
	}
	if decoded["rendered"].(bool) != true {
		t.Errorf("rendered: want true, got %v", decoded["rendered"])
	}
	if _, ok := decoded["total_frame_duration_ns"]; !ok {
		t.Error("missing total_frame_duration_ns")
	}
	if _, ok := decoded["ui_work_duration_ns"]; !ok {
		t.Error("missing ui_work_duration_ns")
	}
}

func TestDiagnosticsWriterMultipleFrames(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	dw := NewDiagnosticsWriter(&buf)

	for i := int64(0); i < 3; i++ {
		diag := FrameDiagnostics{
			FrameIndex: i,
			Rendered:   i%2 == 0,
		}
		if err := dw.WriteFrame(diag); err != nil {
			t.Fatalf("WriteFrame error at index %d: %v", i, err)
		}
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 JSON lines, got %d", len(lines))
	}

	for i, line := range lines {
		var decoded map[string]any
		if err := json.Unmarshal([]byte(line), &decoded); err != nil {
			t.Fatalf("line %d: invalid JSON: %v", i, err)
		}
		idx := decoded["frame_index"].(float64)
		if int64(idx) != int64(i) {
			t.Errorf("line %d: frame_index = %v, want %d", i, idx, i)
		}
	}
}

func TestDiagnosticsWriterSkippedFrame(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	dw := NewDiagnosticsWriter(&buf)

	diag := FrameDiagnostics{
		FrameIndex:    5,
		Rendered:      false,
		SkippedReason: "clean",
	}

	if err := dw.WriteFrame(diag); err != nil {
		t.Fatalf("WriteFrame error: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if decoded["rendered"].(bool) != false {
		t.Errorf("rendered: want false, got %v", decoded["rendered"])
	}
	if decoded["skipped_reason"].(string) != "clean" {
		t.Errorf("skipped_reason: want 'clean', got %v", decoded["skipped_reason"])
	}
	// Skipped frames should have zero total_frame_duration_ns.
	if td, ok := decoded["total_frame_duration_ns"]; !ok || td.(float64) != 0 {
		t.Errorf("total_frame_duration_ns: want 0, got %v", td)
	}
}

func TestDiagnosticsWriterConcurrentSafe(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	dw := NewDiagnosticsWriter(&buf)

	done := make(chan struct{})
	go func() {
		for i := 0; i < 50; i++ {
			_ = dw.WriteFrame(FrameDiagnostics{FrameIndex: int64(i), Rendered: true})
		}
		done <- struct{}{}
	}()
	go func() {
		for i := 50; i < 100; i++ {
			_ = dw.WriteFrame(FrameDiagnostics{FrameIndex: int64(i), Rendered: false, SkippedReason: "clean"})
		}
		done <- struct{}{}
	}()

	<-done
	<-done

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 100 {
		t.Errorf("expected 100 JSON lines, got %d", len(lines))
	}
}

func TestWriteDiagnosticsJSONLConvenience(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	diag := FrameDiagnostics{
		FrameIndex:         42,
		TotalFrameDuration: time.Millisecond,
		Rendered:           true,
	}

	if err := WriteDiagnosticsJSONL(&buf, diag); err != nil {
		t.Fatalf("WriteDiagnosticsJSONL error: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if decoded["frame_index"].(float64) != 42 {
		t.Errorf("frame_index: want 42, got %v", decoded["frame_index"])
	}
}
