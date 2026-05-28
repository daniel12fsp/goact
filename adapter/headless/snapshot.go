package headless

import (
	"time"

	"toolkit/core"
)

// PixelBuffer represents an offscreen RGBA pixel surface.
// Each pixel is 4 bytes: R, G, B, A.
type PixelBuffer struct {
	Width  int
	Height int
	Pixels []byte
}

// NewPixelBuffer creates an RGBA pixel buffer of the given dimensions.
// All pixels are initialised to transparent black (0, 0, 0, 0).
func NewPixelBuffer(width, height int) *PixelBuffer {
	if width <= 0 {
		width = 1
	}
	if height <= 0 {
		height = 1
	}
	return &PixelBuffer{
		Width:  width,
		Height: height,
		Pixels: make([]byte, width*height*4),
	}
}

// Copy returns a deep copy of the pixel buffer.
func (pb *PixelBuffer) Copy() *PixelBuffer {
	if pb == nil {
		return nil
	}
	pixels := make([]byte, len(pb.Pixels))
	copy(pixels, pb.Pixels)
	return &PixelBuffer{
		Width:  pb.Width,
		Height: pb.Height,
		Pixels: pixels,
	}
}

// CursorRecord captures a cursor state change at a point in time.
type CursorRecord struct {
	Time  time.Time
	Shape core.CursorShape
	X, Y  int
}

// DPI stores horizontal and vertical dots-per-inch values.
type DPI struct {
	X float64
	Y float64
}

// Snapshot captures the full state of the headless driver for test assertions.
type Snapshot struct {
	Width        int               `json:"width"`
	Height       int               `json:"height"`
	DPI          DPI               `json:"dpi"`
	CursorShape  core.CursorShape  `json:"cursorShape"`
	CursorX      int               `json:"cursorX"`
	CursorY      int               `json:"cursorY"`
	CursorRecord []CursorRecord    `json:"cursorRecord,omitempty"`
	ClipData     map[string]string `json:"clipData,omitempty"`
	FrameCount   int               `json:"frameCount"`
	Metrics      core.Metrics      `json:"metrics"`
	PresentCount int               `json:"presentCount"`
}

// Snapshot captures the entire driver state for deterministic assertions.
func (d *Driver) Snapshot() Snapshot {
	d.mu.Lock()
	defer d.mu.Unlock()

	clipData := make(map[string]string, len(d.clip.data))
	for k, v := range d.clip.data {
		clipData[k] = v
	}

	history := make([]CursorRecord, len(d.cursorHistory))
	copy(history, d.cursorHistory)

	return Snapshot{
		Width:        d.width,
		Height:       d.height,
		DPI:          d.dpi,
		CursorShape:  d.cursorShape,
		CursorX:      d.cursorX,
		CursorY:      d.cursorY,
		CursorRecord: history,
		ClipData:     clipData,
		FrameCount:   len(d.frameInfos),
		Metrics:      core.MetricsFromFrames(d.frameInfos),
		PresentCount: d.presentCount,
	}
}
