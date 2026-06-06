package x11

import (
	"time"
	"toolkit/ferror"

	"toolkit/core"
)

// Sentinel errors for the X11 extension seam layer.
var (
	// ErrX11IMENotAvailable is returned when IME operations are attempted
	// but the platform IME support is not available.
	ErrX11IMENotAvailable = ferror.Sentinel("x11", "IME", "not_available")

	// ErrX11DnDNotAvailable is returned when drag-and-drop operations are
	// attempted but the XDND protocol is not available.
	ErrX11DnDNotAvailable = ferror.Sentinel("x11", "XDND", "not_available")

	// ErrX11ATSpiNotAvailable is returned when AT-SPI operations are
	// attempted but the accessibility bus is not available.
	ErrX11ATSpiNotAvailable = ferror.Sentinel("x11", "AT-SPI", "not_available")

	// ErrX11SHMNotAvailable is returned when MIT-SHM shared memory
	// operations are attempted but not available.
	ErrX11SHMNotAvailable = ferror.Sentinel("x11", "MIT-SHM", "not_available")

	// ErrX11RenderNotAvailable is returned when XRender operations are
	// attempted but not available.
	ErrX11RenderNotAvailable = ferror.Sentinel("x11", "XRender", "not_available")
)

// ---------------------------------------------------------------------------
// IME seam types for the X11 adapter layer.
// ---------------------------------------------------------------------------

// X11IMEEventType maps core.IMEEventType values to X11 IME protocol
// event types (e.g. XIM_COMMIT, XIM_PREEDIT_START).
type X11IMEEventType int

// IMEContext is an opaque handle representing an active IME input context
// on the X11 display connection.
type IMEContext struct {
	connectionID uint
	windowID     uint
	locale       string
}

// IMEStartFunc is an injectable seam for starting an IME input context.
type IMEStartFunc func(window uint, locale string) (*IMEContext, error)

// IMEStopFunc is an injectable seam for stopping an IME input context.
type IMEStopFunc func(ctx *IMEContext) error

// IMEForwardEventFunc is an injectable seam for forwarding a core.IMEEvent
// to the X11 IME server for processing.
type IMEForwardEventFunc func(ctx *IMEContext, evt core.IMEEvent) error

// IMESeams groups injectable function pointers for X11 IME operations.
// Each field can be replaced in tests with a fake to enable deterministic,
// display-independent verification.
type IMESeams struct {
	Start        IMEStartFunc
	Stop         IMEStopFunc
	ForwardEvent IMEForwardEventFunc
}

// DefaultIMESeams returns an IMESeams value wired to stub implementations
// that return ErrX11IMENotAvailable for all operations.
func DefaultIMESeams() IMESeams {
	return IMESeams{
		Start: func(window uint, locale string) (*IMEContext, error) {
			return nil, ErrX11IMENotAvailable
		},
		Stop: func(ctx *IMEContext) error {
			return ErrX11IMENotAvailable
		},
		ForwardEvent: func(ctx *IMEContext, evt core.IMEEvent) error {
			return ErrX11IMENotAvailable
		},
	}
}

// ---------------------------------------------------------------------------
// XDND (Drag-and-Drop) seam types for the X11 adapter layer.
// ---------------------------------------------------------------------------

// XDNDVersion is the protocol version negotiated with the XDND source/target.
type XDNDVersion int

// DragContext holds the state of an active XDND drag operation.
type DragContext struct {
	// SourceWindow is the X11 window ID of the drag source.
	SourceWindow uint
	// TargetWindow is the X11 window ID of the current drop target.
	TargetWindow uint
	// Version is the negotiated XDND protocol version.
	Version XDNDVersion
	// AcceptedActions is the bitmask of actions accepted by the target.
	AcceptedActions core.DragAction
	// MIMETypes is the list of available MIME types from the source.
	MIMETypes []string
}

// XDNDInitiateFunc is an injectable seam for sending XdndInitiate to a target.
type XDNDInitiateFunc func(ctx *DragContext) error

// XDNDRequestDataFunc is an injectable seam for requesting the drag data
// from the source via XdndPosition/XdndDrop.
type XDNDRequestDataFunc func(ctx *DragContext, mime string) ([]byte, error)

// XDNDEndFunc is an injectable seam for sending XdndFinished/XdndLeave
// to complete or abort the drag.
type XDNDEndFunc func(ctx *DragContext, success bool) error

// XDNDEnterFunc is an injectable seam for handling an XdndEnter event
// from a source window.
type XDNDEnterFunc func(sourceWindow uint, version XDNDVersion, mimeTypes []string) (*DragContext, error)

// XDNDPositionFunc is an injectable seam for handling an XdndPosition event,
// returning the accepted action.
type XDNDPositionFunc func(ctx *DragContext, x, y int, actions core.DragAction, keyState core.ModifierKeyState) (core.DragAction, error)

// XDNDDropFunc is an injectable seam for handling an XdndDrop event.
type XDNDDropFunc func(ctx *DragContext, x, y int) error

// XDNDLeaveFunc is an injectable seam for handling an XdndLeave event.
type XDNDLeaveFunc func(ctx *DragContext) error

// XDNDSeams groups injectable function pointers for X11 XDND operations.
type XDNDSeams struct {
	Initiate    XDNDInitiateFunc
	RequestData XDNDRequestDataFunc
	End         XDNDEndFunc
	Enter       XDNDEnterFunc
	Position    XDNDPositionFunc
	Drop        XDNDDropFunc
	Leave       XDNDLeaveFunc
}

// DefaultXDNDSeams returns an XDNDSeams value wired to stub implementations
// that return ErrX11DnDNotAvailable for all operations.
func DefaultXDNDSeams() XDNDSeams {
	return XDNDSeams{
		Initiate: func(ctx *DragContext) error {
			return ErrX11DnDNotAvailable
		},
		RequestData: func(ctx *DragContext, mime string) ([]byte, error) {
			return nil, ErrX11DnDNotAvailable
		},
		End: func(ctx *DragContext, success bool) error {
			return ErrX11DnDNotAvailable
		},
		Enter: func(sourceWindow uint, version XDNDVersion, mimeTypes []string) (*DragContext, error) {
			return nil, ErrX11DnDNotAvailable
		},
		Position: func(ctx *DragContext, x, y int, actions core.DragAction, keyState core.ModifierKeyState) (core.DragAction, error) {
			return 0, ErrX11DnDNotAvailable
		},
		Drop: func(ctx *DragContext, x, y int) error {
			return ErrX11DnDNotAvailable
		},
		Leave: func(ctx *DragContext) error {
			return ErrX11DnDNotAvailable
		},
	}
}

// ---------------------------------------------------------------------------
// AT-SPI seam types for the X11 adapter layer (Linux accessibility).
// ---------------------------------------------------------------------------

// DbusConnection is an opaque handle representing a D-Bus connection
// to the AT-SPI2 bus.
type DbusConnection struct {
	address string
}

// ATSpiRegisterFunc is an injectable seam for registering the toolkit's
// accessibility tree with the AT-SPI2 D-Bus daemon.
type ATSpiRegisterFunc func(conn *DbusConnection, root *core.ATSpiNode) error

// ATSpiUnregisterFunc is an injectable seam for unregistering from the
// AT-SPI2 bus.
type ATSpiUnregisterFunc func(conn *DbusConnection) error

// ATSpiEmitEventFunc is an injectable seam for emitting an accessible
// event over the AT-SPI2 bus.
type ATSpiEmitEventFunc func(conn *DbusConnection, event string, node *core.ATSpiNode) error

// ATSpiTreeUpdateFunc is an injectable seam for reporting tree structure
// changes (children added/removed) to the AT-SPI2 bus.
type ATSpiTreeUpdateFunc func(conn *DbusConnection, parent *core.ATSpiNode, child *core.ATSpiNode, added bool) error

// ATSpiSeams groups injectable function pointers for X11 AT-SPI2
// accessibility bus operations.
type ATSpiSeams struct {
	Register   ATSpiRegisterFunc
	Unregister ATSpiUnregisterFunc
	EmitEvent  ATSpiEmitEventFunc
	TreeUpdate ATSpiTreeUpdateFunc
}

// DefaultATSpiSeams returns an ATSpiSeams value wired to stub
// implementations that return ErrX11ATSpiNotAvailable.
func DefaultATSpiSeams() ATSpiSeams {
	return ATSpiSeams{
		Register: func(conn *DbusConnection, root *core.ATSpiNode) error {
			return ErrX11ATSpiNotAvailable
		},
		Unregister: func(conn *DbusConnection) error {
			return ErrX11ATSpiNotAvailable
		},
		EmitEvent: func(conn *DbusConnection, event string, node *core.ATSpiNode) error {
			return ErrX11ATSpiNotAvailable
		},
		TreeUpdate: func(conn *DbusConnection, parent, child *core.ATSpiNode, added bool) error {
			return ErrX11ATSpiNotAvailable
		},
	}
}

// ---------------------------------------------------------------------------
// Shared X11 memory (MIT-SHM) seam types.
// ---------------------------------------------------------------------------

// SHMCompletionCallback is called when an MIT-SHM PutImage or GetImage
// operation completes. The elapsed time can be used for diagnostic metrics.
type SHMCompletionCallback func(elapsed time.Duration, err error)

// SHMCreateSegmentFunc is an injectable seam for creating a shared memory
// segment suitable for MIT-SHM PutImage / GetImage operations.
type SHMCreateSegmentFunc func(width, height, depth int) (*core.X11SharedMemoryInfo, error)

// SHMDestroySegmentFunc is an injectable seam for detaching and removing
// a shared memory segment.
type SHMDestroySegmentFunc func(info *core.X11SharedMemoryInfo) error

// SHMPutImageFunc is an injectable seam for transferring pixel data to
// the X server via MIT-SHM PutImage. When cb is non-nil, it is called
// asynchronously upon completion.
type SHMPutImageFunc func(info *core.X11SharedMemoryInfo, data []byte, cb SHMCompletionCallback) error

// SHMGetImageFunc is an injectable seam for reading pixel data from the
// X server via MIT-SHM GetImage.
type SHMGetImageFunc func(info *core.X11SharedMemoryInfo) ([]byte, error)

// SHMSeams groups injectable function pointers for MIT-SHM shared memory
// operations in the X11 adapter.
type SHMSeams struct {
	CreateSegment  SHMCreateSegmentFunc
	DestroySegment SHMDestroySegmentFunc
	PutImage       SHMPutImageFunc
	GetImage       SHMGetImageFunc
}

// DefaultSHMSeams returns an SHMSeams value wired to stub implementations
// that return ErrX11SHMNotAvailable for all operations.
func DefaultSHMSeams() SHMSeams {
	return SHMSeams{
		CreateSegment: func(width, height, depth int) (*core.X11SharedMemoryInfo, error) {
			return nil, ErrX11SHMNotAvailable
		},
		DestroySegment: func(info *core.X11SharedMemoryInfo) error {
			return ErrX11SHMNotAvailable
		},
		PutImage: func(info *core.X11SharedMemoryInfo, data []byte, cb SHMCompletionCallback) error {
			return ErrX11SHMNotAvailable
		},
		GetImage: func(info *core.X11SharedMemoryInfo) ([]byte, error) {
			return nil, ErrX11SHMNotAvailable
		},
	}
}

// ---------------------------------------------------------------------------
// XRender seam types.
// ---------------------------------------------------------------------------

// XRenderCreatePictureFunc is an injectable seam for creating an XRender
// Picture object from a drawable.
type XRenderCreatePictureFunc func(drawable uint, width, height int) (*core.X11RenderPicture, error)

// XRenderFreePictureFunc is an injectable seam for freeing an XRender
// Picture object.
type XRenderFreePictureFunc func(pic *core.X11RenderPicture) error

// XRenderCompositeFunc is an injectable seam for compositing two XRender
// pictures together.
type XRenderCompositeFunc func(src, mask, dst *core.X11RenderPicture, srcX, srcY, maskX, maskY, dstX, dstY, width, height int) error

// XRenderFillRectangleFunc is an injectable seam for filling a rectangle
// on an XRender picture with a solid color.
type XRenderFillRectangleFunc func(dst *core.X11RenderPicture, x, y, width, height int, r, g, b, a uint16) error

// XRenderSeams groups injectable function pointers for XRender operations.
type XRenderSeams struct {
	CreatePicture XRenderCreatePictureFunc
	FreePicture   XRenderFreePictureFunc
	Composite     XRenderCompositeFunc
	FillRectangle XRenderFillRectangleFunc
}

// DefaultXRenderSeams returns an XRenderSeams value wired to stub
// implementations that return ErrX11RenderNotAvailable.
func DefaultXRenderSeams() XRenderSeams {
	return XRenderSeams{
		CreatePicture: func(drawable uint, width, height int) (*core.X11RenderPicture, error) {
			return nil, ErrX11RenderNotAvailable
		},
		FreePicture: func(pic *core.X11RenderPicture) error {
			return ErrX11RenderNotAvailable
		},
		Composite: func(src, mask, dst *core.X11RenderPicture, srcX, srcY, maskX, maskY, dstX, dstY, width, height int) error {
			return ErrX11RenderNotAvailable
		},
		FillRectangle: func(dst *core.X11RenderPicture, x, y, width, height int, r, g, b, a uint16) error {
			return ErrX11RenderNotAvailable
		},
	}
}
