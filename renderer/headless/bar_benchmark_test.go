package headless

import (
	"context"
	"testing"

	adapter "toolkit/adapter/headless"
	barapp "toolkit/apps/bar/app"
	barappservices "toolkit/apps/bar/app/services"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	"toolkit/styles"
	"toolkit/ui"
)

// ──────────────────────────────────────────────────────────────────────────────
// Fake service implementations (mirrors bar_unit_test.go fake services)
// ──────────────────────────────────────────────────────────────────────────────

type fakeCPUService struct{ usage float64 }

func (f *fakeCPUService) CPU() (float64, error) { return f.usage, nil }

type fakeRAMService struct {
	usedGB  float64
	totalGB float64
	pct     int
}

func (f *fakeRAMService) RAM() (float64, float64, int, error) { return f.usedGB, f.totalGB, f.pct, nil }

type fakeDiskService struct {
	usedGB  float64
	totalGB float64
	pct     int
}

func (f *fakeDiskService) Disk(string) (float64, float64, int, error) {
	return f.usedGB, f.totalGB, f.pct, nil
}

type fakeBatteryService struct {
	capacity int
	status   string
}

func (f *fakeBatteryService) Battery() (int, string, error) { return f.capacity, f.status, nil }

type fakeVolumeService struct {
	level float64
	muted bool
}

func (f *fakeVolumeService) Volume() (float64, bool, error) { return f.level, f.muted, nil }
func (f *fakeVolumeService) ToggleMute()                    {}
func (f *fakeVolumeService) LaunchMixer()                   {}
func (f *fakeVolumeService) AdjustVolume(float64)           {}

type fakeMicService struct {
	level float64
	muted bool
}

func (f *fakeMicService) Mic() (float64, bool, error) { return f.level, f.muted, nil }
func (f *fakeMicService) ToggleMic()                  {}
func (f *fakeMicService) LaunchMixer()                {}
func (f *fakeMicService) AdjustMic(float64)           {}

type fakeClockService struct{ time string }

func (f *fakeClockService) Now() string { return f.time }

type fakeWMService struct {
	detected   bool
	workspaces []barappservices.WorkspaceInfo
}

func (f *fakeWMService) Detect() bool { return f.detected }
func (f *fakeWMService) GetWorkspaces() ([]barappservices.WorkspaceInfo, error) {
	return f.workspaces, nil
}
func (f *fakeWMService) SwitchWorkspace(string) error { return nil }

type fakeMonitorService struct {
	monitors []barappservices.MonitorInfo
	changeCh chan struct{}
}

func (f *fakeMonitorService) Monitors() ([]barappservices.MonitorInfo, error) { return f.monitors, nil }
func (f *fakeMonitorService) OnChange() <-chan struct{}                       { return f.changeCh }

// ──────────────────────────────────────────────────────────────────────────────
// Bar scene setup helpers
// ──────────────────────────────────────────────────────────────────────────────

// barBenchConfig returns a populated bar app Config with fake services.
func barBenchConfig() barapp.Config {
	return barapp.Config{
		CPUService:     &fakeCPUService{usage: 42},
		RAMService:     &fakeRAMService{usedGB: 8.5, totalGB: 16.0, pct: 53},
		DiskService:    &fakeDiskService{usedGB: 200.0, totalGB: 500.0, pct: 40},
		BatteryService: &fakeBatteryService{capacity: 78, status: "Discharging"},
		VolumeService:  &fakeVolumeService{level: 65, muted: false},
		MicService:     &fakeMicService{level: 40, muted: false},
		ClockService:   &fakeClockService{time: "Wed 06(Jun)/24 03:14:15 PM"},
		WMService: &fakeWMService{
			detected: true,
			workspaces: []barappservices.WorkspaceInfo{
				{ID: "1", Name: "1", Focused: true, Output: ""},
				{ID: "2", Name: "2", Focused: false, Output: ""},
				{ID: "3", Name: "3", Focused: false, Output: ""},
				{ID: "4", Name: "4", Focused: false, Output: ""},
			},
		},
		MonitorService: &fakeMonitorService{
			monitors: []barappservices.MonitorInfo{
				{ID: "eDP-1", X: 0, Y: 0, W: 1920, H: 1080, Primary: true},
			},
			changeCh: make(chan struct{}, 1),
		},
	}
}

// newBarBenchApp creates a bar app for benchmarking and seeds all signals.
func newBarBenchApp() *barapp.App {
	bar, err := barapp.New(barBenchConfig())
	if err != nil {
		panic("barapp.New: " + err.Error())
	}
	// Seed all signal values (replicates setupAllSignals from integration tests).
	bar.Workspace.WMDetected.Set(true)
	bar.Workspace.Err.Set(false)

	bar.CPU.Usage.Set(42)
	bar.CPU.HasUsage.Set(true)
	bar.CPU.Err.Set(false)

	bar.RAM.UsedGB.Set(8.5)
	bar.RAM.TotalGB.Set(16.0)
	bar.RAM.Percentage.Set(53)
	bar.RAM.HasMetrics.Set(true)
	bar.RAM.Err.Set(false)

	bar.Disk.UsedGB.Set(200.0)
	bar.Disk.TotalGB.Set(500.0)
	bar.Disk.Percentage.Set(40)
	bar.Disk.HasMetrics.Set(true)
	bar.Disk.Err.Set(false)

	bar.Battery.Capacity.Set(78)
	bar.Battery.Status.Set("Discharging")
	bar.Battery.HasInfo.Set(true)
	bar.Battery.Err.Set(false)

	bar.Volume.Level.Set(65)
	bar.Volume.Muted.Set(false)
	bar.Volume.Err.Set(false)

	bar.Microphone.Level.Set(40)
	bar.Microphone.Muted.Set(false)
	bar.Microphone.Err.Set(false)

	return bar
}

// barBenchRasterizer pre-builds the rasterizer and draw ops for repeated use.
type barBenchRasterizer struct {
	rast *Rasterizer
	ops  []layout.DrawOp
	buf  *adapter.PixelBuffer
	w    int
	h    int
}

func newBarBenchRasterizer() *barBenchRasterizer {
	toolkitimage.SetAssetBaseDir("../apps/bar/assets/icons")

	app := newBarBenchApp()
	w, h := 1920, 36
	vp := flex.Rect{Width: float64(w), Height: float64(h)}

	fp := font.BitmapProvider()
	measurer := layout.NewFontMeasurer(fp)

	node := app.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), toolkitimage.NewLoader(toolkitimage.DefaultProvider()), measurer)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	rast := NewRasterizer(styles.DefaultRegistry(), fp)
	buf := adapter.NewPixelBuffer(w, h)

	return &barBenchRasterizer{
		rast: rast,
		ops:  ops,
		buf:  buf,
		w:    w,
		h:    h,
	}
}

// renderOnce renders one bar frame.
func (b *barBenchRasterizer) renderOnce() {
	b.rast.Rasterize(b.buf, b.ops)
}

// ──────────────────────────────────────────────────────────────────────────────
// Benchmarks
// ──────────────────────────────────────────────────────────────────────────────

// BenchmarkBarSceneHeadless renders the full bar scene (1920×36) with workspace,
// CPU, RAM, disk, battery, volume, mic, and clock components. This exercises
// text rendering, icons, gradients, and multi-op composite scenes.
//
// Run with -benchtime to control duration:
//
//	go test -bench=BenchmarkBarSceneHeadless -benchtime=60s -cpuprofile=cpu.prof -memprofile=mem.prof
func BenchmarkBarSceneHeadless(b *testing.B) {
	br := newBarBenchRasterizer()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		br.renderOnce()
	}
}

// BenchmarkBarSceneHeadlessNoText renders the bar scene without text, isolating
// the rect/image/border/gradient path to find rendering CPU spikes outside text.
func BenchmarkBarSceneHeadlessNoText(b *testing.B) {
	app := newBarBenchApp()
	w, h := 1920, 36
	vp := flex.Rect{Width: float64(w), Height: float64(h)}

	// Use nil font provider to skip text rasterization.
	measurer := layout.NewFontMeasurer(nil)
	node := app.Render(vp)
	tree, _ := ui.Convert(node, context.Background(), toolkitimage.NewLoader(toolkitimage.DefaultProvider()), measurer)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	rast := NewRasterizer(styles.DefaultRegistry(), nil)
	buf := adapter.NewPixelBuffer(w, h)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rast.Rasterize(buf, ops)
	}
}

// BenchmarkBarSceneHeadlessSingleComponent renders only the CPU component
// to isolate single-component rendering cost.
func BenchmarkBarSceneHeadlessSingleComponent(b *testing.B) {
	app := newBarBenchApp()
	w, h := 1920, 36
	vp := flex.Rect{Width: float64(w), Height: float64(h)}

	// Render just the CPU component node.
	node := ui.Row(nil, ui.Child(app.CPU))

	fp := font.BitmapProvider()
	measurer := layout.NewFontMeasurer(fp)
	tree, _ := ui.Convert(node, context.Background(), toolkitimage.NewLoader(toolkitimage.DefaultProvider()), measurer)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	rast := NewRasterizer(styles.DefaultRegistry(), fp)
	buf := adapter.NewPixelBuffer(w, h)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rast.Rasterize(buf, ops)
	}
}

// BenchmarkBarSceneHeadlessLayoutOnly measures layout + draw-op generation
// cost without rasterization.
func BenchmarkBarSceneHeadlessLayoutOnly(b *testing.B) {
	app := newBarBenchApp()
	w, h := 1920, 36
	vp := flex.Rect{Width: float64(w), Height: float64(h)}

	fp := font.BitmapProvider()
	measurer := layout.NewFontMeasurer(fp)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		node := app.Render(vp)
		tree, _ := ui.Convert(node, context.Background(), toolkitimage.NewLoader(toolkitimage.DefaultProvider()), measurer)
		positioned, _ := layout.LayoutNode(&tree.Root, vp)
		_ = layout.BuildDrawOps(positioned)
	}
}

// BenchmarkBarSceneHeadlessRenderOnly measures Render() + Convert() cost
// without layout or rasterization.
func BenchmarkBarSceneHeadlessRenderOnly(b *testing.B) {
	app := newBarBenchApp()
	w, h := 1920, 36
	vp := flex.Rect{Width: float64(w), Height: float64(h)}

	fp := font.BitmapProvider()
	measurer := layout.NewFontMeasurer(fp)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		node := app.Render(vp)
		_, _ = ui.Convert(node, context.Background(), toolkitimage.NewLoader(toolkitimage.DefaultProvider()), measurer)
	}
}

// ──────────────────────────────────────────────────────────────────────────────
// Explicitly no "testhelper" directive needed for this benchmark package.
// It does not call testing.TB methods.
// ──────────────────────────────────────────────────────────────────────────────

// Compile-time check: bar app satisfies core.AppDefinition.
var _ core.AppDefinition = (*barapp.App)(nil)
