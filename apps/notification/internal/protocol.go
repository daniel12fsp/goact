package internal

const (
	DefaultSocketPath = "/tmp/rofi_notification_daemon"
	DefaultQueueDir   = "~/.cache/rofication"
	QueueFileName     = "notifications.json"
)

var (
	AllowedToExpire    = []string{"notify-send"}
	SingleNotification = []string{"VLC media player"}
)

// Socket commands (no colon suffix — colon added during send).
const (
	CmdNum   = "num"
	CmdList  = "list"
	CmdDel   = "del"
	CmdDelM  = "delm"
	CmdDelA  = "dela"
	CmdSee   = "see"
	CmdClear = "clear"
)
