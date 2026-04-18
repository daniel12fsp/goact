package memory

import (
	"context"
	"runtime"
	"testing"
	"time"

	"my_bar/internal/bar_components"
)

func TestMemoryLeaks_Modules(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory leak test in short mode")
	}

	mod := &testModule{name: "memory_test"}

	var statsBefore runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&statsBefore)

	for i := 0; i < 100; i++ {
		_, _ = mod.Render(context.Background())
	}

	var statsAfter runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&statsAfter)

	heapGrowth := int64(statsAfter.HeapAlloc) - int64(statsBefore.HeapAlloc)
	threshold := int64(10 * 1024 * 1024)

	if heapGrowth > threshold {
		t.Errorf("Heap grew by %d bytes, expected < %d", heapGrowth, threshold)
	}

	t.Logf("Heap growth: %d bytes", heapGrowth)
}

func TestMemoryLeaks_RenderTree(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory leak test in short mode")
	}

	var statsBefore runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&statsBefore)

	for i := 0; i < 100; i++ {
		tree := &module.RenderTree{
			Root: &module.Node{
				Type: module.NodeContainer,
				Children: []*module.Node{
					{Type: module.NodeText, Text: "test"},
					{Type: module.NodeText, Text: "test2"},
					{Type: module.NodeIcon, IconSrc: "", Text: "icon"},
				},
			},
		}
		_ = tree
	}

	runtime.GC()

	var statsAfter runtime.MemStats
	runtime.ReadMemStats(&statsAfter)

	heapGrowth := int64(statsAfter.HeapAlloc) - int64(statsBefore.HeapAlloc)
	threshold := int64(10 * 1024 * 1024)

	if heapGrowth > threshold {
		t.Errorf("Heap grew by %d bytes, expected < %d", heapGrowth, threshold)
	}

	t.Logf("Heap growth: %d bytes", heapGrowth)
}

func TestMemoryLeaks_Sandbox(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory leak test in short mode")
	}

	sandbox := module.NewSandbox(module.Limits{
		MaxGoroutines:   10,
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})

	mod := &testModule{name: "sandbox_memory_test"}

	var statsBefore runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&statsBefore)

	wrapped := module.WrapModule(mod, sandbox)

	for i := 0; i < 100; i++ {
		_, _ = wrapped.Render(context.Background())
	}

	runtime.GC()

	var statsAfter runtime.MemStats
	runtime.ReadMemStats(&statsAfter)

	heapGrowth := int64(statsAfter.HeapAlloc) - int64(statsBefore.HeapAlloc)
	threshold := int64(20 * 1024 * 1024)

	if heapGrowth > threshold {
		t.Errorf("Heap grew by %d bytes, expected < %d", heapGrowth, threshold)
	}

	t.Logf("Heap growth: %d bytes", heapGrowth)
}

func TestMemoryLeaks_LargePayloads(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory leak test in short mode")
	}

	mod := &testModule{name: "large_payload_test"}
	mod.outputFunc = func(ctx context.Context) (*module.RenderTree, error) {
		largeData := make([]byte, 1024*1024)
		return &module.RenderTree{
			Root: &module.Node{
				Type: module.NodeText,
				Text: string(largeData),
			},
		}, nil
	}

	var statsBefore runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&statsBefore)

	sandbox := module.NewSandbox(module.Limits{
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := module.WrapModule(mod, sandbox)

	for i := 0; i < 10; i++ {
		_, _ = wrapped.Render(context.Background())
	}

	runtime.GC()
	runtime.GC()

	var statsAfter runtime.MemStats
	runtime.ReadMemStats(&statsAfter)

	heapGrowth := int64(statsAfter.HeapAlloc) - int64(statsBefore.HeapAlloc)
	threshold := int64(50 * 1024 * 1024)

	if heapGrowth > threshold {
		t.Errorf("Heap grew by %d bytes, expected < %d", heapGrowth, threshold)
	}

	t.Logf("Heap growth: %d bytes", heapGrowth)
}

func TestMemoryLeaks_Goroutines(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory leak test in short mode")
	}

	initialGoroutines := runtime.NumGoroutine()

	mod := &testModule{name: "goroutine_test"}

	sandbox := module.NewSandbox(module.Limits{
		MaxGoroutines:   100,
		Timeout:         5 * time.Second,
		UpdateFrequency: time.Millisecond,
	})
	wrapped := module.WrapModule(mod, sandbox)

	for i := 0; i < 100; i++ {
		_, _ = wrapped.Render(context.Background())
	}

	time.Sleep(100 * time.Millisecond)

	finalGoroutines := runtime.NumGoroutine()

	leaked := finalGoroutines - initialGoroutines
	if leaked > 5 {
		t.Errorf("Leaked %d goroutines, initial=%d, final=%d", leaked, initialGoroutines, finalGoroutines)
	}

	t.Logf("Goroutines: initial=%d, final=%d, leaked=%d", initialGoroutines, finalGoroutines, leaked)
}

func TestMemoryLeaks_Channels(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory leak test in short mode")
	}

	var statsBefore runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&statsBefore)

	for i := 0; i < 100; i++ {
		ch := make(chan module.Event, 100)
		_ = ch
	}

	runtime.GC()

	var statsAfter runtime.MemStats
	runtime.ReadMemStats(&statsAfter)

	heapGrowth := int64(statsAfter.HeapAlloc) - int64(statsBefore.HeapAlloc)
	threshold := int64(1 * 1024 * 1024)

	if heapGrowth > threshold {
		t.Errorf("Heap grew by %d bytes, expected < %d", heapGrowth, threshold)
	}

	t.Logf("Heap growth from channels: %d bytes", heapGrowth)
}

func buildDeepTree(depth int) *module.Node {
	if depth <= 0 {
		return &module.Node{Type: module.NodeText, Text: "leaf"}
	}
	return &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{
			buildDeepTree(depth - 1),
			buildDeepTree(depth - 1),
		},
	}
}

func buildWideTree(width int) *module.Node {
	children := make([]*module.Node, width)
	for i := range children {
		children[i] = &module.Node{Type: module.NodeText, Text: "child"}
	}
	return &module.Node{
		Type:     module.NodeContainer,
		Children: children,
	}
}

func TestMemoryLeaks_NodeTrees(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory leak test in short mode")
	}

	var statsBefore runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&statsBefore)

	for i := 0; i < 100; i++ {
		tree := &module.RenderTree{Root: buildDeepTree(10)}
		_ = tree
	}

	runtime.GC()

	var statsAfter runtime.MemStats
	runtime.ReadMemStats(&statsAfter)

	heapGrowth := int64(statsAfter.HeapAlloc) - int64(statsBefore.HeapAlloc)
	threshold := int64(30 * 1024 * 1024)

	if heapGrowth > threshold {
		t.Errorf("Heap grew by %d bytes, expected < %d", heapGrowth, threshold)
	}

	t.Logf("Heap growth: %d bytes", heapGrowth)
}

func TestMemoryLeaks_WideTree(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory leak test in short mode")
	}

	var statsBefore runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&statsBefore)

	for i := 0; i < 100; i++ {
		tree := &module.RenderTree{Root: buildWideTree(100)}
		_ = tree
	}

	runtime.GC()

	var statsAfter runtime.MemStats
	runtime.ReadMemStats(&statsAfter)

	heapGrowth := int64(statsAfter.HeapAlloc) - int64(statsBefore.HeapAlloc)
	threshold := int64(30 * 1024 * 1024)

	if heapGrowth > threshold {
		t.Errorf("Heap grew by %d bytes, expected < %d", heapGrowth, threshold)
	}

	t.Logf("Heap growth: %d bytes", heapGrowth)
}

func TestMemoryLeaks_LongRunning(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory leak test in short mode")
	}

	sandbox := module.NewSandbox(module.Limits{
		MaxGoroutines:   10,
		Timeout:         5 * time.Second,
		UpdateFrequency: 10 * time.Millisecond,
	})

	mod := &testModule{name: "long_running"}

	wrapped := module.WrapModule(mod, sandbox)

	var statsBefore runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&statsBefore)

	for i := 0; i < 1000; i++ {
		_, _ = wrapped.Render(context.Background())
	}

	runtime.GC()

	var statsAfter runtime.MemStats
	runtime.ReadMemStats(&statsAfter)

	heapGrowth := int64(statsAfter.HeapAlloc) - int64(statsBefore.HeapAlloc)
	threshold := int64(50 * 1024 * 1024)

	if heapGrowth > threshold {
		t.Errorf("Heap grew by %d bytes, expected < %d", heapGrowth, threshold)
	}

	t.Logf("Heap growth after 1000 calls: %d bytes", heapGrowth)
}

type testModule struct {
	name       string
	outputFunc func(context.Context) (*module.RenderTree, error)
}

func (m *testModule) Name() string                      { return m.name }
func (m *testModule) Capabilities() []module.Capability { return nil }
func (m *testModule) Render(ctx context.Context) (*module.RenderTree, error) {
	if m.outputFunc != nil {
		return m.outputFunc(ctx)
	}
	return &module.RenderTree{Root: &module.Node{Type: module.NodeText, Text: "test"}}, nil
}
func (m *testModule) Start(ctx context.Context, host module.ModuleHost) error { return nil }
func (m *testModule) Stop() error                                             { return nil }
func (m *testModule) SetPosition(x int)                                       {}
func (m *testModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}
