package component

// Children holds a typed slice of child components sharing the same props type.
type Children[P any] struct {
	items []Component[P]
}

// NewChildren creates a Children container with the given items.
func NewChildren[P any](items ...Component[P]) Children[P] {
	c := Children[P]{}
	c.items = append(c.items, items...)
	return c
}

// Len returns the number of children.
func (c Children[P]) Len() int { return len(c.items) }

// At returns the child at index i. Returns nil Component[P] if out of bounds.
func (c Children[P]) At(i int) Component[P] {
	if i < 0 || i >= len(c.items) {
		var zero Component[P]
		return zero
	}
	return c.items[i]
}

// All returns the underlying slice of children.
func (c Children[P]) All() []Component[P] { return c.items }

// Append adds one or more children.
func (c *Children[P]) Append(items ...Component[P]) {
	c.items = append(c.items, items...)
}

// Remove removes the child at index i. Order is preserved.
func (c *Children[P]) Remove(i int) {
	if i < 0 || i >= len(c.items) {
		return
	}
	c.items = append(c.items[:i], c.items[i+1:]...)
}

// Each calls fn for every child.
func (c Children[P]) Each(fn func(idx int, child Component[P])) {
	for i, child := range c.items {
		fn(i, child)
	}
}
