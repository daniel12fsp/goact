package core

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
