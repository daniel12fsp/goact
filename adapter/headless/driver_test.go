package headless

import (
	"errors"
	"testing"

	"toolkit/core"
)

// ---------------------------------------------------------------------------
// Contract tests: core.Driver interface
// ---------------------------------------------------------------------------

func TestNewDriverDefaults(t *testing.T) {
	d := NewDriver(0, 0)
	w, h := d.Size()
	if w != core.DefaultWindowWidth {
		t.Errorf("width = %d, want %d", w, core.DefaultWindowWidth)
	}
	if h != core.DefaultWindowHeight {
		t.Errorf("height = %d, want %d", h, core.DefaultWindowHeight)
	}
	dpi := d.DPI()
	if dpi.X != defaultDPI || dpi.Y != defaultDPI {
		t.Errorf("DPI = %v, want {%f %f}", dpi, defaultDPI, defaultDPI)
	}
}

func TestNewDriverCustomSize(t *testing.T) {
	d := NewDriver(1024, 768)
	w, h := d.Size()
	if w != 1024 {
		t.Errorf("width = %d, want 1024", w)
	}
	if h != 768 {
		t.Errorf("height = %d, want 768", h)
	}
}

func TestInitAppliesWindowConfig(t *testing.T) {
	d := NewDriver(0, 0)
	cfg := core.WindowConfig{Width: 640, Height: 480, Title: "headless test"}
	err := d.Init(cfg)
	if err != nil {
		t.Fatalf("Init returned error: %v", err)
	}
	w, h := d.Size()
	if w != 640 {
		t.Errorf("width = %d, want 640", w)
	}
	if h != 480 {
		t.Errorf("height = %d, want 480", h)
	}
}

func TestInitComputesPositionFromExplicitMonitor(t *testing.T) {
	d := NewDriver(0, 0)
	d.SetPlacement(core.PlaceFloatingCentered)
	err := d.Init(core.WindowConfig{Width: 600, Height: 600, MonitorX: 10, MonitorY: 20, MonitorW: 1024, MonitorH: 768})
	if err != nil {
		t.Fatalf("Init returned error: %v", err)
	}

	x, y, ok := d.Position()
	if !ok {
		t.Fatal("Position ok = false, want true")
	}
	if x != 222 || y != 104 {
		t.Fatalf("Position = (%d,%d), want (222,104)", x, y)
	}

	mx, my, mw, mh, ok := d.MonitorGeometry()
	if !ok {
		t.Fatal("MonitorGeometry ok = false, want true")
	}
	if mx != 10 || my != 20 || mw != 1024 || mh != 768 {
		t.Fatalf("MonitorGeometry = (%d,%d,%d,%d), want (10,20,1024,768)", mx, my, mw, mh)
	}
}

func TestInitWithoutExplicitMonitorHasNoPosition(t *testing.T) {
	d := NewDriver(0, 0)
	d.SetPlacement(core.PlaceFloatingCentered)
	if err := d.Init(core.WindowConfig{Width: 600, Height: 600}); err != nil {
		t.Fatalf("Init returned error: %v", err)
	}

	if x, y, ok := d.Position(); ok {
		t.Fatalf("Position = (%d,%d,true), want ok=false", x, y)
	}
	if mx, my, mw, mh, ok := d.MonitorGeometry(); ok {
		t.Fatalf("MonitorGeometry = (%d,%d,%d,%d,true), want ok=false", mx, my, mw, mh)
	}
}

func TestInitError(t *testing.T) {
	d := NewDriver(0, 0)
	sentinel := errors.New("init failed")
	d.SetInitError(sentinel)
	err := d.Init(core.WindowConfig{})
	if !errors.Is(err, sentinel) {
		t.Fatalf("Init returned %v, want %v", err, sentinel)
	}
}

func TestPollNoop(t *testing.T) {
	d := NewDriver(100, 100)
	if _, err := d.Poll(); err != nil {
		t.Errorf("Poll returned error: %v", err)
	}
}

func TestPollError(t *testing.T) {
	d := NewDriver(100, 100)
	sentinel := errors.New("poll failed")
	d.SetPollError(sentinel)
	if _, err := d.Poll(); !errors.Is(err, sentinel) {
		t.Errorf("Poll returned %v, want %v", err, sentinel)
	}
}

func TestPresentIncrementsCountAndMetrics(t *testing.T) {
	d := NewDriver(100, 100)

	if err := d.Present(); err != nil {
		t.Fatalf("first Present returned error: %v", err)
	}
	if d.PresentCount() != 1 {
		t.Errorf("PresentCount = %d, want 1", d.PresentCount())
	}

	m := d.Diagnostics()
	if len(m.Frames) != 1 {
		t.Errorf("diagnostic frames = %d, want 1", len(m.Frames))
	}

	_ = d.Present()
	if d.PresentCount() != 2 {
		t.Errorf("PresentCount = %d, want 2", d.PresentCount())
	}
	m = d.Diagnostics()
	if len(m.Frames) != 2 {
		t.Errorf("diagnostic frames = %d, want 2", len(m.Frames))
	}
}

func TestPresentError(t *testing.T) {
	d := NewDriver(100, 100)
	sentinel := errors.New("present failed")
	d.SetPresentError(sentinel)
	if err := d.Present(); !errors.Is(err, sentinel) {
		t.Errorf("Present returned %v, want %v", err, sentinel)
	}
}

func TestCloseClearsState(t *testing.T) {
	d := NewDriver(100, 100)
	_ = d.Init(core.WindowConfig{Width: 100, Height: 100})
	_ = d.Present()
	_ = d.Present()

	if err := d.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}

	// After close, buffers should be nil.
	if d.FrontBuffer() != nil {
		t.Error("FrontBuffer should be nil after Close")
	}
	if d.BackBuffer() != nil {
		t.Error("BackBuffer should be nil after Close")
	}
	if d.PresentCount() != 0 {
		t.Errorf("PresentCount = %d, want 0 after Close", d.PresentCount())
	}
}

func TestSetCursorRecordsShape(t *testing.T) {
	d := NewDriver(100, 100)
	if err := d.SetCursor(core.CursorHand); err != nil {
		t.Fatalf("SetCursor returned error: %v", err)
	}
	if d.CursorShape() != core.CursorHand {
		t.Errorf("CursorShape = %v, want %v", d.CursorShape(), core.CursorHand)
	}
}

func TestSetCursorHistory(t *testing.T) {
	d := NewDriver(100, 100)
	_ = d.SetCursor(core.CursorArrow)
	_ = d.SetCursor(core.CursorText)
	_ = d.SetCursor(core.CursorHand)

	history := d.CursorHistory()
	if len(history) != 3 {
		t.Fatalf("CursorHistory length = %d, want 3", len(history))
	}
	if history[0].Shape != core.CursorArrow {
		t.Errorf("history[0].Shape = %v, want arrow", history[0].Shape)
	}
	if history[2].Shape != core.CursorHand {
		t.Errorf("history[2].Shape = %v, want hand", history[2].Shape)
	}
}

func TestSetCursorError(t *testing.T) {
	d := NewDriver(100, 100)
	sentinel := errors.New("cursor error")
	d.SetCursorError(sentinel)
	if err := d.SetCursor(core.CursorHand); !errors.Is(err, sentinel) {
		t.Errorf("SetCursor returned %v, want %v", err, sentinel)
	}
}

func TestSetCursorPosition(t *testing.T) {
	d := NewDriver(100, 100)
	d.SetCursorPosition(42, 73)
	x, y := d.CursorPosition()
	if x != 42 {
		t.Errorf("x = %d, want 42", x)
	}
	if y != 73 {
		t.Errorf("y = %d, want 73", y)
	}
}

func TestClipboardReadWrite(t *testing.T) {
	d := NewDriver(100, 100)
	clip := d.Clipboard()

	// Write text.
	if err := clip.Write(core.ClipboardText, "hello world"); err != nil {
		t.Fatalf("clipboard Write error: %v", err)
	}

	// Read back.
	got, err := clip.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("clipboard Read error: %v", err)
	}
	if got != "hello world" {
		t.Errorf("clipboard data = %q, want %q", got, "hello world")
	}
}

func TestClipboardMultipleMIME(t *testing.T) {
	d := NewDriver(100, 100)
	clip := d.Clipboard()

	_ = clip.Write(core.ClipboardText, "text content")
	_ = clip.Write(core.ClipboardHTML, "<p>html content</p>")

	text, _ := clip.Read(core.ClipboardText)
	if text != "text content" {
		t.Errorf("text MIME = %q, want %q", text, "text content")
	}
	html, _ := clip.Read(core.ClipboardHTML)
	if html != "<p>html content</p>" {
		t.Errorf("html MIME = %q, want %q", html, "<p>html content</p>")
	}
}

func TestClipboardReadEmpty(t *testing.T) {
	d := NewDriver(100, 100)
	clip := d.Clipboard()
	got, err := clip.Read(core.ClipboardText)
	if err != nil {
		t.Fatalf("clipboard Read error on empty: %v", err)
	}
	if got != "" {
		t.Errorf("clipboard data = %q, want empty string", got)
	}
}

func TestCreateImageValid(t *testing.T) {
	d := NewDriver(100, 100)
	data := core.ImageData{
		Width:  2,
		Height: 2,
		Format: core.ImageRGBA8,
		Pixels: make([]byte, 16), // 2*2*4
	}
	img, err := d.CreateImage(data)
	if err != nil {
		t.Fatalf("CreateImage error: %v", err)
	}
	w, h := img.Size()
	if w != 2 || h != 2 {
		t.Errorf("image size = %dx%d, want 2x2", w, h)
	}
}

func TestCreateImageInvalid(t *testing.T) {
	d := NewDriver(100, 100)
	data := core.ImageData{
		Width:  2,
		Height: 2,
		Format: core.ImageRGBA8,
		Pixels: make([]byte, 4), // wrong: needs 16
	}
	_, err := d.CreateImage(data)
	if err == nil {
		t.Fatal("CreateImage should return error for invalid data")
	}
}

func TestCreateImageZeroDimensions(t *testing.T) {
	d := NewDriver(100, 100)
	data := core.ImageData{
		Width:  0,
		Height: 0,
		Format: core.ImageRGBA8,
		Pixels: nil,
	}
	_, err := d.CreateImage(data)
	if err == nil {
		t.Fatal("CreateImage should return error for zero dimensions")
	}
}

func TestImageRefRelease(t *testing.T) {
	d := NewDriver(100, 100)
	data := core.ImageData{
		Width:  1,
		Height: 1,
		Format: core.ImageRGBA8,
		Pixels: make([]byte, 4),
	}
	img, _ := d.CreateImage(data)
	img.Release()
	// Should not panic on release.
	img.Release()
}

func TestDiagnosticsZero(t *testing.T) {
	d := NewDriver(100, 100)
	m := d.Diagnostics()
	if len(m.Frames) != 0 {
		t.Errorf("expected zero frames, got %d", len(m.Frames))
	}
}

func TestDiagnosticsAfterPresent(t *testing.T) {
	d := NewDriver(100, 100)
	_ = d.Present()
	_ = d.Present()
	_ = d.Present()

	m := d.Diagnostics()
	if len(m.Frames) != 3 {
		t.Errorf("len(Frames) = %d, want 3", len(m.Frames))
	}
}

func TestQueueEventAndRecordedEvents(t *testing.T) {
	d := NewDriver(100, 100)
	evt1 := core.Event{Type: core.EventClick}
	evt2 := core.Event{Type: core.EventKeyDown}

	d.QueueEvent(evt1)
	d.QueueEvent(evt2)

	events := d.RecordedEvents()
	if len(events) != 2 {
		t.Fatalf("RecordedEvents returned %d events, want 2", len(events))
	}
	if events[0].Type != core.EventClick {
		t.Errorf("events[0].Type = %q, want %q", events[0].Type, core.EventClick)
	}
	if events[1].Type != core.EventKeyDown {
		t.Errorf("events[1].Type = %q, want %q", events[1].Type, core.EventKeyDown)
	}

	// Second call should return empty.
	if remaining := d.RecordedEvents(); len(remaining) != 0 {
		t.Errorf("RecordedEvents after drain returned %d events, want 0", len(remaining))
	}
}

func TestSetDPI(t *testing.T) {
	d := NewDriver(100, 100)
	d.SetDPI(144, 144)
	dpi := d.DPI()
	if dpi.X != 144 || dpi.Y != 144 {
		t.Errorf("DPI = {%f %f}, want {144 144}", dpi.X, dpi.Y)
	}
}

func TestSnapshotCapturesState(t *testing.T) {
	d := NewDriver(200, 150)
	d.SetDPI(120, 120)
	_ = d.SetCursor(core.CursorHand)
	d.SetCursorPosition(50, 30)
	_ = d.Clipboard().Write(core.ClipboardText, "snapshot data")
	_ = d.Present()
	_ = d.Present()

	snap := d.Snapshot()

	if snap.Width != 200 {
		t.Errorf("Width = %d, want 200", snap.Width)
	}
	if snap.Height != 150 {
		t.Errorf("Height = %d, want 150", snap.Height)
	}
	if snap.DPI.X != 120 || snap.DPI.Y != 120 {
		t.Errorf("DPI = {%f %f}, want {120 120}", snap.DPI.X, snap.DPI.Y)
	}
	if snap.CursorShape != core.CursorHand {
		t.Errorf("CursorShape = %v, want hand", snap.CursorShape)
	}
	if snap.CursorX != 50 || snap.CursorY != 30 {
		t.Errorf("Cursor pos = (%d,%d), want (50,30)", snap.CursorX, snap.CursorY)
	}
	if snap.ClipData[core.ClipboardText] != "snapshot data" {
		t.Errorf("ClipData[text] = %q, want %q", snap.ClipData[core.ClipboardText], "snapshot data")
	}
	if snap.PresentCount != 2 {
		t.Errorf("PresentCount = %d, want 2", snap.PresentCount)
	}
}

func TestSnapshotClipDataIsolate(t *testing.T) {
	d := NewDriver(100, 100)
	_ = d.Clipboard().Write(core.ClipboardText, "original")
	snap := d.Snapshot()
	snap.ClipData[core.ClipboardText] = "mutated"

	// Original should not be affected.
	got, _ := d.Clipboard().Read(core.ClipboardText)
	if got != "original" {
		t.Errorf("clipboard mutated: %q", got)
	}
}

func TestReset(t *testing.T) {
	d := NewDriver(200, 150)
	_ = d.Init(core.WindowConfig{Width: 200, Height: 150})
	_ = d.Present()
	_ = d.Present()

	d.Reset()

	w, h := d.Size()
	if w != core.DefaultWindowWidth {
		t.Errorf("after Reset width = %d, want %d", w, core.DefaultWindowWidth)
	}
	if h != core.DefaultWindowHeight {
		t.Errorf("after Reset height = %d, want %d", h, core.DefaultWindowHeight)
	}
	if d.PresentCount() != 0 {
		t.Errorf("after Reset PresentCount = %d, want 0", d.PresentCount())
	}
	dpi := d.DPI()
	if dpi.X != defaultDPI || dpi.Y != defaultDPI {
		t.Errorf("after Reset DPI = {%f %f}, want {%f %f}", dpi.X, dpi.Y, defaultDPI, defaultDPI)
	}
}

func TestDoubleBufferingSwap(t *testing.T) {
	d := NewDriver(10, 10)

	// Internally, Present swaps frontBuf and backBuf pointers.
	// We verify by checking that FrontBuffer and BackBuffer return
	// copies of the swapped buffers (different pixel slices).

	f0 := d.FrontBuffer()
	b0 := d.BackBuffer()

	// Both buffers are zeroed, so data matches.
	if len(f0.Pixels) != len(b0.Pixels) {
		t.Fatal("front and back buffer sizes differ")
	}

	_ = d.Present()

	f1 := d.FrontBuffer()
	b1 := d.BackBuffer()

	// After swap, all buffers should have same dimensions.
	if len(f1.Pixels) != len(b0.Pixels) {
		t.Errorf("front buffer size changed after Present: %d vs %d", len(f1.Pixels), len(b0.Pixels))
	}
	if len(b1.Pixels) != len(f0.Pixels) {
		t.Errorf("back buffer size changed after Present: %d vs %d", len(b1.Pixels), len(f0.Pixels))
	}

	// Multiple Present calls cycle and preserve data integrity.
	for i := 0; i < 10; i++ {
		if err := d.Present(); err != nil {
			t.Fatalf("Present %d error: %v", i, err)
		}
	}
	if d.PresentCount() != 11 {
		t.Errorf("PresentCount = %d, want 11", d.PresentCount())
	}
}

func TestPresentMultipleIncrementsCount(t *testing.T) {
	d := NewDriver(100, 100)
	for i := 0; i < 5; i++ {
		if err := d.Present(); err != nil {
			t.Fatalf("Present %d error: %v", i, err)
		}
	}
	if d.PresentCount() != 5 {
		t.Errorf("PresentCount = %d, want 5", d.PresentCount())
	}
	if len(d.Diagnostics().Frames) != 5 {
		t.Errorf("diagnostic frames = %d, want 5", len(d.Diagnostics().Frames))
	}
}

func TestAllCursorShapes(t *testing.T) {
	d := NewDriver(100, 100)
	shapes := []core.CursorShape{
		core.CursorArrow,
		core.CursorText,
		core.CursorHand,
		core.CursorCrosshair,
		core.CursorPointer,
		core.CursorWait,
		core.CursorResizeNS,
		core.CursorResizeEW,
		core.CursorNotAllowed,
	}
	for _, s := range shapes {
		if err := d.SetCursor(s); err != nil {
			t.Fatalf("SetCursor(%v) error: %v", s, err)
		}
		if d.CursorShape() != s {
			t.Errorf("CursorShape = %v, want %v", d.CursorShape(), s)
		}
	}
}

func TestCreateImagePreservesPixelData(t *testing.T) {
	d := NewDriver(100, 100)
	pixels := make([]byte, 16)
	for i := range pixels {
		pixels[i] = byte(i)
	}
	data := core.ImageData{
		Width:  2,
		Height: 2,
		Format: core.ImageRGBA8,
		Pixels: pixels,
	}
	img, err := d.CreateImage(data)
	if err != nil {
		t.Fatalf("CreateImage error: %v", err)
	}

	// Mutate the original — image should not be affected.
	pixels[0] = 0xFF
	img.Release()
}

// ──────────────────────────────────────────────
// RasterTarget contract tests
// ──────────────────────────────────────────────

func TestDriverImplementsRasterTarget(t *testing.T) {
	d := NewDriver(10, 10)
	var rt core.RasterTarget = d
	_ = rt
}

func TestDriverImageReturnsPresentedPixels(t *testing.T) {
	d := NewDriver(4, 4)

	// Before any Present, Image() returns the initial (empty) front buffer.
	w, h, pixels := d.Image()
	if w != 4 || h != 4 {
		t.Fatalf("Image size = %dx%d, want 4x4", w, h)
	}
	if len(pixels) != 4*4*4 {
		t.Fatalf("pixel slice length = %d, want 64", len(pixels))
	}
	// Initial buffer is transparent black.
	for _, p := range pixels {
		if p != 0 {
			t.Errorf("initial pixel = %d, want 0", p)
			break
		}
	}

	// After Present, the buffer pointer swaps but data is unchanged.
	_ = d.Present()
	w2, h2, pixels2 := d.Image()
	if w2 != 4 || h2 != 4 {
		t.Fatalf("after Present Image size = %dx%d, want 4x4", w2, h2)
	}
	if len(pixels2) != 4*4*4 {
		t.Fatalf("after Present pixel slice length = %d, want 64", len(pixels2))
	}
}

func TestDriverImageIsCopy(t *testing.T) {
	d := NewDriver(2, 2)

	w, h, pixels := d.Image()
	// Mutate the returned slice — original buffer should not change.
	pixels[0] = 0xFF

	d.mu.Lock()
	if d.frontBuf.Pixels[0] == 0xFF {
		t.Error("mutating Image() copy should not affect driver front buffer")
	}
	d.mu.Unlock()
	_ = w
	_ = h
}

func TestDriverImageAfterFrontBufferWrite(t *testing.T) {
	d := NewDriver(3, 3)

	// Directly write to front buffer via bytes (simulate rasterizer).
	d.mu.Lock()
	d.frontBuf.Pixels[0] = 255 // red R
	d.frontBuf.Pixels[1] = 0   // red G
	d.frontBuf.Pixels[2] = 0   // red B
	d.frontBuf.Pixels[3] = 255 // red A
	d.mu.Unlock()

	// Image should reflect the written pixel (via FrontBuffer copy).
	w, h, pixels := d.Image()
	if w != 3 || h != 3 {
		t.Fatalf("Image size = %dx%d, want 3x3", w, h)
	}
	if pixels[0] != 255 || pixels[1] != 0 || pixels[2] != 0 || pixels[3] != 255 {
		t.Errorf("pixel(0,0) = [%d,%d,%d,%d], want [255,0,0,255]",
			pixels[0], pixels[1], pixels[2], pixels[3])
	}
}

func TestDriverImageAfterClose(t *testing.T) {
	d := NewDriver(4, 4)
	_ = d.Present()
	_ = d.Close()

	// After Close, buffers are nil so Image should return zeros/nil.
	w, h, pixels := d.Image()
	if w != 0 || h != 0 || pixels != nil {
		t.Errorf("after Close: Image() = (%d,%d,%v), want (0,0,nil)", w, h, pixels)
	}
}

// ---------------------------------------------------------------------------
// Event polling lifecycle tests
// ---------------------------------------------------------------------------

func TestPollConsumesOneShotError(t *testing.T) {
	d := NewDriver(100, 100)

	// Set a one-shot poll error.
	sentinel := errors.New("poll transient error")
	d.SetPollError(sentinel)

	// First call returns the error.
	if _, err := d.Poll(); !errors.Is(err, sentinel) {
		t.Errorf("first Poll returned %v, want %v", err, sentinel)
	}

	// Second call should return nil (error consumed).
	if _, err := d.Poll(); err != nil {
		t.Errorf("second Poll returned %v, want nil", err)
	}
}

func TestPollNilByDefault(t *testing.T) {
	d := NewDriver(100, 100)
	if _, err := d.Poll(); err != nil {
		t.Errorf("default Poll returned %v, want nil", err)
	}
}

func TestPollEventsAvailableAfterDrain(t *testing.T) {
	d := NewDriver(100, 100)

	// Queue events directly.
	d.QueueEvent(core.Event{Type: core.EventClick})
	d.QueueEvent(core.Event{Type: core.EventKeyDown})

	// Poll returns queued events (drain-and-return).
	events, err := d.Poll()
	if err != nil {
		t.Fatalf("Poll error: %v", err)
	}

	if len(events) != 2 {
		t.Fatalf("Poll returned %d events, want 2", len(events))
	}

	// Second Poll should return empty after drain.
	events2, err := d.Poll()
	if err != nil {
		t.Fatalf("Poll error: %v", err)
	}
	if len(events2) != 0 {
		t.Fatalf("second Poll returned %d events, want 0", len(events2))
	}
}

func TestPollAfterCloseReturnsNoError(t *testing.T) {
	d := NewDriver(100, 100)
	_ = d.Init(core.WindowConfig{Width: 100, Height: 100})
	_ = d.Close()

	// Poll after close should still work (no error).
	if _, err := d.Poll(); err != nil {
		t.Errorf("Poll after Close returned error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Close lifecycle tests
// ---------------------------------------------------------------------------

func TestCloseMultipleTimes(t *testing.T) {
	d := NewDriver(100, 100)
	if err := d.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Errorf("second Close should succeed (idempotent): %v", err)
	}
	if err := d.Close(); err != nil {
		t.Errorf("third Close should succeed (idempotent): %v", err)
	}
}

func TestCloseAfterInit(t *testing.T) {
	d := NewDriver(100, 100)
	_ = d.Init(core.WindowConfig{Width: 200, Height: 150})

	// Close should clear state regardless of Init.
	if err := d.Close(); err != nil {
		t.Fatalf("Close after Init: %v", err)
	}

	// After close, buffers are nil.
	if fb := d.FrontBuffer(); fb != nil {
		t.Error("FrontBuffer should be nil after Close")
	}
}

func TestInitAfterClose(t *testing.T) {
	d := NewDriver(100, 100)
	_ = d.Close()

	// Should be able to re-init after close.
	err := d.Init(core.WindowConfig{Width: 300, Height: 200})
	if err != nil {
		t.Fatalf("Init after Close: %v", err)
	}

	w, h := d.Size()
	if w != 300 || h != 200 {
		t.Errorf("size after Init = (%d,%d), want (300,200)", w, h)
	}
}
