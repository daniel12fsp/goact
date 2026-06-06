package x11

import "toolkit/ferror"

// ErrX11Unavailable is returned by X11 adapter methods to indicate that
// the X11 platform driver is not available in this build.
//
// Under the default build (no build tags), the real XGB-backed driver is
// active and does not return this error for normal operations. Under the
// nox11 build tag, the stub driver returns ErrX11Unavailable for all
// driver operations.
var ErrX11Unavailable = ferror.Sentinel("x11", "NewDriver", "no_X11_build")
