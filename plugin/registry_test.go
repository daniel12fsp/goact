package plugin

import "testing"

func TestRegisterAndResolveEmpty(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	order, err := r.Resolve()
	if err != nil {
		t.Fatalf("unexpected error on empty registry: %v", err)
	}
	if len(order) != 0 {
		t.Fatalf("expected empty order, got %d plugins", len(order))
	}
}

func TestSinglePluginResolution(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	r.Register(Info{ID: "a", Name: "Plugin A", Version: "1.0.0"})

	order, err := r.Resolve()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(order) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(order))
	}
	if order[0].ID != "a" {
		t.Fatalf("expected plugin 'a', got %q", order[0].ID)
	}
}

func TestDependencyOrderDeterministic(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	r.Register(Info{ID: "a", Name: "A", Dependencies: []ID{"b"}})
	r.Register(Info{ID: "b", Name: "B", Dependencies: []ID{"c"}})
	r.Register(Info{ID: "c", Name: "C"})

	// Resolve multiple times and check consistency
	for i := 0; i < 10; i++ {
		order, err := r.Resolve()
		if err != nil {
			t.Fatalf("iteration %d: unexpected error: %v", i, err)
		}
		if len(order) != 3 {
			t.Fatalf("iteration %d: expected 3 plugins, got %d", i, len(order))
		}
		// Dependencies must appear before dependents
		pos := make(map[ID]int)
		for j, info := range order {
			pos[info.ID] = j
		}
		if pos["c"] > pos["b"] {
			t.Fatalf("iteration %d: dependency 'c' should precede 'b'", i)
		}
		if pos["b"] > pos["a"] {
			t.Fatalf("iteration %d: dependency 'b' should precede 'a'", i)
		}
	}
}

func TestMissingDependencyError(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	r.Register(Info{ID: "a", Dependencies: []ID{"missing"}})

	_, err := r.Resolve()
	if err == nil {
		t.Fatal("expected error for missing dependency, got nil")
	}
}

func TestCircularDependencyError(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	r.Register(Info{ID: "a", Dependencies: []ID{"b"}})
	r.Register(Info{ID: "b", Dependencies: []ID{"a"}})

	_, err := r.Resolve()
	if err == nil {
		t.Fatal("expected error for circular dependency, got nil")
	}
}

func TestPluginCount(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	if c := r.PluginCount(); c != 0 {
		t.Fatalf("expected count 0, got %d", c)
	}
	r.Register(Info{ID: "x"})
	if c := r.PluginCount(); c != 1 {
		t.Fatalf("expected count 1, got %d", c)
	}
}

func TestResolveCachedAfterDirty(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	r.Register(Info{ID: "a"})
	order1, err := r.Resolve()
	if err != nil {
		t.Fatalf("first resolve: %v", err)
	}
	// Resolve again without changes — should use cache
	order2, err := r.Resolve()
	if err != nil {
		t.Fatalf("second resolve: %v", err)
	}
	if len(order1) != len(order2) {
		t.Fatalf("cached result has different length: %d vs %d", len(order1), len(order2))
	}
}

func TestRegisterClearsCache(t *testing.T) {
	t.Parallel()
	r := NewRegistry()
	r.Register(Info{ID: "a"})
	_, _ = r.Resolve()
	r.Register(Info{ID: "b"})
	// After new register, resolve should include b
	order, err := r.Resolve()
	if err != nil {
		t.Fatalf("error after re-register: %v", err)
	}
	if len(order) != 2 {
		t.Fatalf("expected 2 plugins after re-register, got %d", len(order))
	}
}
