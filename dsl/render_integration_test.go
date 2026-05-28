package dsl

import (
	"testing"

	"toolkit/flex"
	"toolkit/styles"
)

func TestWithStyleAssignsStableStyleIDAndRegistersDescriptor(t *testing.T) {
	n := Text("visible", WithStyle(
		styles.WithForeground(styles.NewColor(9, 8, 7, 255)),
	))
	if n.Style == "" {
		t.Fatal("Text WithStyle left RenderNode.Style empty")
	}
	rs, ok := styles.DefaultRegistry().Resolve(n.Style)
	if !ok {
		t.Fatalf("style %q was not registered in default registry", n.Style)
	}
	if rs.Foreground != styles.NewColor(9, 8, 7, 255) {
		t.Fatalf("registered foreground = %v, want %v", rs.Foreground, styles.NewColor(9, 8, 7, 255))
	}
}

func TestLeafConstructorsSetDefaultFlexItemSizes(t *testing.T) {
	text := Text("abc")
	if it := flex.ItemFor(text); it.Width != 24 || it.Height != 14 {
		t.Fatalf("Text item = %+v, want width=24 height=14", it)
	}
	button := Button("OK")
	if it := flex.ItemFor(button); it.Width != 32 || it.Height != 24 {
		t.Fatalf("Button item = %+v, want width=32 height=24", it)
	}
}
