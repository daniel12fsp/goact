package registry

import (
	"errors"
	"testing"
)

func TestRegisterAndNewBackend(t *testing.T) {
	// Register a backend
	called := false
	RegisterBackend("test", func() (int, error) {
		called = true
		return 42, nil
	})

	got, err := NewBackend[int]("test")
	if err != nil {
		t.Fatalf("NewBackend error: %v", err)
	}
	if !called {
		t.Error("factory not called")
	}
	if got != 42 {
		t.Errorf("got %d, want 42", got)
	}
}

func TestNewBackend_Unknown(t *testing.T) {
	_, err := NewBackend[int]("nonexistent")
	if err == nil {
		t.Fatal("expected error for unknown backend")
	}
}

func TestNewBackend_FactoryReturnsError(t *testing.T) {
	RegisterBackend("bad", func() (int, error) {
		return 0, errors.New("boom")
	})

	_, err := NewBackend[int]("bad")
	if err == nil {
		t.Fatal("expected error from factory")
	}
	if err.Error() != "boom" {
		t.Errorf("expected 'boom', got %q", err.Error())
	}
}

func TestNewBackend_WrongType(t *testing.T) {
	RegisterBackend("string_backend", func() (string, error) {
		return "hello", nil
	})

	_, err := NewBackend[int]("string_backend")
	if err == nil {
		t.Fatal("expected type mismatch error")
	}
}

func TestRegisterBackend_Overwrite(t *testing.T) {
	RegisterBackend("overwrite", func() (int, error) { return 1, nil })
	RegisterBackend("overwrite", func() (int, error) { return 2, nil })

	got, err := NewBackend[int]("overwrite")
	if err != nil {
		t.Fatalf("NewBackend error: %v", err)
	}
	if got != 2 {
		t.Errorf("got %d, want 2 (overwritten)", got)
	}
}

// Test with a struct type to ensure generics work correctly
type testBackend struct{ Name string }

func TestRegisterBackend_StructType(t *testing.T) {
	RegisterBackend("struct", func() (testBackend, error) {
		return testBackend{Name: "test"}, nil
	})

	got, err := NewBackend[testBackend]("struct")
	if err != nil {
		t.Fatalf("NewBackend error: %v", err)
	}
	if got.Name != "test" {
		t.Errorf("got %q, want 'test'", got.Name)
	}
}

// Test concurrent registration safety
func TestRegisterBackend_Concurrent(t *testing.T) {
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			name := "concurrent_" + string(rune('a'+id))
			RegisterBackend(name, func() (int, error) { return id, nil })
			_, _ = NewBackend[int](name)
			done <- true
		}(i)
	}
	for i := 0; i < 10; i++ {
		<-done
	}
}
