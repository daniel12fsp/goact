package theme

import "toolkit/styles"

// Resolver resolves theme-dependent values at runtime.
type Resolver interface {
	// Resolve returns the resolved style descriptor for the active theme.
	Resolve(id styles.ID) styles.Descriptor
	// Active returns the current theme ID.
	Active() ID
}
