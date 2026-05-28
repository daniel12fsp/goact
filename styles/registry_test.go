package styles

import (
	"testing"
)

func TestRegistry_RegisterAndResolve(t *testing.T) {
	r := NewRegistry()

	btnID := ID("button")
	r.Register(btnID,
		WithBackground(NewColor(0, 120, 212, 255)),
		WithForeground(NewColor(255, 255, 255, 255)),
		WithOpacity(1.0),
		WithSize(100, 40),
		WithPadding(8),
		WithMargin(4),
	)

	got, ok := r.Resolve(btnID)
	if !ok {
		t.Fatal("Resolve returned false for registered ID")
	}

	if got.Background.String() != "rgba(0,120,212,255)" {
		t.Errorf("Background = %q, want rgba(0,120,212,255)", got.Background.String())
	}
	if got.Foreground.String() != "rgba(255,255,255,255)" {
		t.Errorf("Foreground = %q, want rgba(255,255,255,255)", got.Foreground.String())
	}
	if got.Opacity != 1.0 {
		t.Errorf("Opacity = %v, want 1.0", got.Opacity)
	}
	if got.Width != 100 || got.Height != 40 {
		t.Errorf("Size = (%v,%v), want (100,40)", got.Width, got.Height)
	}
}

func TestRegistry_ResolveUnknown(t *testing.T) {
	r := NewRegistry()
	_, ok := r.Resolve("nonexistent")
	if ok {
		t.Error("Resolve for unknown ID returned true")
	}
}

func TestRegistry_MustResolve(t *testing.T) {
	r := NewRegistry()
	r.Register("active", WithOpacity(0.8))

	got := r.MustResolve("active")
	if got.Opacity != 0.8 {
		t.Errorf("MustResolve Opacity = %v, want 0.8", got.Opacity)
	}
}

func TestRegistry_MustResolvePanic(t *testing.T) {
	r := NewRegistry()
	defer func() {
		if v := recover(); v == nil {
			t.Error("MustResolve did not panic for unknown ID")
		}
	}()
	r.MustResolve("unknown")
}

func TestRegistry_RegisterReturnsID(t *testing.T) {
	r := NewRegistry()
	want := ID("my-id")
	got := r.Register(want)
	if got != want {
		t.Errorf("Register returned %q, want %q", got, want)
	}
}

func TestRegistry_OverwriteExisting(t *testing.T) {
	r := NewRegistry()
	r.Register("dup", WithOpacity(0.5))
	r.Register("dup", WithOpacity(1.0))

	got := r.MustResolve("dup")
	if got.Opacity != 1.0 {
		t.Errorf("after overwrite Opacity = %v, want 1.0", got.Opacity)
	}
}

func TestRegistry_DeterministicResolution(t *testing.T) {
	// Multiple resolutions of the same ID must return identical values.
	r := NewRegistry()
	r.Register("stable", WithSize(320, 240))

	a := r.MustResolve("stable")
	b := r.MustResolve("stable")

	if a.Width != b.Width || a.Height != b.Height {
		t.Error("non-deterministic resolution")
	}
}

func TestRegistry_DefaultsApplied(t *testing.T) {
	r := NewRegistry()
	r.Register("defaults")

	got := r.MustResolve("defaults")
	if got.Opacity != 1.0 {
		t.Errorf("default Opacity = %v, want 1.0", got.Opacity)
	}
}

func TestRegistry_MultipleIDs(t *testing.T) {
	r := NewRegistry()
	r.Register("a", WithSize(10, 20))
	r.Register("b", WithSize(30, 40))

	ra := r.MustResolve("a")
	rb := r.MustResolve("b")

	if ra.Width != 10 || ra.Height != 20 {
		t.Errorf("a has size (%v,%v), want (10,20)", ra.Width, ra.Height)
	}
	if rb.Width != 30 || rb.Height != 40 {
		t.Errorf("b has size (%v,%v), want (30,40)", rb.Width, rb.Height)
	}
}
