package arena

import (
	"testing"
	"unsafe"
)

func TestAllocInt(t *testing.T) {
	a := NewSize(256)
	p := Alloc[int](a)
	*p = 42
	if *p != 42 {
		t.Fatalf("expected 42, got %d", *p)
	}
	if a.Len() == 0 {
		t.Fatal("expected non-zero allocation")
	}
}

func TestAllocSlice(t *testing.T) {
	a := NewSize(256)
	s := AllocSlice[int](a, 5)
	if len(s) != 5 || cap(s) != 5 {
		t.Fatalf("len=%d cap=%d, want 5", len(s), cap(s))
	}
	s[0] = 1
	s[4] = 42
	if s[4] != 42 {
		t.Fatalf("expected 42, got %d", s[4])
	}
}

func TestAllocZeroSlice(t *testing.T) {
	a := NewSize(256)
	s := AllocSlice[int](a, 0)
	if s != nil {
		t.Fatal("expected nil slice for n=0")
	}
}

func TestReset(t *testing.T) {
	a := NewSize(256)
	_ = Alloc[int](a)
	before := a.Len()
	if before == 0 {
		t.Fatal("expected non-zero len after alloc")
	}
	a.Reset()
	if a.Len() != 0 {
		t.Fatalf("expected 0 after reset, got %d", a.Len())
	}
}

func TestResetReuse(t *testing.T) {
	a := NewSize(256)
	p1 := Alloc[int](a)
	*p1 = 10
	a.Reset()
	p2 := Alloc[int](a)
	*p2 = 20
	if unsafeAdd(p1) != unsafeAdd(p2) {
		t.Fatal("expected same address after reset")
	}
	if *p2 != 20 {
		t.Fatalf("expected 20, got %d", *p2)
	}
	if *p1 != 20 {
		t.Fatalf("expected old pointer to show 20 (reused), got %d", *p1)
	}
}

func TestGrowth(t *testing.T) {
	a := NewSize(64) // Small initial size
	// Allocate bigger than initial.
	s := AllocSlice[byte](a, 128)
	if len(s) != 128 {
		t.Fatalf("expected 128, got %d", len(s))
	}
	if a.Cap() < 128 {
		t.Fatalf("expected capacity >= 128, got %d", a.Cap())
	}
}

func TestStructAlloc(t *testing.T) {
	type pair struct{ x, y int }
	a := NewSize(256)
	p := Alloc[pair](a)
	p.x = 1
	p.y = 2
	if p.x != 1 || p.y != 2 {
		t.Fatalf("got {%d, %d}, want {1, 2}", p.x, p.y)
	}
}

func TestNilSliceAlloc(t *testing.T) {
	a := NewSize(256)
	s := AllocSlice[int](a, 0)
	if s != nil {
		t.Fatal("AllocSlice with n=0 should return nil")
	}
}

func unsafeAdd(p *int) uintptr {
	return uintptr(unsafe.Pointer(p))
}
