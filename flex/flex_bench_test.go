package flex

import (
	"testing"
)

func BenchmarkCompute_10Items(b *testing.B) {
	c := NewContainer(WithSize(800, 600))
	items := make([]Item, 10)
	for i := range items {
		items[i] = Item{Width: 50, Height: 30, Grow: 1}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Compute(c, items)
	}
}

func BenchmarkCompute_100Items(b *testing.B) {
	c := NewContainer(WithSize(800, 600))
	items := make([]Item, 100)
	for i := range items {
		items[i] = Item{Width: 50, Height: 30, Grow: 1}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Compute(c, items)
	}
}

func BenchmarkCompute_1000Items(b *testing.B) {
	c := NewContainer(WithSize(800, 600))
	items := make([]Item, 1000)
	for i := range items {
		items[i] = Item{Width: 50, Height: 30, Grow: 1}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Compute(c, items)
	}
}

func BenchmarkCompute_WrapWithGrow(b *testing.B) {
	c := NewContainer(WithSize(400, 400), WithWrap(WrapWrap))
	items := make([]Item, 50)
	for i := range items {
		items[i] = Item{Width: 80, Height: 40, Grow: 1}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Compute(c, items)
	}
}

func BenchmarkCompute_Shrink(b *testing.B) {
	c := NewContainer(WithSize(200, 100))
	items := make([]Item, 20)
	for i := range items {
		items[i] = Item{Width: 100, Height: 50, Shrink: 1}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Compute(c, items)
	}
}

func BenchmarkCompute_ColumnDirection(b *testing.B) {
	c := NewContainer(WithSize(200, 800), WithDirection(DirectionColumn))
	items := make([]Item, 50)
	for i := range items {
		items[i] = Item{Width: 100, Height: 10, Grow: 1}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Compute(c, items)
	}
}
