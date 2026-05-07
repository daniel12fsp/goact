// Package x11 provides X11-based system tray (traybar) support.
package x11

// Atom name constants for freedesktop.org system tray specification.
const (
	SystemTraySelectionFormat    = "_NET_SYSTEM_TRAY_S%d"
	AtomNetSystemTrayOpcode      = "_NET_SYSTEM_TRAY_OPCODE"
	AtomNetSystemTrayMessageData = "_NET_SYSTEM_TRAY_MESSAGE_DATA"
	AtomNetSystemTrayOrientation = "_NET_SYSTEM_TRAY_ORIENTATION"
	AtomNetSystemTrayColors      = "_NET_SYSTEM_TRAY_COLORS"
	AtomManager                  = "MANAGER"
	AtomXEmbed                   = "_XEMBED"
	AtomXEmbedInfo               = "_XEMBED_INFO"
)

// System tray client message opcodes.
const (
	OpcodeRequestDock   = 0
	OpcodeBeginMessage  = 1
	OpcodeCancelMessage = 2
)

// XEmbed protocol opcodes.
const (
	XEmbedEmbeddedNotify   = 0
	XEmbedWindowActivate   = 1
	XEmbedWindowDeactivate = 2
)

// XEmbed protocol constants.
const (
	XEmbedVersion              = 0
	TrayOrientationHorz        = 0
	XEmbedMappedFlag    uint32 = 1
)

// MessageDataSize is the size in bytes of the system tray message data union.
const (
	MessageDataSize = 20
)

// DefaultIconSize is the default tray icon size in pixels.
const DefaultIconSize = 24

// DefaultSpacing is the default spacing between tray icons in pixels.
const DefaultSpacing = 4
