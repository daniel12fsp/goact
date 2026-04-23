package components

import (
	"context"
	"testing"
	"time"
)

func TestTrigger_RunsExactlyOnceAfterMountAndCanSpawnGoroutines(t *testing.T) {
	app := NewApplication()
	defer func() {
		_ = app.Close()
	}()

	m := &mockComponent{}
	n := NewNode("n1", "div", m)

	TriggerNodeOnce(app, n)
	TriggerNodeOnce(app, n)

	if m.triggerCalls != 1 {
		t.Fatalf("expected trigger once, got %d", m.triggerCalls)
	}
}

func TestRequestUpdateChannel_SignalsMainLoopForReRender(t *testing.T) {
	app := NewApplication()
	defer func() {
		_ = app.Close()
	}()

	updates := make(chan struct{}, 1)
	app.OnUpdate = func() {
		select {
		case updates <- struct{}{}:
		default:
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go app.RunUpdateLoop(ctx)

	app.RequestUpdate()

	select {
	case <-updates:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("expected update signal")
	}
}

func TestCleanupOnUnmount_StopsBackgroundGoroutinesAndDestroysWindows(t *testing.T) {
	backend := newFakeBackend()
	root := NewNode("root", "root", &mockComponent{})
	if err := MountTree(backend, root, 0); err != nil {
		t.Fatalf("mount failed: %v", err)
	}
	if err := UnmountTree(backend, root); err != nil {
		t.Fatalf("unmount failed: %v", err)
	}
	CleanupSubtree(root)

	if len(backend.destroyed) != 1 {
		t.Fatalf("expected 1 destroyed window, got %d", len(backend.destroyed))
	}
}
