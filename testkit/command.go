package testkit

import (
	"errors"
	"fmt"
)

// ErrUnsupported is returned by testkit components when a requested
// optional capability is not supported by the fake implementation.
var ErrUnsupported = fmt.Errorf("testkit: unsupported capability")

// IsUnsupported reports whether err indicates an unsupported capability.
func IsUnsupported(err error) bool {
	return errors.Is(err, ErrUnsupported)
}
