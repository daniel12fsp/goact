package signal

import "testing"

func BenchmarkSignalGet(b *testing.B) {
	s := New(42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s.Get()
	}
}

func BenchmarkSignalSet(b *testing.B) {
	s := New(0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Set(i)
	}
}

func BenchmarkSignalGetSet(b *testing.B) {
	s := New(0)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Set(i)
		_ = s.Get()
	}
}

func BenchmarkSignalSetSameValue(b *testing.B) {
	s := New(42)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Set(42) // identical write, should be no-op
	}
}

func BenchmarkSignalWithTracker(b *testing.B) {
	s := New(0)
	tr := NewTracker(nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tr.Track(func() {
			_ = s.Get()
		})
	}
}
