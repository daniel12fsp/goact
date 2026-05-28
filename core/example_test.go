package core_test

import (
	"fmt"
	"time"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
)

// emptyClock returns a fixed time for deterministic examples.
type emptyClock struct{}

func (emptyClock) Now() time.Time                  { return time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC) }
func (emptyClock) Since(t time.Time) time.Duration { return time.Since(t) }

func ExampleEvent() {
	e := &core.Event{Type: core.EventClick}
	e.PreventDefault()
	e.StopPropagation()
	fmt.Println(e.DefaultPrevented(), e.PropagationStopped())
	// Output: true true
}

func ExampleRuntime_MarkDirty() {
	rt := core.NewRuntime(emptyClock{}, 60)
	dirty := rt.MarkDirty()
	fmt.Println(dirty)
	// Output: true
}

func ExampleFrameInfo_OverBudget() {
	f := core.FrameInfo{Total: 20 * time.Millisecond}
	fmt.Println(f.OverBudget())
	// Output: true
}

func ExampleFrameBudget() {
	fmt.Println(core.FrameBudget)
	// Output: 16.666666ms
}

func ExampleHitTest() {
	results := []core.HitResult{
		{Target: nil, Region: layout.HitRegion{Rect: flex.Rect{X: 0, Y: 0, Width: 100, Height: 100}, Z: 0}},
		{Target: nil, Region: layout.HitRegion{Rect: flex.Rect{X: 10, Y: 10, Width: 50, Height: 50}, Z: 1}},
	}
	hit := core.HitTest(25, 25, results)
	if hit != nil && hit.Region.Z == 1 {
		fmt.Println("topmost hit at z=1")
	}
	// Output: topmost hit at z=1
}

func ExampleMetricsFromFrames() {
	frames := []core.FrameInfo{
		{Total: 5 * time.Millisecond},
		{Total: 10 * time.Millisecond},
		{Total: 15 * time.Millisecond},
	}
	m := core.MetricsFromFrames(frames)
	fmt.Println(m.MinFrameTime, m.MaxFrameTime, m.AvgFrameTime)
	// Output: 5ms 15ms 10ms
}

func ExampleCapabilities() {
	// Zero value: all false.
	var caps core.Capabilities
	fmt.Println("zero HardwareAccelerated:", caps.HardwareAccelerated)

	// Populated profile.
	desk := core.Capabilities{
		HardwareAccelerated: true,
		HighDPI:             true,
		Pointer:             true,
		Keyboard:            true,
		Clipboard:           true,
	}
	fmt.Println("desktop Pointer:", desk.Pointer)
	fmt.Println("desktop Touch:", desk.Touch)
	// Output: zero HardwareAccelerated: false
	// desktop Pointer: true
	// desktop Touch: false
}

func ExampleRuntime_EndFrame() {
	rt := core.NewRuntime(emptyClock{}, 60)
	rt.MarkDirty()
	rt.BeginFrame()
	rt.EndFrame()
	fmt.Println(rt.Counters().TotalFrames)
	// Output: 1
}

func ExampleRuntime_ShouldFrame() {
	rt := core.NewRuntime(emptyClock{}, 0) // uncapped
	rt.MarkDirty()
	fmt.Println(rt.ShouldFrame())
	// Output: true
}

func ExampleSnapshotBuilder() {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	b := core.NewSnapshotBuilder(now)
	snap := b.WithTexts([]string{"hello"}).Build()
	fmt.Println(snap.Texts.String())
	// Output: hello
}

func ExampleRuntimeSnapshot_ComponentByName() {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	snap := core.NewSnapshotBuilder(now).
		WithSignals(core.SignalSnapshot{Name: "count", Value: "42"}).
		Build()

	c, ok := snap.ComponentByName("count")
	if ok {
		fmt.Println(c.Kind, c.Signals[0].Value)
	}
	// Output: Signal 42
}
