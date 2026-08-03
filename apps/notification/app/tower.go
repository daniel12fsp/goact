package app

import (
	"fmt"
	"sync"
	"time"

	"toolkit/apps/notification/internal"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/ui"
)

const (
	appKey       = "notification-gui"
	headerHeight = 54
)

// Config configures the notification GUI.
type Config struct {
	SocketPath   string
	PollInterval time.Duration
}

// DefaultConfig returns the default configuration.
func DefaultConfig() Config {
	return Config{
		SocketPath:   internal.DefaultSocketPath,
		PollInterval: 2 * time.Second,
	}
}

// App is the notification GUI app implementing core.AppDefinition.
type App struct {
	client      *internal.Client
	list        *NotificationList
	refreshTick *signal.Signal[int]
	requestStop func()
	stopPoll    chan struct{}
	closeOnce   sync.Once
	closeErr    error
}

// New creates a notification GUI app.
func New(cfg Config) (*App, error) {
	client := internal.NewClient(cfg.SocketPath)
	list := NewNotificationList()

	a := &App{
		client:      client,
		list:        list,
		refreshTick: signal.New(0),
		stopPoll:    make(chan struct{}),
	}

	// Wire list callbacks.
	list.onDirty = func() { a.markDirty() }
	list.onActivate = func(n internal.Notification) {
		if err := client.See(n.ID); err != nil {
			core.EmitError("notification see", err)
		}
		a.requestClose()
	}
	list.onDismiss = func(n internal.Notification) {
		if err := client.Delete(n.ID); err != nil {
			core.EmitError("notification dismiss", err)
		}
		a.refresh()
	}

	// Initial load.
	a.refresh()

	// Start poll goroutine.
	go a.pollLoop(cfg.PollInterval)

	return a, nil
}

// DefaultSize returns default window dimensions.
func (a *App) DefaultSize() (string, string) { return "480px", "600px" }

// WindowPlacement returns PlaceFloatingCentered for an undecorated floating popup.
func (a *App) WindowPlacement() core.WindowPlacement { return core.PlaceFloatingCentered }

// CloseOnOutsideClick requests close only for real outside pointer clicks, not blur.
func (a *App) CloseOnOutsideClick() bool { return true }

// NodeIdentity returns the app identity for event routing.
func (a *App) NodeIdentity() string { return appKey }

// Close clears notifications and releases resources.
func (a *App) Close() error {
	a.closeOnce.Do(func() {
		if a.client != nil {
			if err := a.client.Clear(); err != nil {
				a.closeErr = fmt.Errorf("notification close clear: %w", err)
			}
		}
		close(a.stopPoll)
	})
	return a.closeErr
}

// SetRequestClose receives the framework runtime close callback.
func (a *App) SetRequestClose(fn func()) { a.requestStop = fn }

func (a *App) requestClose() {
	if a.requestStop != nil {
		a.requestStop()
	}
}

// Render returns the UI tree.
func (a *App) Render(vp flex.Rect) *ui.Node {
	_ = a.refreshTick.Get()
	listHeight := vp.Height - headerHeight
	if listHeight < 0 {
		listHeight = 0
	}
	a.list.Viewport.Set(flex.Rect{Width: vp.Width, Height: listHeight})

	return ui.Col([]ui.Option{
		ui.JustifyContent(flex.JustifyFlexStart),
		ui.AlignItems(flex.AlignItemsStretch),
		ui.WithAutoFocus(),
		ui.OnKeyDown(a.handleKeyDown),
		ui.OnClose(func(evt render.Event) { a.requestClose() }),
	},
		// Header bar.
		ui.Row([]ui.Option{
			ui.WithStyle(headerBar),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.ItemHeight(headerHeight - 1),
			ui.Gap(10),
		},
			ui.Rect(ui.WithStyle(headerDot), ui.ItemWidth(11), ui.ItemHeight(11)),
			ui.Text("Notifications", ui.WithStyle(headerTitle), ui.ItemHeight(24), ui.ItemWidth(202)),
			ui.Spacer(ui.Grow(1), ui.ItemHeight(1)),
			ui.Text(fmt.Sprintf("%d unread", a.list.UnreadCount()), ui.WithStyle(headerUnreadPill), ui.ItemHeight(28), ui.ItemWidth(72)),
			ui.Button("Mark all read",
				ui.WithInstanceKey("notification:mark-all-read"),
				ui.WithStyle(headerActionButton),
				ui.WithHover(headerActionButtonHover),
				ui.ItemHeight(28),
				ui.ItemWidth(100),
				ui.OnClick(a.markAllRead),
			),
		),
		ui.Separator(ui.WithStyle(headerDivider), ui.ItemHeight(1)),

		// Notification list.
		ui.View([]ui.NodeChild{
			ui.Child(a.list),
		}, ui.WithStyle(listContainer), ui.Grow(1)),
	)
}

func (a *App) markDirty() {
	a.refreshTick.Set(a.refreshTick.Get() + 1)
}

func (a *App) refresh() {
	notifications, err := a.client.List()
	if err != nil {
		a.list.SetDaemonDown()
		a.markDirty()
		return
	}
	a.list.SetNotifications(notifications)
	a.markDirty()
}

func (a *App) markAllRead() {
	if a.client != nil {
		if err := a.client.Clear(); err != nil {
			core.EmitError("notification clear", err)
			return
		}
	}
	a.list.SetNotifications(nil)
	a.markDirty()
}

func (a *App) pollLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-a.stopPoll:
			return
		case <-ticker.C:
			a.refresh()
		}
	}
}

func (a *App) handleKeyDown(evt render.Event) {
	ce, ok := evt.(core.Event)
	if !ok || ce.Type != core.EventKeyDown {
		return
	}
	kd, ok := ce.Data.(core.KeyEventData)
	if !ok {
		return
	}

	switch kd.Key {
	case "Escape":
		a.requestClose()
	case "ArrowUp":
		a.list.MoveSelection(-1)
	case "ArrowDown":
		a.list.MoveSelection(1)
	case "Return", "KP_Enter", "Enter":
		if n, ok := a.list.Selected(); ok {
			if err := a.client.See(n.ID); err != nil {
				core.EmitError("notification see", err)
			}
			a.requestClose()
		}
	case "Delete", "BackSpace":
		if n, ok := a.list.Selected(); ok {
			if err := a.client.Delete(n.ID); err != nil {
				core.EmitError("notification dismiss", err)
			}
			a.refresh()
		}
	case "r":
		a.refresh()
	}
}
