package core

import (
	"testing"
	"time"
)

// ──────────────────────────────────────────────
// WindowConfig normalization tests
// ──────────────────────────────────────────────

func TestWindowConfigDefaultValues(t *testing.T) {
	t.Parallel()
	cfg := &WindowConfig{}
	cfg.Normalize()

	if cfg.Width != DefaultWindowWidth {
		t.Errorf("Width: want %d, got %d", DefaultWindowWidth, cfg.Width)
	}
	if cfg.Height != DefaultWindowHeight {
		t.Errorf("Height: want %d, got %d", DefaultWindowHeight, cfg.Height)
	}
	if cfg.Title != DefaultWindowTitle {
		t.Errorf("Title: want %q, got %q", DefaultWindowTitle, cfg.Title)
	}
}

func TestWindowConfigPreservesExplicitValues(t *testing.T) {
	t.Parallel()
	cfg := &WindowConfig{Width: 1920, Height: 1080, Title: "My App"}
	cfg.Normalize()

	if cfg.Width != 1920 {
		t.Errorf("Width: want 1920, got %d", cfg.Width)
	}
	if cfg.Height != 1080 {
		t.Errorf("Height: want 1080, got %d", cfg.Height)
	}
	if cfg.Title != "My App" {
		t.Errorf("Title: want %q, got %q", "My App", cfg.Title)
	}
}

func TestWindowConfigClampsToMin(t *testing.T) {
	t.Parallel()
	cfg := &WindowConfig{Width: 100, Height: 100, MinWidth: 800, MinHeight: 600}
	cfg.Normalize()

	if cfg.Width != 800 {
		t.Errorf("Width: want 800 (clamped to MinWidth), got %d", cfg.Width)
	}
	if cfg.Height != 600 {
		t.Errorf("Height: want 600 (clamped to MinHeight), got %d", cfg.Height)
	}
}

func TestWindowConfigClampsToMax(t *testing.T) {
	t.Parallel()
	cfg := &WindowConfig{Width: 4000, Height: 4000, MaxWidth: 1920, MaxHeight: 1080}
	cfg.Normalize()

	if cfg.Width != 1920 {
		t.Errorf("Width: want 1920 (clamped to MaxWidth), got %d", cfg.Width)
	}
	if cfg.Height != 1080 {
		t.Errorf("Height: want 1080 (clamped to MaxHeight), got %d", cfg.Height)
	}
}

func TestWindowConfigZeroMinMaxNoOp(t *testing.T) {
	t.Parallel()
	cfg := &WindowConfig{Width: 100, Height: 100, MinWidth: 0, MaxWidth: 0}
	cfg.Normalize()

	// When Min/Max are 0, they should be ignored. Explicit values survive.
	if cfg.Width != 100 {
		t.Errorf("Width: want 100 (explicit, no min/max clamp), got %d", cfg.Width)
	}
	if cfg.Height != 100 {
		t.Errorf("Height: want 100 (explicit, no min/max clamp), got %d", cfg.Height)
	}
}

func TestWindowConfigChaining(t *testing.T) {
	t.Parallel()
	cfg := (&WindowConfig{}).Normalize()

	if cfg.Width != DefaultWindowWidth {
		t.Errorf("chained Normalize: Width want %d, got %d", DefaultWindowWidth, cfg.Width)
	}
}

// ──────────────────────────────────────────────
// Cursor contract tests
// ──────────────────────────────────────────────

func TestCursorShapeString(t *testing.T) {
	t.Parallel()
	tests := []struct {
		shape CursorShape
		want  string
	}{
		{CursorArrow, "arrow"},
		{CursorText, "text"},
		{CursorHand, "hand"},
		{CursorCrosshair, "crosshair"},
		{CursorPointer, "pointer"},
		{CursorWait, "wait"},
		{CursorResizeNS, "resize-ns"},
		{CursorResizeEW, "resize-ew"},
		{CursorNotAllowed, "not-allowed"},
	}

	for _, tt := range tests {
		got := tt.shape.String()
		if got != tt.want {
			t.Errorf("CursorShape(%d).String() = %q, want %q", tt.shape, got, tt.want)
		}
	}
}

func TestCursorShapeUnknownDefaultsToArrow(t *testing.T) {
	t.Parallel()
	var s CursorShape = 99
	if s.String() != "arrow" {
		t.Errorf("unknown CursorShape.String(): want %q, got %q", "arrow", s.String())
	}
}

// ──────────────────────────────────────────────
// Clipboard contract tests
// ──────────────────────────────────────────────

func TestClipboardConstants(t *testing.T) {
	t.Parallel()
	if ClipboardText != "text/plain" {
		t.Errorf("ClipboardText: want %q, got %q", "text/plain", ClipboardText)
	}
	if ClipboardHTML != "text/html" {
		t.Errorf("ClipboardHTML: want %q, got %q", "text/html", ClipboardHTML)
	}
}

// fakeClipboard implements Clipboard for in-test verification.
type fakeClipboard struct {
	data map[string]string
}

func (fc *fakeClipboard) Read(mime string) (string, error) {
	return fc.data[mime], nil
}

func (fc *fakeClipboard) Write(mime, data string) error {
	if fc.data == nil {
		fc.data = make(map[string]string)
	}
	fc.data[mime] = data
	return nil
}

func TestFakeClipboardWriteThenRead(t *testing.T) {
	t.Parallel()
	cb := &fakeClipboard{}

	if err := cb.Write(ClipboardText, "hello"); err != nil {
		t.Fatalf("Write: unexpected error: %v", err)
	}

	got, err := cb.Read(ClipboardText)
	if err != nil {
		t.Fatalf("Read: unexpected error: %v", err)
	}
	if got != "hello" {
		t.Errorf("Read: want %q, got %q", "hello", got)
	}
}

func TestFakeClipboardReadEmpty(t *testing.T) {
	t.Parallel()
	cb := &fakeClipboard{}

	got, err := cb.Read(ClipboardText)
	if err != nil {
		t.Fatalf("Read: unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("Read on empty clipboard: want %q, got %q", "", got)
	}
}

func TestFakeClipboardMultipleMIMETypes(t *testing.T) {
	t.Parallel()
	cb := &fakeClipboard{}

	if err := cb.Write(ClipboardText, "text data"); err != nil {
		t.Fatalf("Write text: %v", err)
	}
	if err := cb.Write(ClipboardHTML, "<p>html</p>"); err != nil {
		t.Fatalf("Write html: %v", err)
	}

	if got, _ := cb.Read(ClipboardText); got != "text data" {
		t.Errorf("text: want %q, got %q", "text data", got)
	}
	if got, _ := cb.Read(ClipboardHTML); got != "<p>html</p>" {
		t.Errorf("html: want %q, got %q", "<p>html</p>", got)
	}
}

// ──────────────────────────────────────────────
// Image contract tests
// ──────────────────────────────────────────────

func TestImageDataValidRGBA8(t *testing.T) {
	t.Parallel()
	data := ImageData{
		Width:  16,
		Height: 16,
		Format: ImageRGBA8,
		Pixels: make([]byte, 16*16*4),
	}
	if !data.Valid() {
		t.Error("expected valid RGBA8 ImageData")
	}
}

func TestImageDataInvalidDimensions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		data ImageData
	}{
		{"zero width", ImageData{Width: 0, Height: 10, Format: ImageRGBA8, Pixels: make([]byte, 0)}},
		{"zero height", ImageData{Width: 10, Height: 0, Format: ImageRGBA8, Pixels: make([]byte, 0)}},
		{"negative width", ImageData{Width: -1, Height: 10, Format: ImageRGBA8, Pixels: make([]byte, 0)}},
		{"negative height", ImageData{Width: 10, Height: -1, Format: ImageRGBA8, Pixels: make([]byte, 0)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.data.Valid() {
				t.Errorf("expected Valid() == false for %s", tt.name)
			}
		})
	}
}

func TestImageDataInvalidPixelSize(t *testing.T) {
	t.Parallel()
	data := ImageData{
		Width:  16,
		Height: 16,
		Format: ImageRGBA8,
		Pixels: make([]byte, 16*16*3), // should be 16*16*4
	}
	if data.Valid() {
		t.Error("expected Valid() == false for mismatched pixel buffer size")
	}
}

func TestImageDataUnknownFormat(t *testing.T) {
	t.Parallel()
	data := ImageData{
		Width:  16,
		Height: 16,
		Format: ImageFormat(99),
		Pixels: make([]byte, 16*16*4),
	}
	if data.Valid() {
		t.Error("expected Valid() == false for unknown format")
	}
}

// fakeImageRef implements ImageRef for in-test verification.
type fakeImageRef struct {
	width, height int
	released      bool
}

func (fi *fakeImageRef) Size() (int, int) { return fi.width, fi.height }

func (fi *fakeImageRef) Release() { fi.released = true }

func TestFakeImageRefSize(t *testing.T) {
	t.Parallel()
	img := &fakeImageRef{width: 32, height: 32}

	w, h := img.Size()
	if w != 32 || h != 32 {
		t.Errorf("Size: want (32,32), got (%d,%d)", w, h)
	}
}

func TestFakeImageRefRelease(t *testing.T) {
	t.Parallel()
	img := &fakeImageRef{width: 16, height: 16}

	if img.released {
		t.Error("expected released == false before Release()")
	}
	img.Release()
	if !img.released {
		t.Error("expected released == true after Release()")
	}
}

// ──────────────────────────────────────────────
// Diagnostics contract tests
// ──────────────────────────────────────────────

func TestMetricsFromFramesSingle(t *testing.T) {
	t.Parallel()
	frames := []FrameInfo{
		{Total: 10 * time.Millisecond},
	}
	m := MetricsFromFrames(frames)
	if m.MinFrameTime != 10*time.Millisecond {
		t.Errorf("MinFrameTime: want %v, got %v", 10*time.Millisecond, m.MinFrameTime)
	}
	if m.MaxFrameTime != 10*time.Millisecond {
		t.Errorf("MaxFrameTime: want %v, got %v", 10*time.Millisecond, m.MaxFrameTime)
	}
	if m.AvgFrameTime != 10*time.Millisecond {
		t.Errorf("AvgFrameTime: want %v, got %v", 10*time.Millisecond, m.AvgFrameTime)
	}
}

func TestMetricsFromFramesMultiple(t *testing.T) {
	t.Parallel()
	frames := []FrameInfo{
		{Total: 5 * time.Millisecond},
		{Total: 10 * time.Millisecond},
		{Total: 15 * time.Millisecond},
	}
	m := MetricsFromFrames(frames)
	if m.MinFrameTime != 5*time.Millisecond {
		t.Errorf("MinFrameTime: want %v, got %v", 5*time.Millisecond, m.MinFrameTime)
	}
	if m.MaxFrameTime != 15*time.Millisecond {
		t.Errorf("MaxFrameTime: want %v, got %v", 15*time.Millisecond, m.MaxFrameTime)
	}
	if m.AvgFrameTime != 10*time.Millisecond {
		t.Errorf("AvgFrameTime: want %v, got %v", 10*time.Millisecond, m.AvgFrameTime)
	}
}

func TestMetricsDroppedFrames(t *testing.T) {
	t.Parallel()
	overBudget := FrameBudget + time.Millisecond
	frames := []FrameInfo{
		{Total: FrameBudget - time.Millisecond}, // on budget
		{Total: overBudget},                     // over budget
		{Total: overBudget},                     // over budget
	}
	m := MetricsFromFrames(frames)
	if m.DroppedFrames != 2 {
		t.Errorf("DroppedFrames: want 2, got %d", m.DroppedFrames)
	}
}

// ──────────────────────────────────────────────
// Fake Driver contract test (inline — no testkit dependency)
// ──────────────────────────────────────────────

type contractFakeDriver struct {
	initCfg    *WindowConfig
	pollC      int
	presentC   int
	closeC     int
	cursorC    int
	clipboard  Clipboard
	lastCursor CursorShape
	lastImage  ImageData
	metrics    Metrics
}

func (d *contractFakeDriver) Init(config WindowConfig) (Target, error) {
	d.initCfg = &config
	return &noopTarget{}, nil
}

func (d *contractFakeDriver) Poll() ([]Event, error) { d.pollC++; return nil, nil }
func (d *contractFakeDriver) Present() error         { d.presentC++; return nil }
func (d *contractFakeDriver) Size() (int, int)       { return 800, 600 }
func (d *contractFakeDriver) Close() error           { d.closeC++; return nil }
func (d *contractFakeDriver) SetCursor(shape CursorShape) error {
	d.cursorC++
	d.lastCursor = shape
	return nil
}
func (d *contractFakeDriver) Clipboard() Clipboard { return d.clipboard }
func (d *contractFakeDriver) CreateImage(data ImageData) (ImageRef, error) {
	d.lastImage = data
	return &fakeImageRef{width: data.Width, height: data.Height}, nil
}
func (d *contractFakeDriver) Chan() <-chan Event   { return nil }
func (d *contractFakeDriver) Diagnostics() Metrics { return d.metrics }

type noopTarget struct{}

func (noopTarget) HandleEvent(Event)    {}
func (noopTarget) NodeIdentity() string { return "" }

func TestFakeDriverContractInit(t *testing.T) {
	t.Parallel()
	fd := &contractFakeDriver{}

	cfg := WindowConfig{Width: 1024, Height: 768}
	target, err := fd.Init(cfg)
	if err != nil {
		t.Fatalf("Init: unexpected error: %v", err)
	}
	if target == nil {
		t.Fatal("Init: expected non-nil target")
	}
	if fd.initCfg == nil || fd.initCfg.Width != 1024 || fd.initCfg.Height != 768 {
		t.Errorf("Init config not recorded correctly: %+v", fd.initCfg)
	}
}

func TestFakeDriverContractPollPresentClose(t *testing.T) {
	t.Parallel()
	fd := &contractFakeDriver{}

	if _, err := fd.Poll(); err != nil {
		t.Errorf("Poll: %v", err)
	}
	if err := fd.Present(); err != nil {
		t.Errorf("Present: %v", err)
	}
	if err := fd.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}

	if fd.pollC != 1 || fd.presentC != 1 || fd.closeC != 1 {
		t.Errorf("call counts: poll=%d present=%d close=%d, want all 1", fd.pollC, fd.presentC, fd.closeC)
	}
}

func TestFakeDriverContractSetCursor(t *testing.T) {
	t.Parallel()
	fd := &contractFakeDriver{}

	if err := fd.SetCursor(CursorHand); err != nil {
		t.Errorf("SetCursor: %v", err)
	}
	if fd.cursorC != 1 {
		t.Errorf("SetCursor call count: want 1, got %d", fd.cursorC)
	}
	if fd.lastCursor != CursorHand {
		t.Errorf("lastCursor: want %v, got %v", CursorHand, fd.lastCursor)
	}
}

func TestFakeDriverContractClipboard(t *testing.T) {
	t.Parallel()
	fd := &contractFakeDriver{clipboard: &fakeClipboard{data: make(map[string]string)}}
	cb := fd.Clipboard()

	if cb == nil {
		t.Fatal("Clipboard: expected non-nil")
	}

	if err := cb.Write(ClipboardText, "test data"); err != nil {
		t.Fatalf("Clipboard.Write: %v", err)
	}
	got, err := cb.Read(ClipboardText)
	if err != nil {
		t.Fatalf("Clipboard.Read: %v", err)
	}
	if got != "test data" {
		t.Errorf("clipboard content: want %q, got %q", "test data", got)
	}
}

func TestFakeDriverContractCreateImage(t *testing.T) {
	t.Parallel()
	fd := &contractFakeDriver{}

	data := ImageData{Width: 32, Height: 32, Format: ImageRGBA8, Pixels: make([]byte, 32*32*4)}
	img, err := fd.CreateImage(data)
	if err != nil {
		t.Fatalf("CreateImage: %v", err)
	}
	if img == nil {
		t.Fatal("CreateImage: expected non-nil ImageRef")
	}

	w, h := img.Size()
	if w != 32 || h != 32 {
		t.Errorf("ImageRef.Size: want (32,32), got (%d,%d)", w, h)
	}

	if fd.lastImage.Width != 32 || fd.lastImage.Height != 32 {
		t.Errorf("recorded ImageData: want (32,32), got (%d,%d)", fd.lastImage.Width, fd.lastImage.Height)
	}
}

func TestFakeDriverContractDiagnostics(t *testing.T) {
	t.Parallel()
	fd := &contractFakeDriver{
		metrics: Metrics{
			Frames:        []FrameInfo{{Total: 8 * time.Millisecond}},
			MinFrameTime:  8 * time.Millisecond,
			MaxFrameTime:  8 * time.Millisecond,
			AvgFrameTime:  8 * time.Millisecond,
			DroppedFrames: 0,
		},
	}

	m := fd.Diagnostics()
	if len(m.Frames) != 1 {
		t.Errorf("Frames: want 1, got %d", len(m.Frames))
	}
	if m.MinFrameTime != 8*time.Millisecond {
		t.Errorf("MinFrameTime: want %v, got %v", 8*time.Millisecond, m.MinFrameTime)
	}
}

func TestFakeDriverContractSize(t *testing.T) {
	t.Parallel()
	fd := &contractFakeDriver{}
	w, h := fd.Size()
	if w != 800 || h != 600 {
		t.Errorf("Size: want (800,600), got (%d,%d)", w, h)
	}
}
