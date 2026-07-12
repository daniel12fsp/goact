package testkit

import (
	"fmt"
)

// ErrUnsupported is returned by testkit components when a requested
// optional capability is not supported by the fake implementation.
var ErrUnsupported = fmt.Errorf("testkit: unsupported capability")
