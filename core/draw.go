package core

import (
	"toolkit/layout"
)

// FrameBuffer carries rendered pixel data from the rasteriser to the driver.
type FrameBuffer struct {
	Width  int
	Height int
	Pixels []byte
}

// FrameBufferDrawer is implemented by platform drivers that can accept
// rendered frame buffers for presentation.
type FrameBufferDrawer interface {
	DrawFrameBuffer(buf FrameBuffer) error
}

// DrawFrame is a utility that rasterises draw ops into a frame buffer
// and pushes it to the driver, if the driver supports it.
//
// Deprecated: applications should manage their own rasteriser and
// call snapshot/present directly.
func DrawFrame(driver Driver, buf FrameBuffer, ops []layout.DrawOp) error {
	if d, ok := driver.(FrameBufferDrawer); ok {
		return d.DrawFrameBuffer(buf)
	}
	return nil
}
