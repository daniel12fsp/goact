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
	signal.Batch(func() {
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
	})
}

// Render returns the notification count segment, or nil when no notifications exist.
func (n *Notifications) Render(_ interface{}) *ui.Node {
	hasErr := n.Err.Get()
	total := n.Total.Get()
	critical := n.Critical.Get()

	if hasErr {
		return n.notificationRow("ERR", ui.Extend(notificationIconStyle, ui.Foreground(dangerRed)), errTextStyle)
	}

	if total <= 0 {
		return nil
	}

	iconStyle := notificationIconStyle
	textStyle := notificationTextStyle
	if critical > 0 {
		iconStyle = ui.Extend(notificationIconStyle, ui.Foreground(dangerRed))
		textStyle = criticalNotificationTextStyle
	}

	return n.notificationRow(fmt.Sprintf("%d", total), iconStyle, textStyle)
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
