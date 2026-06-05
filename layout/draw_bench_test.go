package layout

import (
	"testing"

	"toolkit/flex"
	"toolkit/render"
)

func BenchmarkDrawOpBuilder_Empty(b *testing.B) {
	builder := NewDrawOpBuilder()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		builder.Build(nil)
	}
}

func BenchmarkDrawOpBuilder_SingleNode(b *testing.B) {
	builder := NewDrawOpBuilder()
	nodes := []PositionedNode{
		{
			Node: render.RenderNode{Kind: render.KindView, Style: "box"},
			Rect: flex.Rect{X: 0, Y: 0, Width: 100, Height: 100},
			Z:    0,
		},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		builder.Build(nodes)
	}
}

func BenchmarkDrawOpBuilder_10Nodes(b *testing.B) {
	builder := NewDrawOpBuilder()
	nodes := make([]PositionedNode, 10)
	for i := range nodes {
		nodes[i] = PositionedNode{
			Node: render.RenderNode{Kind: render.KindView, Style: "box"},
			Rect: flex.Rect{X: float64(i * 10), Y: 0, Width: 50, Height: 50},
			Z:    i,
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		builder.Build(nodes)
	}
}

func BenchmarkDrawOpBuilder_100Nodes(b *testing.B) {
	builder := NewDrawOpBuilder()
	nodes := make([]PositionedNode, 100)
	for i := range nodes {
		kind := render.KindView
		switch i % 3 {
		case 0:
			kind = render.KindText
		case 1:
			kind = render.KindImage
		}
		nodes[i] = PositionedNode{
			Node: render.RenderNode{Kind: kind, Style: "item", ImagePixels: []byte{0, 0, 0, 0}, ImageWidth: 1, ImageHeight: 1},
			Rect: flex.Rect{X: float64((i % 10) * 80), Y: float64((i / 10) * 60), Width: 70, Height: 50},
			Z:    i,
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		builder.Build(nodes)
	}
}

func BenchmarkDrawOpBuilder_MixedKinds(b *testing.B) {
	builder := NewDrawOpBuilder()
	nodes := []PositionedNode{
		{Node: render.RenderNode{Kind: render.KindView, Style: "bg"}, Rect: flex.Rect{X: 0, Y: 0, Width: 200, Height: 200}, Z: 0},
		{Node: render.RenderNode{Kind: render.KindText, Style: "title"}, Rect: flex.Rect{X: 10, Y: 10, Width: 180, Height: 30}, Z: 1},
		{Node: render.RenderNode{Kind: render.KindImage, Style: "photo", ImagePixels: []byte{0, 0, 0, 0}, ImageWidth: 1, ImageHeight: 1}, Rect: flex.Rect{X: 10, Y: 50, Width: 64, Height: 64}, Z: 2},
		{Node: render.RenderNode{Kind: render.KindStack, Style: ""}, Rect: flex.Rect{X: 0, Y: 0, Width: 200, Height: 200}, Z: 0},
		{Node: render.RenderNode{Kind: render.KindView, Style: "overlay"}, Rect: flex.Rect{X: 50, Y: 50, Width: 100, Height: 100}, Z: 3},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		builder.Build(nodes)
	}
}
