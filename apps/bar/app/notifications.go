package app

import (
	"fmt"

	"toolkit/apps/bar/app/services"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

// Notifications renders the unread notification count from notification-daemon.
type Notifications struct {
	Total    *signal.Signal[int]
	Critical *signal.Signal[int]
	Err      *signal.Signal[bool]
	svc      services.NotificationService

	lastTotal, lastCritical, lastErr int
	cached                           *ui.Node
}

// NewNotifications creates a notification count component.
func NewNotifications(svc services.NotificationService) *Notifications {
	return &Notifications{
		Total:    signal.New(0),
		Critical: signal.New(0),
		Err:      signal.New(false),
		svc:      svc,
	}
}

// Update applies a daemon count result. Errors render an ERR notification segment.
func (n *Notifications) Update(total, critical int, err bool) {
	if err {
		n.Err.Set(true)
		return
	}
	if total < 0 {
		total = 0
	}
	if critical < 0 {
		critical = 0
	}
	n.Total.Set(total)
	n.Critical.Set(critical)
	n.Err.Set(false)
}

// Render returns the notification count segment, or nil when no notifications exist.
func (n *Notifications) Render(_ interface{}) *ui.Node {
	if n.Total.Generation() == n.lastTotal && n.Critical.Generation() == n.lastCritical && n.Err.Generation() == n.lastErr && n.cached != nil {
		return n.cached
	}
	n.lastTotal = n.Total.Generation()
	n.lastCritical = n.Critical.Generation()
	n.lastErr = n.Err.Generation()

	if n.Err.Get() {
		n.cached = n.notificationRow("ERR", ui.Extend(notificationIconStyle, ui.Foreground(dangerRed)), errTextStyle)
		return n.cached
	}

	total := n.Total.Get()
	if total <= 0 {
		n.cached = nil
		return nil
	}

	critical := n.Critical.Get()
	iconStyle := notificationIconStyle
	textStyle := notificationTextStyle
	if critical > 0 {
		iconStyle = ui.Extend(notificationIconStyle, ui.Foreground(dangerRed))
		textStyle = criticalNotificationTextStyle
	}

	n.cached = n.notificationRow(fmt.Sprintf("%d", total), iconStyle, textStyle)
	return n.cached
}

func (n *Notifications) notificationRow(label string, iconStyle, textStyle styles.Descriptor) *ui.Node {
	return ui.Row([]ui.Option{
		ui.WithStyle(notificationSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:notifications"),
		ui.OnClick(func() {
			if n.svc == nil {
				return
			}
			if err := n.svc.LaunchViewer(); err != nil {
				core.EmitError("notification launch", err)
			}
		}),
	},
		ui.Image("notification.svg", ui.WithStyle(iconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize), ui.WithInstanceKey("bar:notifications-icon")),
		ui.Text(label, ui.WithStyle(textStyle), ui.ItemHeight(16)),
	)
}
