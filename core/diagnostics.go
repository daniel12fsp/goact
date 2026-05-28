package core

import "time"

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
	FrameIndex int64

	// TotalFrameDuration is the full frame processing time.
	TotalFrameDuration time.Duration

	// UIWorkDuration is the time spent on app update/layout/render work.
	UIWorkDuration time.Duration

	// Rendered indicates whether a render/present occurred.
	Rendered bool

	// SkippedReason is populated when Rendered is false.
	SkippedReason string
}

// Metrics aggregates frame diagnostics over a window.
type Metrics struct {
	Frames        []FrameInfo
	MinFrameTime  time.Duration
	MaxFrameTime  time.Duration
	AvgFrameTime  time.Duration
	DroppedFrames int
}
