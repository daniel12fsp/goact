package core

import "time"

// FrameCounters tracks cumulative frame statistics.
type FrameCounters struct {
	TotalFrames   int64
	IdleFrames    int64
	SkippedDraws  int64
	DroppedFrames int64
}

// RecordFrame updates TotalFrames.
func (c *FrameCounters) RecordFrame() { c.TotalFrames++ }

// RecordIdle increments the idle frame counter.
func (c *FrameCounters) RecordIdle() { c.IdleFrames++ }

// RecordSkippedDraw increments the skipped draw counter.
func (c *FrameCounters) RecordSkippedDraw() { c.SkippedDraws++ }

// RecordDroppedFrame increments the dropped frame counter.
func (c *FrameCounters) RecordDroppedFrame() { c.DroppedFrames++ }

// Zero returns true when all counters are zero.
func (c FrameCounters) Zero() bool {
	return c.TotalFrames == 0 &&
		c.IdleFrames == 0 &&
		c.SkippedDraws == 0 &&
		c.DroppedFrames == 0
}

// MetricsFromFrames computes aggregate metrics from a slice of frame info.
func MetricsFromFrames(frames []FrameInfo) Metrics {
	m := Metrics{Frames: frames}
	if len(frames) == 0 {
		return m
	}
	m.MinFrameTime = frames[0].Total
	m.MaxFrameTime = frames[0].Total
	var sum time.Duration
	for _, f := range frames {
		if f.Total < m.MinFrameTime {
			m.MinFrameTime = f.Total
		}
		if f.Total > m.MaxFrameTime {
			m.MaxFrameTime = f.Total
		}
		sum += f.Total
		if f.OverBudget() {
			m.DroppedFrames++
		}
	}
	m.AvgFrameTime = sum / time.Duration(len(frames))
	return m
}
