package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"toolkit/apps/notification/daemon"
	"toolkit/apps/notification/internal"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/ui"
)

func newTestApp() *App {
	return &App{
		list:        NewNotificationList(),
		refreshTick: signal.New(0),
		stopPoll:    make(chan struct{}),
	}
}

func testPipelineForApp(t *testing.T, a *App) (*core.EventPipeline, render.InstanceKey) {
	t.Helper()
	vp := flex.Rect{Width: 480, Height: 600}
	node := a.Render(vp)
	node.InstanceKey = ui.InstanceKey(a.NodeIdentity())
	tree, _ := ui.Convert(node, context.Background(), nil, nil)

	_, regions := layout.LayoutNode(&tree.Root, vp)
	hits := make([]core.HitResult, len(regions))
	for i, r := range regions {
		hits[i] = core.HitResult{Target: render.InstanceKey(a.NodeIdentity()), Region: r}
	}

	pipeline := core.NewEventPipeline()
	for _, h := range hits {
		key := h.Region.InstanceKey
		if key == "" {
			key = h.Target
		}
		if key != "" && h.Region.AutoFocus {
			pipeline.SetAutoFocusTarget(key, true)
		}
	}
	pipeline.SetHandlerMap(tree.HandlerMap)
	pipeline.UpdateTree(hits)
	pipeline.PropagateStatus(&tree.Root)
	pipeline.PropagateFocus(&tree.Root)
	return pipeline, render.InstanceKey(a.NodeIdentity())
}

func TestApp_BlurDoesNotClose(t *testing.T) {
	t.Parallel()
	a := newTestApp()
	closed := false
	a.SetRequestClose(func() { closed = true })

	pipeline, appID := testPipelineForApp(t, a)
	pipeline.Process([]core.Event{{Type: core.EventBlur}}, appID)

	if closed {
		t.Fatal("blur closed app; want only outside click or explicit close")
	}
}

func TestApp_CloseEventCloses(t *testing.T) {
	t.Parallel()
	a := newTestApp()
	closed := false
	a.SetRequestClose(func() { closed = true })

	pipeline, appID := testPipelineForApp(t, a)
	pipeline.Process([]core.Event{{Type: core.EventClose}}, appID)

	if !closed {
		t.Fatal("close event did not request close")
	}
}

func TestApp_EscapeCloses(t *testing.T) {
	t.Parallel()
	a := newTestApp()
	closed := false
	a.SetRequestClose(func() { closed = true })

	a.handleKeyDown(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Escape"},
	})

	if !closed {
		t.Fatal("Escape did not request close")
	}
}

func TestApp_EscapeClosesThroughEventPipeline(t *testing.T) {
	t.Parallel()
	a := newTestApp()
	closed := false
	a.SetRequestClose(func() { closed = true })

	pipeline, appID := testPipelineForApp(t, a)
	pipeline.Process([]core.Event{{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Escape"},
	}}, appID)

	if !closed {
		t.Fatal("Escape key event did not request close through pipeline")
	}
}

func TestApp_CloseOnOutsideClickEnabled(t *testing.T) {
	t.Parallel()
	a := newTestApp()
	if !a.CloseOnOutsideClick() {
		t.Fatal("CloseOnOutsideClick = false, want true")
	}
}

func TestApp_CloseDoesNotPanicWithoutPollLoop(t *testing.T) {
	a := newTestApp()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = a.Close()
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Close blocked")
	}
}

func TestApp_CloseClearsDaemonNotifications(t *testing.T) {
	dir := t.TempDir()
	sock := filepath.Join(dir, "notification.sock")
	queueFile := filepath.Join(dir, internal.QueueFileName)
	q := daemon.NewQueue()
	q.Put(&internal.Notification{Application: "app", Summary: "message"})
	srv := daemon.NewServerWithQueueFile(q, sock, queueFile)
	if err := srv.Start(); err != nil {
		t.Fatalf("server start: %v", err)
	}
	t.Cleanup(srv.Shutdown)

	a := newTestApp()
	a.client = internal.NewClient(sock)
	if err := a.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if total, _ := q.Count(); total != 0 {
		t.Fatalf("queue count after close = %d, want 0", total)
	}
	loaded := daemon.LoadQueue(queueFile)
	if total, _ := loaded.Count(); total != 0 {
		t.Fatalf("persisted queue count after close = %d, want 0", total)
	}
}
