// Package arena provides a bump allocator for per-frame temporary allocations.
// Allocations from an arena are freed in bulk by calling Reset — no individual
// free, no GC pressure. The backing buffer grows as needed.
//
// Arena is NOT safe for concurrent use. Each frame should use its own arena.
//
// #nosec G103 -- arena fundamentally uses unsafe.Pointer for bump allocation
package arena

import "unsafe"

// Arena is a bump allocator backed by a byte slice.
// Use Alloc[T] to allocate a single value of type T.
// Use AllocSlice[T] to allocate a slice of T.
// Call Reset to free all allocations at once.
type Arena struct {
	buf []byte
	off int
}

// DefaultSize is the initial backing buffer size (1 MiB).
const DefaultSize = 1 << 20

// New creates an arena with the default initial size.
func New() *Arena {
	return NewSize(DefaultSize)
}

// NewSize creates an arena with the given initial backing size in bytes.
func NewSize(size int) *Arena {
	return &Arena{buf: make([]byte, size)}
}

// Reset frees all allocations. The backing buffer is retained for reuse.
func (a *Arena) Reset() {
	a.off = 0
}

// Alloc allocates a single value of type T and returns a pointer to it.
// The value is zero-initialised. Panics if T is too large for the remaining
// space after growth (should never happen for reasonable types).
func Alloc[T any](a *Arena) *T {
	var zero T
	size := int(unsafe.Sizeof(zero))
	align := int(unsafe.Alignof(zero))
	return (*T)(a.alloc(size, align))
}

// AllocSlice allocates a slice of T with the given length and capacity.
// Both length and capacity are set to n. The slice elements are
// zero-initialised. Returns a nil slice if n == 0.
func AllocSlice[T any](a *Arena, n int) []T {
	if n == 0 {
		return nil
	}
	var zero T
	elemSize := int(unsafe.Sizeof(zero))
	elemAlign := int(unsafe.Alignof(zero))
	totalSize := elemSize * n

	ptr := a.alloc(totalSize, elemAlign)
	if ptr == nil {
		return nil
	}

	// Return a slice header pointing into the arena.
	// We use unsafe to construct the slice without a heap allocation.
	var s []T
	sh := (*sliceHeader)(unsafe.Pointer(&s))
	sh.data = ptr
	sh.len = n
	sh.cap = n
	return s
}

// sliceHeader mirrors reflect.SliceHeader for unsafe slice construction.
type sliceHeader struct {
	data unsafe.Pointer
	len  int
	cap  int
}

// alloc bumps the offset by the aligned size and returns a pointer to the
// allocated region. Grows the backing buffer if needed.
func (a *Arena) alloc(size, align int) unsafe.Pointer {
	// Align the current offset.
	aligned := (a.off + align - 1) &^ (align - 1)

	if aligned+size > len(a.buf) {
		a.grow(aligned + size)
		aligned = a.off // After grow, off is 0 and buf is fresh.
	}

	ptr := unsafe.Pointer(&a.buf[aligned])
	a.off = aligned + size

	// Zero the allocated region.
	clear(a.buf[aligned:a.off])

	return ptr
}

// grow replaces the backing buffer with a new one at least minSize bytes.
// The old buffer is discarded (all prior allocations are invalidated).
func (a *Arena) grow(minSize int) {
	newSize := len(a.buf) * 2
	if newSize < minSize {
		newSize = minSize
	}
	a.buf = make([]byte, newSize)
	a.off = 0
}

// Len returns the number of bytes currently allocated from the arena.
func (a *Arena) Len() int { return a.off }

// Cap returns the total capacity of the backing buffer.
func (a *Arena) Cap() int { return len(a.buf) }
