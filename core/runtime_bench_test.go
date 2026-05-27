package core

import (
	"testing"
	"time"
)

func BenchmarkRuntimeMarkDirty(b *testing.B) {
	rt := NewRuntime(&fakeClock{}, 0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rt.MarkDirty()
	}
}

func BenchmarkRuntimeBeginEndFrame(b *testing.B) {
	rt := NewRuntime(&fakeClock{}, 0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rt.MarkDirty()
		if rt.BeginFrame() {
			rt.EndFrame()
		}
	}
}

func BenchmarkRuntimeNoopFrame(b *testing.B) {
	rt := NewRuntime(&fakeClock{}, 0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// No MarkDirty → no frame work, idle only.
		rt.BeginFrame()
	}
}

func BenchmarkRuntimeDirtyLoop(b *testing.B) {
	rt := NewRuntime(&fakeClock{}, 0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rt.MarkDirty()
		if rt.BeginFrame() {
			rt.EndFrame()
		}
		rt.MarkDirty()
		if rt.BeginFrame() {
			rt.EndFrame()
		}
	}
}

func BenchmarkRuntimeCappedFramerate(b *testing.B) {
	fc := &fakeClock{}
	rt := NewRuntime(fc, 60)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rt.MarkDirty()
		if rt.BeginFrame() {
			rt.EndFrame()
		}
		fc.Advance(time.Millisecond) // 1ms steps → most frames suppressed at 60 Hz
	}
}

func BenchmarkRuntimeCounters(b *testing.B) {
	rt := NewRuntime(&fakeClock{}, 0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = rt.Counters()
	}
}
