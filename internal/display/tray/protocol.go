package tray

const (
	SystemTraySelectionFormat    = "_NET_SYSTEM_TRAY_S%d"
	AtomNetSystemTrayOpcode      = "_NET_SYSTEM_TRAY_OPCODE"
	AtomNetSystemTrayMessageData = "_NET_SYSTEM_TRAY_MESSAGE_DATA"
	AtomManager                  = "MANAGER"
	AtomXEmbed                   = "_XEMBED"
	AtomXEmbedInfo               = "_XEMBED_INFO"
)

const (
	OpcodeRequestDock   = 0
	OpcodeBeginMessage  = 1
	OpcodeCancelMessage = 2
)

const (
	XEmbedEmbeddedNotify   = 0
	XEmbedWindowActivate   = 1
	XEmbedWindowDeactivate = 2
)

const (
	MessageDataSize = 20
)

const DefaultIconSize = 24
const DefaultSpacing = 4
