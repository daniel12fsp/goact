package ui

import (
	"time"

	headlessadapter "toolkit/adapter/headless"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	"toolkit/layout"
	renderhless "toolkit/renderer/headless"
	"toolkit/styles"
)

// AppOptions configures the application runtime.
type AppOptions struct {
	Driver core.Driver
	Width  int
	Height int
	FPS    int
}

// Run bootstraps the application: creates a runtime, renders the root
// component, and drives the frame loop.
func Run(root *Node, opts AppOptions) {
	if opts.FPS <= 0 {
		opts.FPS = 60
	}
	if opts.Width <= 0 {
		opts.Width = 800
	}
	if opts.Height <= 0 {
		opts.Height = 600
	}

	clk := &systemClock{}
	rt := core.NewRuntime(clk, float64(opts.FPS))

	wc := core.WindowConfig{Width: opts.Width, Height: opts.Height, Title: "Toolkit App"}
	if _, err := opts.Driver.Init(wc); err != nil {
		return
	}
	defer func() {
		if err := opts.Driver.Close(); err != nil {
			// Driver close failures are non-fatal on shutdown.
			_ = err
		}
	}()

	pipeline := core.NewEventPipeline()
	pipeline.SetDirtyCallback(func() { rt.MarkDirty() })
	pipeline.SetDriver(opts.Driver)

	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), font.BitmapProvider())
	rt.MarkDirty()

	period := time.Second / time.Duration(opts.FPS)
	ticker := time.NewTicker(period)
	defer ticker.Stop()

	for range ticker.C {
		events, err := opts.Driver.Poll()
		if err != nil {
			return
		}
		if pipeline.Process(events, nil) {
			rt.MarkDirty()
		}

		if rt.BeginFrame() {
			w, h := opts.Driver.Size()
			if w <= 0 {
				w = opts.Width
			}
			if h <= 0 {
				h = opts.Height
			}
			viewport := flex.Rect{Width: float64(w), Height: float64(h)}

			tree := Convert(root)
			positionedNodes, _ := layout.LayoutNode(&tree.Root, viewport)
			ops := layout.BuildDrawOps(positionedNodes)

			buf := rast.Snapshot(w, h, ops, nil)
			blitBuffer(opts.Driver, buf)
			if err := opts.Driver.Present(); err != nil {
				// Present failure is non-fatal.
				_ = err
			}
			rt.EndFrame()
		}
	}
}

func blitBuffer(driver core.Driver, buf *headlessadapter.PixelBuffer) {
	switch d := driver.(type) {
	case *headlessadapter.Driver:
		if err := d.WriteBackBuffer(buf.Pixels); err != nil {
			_ = err
		}
	case interface {
		DrawPixelBuffer(*headlessadapter.PixelBuffer) error
	}:
		if err := d.DrawPixelBuffer(buf); err != nil {
			_ = err
		}
	}
}

type systemClock struct{}

func (systemClock) Now() time.Time                  { return time.Now() }
func (systemClock) Since(t time.Time) time.Duration { return time.Since(t) }
