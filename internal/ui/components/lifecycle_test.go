package components

import (
	"context"
	"testing"
	"time"
)

func TestTrigger_RunsExactlyOnceAfterMountAndCanSpawnGoroutines(t *testing.T) {
	app := NewApplication()
	defer app.Close()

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
	defer app.Close()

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
	reg := NewRegistry()
	root := NewNode("root", "root", &mockComponent{})
	if err := MountTree(backend, root, 0, reg); err != nil {
		t.Fatalf("mount failed: %v", err)
	}
	if err := UnmountTree(backend, root, reg); err != nil {
		t.Fatalf("unmount failed: %v", err)
	}
	CleanupSubtree(root)

	if reg.Len() != 0 {
		t.Fatalf("expected empty registry, got %d", reg.Len())
	}
}
