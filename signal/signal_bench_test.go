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

func BenchmarkSignalSetManyTrackedUnbatched(b *testing.B) {
	signals := make([]*Signal[int], 8)
	for i := range signals {
		signals[i] = New(0)
	}
	tr := NewTracker(nil)
	tr.Track(func() {
		for _, s := range signals {
			_ = s.Get()
		}
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, s := range signals {
			s.Set(i)
		}
	}
}

func BenchmarkSignalSetManyTrackedBatched(b *testing.B) {
	signals := make([]*Signal[int], 8)
	for i := range signals {
		signals[i] = New(0)
	}
	tr := NewTracker(nil)
	tr.Track(func() {
		for _, s := range signals {
			_ = s.Get()
		}
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Batch(func() {
			for _, s := range signals {
				s.Set(i)
			}
		})
	}
}
