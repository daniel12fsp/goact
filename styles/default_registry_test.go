package styles

import "testing"

func TestDefaultRegistry_RegisterDescriptorResolves(t *testing.T) {
	id := ID("unit-default-registry")
	d := New(WithBackground(NewColor(1, 2, 3, 255)), WithOpacity(0.75))

	DefaultRegistry().RegisterDescriptor(id, d)

	got, ok := DefaultRegistry().Resolve(id)
	if !ok {
		t.Fatalf("DefaultRegistry().Resolve(%q) not found", id)
	}
	if got.Background != d.Background || got.Opacity != d.Opacity {
		t.Fatalf("resolved descriptor = %+v, want %+v", got.Descriptor, d)
	}
}
