package core

import (
	"encoding/json"
	"io"
	"sync"
	"time"

	"toolkit/ferror"
)

// FrameBudget is the target time per frame at 60 FPS (≈16.67 ms).
const FrameBudget = time.Millisecond * 100 / 6 // 16.666… ms

// FrameInfo captures timing data for one frame.
type FrameInfo struct {
	Start       time.Time
	End         time.Time
	CPUDuration time.Duration
	GPUDuration time.Duration
	Total       time.Duration
}

// OverBudget reports whether the frame exceeded the 60 FPS budget.
func (f FrameInfo) OverBudget() bool { return f.Total > FrameBudget }

// FrameDiagnostics captures per-frame metrics for diagnostics output.
// This is the observable diagnostic record for one frame loop iteration.
type FrameDiagnostics struct {
	// FrameIndex is the monotonic frame sequence number.
	FrameIndex int64 `json:"frame_index"`

	// TotalFrameDuration is the full frame processing time.
	TotalFrameDuration time.Duration `json:"total_frame_duration_ns"`

	// UIWorkDuration is the time spent on app update/layout/render work.
	UIWorkDuration time.Duration `json:"ui_work_duration_ns"`

	// Rendered indicates whether a render/present occurred.
	Rendered bool `json:"rendered"`

	// SkippedReason is populated when Rendered is false.
	SkippedReason string `json:"skipped_reason,omitempty"`

	// Errors collects framework errors that occurred during this frame.
	Errors []ferror.Diagnostics `json:"errors,omitempty"`

	// EventTraces collects pipeline/focus diagnostic trace lines for this frame.
	// Only populated when diagnostics are enabled.
	EventTraces []string `json:"event_traces,omitempty"`
}

// Metrics aggregates frame diagnostics over a window.
type Metrics struct {
	Frames        []FrameInfo
	MinFrameTime  time.Duration
	MaxFrameTime  time.Duration
	AvgFrameTime  time.Duration
	DroppedFrames int
}

// DiagnosticsWriter writes per-frame diagnostics as JSON Lines to an io.Writer.
type DiagnosticsWriter struct {
	w   io.Writer
	enc *json.Encoder
	mu  sync.Mutex
}

// NewDiagnosticsWriter creates a DiagnosticsWriter that writes JSON Lines
// diagnostics to w. Each WriteFrame call produces one JSON line.
func NewDiagnosticsWriter(w io.Writer) *DiagnosticsWriter {
	return &DiagnosticsWriter{
		w:   w,
		enc: json.NewEncoder(w),
	}
}

// WriteFrame encodes one FrameDiagnostics as a JSON Line and writes it.
// Returns any encoding or write error.
func (dw *DiagnosticsWriter) WriteFrame(diag FrameDiagnostics) error {
	dw.mu.Lock()
	defer dw.mu.Unlock()
	return dw.enc.Encode(diag)
}

// WriteDiagnosticsJSONL is a convenience function that marshals a
// FrameDiagnostics value to a single JSON line and writes it to w.
func WriteDiagnosticsJSONL(w io.Writer, diag FrameDiagnostics) error {
	return json.NewEncoder(w).Encode(diag)
}
